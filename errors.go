package fastapi

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"sync/atomic"
)

type ValidationError struct {
	Errors []ValidationDetail `json:"errors"`
}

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

func JSONResponse(status int, v any) (Response, error) {
	body, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		return Response{}, err
	}
	return Response{Status: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: body}, nil
}

type errorHandlers struct {
	spec       map[string]string
	seen       map[reflect.Type]bool
	concrete   []errorMatch
	http       errorMatch
	interfaces []errorMatch
	started    atomic.Bool
}

type errorMatch func(err error) *function

const goErrorFn = "error"

var raised = map[reflect.Type]string{
	reflect.TypeFor[*HTTPError]():       "http",
	reflect.TypeFor[*ValidationError](): "validation",
}

func (a *App) ExceptionHandler[E error](h func(ctx context.Context, err E) (Response, error)) {
	t, hs := reflect.TypeFor[E](), a.errors
	if hs.started.Load() {
		panic(fmt.Sprintf("fastapi: exception handler for %s registered after the app started", t))
	}
	if hs.seen[t] {
		panic(fmt.Sprintf("fastapi: exception handler for %s registered twice", t))
	}
	hs.seen[t] = true
	name := "exception handler for " + t.String()
	kind := raised[t]
	if kind != "" {
		hs.spec[kind] = a.add(&function{name: name, call: func(ctx context.Context, args []byte) (any, error) {
			var e E
			if err := json.Unmarshal(args, &e); err != nil {
				return nil, err
			}
			return h(ctx, e)
		}}).id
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
	case kind == "http":
		hs.http = match
	case t.Kind() == reflect.Interface:
		hs.interfaces = append(hs.interfaces, match)
	default:
		hs.concrete = append(hs.concrete, match)
	}
}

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
