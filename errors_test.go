package fastapi

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

type outOfStock struct{ SKU string }

func (e *outOfStock) Error() string { return "out of stock: " + e.SKU }

type plainError string

func (e plainError) Error() string { return string(e) }

type reason struct {
	ID int64 `json:"id"`
}

type kindInput struct {
	Kind string `path:"kind"`
}

func failing(errs map[string]error) *App {
	app := oneWorker()
	fail := func(_ context.Context, in kindInput) (string, error) { return "", errs[in.Kind] }
	app.Depends("fail", fail)
	app.Get("/dep/{kind}", reply("unreachable"), Require("fail"))
	app.Get("/int/{n}", func(_ context.Context, in struct {
		N int `path:"n"`
	}) (int, error) {
		return in.N, nil
	})
	app.Get("/{kind}", fail)
	return app
}

func answerOutOfStock(ctx context.Context, err *outOfStock) (Response, error) {
	if err.SKU == "\xff" {
		return Response{Status: 409}, nil
	}
	return JSONResponse(409, map[string]any{"sku": err.SKU, "path": Request(ctx).URL.Path})
}

func answerPlainError(_ context.Context, err plainError) (Response, error) {
	switch err {
	case "http":
		return Response{}, &HTTPError{Status: 410, Detail: "gone"}
	case "stock":
		return Response{}, &outOfStock{"again"}
	case "panic":
		panic("oh")
	}
	return Response{}, errors.New("failed")
}

func answerHTTPError(_ context.Context, err *HTTPError) (Response, error) {
	if r, ok := err.Detail.(reason); ok {
		return JSONResponse(err.Status, r)
	}
	return JSONResponse(err.Status, map[string]any{"message": err.Detail, "why": err.Header["X-Why"]})
}

func handled() *App {
	errs := map[string]error{}
	errs["stock"] = &outOfStock{"a1"}
	errs["not-utf8"] = &outOfStock{"\xff"}
	errs["typed"] = &HTTPError{Status: 403, Detail: reason{9007199254740993}}
	errs["wrapped"] = fmt.Errorf("order: %w", &outOfStock{"a2"})
	errs["http"] = &HTTPError{Status: 403, Detail: "no", Header: map[string]string{"X-Why": "z"}}
	errs["wrapped-http"] = fmt.Errorf("order: %w", &HTTPError{Status: 403, Detail: "no"})
	errs["other"] = errors.New("other")
	errs["to-http"] = plainError("http")
	errs["to-error"] = plainError("error")
	errs["to-stock"] = plainError("stock")
	errs["to-panic"] = plainError("panic")
	app := failing(errs)
	app.CORS(map[string]any{"allow_origins": []string{"*"}})
	app.Middleware(func(ctx context.Context, next Next) (*Response, error) {
		res, err := next(ctx)
		if err == nil {
			res.Header.Set("X-Status", strconv.Itoa(res.Status))
		}
		return res, err
	})
	app.ExceptionHandler(func(_ context.Context, err error) (Response, error) {
		return JSONResponse(503, "any: "+err.Error())
	})
	app.ExceptionHandler(answerOutOfStock)
	app.ExceptionHandler(answerPlainError)
	app.ExceptionHandler(answerHTTPError)
	app.ExceptionHandler(func(_ context.Context, err *RequestValidationError) (Response, error) {
		return JSONResponse(400, err.Errors)
	})
	return app
}

func unhandled() *App {
	errs := map[string]error{}
	errs["http"] = &HTTPError{Status: 403, Detail: "no"}
	errs["other"] = errors.New("other")
	app := failing(errs)
	app.ExceptionHandler(func(context.Context, *outOfStock) (Response, error) { return Response{Status: 409}, nil })
	return app
}

func rejecting() *App {
	app := oneWorker()
	app.Post("/body", func(context.Context, struct {
		V tItem `body:""`
	}) (None, error) {
		return None{}, nil
	})
	app.Post("/int", func(context.Context, struct {
		V int `body:""`
	}) (None, error) {
		return None{}, nil
	})
	app.Post("/two", func(context.Context, struct {
		A int `body:"a"`
		B int `body:"b"`
	}) (None, error) {
		return None{}, nil
	})
	app.Post("/form", func(context.Context, struct {
		N int `form:"n"`
	}) (None, error) {
		return None{}, nil
	})
	app.ExceptionHandler(func(_ context.Context, err *RequestValidationError) (Response, error) {
		return JSONResponse(400, []any{err.Errors[0].Loc, err.Errors[0].Input})
	})
	return app
}

type tAnswer struct {
	name, path string
	status     int
	want       string
	body       string
	headers    []string
}

func (c tAnswer) check(t *testing.T, url string) {
	t.Helper()
	method := "GET"
	if c.body != "" {
		method = "POST"
	}
	status, body, _ := do(t, method, url+c.path, c.body, c.headers...)
	body = strings.ReplaceAll(strings.TrimSpace(body), "unable to unmarshal", "cannot unmarshal")
	if status != c.status || body != c.want {
		t.Errorf("got %d %s\nwant %d %s", status, body, c.status, c.want)
	}
}

func TestApp_ExceptionHandler(t *testing.T) {
	const tooLarge = "json: cannot unmarshal JSON number 99999999999999999999 into Go int: value out of range"
	const notInt = `{"type":"int_parsing","loc":["path","n"],"msg":"Input should be a valid integer, unable to parse string as an integer","input":"x"}`
	srv := startApp(t, handled())
	for _, c := range []tAnswer{
		{"own type", "/stock", 409, `{"path":"/stock","sku":"a1"}`, "", nil},
		{"own type, wrapped", "/wrapped", 409, `{"path":"/wrapped","sku":"a2"}`, "", nil},
		{"own type, from a dependency", "/dep/stock", 409, `{"path":"/dep/stock","sku":"a1"}`, "", nil},
		{"own type, empty answer", "/not-utf8", 409, "", "", nil},
		{"HTTPError", "/http", 403, `{"message":"no","why":"z"}`, "", nil},
		{"HTTPError, wrapped", "/wrapped-http", 403, `{"message":"no","why":""}`, "", nil},
		{"HTTPError, from a dependency", "/dep/http", 403, `{"message":"no","why":"z"}`, "", nil},
		{"HTTPError keeps the Go value of its detail", "/typed", 403, `{"id":9007199254740993}`, "", nil},
		{"404 of FastAPI", "/no/such/path", 404, `{"message":"Not Found","why":""}`, "", nil},
		{"422 of FastAPI", "/int/x", 400, "[" + notInt + "]", "", nil},
		{"422 of Go", "/int/99999999999999999999", 400, `[{"type":"value_error","loc":["path","n"],"msg":"` + tooLarge + `","input":99999999999999999999}]`, "", nil},
		{"interface, after the concrete types", "/other", 503, `"any: other"`, "", nil},
		{"handler returns an HTTPError", "/to-http", 410, `{"detail":"gone"}`, "", nil},
		{"handler returns an error", "/to-error", 500, "Internal Server Error", "", nil},
		{"handler returns a handled type", "/to-stock", 500, "Internal Server Error", "", nil},
		{"handler panics", "/to-panic", 500, "Internal Server Error", "", nil},
	} {
		t.Run(c.name, func(t *testing.T) { c.check(t, srv.URL) })
	}
	t.Run("the middleware sees the answer", func(t *testing.T) {
		_, _, h := do(t, "GET", srv.URL+"/stock", "", "Origin", "http://a")
		if h.Get("Access-Control-Allow-Origin") != "*" || h.Get("Content-Type") != "application/json" || h.Get("X-Status") != "409" {
			t.Error(h)
		}
	})

	unhandledApp := unhandled()
	plain := startApp(t, unhandledApp)
	for _, c := range []tAnswer{
		{"unhandled HTTPError", "/http", 403, `{"detail":"no"}`, "", nil},
		{"unhandled error", "/other", 500, "Internal Server Error", "", nil},
		{"unhandled 404", "/no/such/path", 404, `{"detail":"Not Found"}`, "", nil},
		{"unhandled 422 of FastAPI", "/int/x", 422, `{"detail":[` + notInt + `]}`, "", nil},
		{"unhandled 422 of Go", "/int/99999999999999999999", 422, `{"detail":"` + tooLarge + `"}`, "", nil},
	} {
		t.Run(c.name, func(t *testing.T) { c.check(t, plain.URL) })
	}

	inputs := startApp(t, rejecting())
	form, text := []string{"Content-Type", "application/x-www-form-urlencoded"}, []string{"Content-Type", "text/plain"}
	for _, c := range []tAnswer{
		{"input NaN", "/body", 400, `[["body","price"],"nan"]`, `{"name":"a","price":NaN,"tags":[]}`, nil},
		{"input lone surrogate", "/body", 400, `[["body","name"],["?"]]`, `{"name":["\ud800"],"price":1,"tags":[]}`, nil},
		{"input not UTF-8", "/body", 400, `[["body"],"` + "\ufffd" + `"]`, "\xff", text},
		{"input past 64 bits", "/int", 400, `[["body"],99999999999999999999]`, "99999999999999999999", nil},
		{"input of two bodies", "/two", 400, `[["body","b"],99999999999999999999]`, `{"a":1,"b":99999999999999999999}`, nil},
		{"input form", "/form", 400, `[["body","n"],"x"]`, "n=x", form},
		{"input form past 64 bits", "/form", 400, `[["body","n"],99999999999999999999]`, "n=99999999999999999999", form},
	} {
		t.Run(c.name, func(t *testing.T) { c.check(t, inputs.URL) })
	}

	twice := New()
	twice.ExceptionHandler(answerOutOfStock)
	for _, c := range []struct {
		name string
		app  *App
	}{
		{"registered twice", twice},
		{"registered after the start", unhandledApp},
	} {
		t.Run(c.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			c.app.ExceptionHandler(answerOutOfStock)
		})
	}
}

func TestJSONResponse(t *testing.T) {
	for _, c := range []struct {
		name string
		v    any
		want string
	}{
		{"object, keys in order", map[string]int{"b": 1, "a": 2}, `{"a":2,"b":1}`},
		{"string", "x", `"x"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, err := JSONResponse(418, c.v)
			if err != nil || r.Status != 418 || string(r.Body) != c.want || r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("got %v %d %s %v", err, r.Status, r.Body, r.Header)
			}
		})
	}
	t.Run("not encodable", func(t *testing.T) {
		if _, err := JSONResponse(200, make(chan int)); err == nil {
			t.Error("no error")
		}
	})
}

func TestRequestValidationError_Error(t *testing.T) {
	one := ValidationDetail{Type: "missing", Loc: []any{"query", "q"}, Msg: "Field required"}
	for _, c := range []struct {
		name string
		errs []ValidationDetail
		want string
	}{
		{"one", []ValidationDetail{one}, "validation error: [query q]: Field required"},
		{"several", []ValidationDetail{one, one}, "2 validation errors"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := (&RequestValidationError{c.errs}).Error(); got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}
