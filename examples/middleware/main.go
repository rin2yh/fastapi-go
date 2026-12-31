package main

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	fastapi "github.com/rin2yh/go-fastapi-wasm2go"
)

type requestIDKey struct{}

type Hello struct {
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

var requests atomic.Int64

func assignRequestID(ctx context.Context, next fastapi.Next) (*fastapi.Response, error) {
	id := strconv.FormatInt(requests.Add(1), 10)
	res, err := next(context.WithValue(ctx, requestIDKey{}, id))
	if err != nil {
		return nil, err
	}
	res.Header.Set("X-Request-ID", id)
	return res, nil
}

func requireKey(ctx context.Context, next fastapi.Next) (*fastapi.Response, error) {
	r := fastapi.Request(ctx)
	if r.URL.Path == "/hello" && r.Header.Get("X-Api-Key") != "secret" {
		body := []byte(`{"detail":"missing or wrong X-Api-Key"}`)
		return &fastapi.Response{Status: http.StatusUnauthorized, Header: http.Header{"Content-Type": {"application/json"}}, Body: body}, nil
	}
	return next(ctx)
}

func measureTime(ctx context.Context, next fastapi.Next) (*fastapi.Response, error) {
	start := time.Now()
	res, err := next(ctx)
	if err != nil {
		return nil, err
	}
	res.Header.Set("X-Process-Time", time.Since(start).String())
	return res, nil
}

func sayHello(ctx context.Context, _ fastapi.None) (Hello, error) {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return Hello{Message: "hello", RequestID: id}, nil
}

func main() {
	app := fastapi.New(fastapi.Title("middleware"))
	app.Get("/hello", sayHello)

	app.Middleware(assignRequestID)
	app.Middleware(requireKey)
	app.GZip(map[string]any{"minimum_size": 500})
	app.TrustedHost(map[string]any{"allowed_hosts": []string{"localhost", "127.0.0.1"}})
	app.Middleware(measureTime)

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
	log.Print("listening on http://localhost:8000")
	log.Fatal(http.ListenAndServe("localhost:8000", app))
}
