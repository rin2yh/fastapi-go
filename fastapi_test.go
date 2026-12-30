package fastapi

import (
	"compress/gzip"
	"context"
	"io"
	"strings"
	"testing"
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
