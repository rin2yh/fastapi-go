package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"

	fastapi "github.com/rin2yh/go-fastapi-wasm2go"
)

type Item struct {
	Name      string   `json:"name" min_length:"1" description:"The item's name" validate:"trimmed"`
	Price     float64  `json:"price" gt:"0"`
	SalePrice *float64 `json:"sale_price" gt:"0"`
	Size      string   `json:"size" enum:"S,M,L" default:"M"`
	Tags      []string `json:"tags,omitempty"`
}

func (i *Item) Validate() error {
	if i.SalePrice != nil && *i.SalePrice >= i.Price {
		return &fastapi.ValidationError{Loc: []any{"sale_price"}, Msg: "sale_price must be below price", Type: "sale_price_too_high"}
	}
	return nil
}

func trimmed(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("must not be blank")
	}
	return s, nil
}

type User struct {
	Name string `json:"name"`
}

type Token struct {
	Bearer fastapi.HTTPCredentials `security:"bearer"`
}

type GetItem struct {
	ID int `path:"id" ge:"1"`
}

type CreateItem struct {
	Item Item `body:"item"`
	User User `depends:"current_user"`
}

type store struct {
	mu    sync.Mutex
	items []Item
}

func currentUser(_ context.Context, in Token) (User, error) {
	if in.Bearer.Credentials != "secret" {
		return User{}, &fastapi.HTTPError{Status: http.StatusUnauthorized, Detail: "bad token"}
	}
	return User{Name: "rin"}, nil
}

func (s *store) createItem(_ context.Context, in CreateItem) (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = append(s.items, in.Item)
	log.Printf("%s created %s", in.User.Name, in.Item.Name)
	return in.Item, nil
}

func (s *store) readItem(_ context.Context, in GetItem) (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if in.ID > len(s.items) {
		return Item{}, &fastapi.HTTPError{Status: http.StatusNotFound, Detail: "no such item"}
	}
	return s.items[in.ID-1], nil
}

func main() {
	app := fastapi.New(fastapi.Title("shop"), fastapi.Version("1.0.0"))
	app.Security("bearer", fastapi.HTTPBearer())
	app.Depends("current_user", currentUser)
	app.Validator("trimmed", trimmed)

	s := &store{}
	items := app.Group("/items", fastapi.Tags("items"))
	items.Post("", s.createItem, fastapi.Status(http.StatusCreated))
	items.Get("/{id}", s.readItem)

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
	log.Print("listening on http://localhost:8000")
	log.Fatal(http.ListenAndServe("localhost:8000", app))
}
