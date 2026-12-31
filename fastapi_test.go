package fastapi

import (
	"compress/gzip"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

type tCall struct {
	name, method, path string
	headers            []string
	status             int
	want               string
}

func (c tCall) check(t *testing.T, url string) {
	t.Helper()
	status, body, _ := do(t, c.method, url+c.path, "", c.headers...)
	if status != c.status || !strings.Contains(body, c.want) {
		t.Errorf("got %d %s\nwant %d ...%s...", status, body, c.status, c.want)
	}
}

func reply(s string) Handler[None, string] {
	return func(context.Context, None) (string, error) { return s, nil }
}

func oneWorker(opts ...Option) *App {
	app := New(opts...)
	app.Workers = 1
	return app
}

func TestArg(t *testing.T) {
	srv := startApp(t, oneWorker(Arg("docs_url", "/manual"), Arg("contact", map[string]any{"name": "rin"})))
	for _, c := range []tCall{
		{"given", "GET", "/manual", nil, 200, `swagger-ui`},
		{"replaces the default", "GET", "/docs", nil, 404, `Not Found`},
		{"object", "GET", "/openapi.json", nil, 200, `"contact":{"name":"rin"}`},
	} {
		t.Run(c.name, func(t *testing.T) { c.check(t, srv.URL) })
	}
}

func TestRouteArg(t *testing.T) {
	app := oneWorker()
	app.Get("/hidden", reply("hidden"), RouteArg("include_in_schema", false))
	srv := startApp(t, app)
	for _, c := range []tCall{
		{"still served", "GET", "/hidden", nil, 200, `"hidden"`},
		{"not in the schema", "GET", "/openapi.json", nil, 200, `"paths":{}`},
	} {
		t.Run(c.name, func(t *testing.T) { c.check(t, srv.URL) })
	}
}

func putAndPatch() *App {
	app := oneWorker()
	app.Put("/thing", reply("put"))
	app.Patch("/thing", reply("patch"))
	return app
}

func TestRouter_Put(t *testing.T) {
	tCall{"", "PUT", "/thing", nil, 200, `"put"`}.check(t, startApp(t, putAndPatch()).URL)
}

func TestRouter_Patch(t *testing.T) {
	tCall{"", "PATCH", "/thing", nil, 200, `"patch"`}.check(t, startApp(t, putAndPatch()).URL)
}

func TestRouter_Group(t *testing.T) {
	app := oneWorker()
	app.Depends("guard", func(_ context.Context, in struct {
		Pass string `query:"pass" default:""`
	}) (None, error) {
		if in.Pass != "yes" {
			return None{}, &HTTPError{Status: 403, Detail: "guarded"}
		}
		return None{}, nil
	})
	outer := app.Group("/outer", Tags("outer"), Require("guard"))
	outer.Group("/inner", Tags("inner")).Get("/leaf", reply("inner leaf"), Tags("leaf"))
	outer.Get("/leaf", reply("outer leaf"))
	srv := startApp(t, app)
	for _, c := range []tCall{
		{"prefix", "GET", "/outer/leaf?pass=yes", nil, 200, `"outer leaf"`},
		{"nested prefix", "GET", "/outer/inner/leaf?pass=yes", nil, 200, `"inner leaf"`},
		{"dependency", "GET", "/outer/leaf", nil, 403, `"guarded"`},
		{"nested dependency", "GET", "/outer/inner/leaf", nil, 403, `"guarded"`},
		{"tags", "GET", "/openapi.json", nil, 200, `"/outer/leaf":{"get":{"tags":["outer"],`},
		{"nested tags", "GET", "/openapi.json", nil, 200, `"/outer/inner/leaf":{"get":{"tags":["outer","inner","leaf"],`},
	} {
		t.Run(c.name, func(t *testing.T) { c.check(t, srv.URL) })
	}
}

func TestApp_Security(t *testing.T) {
	app := oneWorker()
	app.Security("basic", HTTPBasic())
	app.Security("key", APIKeyHeader("X-Key"))
	app.Security("oauth2", OAuth2PasswordBearer("login"))
	app.Get("/basic", func(_ context.Context, in struct {
		C BasicCredentials `security:"basic"`
	}) (string, error) {
		return in.C.Username + "/" + in.C.Password, nil
	})
	app.Get("/key", func(_ context.Context, in struct {
		Key string `security:"key"`
	}) (string, error) {
		return in.Key, nil
	})
	app.Get("/oauth2", func(_ context.Context, in struct {
		Token string `security:"oauth2"`
	}) (string, error) {
		return in.Token, nil
	})
	srv := startApp(t, app)
	for _, c := range []tCall{
		{"basic", "GET", "/basic", []string{"Authorization", "Basic cmluOnB3"}, 200, `"rin/pw"`},
		{"basic missing", "GET", "/basic", nil, 401, `Not authenticated`},
		{"api key", "GET", "/key", []string{"X-Key", "k1"}, 200, `"k1"`},
		{"api key missing", "GET", "/key", nil, 401, `Not authenticated`},
		{"oauth2", "GET", "/oauth2", []string{"Authorization", "Bearer tok"}, 200, `"tok"`},
		{"oauth2 missing", "GET", "/oauth2", nil, 401, `Not authenticated`},
		{"oauth2 token URL", "GET", "/openapi.json", nil, 200, `"tokenUrl":"login"`},
	} {
		t.Run(c.name, func(t *testing.T) { c.check(t, srv.URL) })
	}
}

func TestApp_GZip(t *testing.T) {
	app := oneWorker()
	app.GZip(map[string]any{"minimum_size": 100})
	large := strings.Repeat("a", 1000)
	app.Get("/small", reply("small"))
	app.Get("/large", reply(large))
	srv := startApp(t, app)
	for _, c := range []struct{ name, path, encoding, want string }{
		{"above minimum_size", "/large", "gzip", `"` + large + `"`},
		{"below minimum_size", "/small", "", `"small"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, body, h := do(t, "GET", srv.URL+c.path, "", "Accept-Encoding", "gzip")
			if got := h.Get("Content-Encoding"); got != c.encoding {
				t.Fatalf("Content-Encoding %q", got)
			}
			if c.encoding == "gzip" {
				r, err := gzip.NewReader(strings.NewReader(body))
				if err != nil {
					t.Fatal(err)
				}
				b, err := io.ReadAll(r)
				if err != nil {
					t.Fatal(err)
				}
				body = string(b)
			}
			if body != c.want {
				t.Errorf("got %s", body)
			}
		})
	}
}

type tSpan struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	Note  string    `json:"note" default:"" validate:"trimmed"`
}

func (s *tSpan) Validate() error {
	if !s.End.After(s.Start) {
		return &ValidationError{Loc: []any{"end"}, Msg: "end must be after {start}", Type: "span_order"}
	}
	if s.Note == "both" {
		return errors.Join(errors.New("first"), &ValidationError{Loc: []any{"note"}, Msg: "second"})
	}
	if s.Note == "panic" {
		panic("oh")
	}
	return nil
}

type tPlan struct {
	Name  string  `json:"name" validate:"trimmed,no_admin"`
	Spans []tSpan `json:"spans"`
	Nick  *string `json:"nick" validate:"trimmed"`
}

func validatedApp() *App {
	app := oneWorker()
	app.Validator("trimmed", func(s string) (string, error) { return strings.TrimSpace(s), nil })
	app.Validator("no_admin", func(s string) (string, error) {
		if s == "admin" {
			return "", errors.New("reserved")
		}
		return s, nil
	})
	app.Validator("even", func(n int) (int, error) {
		if n%2 != 0 {
			return 0, errors.New("odd")
		}
		return n, nil
	})
	app.Post("/spans", func(_ context.Context, in struct {
		Span tSpan `body:""`
	}) (tSpan, error) {
		return in.Span, nil
	})
	app.Post("/plans", func(_ context.Context, in struct {
		Plan tPlan `body:""`
	}) (tPlan, error) {
		return in.Plan, nil
	})
	app.Get("/even", func(_ context.Context, in struct {
		N int `query:"n" validate:"even"`
	}) (int, error) {
		return in.N, nil
	})
	return app
}

func TestApp_Validator(t *testing.T) {
	srv := startApp(t, validatedApp())
	span := `{"start":"2026-01-01T00:00:00Z","end":"2026-01-02T00:00:00Z"}`
	for _, c := range []struct {
		name, method, path, body string
		status                   int
		want                     string
	}{
		{"model passes", "POST", "/spans", span, 200, `"end":"2026-01-02T00:00:00Z"`},
		{"model fails at a field", "POST", "/spans", `{"start":"2026-01-02T00:00:00Z","end":"2026-01-01T00:00:00Z"}`, 422, `{"type":"span_order","loc":["body","end"],"msg":"end must be after {start}","input":"2026-01-01T00:00:00+00:00"}`},
		{"joined errors", "POST", "/spans", span[:len(span)-1] + `,"note":"both"}`, 422, `"loc":["body"],"msg":"Value error, first"`},
		{"joined errors, second", "POST", "/spans", span[:len(span)-1] + `,"note":"both"}`, 422, `"loc":["body","note"],"msg":"Value error, second","input":"both"`},
		{"model panics", "POST", "/spans", span[:len(span)-1] + `,"note":"panic"}`, 500, `Internal Server Error`},
		{"field rewrites", "POST", "/plans", `{"name":" a ","spans":[],"nick":" n "}`, 200, `{"name":"a","spans":[],"nick":"n"}`},
		{"field fails", "POST", "/plans", `{"name":"admin","spans":[]}`, 422, `{"type":"value_error","loc":["body","name"],"msg":"Value error, reserved","input":"admin"`},
		{"nested model fails", "POST", "/plans", `{"name":"a","spans":[` + span + `,{"start":"2026-01-02T00:00:00Z","end":"2026-01-01T00:00:00Z"}]}`, 422, `"loc":["body","spans",1,"end"]`},
		{"null skips the validator", "POST", "/plans", `{"name":"a","spans":[],"nick":null}`, 200, `"nick":null`},
		{"parameter passes", "GET", "/even?n=4", "", 200, `4`},
		{"parameter fails", "GET", "/even?n=3", "", 422, `"loc":["query","n"],"msg":"Value error, odd","input":3`},
		{"openapi", "GET", "/openapi.json", "", 200, `"tSpan"`},
		{"still serves", "POST", "/spans", span, 200, `"note":""`},
	} {
		t.Run(c.name, func(t *testing.T) {
			status, body, _ := do(t, c.method, srv.URL+c.path, c.body)
			if status != c.status || !strings.Contains(body, c.want) {
				t.Errorf("got %d %s\nwant %d ...%s...", status, body, c.status, c.want)
			}
		})
	}
}

func BenchmarkStart(b *testing.B) {
	for b.Loop() {
		app := New()
		app.Workers = 1
		app.Get("/", func(context.Context, None) (string, error) { return "", nil })
		if err := app.Start(); err != nil {
			b.Fatal(err)
		}
		app.Close()
	}
}
