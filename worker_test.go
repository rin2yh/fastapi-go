package fastapi

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const patience = 10 * time.Second

func startApp(t testing.TB, app *App) *httptest.Server {
	t.Helper()
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app)
	t.Cleanup(func() { app.Close(); srv.Close() })
	return srv
}

func await(t testing.TB, what string, c <-chan struct{}) {
	t.Helper()
	select {
	case <-c:
	case <-time.After(patience):
		t.Fatalf("%s: timed out", what)
	}
}

func crash(t testing.TB, w *worker) {
	t.Helper()
	id := requestIDs.Add(1)
	if err := w.add(id, &exchange{ctx: context.Background()}); err != nil {
		t.Fatal(err)
	}
	meta, err := json.Marshal(describe(httptest.NewRequest("GET", "/ok", nil), false))
	if err != nil {
		t.Fatal(err)
	}
	w.in.push(frame{kind: 'R', id: id, meta: meta})
}

func waitApp() (app *App, started, cancelled chan struct{}) {
	started, cancelled = make(chan struct{}), make(chan struct{})
	app = New()
	app.Workers = 1
	app.Get("/ok", func(context.Context, None) (string, error) { return "ok", nil })
	app.Get("/wait", func(ctx context.Context, _ None) (string, error) {
		close(started)
		<-ctx.Done()
		close(cancelled)
		return "", ctx.Err()
	})
	return app, started, cancelled
}

func Test_pool_keep(t *testing.T) {
	app, started, cancelled := waitApp()
	srv := startApp(t, app)
	first := app.pool.workers[0].Load()

	status := make(chan int, 1)
	go func() {
		code, _, _ := do(t, "GET", srv.URL+"/wait", "")
		status <- code
	}()
	await(t, "the handler's start", started)
	crash(t, first)
	await(t, "the worker's end", first.dead)
	await(t, "the handler's cancellation", cancelled)
	if code := <-status; code != 500 {
		t.Errorf("the request in flight got %d", code)
	}

	for deadline := time.Now().Add(patience); ; time.Sleep(time.Millisecond) {
		if w := app.pool.workers[0].Load(); w != nil && w != first {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the worker was not replaced")
		}
	}
	if code, body, _ := do(t, "GET", srv.URL+"/ok", ""); code != 200 || body != `"ok"` {
		t.Errorf("after the restart: %d %s", code, body)
	}
}

func Test_pool_close(t *testing.T) {
	t.Run("a request is in flight", func(t *testing.T) {
		app, started, cancelled := waitApp()
		srv := startApp(t, app)
		status := make(chan int, 1)
		go func() {
			code, _, _ := do(t, "GET", srv.URL+"/wait", "")
			status <- code
		}()
		await(t, "the handler's start", started)

		closed := make(chan struct{})
		go func() { app.Close(); close(closed) }()
		await(t, "Close", closed)
		await(t, "the handler's cancellation", cancelled)
		if code := <-status; code != 500 {
			t.Errorf("the request in flight got %d", code)
		}
		if code, _, _ := do(t, "GET", srv.URL+"/ok", ""); code != 503 {
			t.Errorf("after Close: %d", code)
		}
		if err := app.Close(); err != nil {
			t.Errorf("second Close: %v", err)
		}
	})
	t.Run("workers are restarting", func(t *testing.T) {
		for range 20 {
			app, _, _ := waitApp()
			app.Workers = 4
			if err := app.Start(); err != nil {
				t.Fatal(err)
			}
			var first []*worker
			for i := range app.pool.workers {
				first = append(first, app.pool.workers[i].Load())
			}
			for _, w := range first {
				crash(t, w)
			}
			for i, w := range first {
				await(t, "the worker's end", w.dead)
				for i == 0 && (app.pool.workers[0].Load() == nil || app.pool.workers[0].Load() == w) {
					time.Sleep(10 * time.Microsecond)
				}
			}
			app.Close()
			for i := range app.pool.workers {
				if w := app.pool.workers[i].Load(); w != nil {
					select {
					case <-w.dead:
					default:
						t.Fatal("a worker outlived Close")
					}
				}
			}
		}
	})
}

func Test_respond(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	defer slog.SetDefault(old)
	out, err := respond(1, &function{name: "forgetful"}, nil)
	if err == nil || out.kind != 'V' || !strings.Contains(buf.String(), "forgetful") {
		t.Error(err, buf.String())
	}
}
