package fastapi

import (
	"context"
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"reflect"
)

//go:embed errors.py
var errorsPy string

// ValidationError is FastAPI's RequestValidationError: a request that does not fit its declaration.
type ValidationError struct {
	Errors []ValidationDetail `json:"errors"`
}

// ValidationDetail is one entry of a ValidationError. Its JSON is the one FastAPI answers with.
type ValidationDetail struct {
	Type  string         `json:"type"`
	Loc   []any          `json:"loc"`
	Msg   string         `json:"msg"`
	Input jsontext.Value `json:"input,omitzero"`
	Ctx   map[string]any `json:"ctx,omitzero"`
}

func (e *ValidationError) Error() string {
	if len(e.Errors) == 1 {
		return fmt.Sprintf("validation error: %v: %s", e.Errors[0].Loc, e.Errors[0].Msg)
	}
	return fmt.Sprintf("%d validation errors", len(e.Errors))
}

// JSONResponse is v encoded as a Response.
func JSONResponse(status int, v any) (Response, error) {
	body, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		return Response{}, err
	}
	return Response{Status: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: body}, nil
}

// errorHandlers are the functions registered with ExceptionHandler.
type errorHandlers struct {
	spec       map[string]string // what errors.py registers: a kind of exception and a function id
	seen       map[reflect.Type]bool
	concrete   []errorMatch
	http       errorMatch
	interfaces []errorMatch
}

// errorMatch returns the call that answers err, or nil if err has another type.
type errorMatch func(err error) *function

// goErrorFn is the function id that stands for the handler matched to a request's own error.
const goErrorFn = "error"

// ExceptionHandler registers the function that answers errors of type E, as FastAPI's exception_handler.
//
//   - *ValidationError replaces the answer to an invalid request, 422.
//   - *HTTPError replaces the answer to every HTTPException: those returned by Go functions and
//     FastAPI's own, such as 404 for an unknown path.
//   - Any other type is matched, as by errors.As, against the errors handlers and dependencies return.
//     Concrete types come first, then *HTTPError, then interfaces, each in the order of registration.
//
// When h returns an *HTTPError, FastAPI's default answer to it is sent; any other error is a 500.
func (a *App) ExceptionHandler[E error](h func(ctx context.Context, err E) (Response, error)) {
	t, hs := reflect.TypeFor[E](), a.errors
	if hs.seen[t] {
		panic(fmt.Sprintf("fastapi: exception handler for %s registered twice", t))
	}
	hs.seen[t] = true
	name := "exception handler for " + t.String()
	// fromPython registers h for an exception FastAPI raises itself.
	fromPython := func(kind string) {
		f := &function{id: fmt.Sprintf("f%d", len(a.funcs)+1), name: name, spec: funcSpec{Name: kind, Params: []paramSpec{}}}
		f.call = func(ctx context.Context, args []byte) (any, error) {
			var e E
			if err := json.Unmarshal(args, &e); err != nil {
				return nil, err
			}
			return h(ctx, e)
		}
		a.funcs[f.id] = f
		hs.spec[kind] = f.id
	}
	hs.spec["go"] = goErrorFn
	match := func(err error) *function {
		e, ok := errors.AsType[E](err)
		if !ok {
			return nil
		}
		return &function{name: name, call: func(ctx context.Context, _ []byte) (any, error) { return h(ctx, e) }}
	}
	switch {
	case t == reflect.TypeFor[*HTTPError]():
		fromPython("http")
		hs.http = match
	case t.Kind() == reflect.Interface:
		hs.interfaces = append(hs.interfaces, match)
	default:
		if t == reflect.TypeFor[*ValidationError]() {
			fromPython("validation")
		}
		hs.concrete = append(hs.concrete, match)
	}
}

// match finds the handler of an error a Go function returned, or nil if FastAPI's default answers it.
func (hs *errorHandlers) match(err error) *function {
	if hs == nil {
		return nil
	}
	for _, m := range hs.concrete {
		if f := m(err); f != nil {
			return f
		}
	}
	if _, ok := errors.AsType[*HTTPError](err); ok {
		if hs.http == nil {
			return nil
		}
		return hs.http(err)
	}
	for _, m := range hs.interfaces {
		if f := m(err); f != nil {
			return f
		}
	}
	return nil
}
