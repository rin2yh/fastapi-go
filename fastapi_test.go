package fastapi

import (
	"bytes"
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
