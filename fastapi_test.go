package fastapi

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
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
	t.Run("max_body_size", func(t *testing.T) {
		app := oneWorker(Arg("max_body_size", 10))
		app.Post("/", func(_ context.Context, in struct {
			S string `body:""`
		}) (int, error) {
			return len(in.S), nil
		})
		url := startApp(t, app).URL
		for _, c := range []struct {
			body   string
			status int
		}{
			{`"short"`, 200},
			{`"longer than ten"`, 413},
		} {
			if status, body, _ := do(t, "POST", url, c.body); status != c.status {
				t.Errorf("%s: %d %s", c.body, status, body)
			}
		}
	})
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

type tKey struct{}

var errBoom = errors.New("boom")

type tMiddleware struct {
	seen    atomic.Value
	release chan struct{}
	ran     atomic.Bool
}

func (m *tMiddleware) app() *App {
	app := oneWorker()
	app.Depends("value", func(ctx context.Context, _ None) (string, error) {
		s, _ := ctx.Value(tKey{}).(string)
		return s, nil
	})
	app.Get("/value", func(ctx context.Context, in struct {
		V string `depends:"value"`
	}) (string, error) {
		s, _ := ctx.Value(tKey{}).(string)
		return in.V + "/" + s, nil
	})
	app.Post("/len", func(_ context.Context, in struct {
		S string `body:""`
	}) (int, error) {
		return len(in.S), nil
	})
	app.Get("/large", func(context.Context, None) (Response, error) {
		return Response{Body: bytes.Repeat([]byte("a"), 1<<20)}, nil
	})
	app.Get("/boom", func(context.Context, None) (None, error) { return None{}, errBoom })
	app.Get("/http", func(context.Context, None) (None, error) {
		return None{}, &HTTPError{Status: 409, Detail: "taken"}
	})
	app.Get("/cookies", func(context.Context, None) (Response, error) {
		return Response{Header: http.Header{"Set-Cookie": {"a=1", "b=2"}}}, nil
	})
	app.Get("/wait", func(ctx context.Context, _ None) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	})
	app.Depends("slow", func(context.Context, None) (string, error) {
		<-m.release
		return "", nil
	})
	app.Get("/slow", func(_ context.Context, _ struct {
		S string `depends:"slow"`
	}) (string, error) {
		m.ran.Store(true)
		return "", nil
	})
	app.Middleware(m.run)
	return app
}

func (m *tMiddleware) run(ctx context.Context, next Next) (*Response, error) {
	r := Request(ctx)
	mode := r.URL.Query().Get("mw")
	switch mode {
	case "reject":
		return &Response{Status: 403, Header: http.Header{"X-Why": {"no"}}, Body: []byte("rejected")}, nil
	case "http error":
		return nil, &HTTPError{Status: 401, Detail: "bad"}
	case "panic":
		panic("oh")
	case "nil":
		return nil, nil
	case "recover":
		_, err := next(ctx)
		m.seen.Store(err)
		return &Response{Status: 503, Body: []byte("recovered")}, nil
	case "timeout", "timeout error":
		short, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
		defer cancel()
		res, err := next(short)
		if mode == "timeout" && errors.Is(err, context.DeadlineExceeded) {
			return &Response{Status: 504}, nil
		}
		return res, err
	}
	res, err := next(context.WithValue(ctx, tKey{}, r.Header.Get("X-Value")))
	if err != nil {
		return nil, err
	}
	switch mode {
	case "twice":
		if _, err := next(ctx); err == nil {
			return nil, errors.New("next ran twice")
		}
		return res, nil
	case "replace":
		res.Status, res.Body = 202, []byte("replaced")
		return res, nil
	case "status":
		res.Status = 299
	case "zero":
		res.Status = 0
	case "copy":
		out := *res
		res = &out
	}
	res.Header.Set("X-Status", fmt.Sprint(res.Status))
	res.Header.Set("X-Type", res.Header.Get("Content-Type"))
	return res, nil
}

func orderedApp(add func(string)) *App {
	mark := func(name string) Middleware {
		return func(ctx context.Context, next Next) (*Response, error) {
			add(name + " in")
			res, err := next(ctx)
			if err != nil {
				return nil, err
			}
			add(name + " out, CORS " + res.Header.Get("Access-Control-Allow-Origin"))
			return res, nil
		}
	}
	app := oneWorker()
	app.Get("/", func(context.Context, None) (string, error) {
		add("handler")
		return "", nil
	})
	app.Middleware(mark("a"))
	app.CORS(map[string]any{"allow_origins": []string{"*"}})
	app.Middleware(mark("b"))
	return app
}

func echoApp(text string, inner *atomic.Value) *App {
	app := oneWorker()
	app.GZip(nil)
	app.Get("/", func(context.Context, None) (Response, error) {
		return Response{Header: http.Header{"X-Inner": {text}}, Body: bytes.Repeat([]byte("a"), 5000)}, nil
	})
	app.Get("/http", func(context.Context, None) (None, error) {
		return None{}, &HTTPError{Status: 409, Header: map[string]string{"X-Inner": text}}
	})
	app.Middleware(func(ctx context.Context, next Next) (*Response, error) {
		res, err := next(ctx)
		if err != nil {
			return nil, err
		}
		inner.Store(res.Header.Get("X-Inner"))
		res.Header.Set("X-Echo", Request(ctx).Header.Get("X-Echo"))
		if Request(ctx).URL.Query().Has("replace") {
			res.Body = []byte("short")
		}
		return res, nil
	})
	return app
}

func TestApp_Middleware(t *testing.T) {
	m := &tMiddleware{release: make(chan struct{})}
	url := startApp(t, m.app()).URL
	for _, c := range []struct {
		name, method, path, body string
		status                   int
		want, xStatus            string
	}{
		{"context reaches handler and dependency", "GET", "/value", "", 200, `"v/v"`, "200"},
		{"status", "GET", "/value?mw=status", "", 299, `"v/v"`, "299"},
		{"status 0 means 200", "GET", "/value?mw=zero", "", 200, `"v/v"`, "0"},
		{"copy of the response keeps the body", "GET", "/value?mw=copy", "", 200, `"v/v"`, "200"},
		{"not found", "GET", "/nope", "", 404, `Not Found`, "404"},
		{"invalid", "POST", "/len", `1`, 422, `string_type`, "422"},
		{"HTTPError of a handler", "GET", "/http", "", 409, `taken`, "409"},
		{"large request body", "POST", "/len", `"` + strings.Repeat("a", 1<<20) + `"`, 200, `1048576`, "200"},
		{"large response body", "GET", "/large", "", 200, strings.Repeat("a", 1<<20), "200"},
		{"reject", "GET", "/value?mw=reject", "", 403, `rejected`, ""},
		{"replace", "GET", "/value?mw=replace", "", 202, `replaced`, ""},
		{"twice", "GET", "/cookies?mw=twice", "", 200, ``, ""},
		{"handler error", "GET", "/boom", "", 500, `Internal Server Error`, ""},
		{"handler error recovered", "GET", "/boom?mw=recover", "", 503, `recovered`, ""},
		{"HTTPError of a middleware", "GET", "/value?mw=http+error", "", 500, `Internal Server Error`, ""},
		{"panic", "GET", "/value?mw=panic", "", 500, `Internal Server Error`, ""},
		{"nil", "GET", "/value?mw=nil", "", 500, `Internal Server Error`, ""},
		{"timeout", "GET", "/slow?mw=timeout", "", 504, ``, ""},
		{"timeout error", "GET", "/wait?mw=timeout+error", "", 500, `Internal Server Error`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			status, body, h := do(t, c.method, url+c.path, c.body, "X-Value", "v")
			if status != c.status || !strings.Contains(body, c.want) || h.Get("X-Status") != c.xStatus {
				t.Errorf("got %d %.200s %v\nwant %d ...%.200s... %s", status, body, h, c.status, c.want, c.xStatus)
			}
		})
	}
	t.Run("next returns the error of the handler", func(t *testing.T) {
		if err, _ := m.seen.Load().(error); !errors.Is(err, errBoom) {
			t.Error(err)
		}
	})
	t.Run("what is inside ends after a timeout", func(t *testing.T) {
		close(m.release)
		time.Sleep(100 * time.Millisecond)
		if m.ran.Load() {
			t.Error("the handler ran after the request ended")
		}
	})
	t.Run("headers of the original response", func(t *testing.T) {
		_, _, h := do(t, "GET", url+"/cookies", "")
		if got := h.Values("Set-Cookie"); len(got) != 2 || got[0] != "a=1" || got[1] != "b=2" {
			t.Error(got)
		}
		if _, _, h := do(t, "GET", url+"/value", "", "X-Value", "v"); h.Get("X-Type") != "application/json" {
			t.Error(h)
		}
	})
	t.Run("the last one added is the outermost", func(t *testing.T) {
		var mu sync.Mutex
		var log []string
		srv := startApp(t, orderedApp(func(s string) { mu.Lock(); log = append(log, s); mu.Unlock() }))
		if status, body, _ := do(t, "GET", srv.URL+"/", "", "Origin", "http://a"); status != 200 {
			t.Fatal(status, body)
		}
		mu.Lock()
		defer mu.Unlock()
		if got, want := strings.Join(log, "; "), "b in; a in; handler; a out, CORS ; b out, CORS *"; got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
	})
	t.Run("header bytes", func(t *testing.T) {
		const text = "\u3042\u00e9"
		var inner atomic.Value
		srv := startApp(t, echoApp(text, &inner))
		for _, c := range []struct{ path, echo, body string }{
			{"/", text, ""},
			{"/", "\xe9", ""},
			{"/http", text, ""},
			{"/http", "\xe9", ""},
			{"/?replace", text, "short"},
			{"/?replace", "\xe9", "short"},
		} {
			_, body, h := do(t, "GET", srv.URL+c.path, "", "X-Echo", c.echo)
			if h.Get("X-Echo") != c.echo || h.Get("X-Inner") != text || inner.Load() != text {
				t.Errorf("%s %q: %q %q", c.path, c.echo, h, inner.Load())
			}
			if c.body != "" && body != c.body {
				t.Errorf("%s: body %q", c.path, body)
			}
		}
	})
}

func TestApp_TrustedHost(t *testing.T) {
	app := oneWorker()
	app.Get("/", reply("hello"))
	app.TrustedHost(map[string]any{"allowed_hosts": []string{"127.0.0.1"}})
	url := startApp(t, app).URL
	for _, c := range []struct {
		name, url string
		status    int
	}{
		{"allowed", url, 200},
		{"other host", strings.Replace(url, "127.0.0.1", "localhost", 1), 400},
	} {
		t.Run(c.name, func(t *testing.T) {
			if status, body, _ := do(t, "GET", c.url, ""); status != c.status {
				t.Error(status, body)
			}
		})
	}
}

func TestApp_HTTPSRedirect(t *testing.T) {
	app := oneWorker()
	app.Get("/", reply("hello"))
	app.HTTPSRedirect()
	url := startApp(t, app).URL
	res, err := http.DefaultTransport.RoundTrip(httptest.NewRequest("GET", url+"/", nil))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if want := strings.Replace(url, "http:", "https:", 1) + "/"; res.StatusCode != 307 || res.Header.Get("Location") != want {
		t.Error(res.StatusCode, res.Header)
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
