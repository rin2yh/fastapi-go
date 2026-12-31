package main

import (
	"context"
	"log"
	"net/http"

	fastapi "github.com/rin2yh/go-fastapi-wasm2go"
)

type Order struct {
	SKU   string `json:"sku" min_length:"1"`
	Count int    `json:"count" ge:"1"`
}

type CreateOrder struct {
	Order Order `body:"order"`
}

type OutOfStock struct {
	SKU string
}

func (e *OutOfStock) Error() string { return "out of stock: " + e.SKU }

type Problem struct {
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail any    `json:"detail,omitempty"`
}

func createOrder(_ context.Context, in CreateOrder) (Order, error) {
	if in.Order.SKU == "sold-out" {
		return Order{}, &OutOfStock{SKU: in.Order.SKU}
	}
	return in.Order, nil
}

func reportProblem(status int, title string, detail any) (fastapi.Response, error) {
	r, err := fastapi.JSONResponse(status, Problem{Title: title, Status: status, Detail: detail})
	if err != nil {
		return r, err
	}
	r.Header.Set("Content-Type", "application/problem+json")
	return r, nil
}

func reportOutOfStock(_ context.Context, err *OutOfStock) (fastapi.Response, error) {
	return reportProblem(http.StatusConflict, "Out of stock", err.SKU)
}

func reportInvalid(_ context.Context, err *fastapi.RequestValidationError) (fastapi.Response, error) {
	return reportProblem(http.StatusUnprocessableEntity, "Invalid request", err.Errors)
}

func reportHTTPError(_ context.Context, err *fastapi.HTTPError) (fastapi.Response, error) {
	r, rerr := reportProblem(err.Status, http.StatusText(err.Status), err.Detail)
	if rerr != nil {
		return r, rerr
	}
	for k, v := range err.Header {
		r.Header.Set(k, v)
	}
	return r, nil
}

func main() {
	app := fastapi.New(fastapi.Title("errors"), fastapi.Version("1.0.0"))
	app.Post("/orders", createOrder, fastapi.Status(http.StatusCreated))

	app.ExceptionHandler(reportOutOfStock)
	app.ExceptionHandler(reportInvalid)
	app.ExceptionHandler(reportHTTPError)

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
	log.Print("listening on http://localhost:8000")
	log.Fatal(http.ListenAndServe("localhost:8000", app))
}
