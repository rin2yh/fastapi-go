package fastapi

import (
	"compress/gzip"
	"context"
	"encoding/json/v2"
	"io"
	"strings"
	"testing"
)

// TestOptions checks that what Go sets reaches FastAPI. FastAPI's own behaviour is conformance's subject.
func TestOptions(t *testing.T) {
	app := New(Arg("docs_url", "/manual"), Arg("contact", map[string]any{"name": "rin"}))
	app.Workers = 1
	app.GZip(map[string]any{"minimum_size": 100})
	app.Security("basic", HTTPBasic())
	app.Security("key", APIKeyHeader("X-Key"))
	app.Security("oauth2", OAuth2PasswordBearer("login"))
	app.Depends("guard", func(_ context.Context, in struct {
		Pass string `query:"pass" default:""`
	}) (None, error) {
		if in.Pass != "yes" {
			return None{}, &HTTPError{Status: 403, Detail: "guarded"}
		}
		return None{}, nil
	})
	reply := func(s string) Handler[None, string] {
		return func(context.Context, None) (string, error) { return s, nil }
	}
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
	app.Put("/thing", reply("put"))
	app.Patch("/thing", reply("patch"))
	app.Get("/small", reply("small"))
	app.Get("/large", reply(strings.Repeat("a", 1000)))
	app.Get("/hidden", reply("hidden"), RouteArg("include_in_schema", false))
	outer := app.Group("/outer", Tags("outer"), Require("guard"))
	outer.Group("/inner", Tags("inner")).Get("/leaf", reply("leaf"), Tags("leaf"))
	outer.Get("/leaf", reply("outer leaf"))
	srv := startApp(t, app)

	for _, c := range []struct {
		name, method, path string
		headers            []string
		status             int
		want               string
	}{
		{"basic", "GET", "/basic", []string{"Authorization", "Basic cmluOnB3"}, 200, `"rin/pw"`},
		{"basic missing", "GET", "/basic", nil, 401, `Not authenticated`},
		{"api key", "GET", "/key", []string{"X-Key", "k1"}, 200, `"k1"`},
		{"api key missing", "GET", "/key", nil, 401, `Not authenticated`},
		{"oauth2", "GET", "/oauth2", []string{"Authorization", "Bearer tok"}, 200, `"tok"`},
		{"oauth2 missing", "GET", "/oauth2", nil, 401, `Not authenticated`},
		{"put", "PUT", "/thing", nil, 200, `"put"`},
		{"patch", "PATCH", "/thing", nil, 200, `"patch"`},
		{"group", "GET", "/outer/leaf?pass=yes", nil, 200, `"outer leaf"`},
		{"nested group", "GET", "/outer/inner/leaf?pass=yes", nil, 200, `"leaf"`},
		{"group dependency", "GET", "/outer/inner/leaf", nil, 403, `"guarded"`},
		{"app argument", "GET", "/manual", nil, 200, `swagger-ui`},
		{"app argument replaces the default", "GET", "/docs", nil, 404, `Not Found`},
		{"route argument", "GET", "/hidden", nil, 200, `"hidden"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			status, body, _ := do(t, c.method, srv.URL+c.path, "", c.headers...)
			if status != c.status || !strings.Contains(body, c.want) {
				t.Errorf("got %d %s\nwant %d ...%s...", status, body, c.status, c.want)
			}
		})
	}

	t.Run("gzip", func(t *testing.T) {
		_, body, h := do(t, "GET", srv.URL+"/large", "", "Accept-Encoding", "gzip")
		if h.Get("Content-Encoding") != "gzip" {
			t.Fatal(h)
		}
		r, err := gzip.NewReader(strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if b, err := io.ReadAll(r); err != nil || string(b) != `"`+strings.Repeat("a", 1000)+`"` {
			t.Errorf("%v %s", err, b)
		}
		if _, body, h := do(t, "GET", srv.URL+"/small", "", "Accept-Encoding", "gzip"); h.Get("Content-Encoding") != "" || body != `"small"` {
			t.Errorf("below minimum_size: %v %q", h, body)
		}
	})

	t.Run("openapi", func(t *testing.T) {
		_, body, _ := do(t, "GET", srv.URL+"/openapi.json", "")
		var doc struct {
			Info struct {
				Contact struct {
					Name string `json:"name"`
				} `json:"contact"`
			} `json:"info"`
			Paths map[string]map[string]struct {
				Tags []string `json:"tags"`
			} `json:"paths"`
			Components struct {
				Schemes map[string]struct {
					Type   string `json:"type"`
					Scheme string `json:"scheme"`
					Name   string `json:"name"`
					Flows  struct {
						Password struct {
							TokenURL string `json:"tokenUrl"`
						} `json:"password"`
					} `json:"flows"`
				} `json:"securitySchemes"`
			} `json:"components"`
		}
		if err := json.Unmarshal([]byte(body), &doc); err != nil {
			t.Fatal(err)
		}
		if doc.Info.Contact.Name != "rin" {
			t.Errorf("contact: %+v", doc.Info)
		}
		if _, ok := doc.Paths["/hidden"]; ok {
			t.Error("/hidden is in the schema")
		}
		if tags := strings.Join(doc.Paths["/outer/inner/leaf"]["get"].Tags, " "); tags != "outer inner leaf" {
			t.Errorf("nested tags: %s", tags)
		}
		if tags := strings.Join(doc.Paths["/outer/leaf"]["get"].Tags, " "); tags != "outer" {
			t.Errorf("outer tags: %s", tags)
		}
		s := doc.Components.Schemes
		if s["HTTPBasic"].Scheme != "basic" || s["APIKeyHeader"].Name != "X-Key" ||
			s["OAuth2PasswordBearer"].Flows.Password.TokenURL != "login" {
			t.Errorf("security schemes: %+v", s)
		}
	})
}
