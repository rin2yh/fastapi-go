package fastapi

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

type outOfStock struct{ SKU string }

func (e *outOfStock) Error() string { return "out of stock: " + e.SKU }

type plainError string

func (e plainError) Error() string { return string(e) }

func serve(t *testing.T, app *App) string {
	t.Helper()
	app.Workers = 1
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app)
	t.Cleanup(func() { srv.Close(); app.Close() })
	return srv.URL
}

// failing serves GET /{kind}, whose handler returns errs[kind], and GET /dep/{kind}, whose dependency does.
func failing(app *App, errs map[string]error) {
	type in struct {
		Kind string `path:"kind"`
	}
	fail := func(_ context.Context, in in) (string, error) { return "", errs[in.Kind] }
	app.Depends("fail", fail)
	app.Get("/dep/{kind}", func(context.Context, None) (string, error) { return "unreachable", nil }, Require("fail"))
	app.Get("/int/{n}", func(_ context.Context, in struct {
		N int `path:"n"`
	}) (int, error) {
		return in.N, nil
	})
	app.Get("/{kind}", fail)
}

type wantCase struct {
	path   string
	status int
	body   string
}

func check(t *testing.T, url string, cases []wantCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(strings.TrimPrefix(c.path, "/"), func(t *testing.T) {
			if status, body, _ := do(t, "GET", url+c.path, ""); status != c.status || strings.TrimSpace(body) != c.body {
				t.Errorf("got %d %s\nwant %d %s", status, body, c.status, c.body)
			}
		})
	}
}

func TestExceptionHandler(t *testing.T) {
	app := New()
	app.CORS(map[string]any{"allow_origins": []string{"*"}})
	failing(app, map[string]error{
		"stock":        &outOfStock{"a1"},
		"wrapped":      fmt.Errorf("order: %w", &outOfStock{"a2"}),
		"http":         &HTTPError{Status: 403, Detail: "no", Header: map[string]string{"X-Why": "z"}},
		"wrapped-http": fmt.Errorf("order: %w", &HTTPError{Status: 403, Detail: "no"}),
		"other":        errors.New("other"),
		"to-http":      plainError("http"),
		"to-error":     plainError("error"),
		"to-stock":     plainError("stock"),
		"to-panic":     plainError("panic"),
	})
	// Registered before the concrete types, to show that those still come first.
	app.ExceptionHandler(func(_ context.Context, err error) (Response, error) {
		return JSONResponse(503, "any: "+err.Error())
	})
	app.ExceptionHandler(func(ctx context.Context, err *outOfStock) (Response, error) {
		return JSONResponse(409, map[string]any{"sku": err.SKU, "path": Request(ctx).URL.Path})
	})
	app.ExceptionHandler(func(_ context.Context, err plainError) (Response, error) {
		switch err {
		case "http":
			return Response{}, &HTTPError{Status: 410, Detail: "gone"}
		case "stock":
			return Response{}, &outOfStock{"again"}
		case "panic":
			panic("oh")
		}
		return Response{}, errors.New("failed")
	})
	app.ExceptionHandler(func(_ context.Context, err *HTTPError) (Response, error) {
		return JSONResponse(err.Status, map[string]any{"message": err.Detail, "why": err.Header["x-why"] + err.Header["X-Why"]})
	})
	app.ExceptionHandler(func(_ context.Context, err *ValidationError) (Response, error) {
		return JSONResponse(400, err.Errors)
	})
	url := serve(t, app)

	check(t, url, []wantCase{
		{"/stock", 409, `{"path":"/stock","sku":"a1"}`},
		{"/wrapped", 409, `{"path":"/wrapped","sku":"a2"}`},
		{"/dep/stock", 409, `{"path":"/dep/stock","sku":"a1"}`},
		{"/http", 403, `{"message":"no","why":"z"}`},
		{"/dep/http", 403, `{"message":"no","why":"z"}`},
		{"/wrapped-http", 403, `{"message":"no","why":""}`},
		{"/no/such/path", 404, `{"message":"Not Found","why":""}`},
		{"/int/x", 400, `[{"type":"int_parsing","loc":["path","n"],"msg":"Input should be a valid integer, unable to parse string as an integer","input":"x"}]`},
		{"/other", 503, `"any: other"`},
		{"/to-http", 410, `{"detail":"gone"}`},
		{"/to-error", 500, "Internal Server Error"},
		{"/to-stock", 500, "Internal Server Error"},
		{"/to-panic", 500, "Internal Server Error"},
	})
	if _, _, h := do(t, "GET", url+"/stock", "", "Origin", "http://a"); h.Get("Access-Control-Allow-Origin") != "*" || h.Get("Content-Type") != "application/json" {
		t.Error(h)
	}
}

// Errors without a handler of their own keep FastAPI's answers.
func TestExceptionHandlerLeavesOthers(t *testing.T) {
	app := New()
	failing(app, map[string]error{"http": &HTTPError{Status: 403, Detail: "no"}, "other": errors.New("other")})
	app.ExceptionHandler(func(context.Context, *outOfStock) (Response, error) { return Response{Status: 409}, nil })
	check(t, serve(t, app), []wantCase{
		{"/http", 403, `{"detail":"no"}`},
		{"/other", 500, "Internal Server Error"},
		{"/no/such/path", 404, `{"detail":"Not Found"}`},
		{"/int/x", 422, `{"detail":[{"type":"int_parsing","loc":["path","n"],"msg":"Input should be a valid integer, unable to parse string as an integer","input":"x"}]}`},
	})
}

func TestExceptionHandlerTwice(t *testing.T) {
	app := New()
	h := func(context.Context, *outOfStock) (Response, error) { return Response{}, nil }
	app.ExceptionHandler(h)
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	app.ExceptionHandler(h)
}
