// Command shop is a FastAPI application written in Go. Open http://localhost:8000/docs.
package main

import (
	"context"
	"log"
	"net/http"
	"sync"

	fastapi "github.com/rin2yh/go-fastapi-wasm2go"
)

type Item struct {
	Name  string   `json:"name" min_length:"1" description:"The item's name"`
	Price float64  `json:"price" gt:"0"`
	Size  string   `json:"size" enum:"S,M,L" default:"M"`
	Tags  []string `json:"tags,omitempty"`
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
