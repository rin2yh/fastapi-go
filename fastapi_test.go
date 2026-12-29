package fastapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type tItem struct {
	Name  string    `json:"name" min_length:"1"`
	Price float64   `json:"price" gt:"0"`
	Size  string    `json:"size" enum:"S,M" default:"M"`
	Tags  []string  `json:"tags"`
	Child *tItem    `json:"child"`
	At    time.Time `json:"at,omitzero"`
}
type tUser struct {
	Name string `json:"name"`
}

var userCalls atomic.Int64

func testApp(t testing.TB, workers int) *httptest.Server {
	t.Helper()
	app := New(Title("test"))
	app.Workers = workers
	app.CORS(map[string]any{"allow_origins": []string{"*"}})
	app.Security("bearer", HTTPBearer())
	app.Depends("user", func(_ context.Context, in struct {
		Token string `query:"token"`
	}) (tUser, error) {
		userCalls.Add(1)
		if in.Token == "bad" {
			return tUser{}, &HTTPError{Status: 401, Detail: "bad token", Header: map[string]string{"WWW-Authenticate": "x"}}
		}
		return tUser{in.Token}, nil
	})
	app.Depends("again", func(_ context.Context, in struct {
		User tUser `depends:"user"`
	}) (string, error) {
		return in.User.Name + "!", nil
	})
	app.Get("/items/{id}", func(_ context.Context, in struct {
		ID    int      `path:"id" ge:"1"`
		Q     string   `query:"q" default:"x"`
		Limit *int     `query:""`
		Tag   []string `query:"tag" default:"[]"`
		Agent string   `header:"X-Agent" default:""`
		Sess  string   `cookie:"sess" default:""`
	}) (map[string]any, error) {
		return map[string]any{"id": in.ID, "q": in.Q, "limit": in.Limit, "tag": in.Tag, "agent": in.Agent, "sess": in.Sess}, nil
	})
	app.Post("/items", func(_ context.Context, in struct {
		Item  tItem  `body:""`
		User  tUser  `depends:"user"`
		Again string `depends:"again"`
	}) (tItem, error) {
		in.Item.Name += "/" + in.Again
		return in.Item, nil
	}, Status(201))
	app.Post("/form", func(_ context.Context, in struct {
		A string `form:"a"`
		B int    `form:"b"`
	}) (string, error) {
		return fmt.Sprint(in.A, in.B), nil
	})
	app.Get("/me", func(_ context.Context, in struct {
		C HTTPCredentials `security:"bearer"`
	}) (string, error) {
		return in.C.Credentials, nil
	})
	app.Get("/boom", func(context.Context, None) (None, error) { return None{}, errors.New("boom") })
	app.Get("/panic", func(context.Context, None) (None, error) { panic("oh") })
	app.Get("/raw", func(ctx context.Context, _ None) (Response, error) {
		return Response{Status: 418, Header: http.Header{"Content-Type": {"text/x-tea"}}, Body: []byte(Request(ctx).URL.Path)}, nil
	})
	app.Get("/slow", func(ctx context.Context, _ None) (string, error) {
		time.Sleep(200 * time.Millisecond)
		return "ok", nil
	})
	app.Post("/len", func(_ context.Context, in struct {
		S string `body:""`
	}) (int, error) {
		return len(in.S), nil
	})
	app.Delete("/gone", func(context.Context, None) (None, error) { return None{}, nil }, Status(204), Require("user"))
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app)
	t.Cleanup(func() { srv.Close(); app.Close() })
	return srv
}

func do(t testing.TB, method, url, body string, headers ...string) (int, string, http.Header) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(b), res.Header
}

func TestFastAPI(t *testing.T) {
	srv := testApp(t, 1)
	for _, c := range []struct {
		name, method, path, body string
		headers                  []string
		status                   int
		want                     string
	}{
		{"path and defaults", "GET", "/items/3", "", nil, 200, `"q":"x"`},
		{"all sources", "GET", "/items/3?q=%E3%81%82&limit=5&tag=a&tag=b", "", []string{"X-Agent", "go", "Cookie", "sess=s1"}, 200, `"limit":5,`},
		{"path invalid", "GET", "/items/0", "", nil, 422, `"greater_than_equal"`},
		{"path not int", "GET", "/items/abc", "", nil, 422, `"int_parsing"`},
		{"int past 64 bits", "GET", "/items/99999999999999999999", "", nil, 422, `detail`},
		{"body", "POST", "/items?token=rin", `{"name":"a","price":"1.5","tags":["x"],"child":{"name":"b","price":2,"tags":[]},"at":"2026-01-02T03:04:05Z"}`, nil, 201, `"name":"a/rin!","price":1.5,"size":"M"`},
		{"body invalid", "POST", "/items?token=rin", `{"name":"","price":-1,"size":"XL"}`, nil, 422, `"string_too_short"`},
		{"dependency error", "POST", "/items?token=bad", `{"name":"a","price":1,"tags":[]}`, nil, 401, `"bad token"`},
		{"dependency missing", "POST", "/items", `{"name":"a","price":1,"tags":[]}`, nil, 422, `"token"`},
		{"form", "POST", "/form", "a=x&b=2", []string{"Content-Type", "application/x-www-form-urlencoded"}, 200, `"x2"`},
		{"security", "GET", "/me", "", []string{"Authorization", "Bearer tok"}, 200, `"tok"`},
		{"security missing", "GET", "/me", "", nil, 401, `Not authenticated`},
		{"handler error", "GET", "/boom", "", nil, 500, `Internal Server Error`},
		{"handler panic", "GET", "/panic", "", nil, 500, `Internal Server Error`},
		{"raw", "GET", "/raw", "", nil, 418, `/raw`},
		{"no content", "DELETE", "/gone?token=a", "", nil, 204, ``},
		{"route dependency", "DELETE", "/gone?token=bad", "", nil, 401, `bad token`},
		{"not found", "GET", "/nope", "", nil, 404, `"Not Found"`},
		{"method", "PUT", "/items/1", "", nil, 405, `Method Not Allowed`},
		{"docs", "GET", "/docs", "", nil, 200, `swagger-ui`},
		{"openapi", "GET", "/openapi.json", "", nil, 200, `"HTTPBearer"`},
		{"large body", "POST", "/len", `"` + strings.Repeat("a", 1<<20) + `"`, nil, 200, `1048576`},
	} {
		t.Run(c.name, func(t *testing.T) {
			status, body, _ := do(t, c.method, srv.URL+c.path, c.body, c.headers...)
			if status != c.status || !strings.Contains(body, c.want) {
				t.Errorf("got %d %s\nwant %d ...%s...", status, body, c.status, c.want)
			}
		})
	}
	t.Run("headers", func(t *testing.T) {
		_, _, h := do(t, "GET", srv.URL+"/raw", "", "Origin", "http://a")
		if h.Get("Content-Type") != "text/x-tea" || h.Get("Access-Control-Allow-Origin") != "*" {
			t.Error(h)
		}
	})
	t.Run("dependency runs once per request", func(t *testing.T) {
		before := userCalls.Load()
		do(t, "POST", srv.URL+"/items?token=a", `{"name":"a","price":1,"tags":[]}`)
		if n := userCalls.Load() - before; n != 1 {
			t.Errorf("%d calls", n)
		}
	})
	t.Run("one interpreter serves handlers in parallel", func(t *testing.T) {
		start := time.Now()
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				if status, body, _ := do(t, "GET", srv.URL+"/slow", ""); status != 200 {
					t.Error(status, body)
				}
			})
		}
		wg.Wait()
		if d := time.Since(start); d > time.Second {
			t.Errorf("20 handlers of 200ms took %v", d)
		}
	})
}

type tKey struct{}

// serve starts an application of one worker.
func serve(t testing.TB, app *App) string {
	t.Helper()
	app.Workers = 1
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app)
	t.Cleanup(func() { srv.Close(); app.Close() })
	return srv.URL
}

func TestMiddleware(t *testing.T) {
	errBoom := errors.New("boom")
	var seen atomic.Value // the error the middleware got from next
	release := make(chan struct{})
	var ran atomic.Bool
	app := New()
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
	app.Get("/http", func(context.Context, None) (None, error) { return None{}, &HTTPError{Status: 409, Detail: "taken"} })
	app.Get("/cookies", func(context.Context, None) (Response, error) {
		return Response{Header: http.Header{"Set-Cookie": {"a=1", "b=2"}}}, nil
	})
	app.Get("/wait", func(ctx context.Context, _ None) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	})
	app.Depends("slow", func(context.Context, None) (string, error) {
		<-release
		return "", nil
	})
	app.Get("/slow", func(_ context.Context, _ struct {
		S string `depends:"slow"`
	}) (string, error) {
		ran.Store(true)
		return "", nil
	})
	app.Middleware(func(ctx context.Context, next Next) (*Response, error) {
		r := Request(ctx)
		switch r.URL.Query().Get("mw") {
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
			seen.Store(err)
			return &Response{Status: 503, Body: []byte("recovered")}, nil
		case "timeout":
			short, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
			defer cancel()
			if _, err := next(short); errors.Is(err, context.DeadlineExceeded) {
				return &Response{Status: 504}, nil
			}
			return nil, errors.New("no timeout")
		case "timeout error":
			short, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
			defer cancel()
			return next(short)
		case "twice":
			res, err := next(ctx)
			if err != nil {
				return nil, err
			}
			if _, err := next(ctx); err == nil {
				return nil, errors.New("next ran twice")
			}
			return res, nil
		case "replace":
			res, err := next(ctx)
			if err != nil {
				return nil, err
			}
			res.Status, res.Body = 202, []byte("replaced")
			return res, nil
		}
		res, err := next(context.WithValue(ctx, tKey{}, r.Header.Get("X-Value")))
		if err != nil {
			return nil, err
		}
		res.Header.Set("X-Status", fmt.Sprint(res.Status))
		res.Header.Set("X-Type", res.Header.Get("Content-Type"))
		if r.URL.Query().Get("mw") == "status" {
			res.Status = 299
		}
		return res, nil
	})
	url := serve(t, app)

	for _, c := range []struct {
		name, method, path, body string
		status                   int
		want, header             string // header is X-Status
	}{
		{"context reaches handler and dependency", "GET", "/value", "", 200, `"v/v"`, "200"},
		{"status", "GET", "/value?mw=status", "", 299, `"v/v"`, "200"},
		{"not found", "GET", "/nope", "", 404, `Not Found`, "404"},
		{"invalid", "POST", "/len", `1`, 422, `string_type`, "422"},
		{"HTTPError of a handler", "GET", "/http", "", 409, `taken`, "409"},
		{"large body", "POST", "/len", `"` + strings.Repeat("a", 1<<20) + `"`, 200, `1048576`, "200"},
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
			if status != c.status || !strings.Contains(body, c.want) || h.Get("X-Status") != c.header {
				t.Errorf("got %d %.200s %v\nwant %d ...%s... %s", status, body, h, c.status, c.want, c.header)
			}
		})
	}
	t.Run("error of the handler", func(t *testing.T) {
		if err, _ := seen.Load().(error); !errors.Is(err, errBoom) {
			t.Error(err)
		}
	})
	t.Run("what is inside ends after a timeout", func(t *testing.T) {
		close(release)
		time.Sleep(100 * time.Millisecond)
		if ran.Load() {
			t.Error("the handler ran after the request ended")
		}
	})
	t.Run("original body and headers", func(t *testing.T) {
		if _, body, _ := do(t, "GET", url+"/large", ""); body != strings.Repeat("a", 1<<20) {
			t.Error(len(body))
		}
		_, _, h := do(t, "GET", url+"/cookies", "")
		if got := h.Values("Set-Cookie"); len(got) != 2 || got[0] != "a=1" || got[1] != "b=2" {
			t.Error(got)
		}
		if _, _, h := do(t, "GET", url+"/value", "", "X-Value", "v"); h.Get("X-Type") != "application/json" {
			t.Error(h)
		}
	})
}

func TestMiddlewareHeaders(t *testing.T) {
	const text = "\u3042\u00e9"
	app := New()
	app.GZip(nil)
	app.Get("/", func(context.Context, None) (Response, error) {
		return Response{Header: http.Header{"X-Inner": {text}}, Body: bytes.Repeat([]byte("a"), 5000)}, nil
	})
	app.Get("/http", func(context.Context, None) (None, error) {
		return None{}, &HTTPError{Status: 409, Header: map[string]string{"X-Inner": text}}
	})
	var inner atomic.Value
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
	url := serve(t, app)
	for _, path := range []string{"/", "/http", "/?replace"} {
		for _, echo := range []string{text, "\xe9"} {
			_, body, h := do(t, "GET", url+path, "", "X-Echo", echo)
			if h.Get("X-Echo") != echo || h.Get("X-Inner") != text || inner.Load() != text {
				t.Errorf("%s %q: %q %q", path, echo, h, inner.Load())
			}
			if path == "/?replace" && body != "short" {
				t.Errorf("%q", body)
			}
		}
	}
}

func TestMiddlewareNilResponseIsLogged(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	defer slog.SetDefault(old)
	out, err := respond(1, &function{name: "forgetful"}, nil)
	if err == nil || out.kind != 'V' || !strings.Contains(buf.String(), "forgetful") {
		t.Error(err, buf.String())
	}
}

// The last middleware added is the outermost, as in FastAPI.
func TestMiddlewareOrder(t *testing.T) {
	var mu sync.Mutex
	var log []string
	add := func(s string) { mu.Lock(); log = append(log, s); mu.Unlock() }
	app := New()
	app.Get("/", func(context.Context, None) (string, error) { add("handler"); return "", nil })
	mark := func(name string) Middleware {
		return func(ctx context.Context, next Next) (*Response, error) {
			add(name + " in")
			res, err := next(context.WithValue(ctx, tKey{}, name))
			if err != nil {
				return nil, err
			}
			add(name + " out, CORS " + res.Header.Get("Access-Control-Allow-Origin"))
			return res, nil
		}
	}
	app.Middleware(mark("a"))
	app.CORS(map[string]any{"allow_origins": []string{"*"}})
	app.Middleware(mark("b"))
	url := serve(t, app)
	if status, body, _ := do(t, "GET", url+"/", "", "Origin", "http://a"); status != 200 {
		t.Fatal(status, body)
	}
	mu.Lock()
	defer mu.Unlock()
	if got, want := strings.Join(log, "; "), "b in; a in; handler; a out, CORS ; b out, CORS *"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestStarletteMiddleware(t *testing.T) {
	hello := func(context.Context, None) (string, error) { return "hello", nil }
	t.Run("TrustedHost", func(t *testing.T) {
		app := New()
		app.Get("/", hello)
		app.TrustedHost(map[string]any{"allowed_hosts": []string{"127.0.0.1"}})
		url := serve(t, app)
		if status, body, _ := do(t, "GET", url, ""); status != 200 {
			t.Error(status, body)
		}
		if status, body, _ := do(t, "GET", strings.Replace(url, "127.0.0.1", "localhost", 1), ""); status != 400 {
			t.Error(status, body)
		}
	})
	t.Run("max_body_size", func(t *testing.T) {
		app := New(Arg("max_body_size", 10))
		app.Post("/", func(_ context.Context, in struct {
			S string `body:""`
		}) (int, error) {
			return len(in.S), nil
		})
		url := serve(t, app)
		if status, body, _ := do(t, "POST", url, `"short"`); status != 200 {
			t.Error(status, body)
		}
		if status, body, _ := do(t, "POST", url, `"longer than ten"`); status != 413 {
			t.Error(status, body)
		}
	})
	t.Run("HTTPSRedirect", func(t *testing.T) {
		app := New()
		app.Get("/", hello)
		app.HTTPSRedirect()
		url := serve(t, app)
		res, err := http.DefaultTransport.RoundTrip(httptest.NewRequest("GET", url+"/", nil))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if want := strings.Replace(url, "http:", "https:", 1) + "/"; res.StatusCode != 307 || res.Header.Get("Location") != want {
			t.Error(res.StatusCode, res.Header)
		}
	})
}

func BenchmarkGet(b *testing.B) {
	srv := testApp(b, 0)
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			res, err := http.Get(srv.URL + "/items/3")
			if err != nil {
				b.Error(err)
				return
			}
			_, _ = io.Copy(io.Discard, res.Body)
			res.Body.Close()
		}
	})
}

func BenchmarkPost(b *testing.B) {
	srv := testApp(b, 0)
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			res, err := http.Post(srv.URL+"/items?token=a", "application/json", bytes.NewBufferString(`{"name":"a","price":1,"tags":[]}`))
			if err != nil {
				b.Error(err)
				return
			}
			_, _ = io.Copy(io.Discard, res.Body)
			res.Body.Close()
		}
	})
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
