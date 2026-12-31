package fastapi

import (
	"context"
	"encoding/binary"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	"github.com/rin2yh/go-fastapi-wasm2go/internal/py"
	"github.com/rin2yh/go-fastapi-wasm2go/internal/pylib"
)

type frame struct {
	kind byte
	id   uint32
	meta []byte
	body []byte
}

func (f frame) encode() []byte {
	b := make([]byte, 0, 9+len(f.meta)+len(f.body))
	b = append(b, f.kind)
	b = binary.LittleEndian.AppendUint32(b, f.id)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(f.meta)))
	return append(append(b, f.meta...), f.body...)
}

func decodeFrame(b []byte) frame {
	n := 9 + binary.LittleEndian.Uint32(b[5:])
	return frame{b[0], binary.LittleEndian.Uint32(b[1:]), b[9:n], b[n:]}
}

type queue struct {
	mu     sync.Mutex
	items  []frame
	signal chan struct{}
}

func newQueue() *queue { return &queue{signal: make(chan struct{}, 1)} }

func (q *queue) push(f frame) {
	q.mu.Lock()
	q.items = append(q.items, f)
	q.mu.Unlock()
	select {
	case q.signal <- struct{}{}:
	default:
	}
}

func (q *queue) pop() (frame, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return frame{}, false
	}
	f := q.items[0]
	q.items[0] = frame{}
	q.items = q.items[1:]
	return f, true
}

type exchange struct {
	ctx context.Context
	out *queue

	onError *function

	mu       sync.Mutex
	inner    map[uint32]*inner
	failed   map[uint32]error
	cleanups []cleanup
	cleaning int
	cleaned  chan struct{}
	over     bool
	ended    bool
}

type cleanup struct {
	call uint32
	fn   *function
	run  func(err error)
}

type thrown struct {
	Call       uint32                  `json:"call"`
	HTTP       *HTTPError              `json:"http"`
	Validation *RequestValidationError `json:"validation"`
	Error      string                  `json:"error"`
}

var errEnded = errors.New("fastapi: the request ended before the cleanup")

func (x *exchange) later(c cleanup) bool {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.ended {
		return false
	}
	x.cleanups = append(x.cleanups, c)
	return true
}

func (x *exchange) take(call uint32) (cleanup, bool) {
	x.mu.Lock()
	defer x.mu.Unlock()
	i := len(x.cleanups) - 1
	if call != 0 {
		i = slices.IndexFunc(x.cleanups, func(c cleanup) bool { return c.call == call })
	}
	if i < 0 {
		return cleanup{}, false
	}
	c := x.cleanups[i]
	x.cleanups = slices.Delete(x.cleanups, i, i+1)
	x.cleaning++
	return c, true
}

func (x *exchange) run(c cleanup, err error) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("fastapi: panic", "func", c.fn.name, "panic", r, "stack", string(debug.Stack()))
		}
		x.mu.Lock()
		x.cleaning--
		x.mu.Unlock()
		x.notify()
	}()
	c.run(err)
}

func (x *exchange) notify() {
	select {
	case x.cleaned <- struct{}{}:
	default:
	}
}

func (x *exchange) finish() {
	x.mu.Lock()
	x.over = true
	x.mu.Unlock()
	x.notify()
}

func (x *exchange) settle(dead <-chan struct{}, flush func()) {
	for flushed := false; ; {
		x.mu.Lock()
		left, over := len(x.cleanups), x.over
		x.ended = left == 0 && x.cleaning == 0
		ended := x.ended
		x.mu.Unlock()
		switch {
		case ended:
			return
		case over && left > 0:
			for c, ok := x.take(0); ok; c, ok = x.take(0) {
				x.run(c, errEnded)
			}
			continue
		case !flushed:
			flush()
			flushed = true
		}
		select {
		case <-x.cleaned:
		case <-dead:
			dead = nil
			x.finish()
		}
	}
}

func (x *exchange) resolve(t *thrown) error {
	if t == nil {
		return nil
	}
	x.mu.Lock()
	err := x.failed[t.Call]
	x.mu.Unlock()
	switch {
	case err != nil:
		return err
	case t.HTTP != nil:
		return t.HTTP
	case t.Validation != nil:
		return t.Validation
	}
	return errors.New(t.Error)
}

type inner struct {
	ctx   context.Context
	reply chan frame
}

func (x *exchange) inside(middleware uint32) *inner {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.inner[middleware]
}

func (x *exchange) fail(call uint32, err error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.failed == nil {
		x.failed = map[uint32]error{}
	}
	x.failed[call] = err
}

func (x *exchange) next(ctx context.Context, w *worker, middleware uint32) (res *Response, raised bool, err error) {
	in := &inner{ctx, make(chan frame, 1)}
	x.mu.Lock()
	if x.inner[middleware] != nil {
		x.mu.Unlock()
		return nil, false, errors.New("fastapi: the middleware called next twice")
	}
	if x.inner == nil {
		x.inner = map[uint32]*inner{}
	}
	x.inner[middleware] = in
	x.mu.Unlock()
	w.in.push(frame{kind: 'N', id: middleware})
	var f frame
	select {
	case f = <-in.reply:
	case <-ctx.Done():
		return nil, false, ctx.Err()
	case <-x.ctx.Done():
		return nil, false, x.ctx.Err()
	}
	var r struct {
		Status  int         `json:"status"`
		Headers [][2]string `json:"headers"`
		Error   *string     `json:"error"`
		Call    uint32      `json:"call"`
	}
	if err := json.Unmarshal(f.meta, &r); err != nil {
		return nil, false, err
	}
	if r.Error != nil {
		x.mu.Lock()
		defer x.mu.Unlock()
		if err := x.failed[r.Call]; err != nil {
			return nil, true, err
		}
		return nil, true, errors.New(*r.Error)
	}
	res = &Response{Status: r.Status, Header: headerOf(r.Headers), from: middleware}
	res.encoding = res.Header.Get("Content-Encoding")
	return res, false, nil
}

type worker struct {
	funcs   map[string]*function
	in      *queue
	stop    chan struct{}
	dead    chan struct{}
	built   chan error
	load    atomic.Int64
	current []byte
	reply   []byte

	mu     sync.Mutex
	open   map[uint32]*exchange
	closed bool
}

var guestFS = sync.OnceValues(func() (base.FS, error) {
	fsys := base.NewMemFS()
	return fsys, errors.Join(
		fsys.MkdirAll("lib", 0o755), fsys.MkdirAll("app", 0o755), fsys.WriteFile("lib/python.zip", pylib.Zip, 0o444))
})

func startWorker(spec []byte, funcs map[string]*function) (*worker, error) {
	fsys, err := guestFS()
	if err != nil {
		return nil, err
	}
	w := &worker{
		funcs: funcs, in: newQueue(), stop: make(chan struct{}), dead: make(chan struct{}),
		built: make(chan error, 1), open: map[uint32]*exchange{},
	}
	w.in.push(frame{kind: 'A', body: spec})
	go w.run(fsys)
	select {
	case err := <-w.built:
		if err != nil {
			close(w.stop)
		}
		return w, err
	case <-w.dead:
		return nil, errors.New("fastapi: the interpreter ended while it started")
	}
}

func (w *worker) run(fsys base.FS) {
	wasi := base.NewWASI(base.WASIConfig{Stdout: os.Stdout, Stderr: os.Stderr, FS: fsys})
	var mod *base.Module
	defer func() {
		if r := recover(); r != nil {
			slog.Error("fastapi: the interpreter failed", "panic", r, "stack", string(debug.Stack()))
		}
		w.mu.Lock()
		w.closed = true
		w.mu.Unlock()
		close(w.dead)
		_ = wasi.CloseAll()
		if mod != nil {
			py.Release(mod)
		}
	}()
	image, err := booted()
	if err != nil {
		panic(err)
	}
	if mod, err = image.Start(wasi, w); err != nil {
		panic(err)
	}
	if exec(mod, "fastapigo_guest.build()") == 0 {
		exec(mod, "fastapigo_guest.serve()")
	}
}

func exec(m *base.Module, source string) int32 { return py.Exec(m, source) }

func (w *worker) Poll(_ *base.Module, ms int64) int32 {
	var timeout <-chan time.Time
	if ms > 0 {
		t := time.NewTimer(time.Duration(ms) * time.Millisecond)
		defer t.Stop()
		timeout = t.C
	}
	if w.reply != nil {
		w.current, w.reply = w.reply, nil
		return int32(len(w.current))
	}
	for {
		if f, ok := w.in.pop(); ok {
			w.current = f.encode()
			return int32(len(w.current))
		}
		if ms == 0 {
			return -1
		}
		select {
		case <-w.in.signal:
		case <-timeout:
			return -1
		case <-w.stop:
			return -2
		}
	}
}

func (w *worker) Read(m *base.Module, p int32) {
	copy(py.Memory(m)[uint32(p):], w.current)
	w.current = nil
}

func (w *worker) Send(m *base.Module, p, n int32) {
	b := make([]byte, n)
	copy(b, py.Memory(m)[uint32(p):])
	f := decodeFrame(b)
	switch f.kind {
	case 'U':
		var u struct {
			Error *string `json:"error"`
		}
		err := json.Unmarshal(f.meta, &u)
		if u.Error != nil {
			err = errors.New("fastapi: " + *u.Error)
		}
		select {
		case w.built <- err:
		default:
		}
	case 'C':
		go w.call(f)
	case 'N':
		var n struct {
			Middleware uint32 `json:"middleware"`
		}
		if err := json.Unmarshal(f.meta, &n); err != nil {
			panic(err)
		}
		if x := w.find(f.id); x != nil {
			if in := x.inside(n.Middleware); in != nil {
				in.reply <- f
			}
		}
	case 'K':
		w.reply = w.check(f).encode()
	case 'Q':
		if x := w.find(f.id); x != nil {
			x.finish()
		}
	default:
		if x := w.find(f.id); x != nil {
			x.out.push(f)
		}
	}
}

func (w *worker) call(f frame) {
	var c struct {
		Fn         string  `json:"fn"`
		RID        uint32  `json:"rid"`
		Middleware uint32  `json:"middleware"`
		Cleanup    uint32  `json:"cleanup"`
		Thrown     *thrown `json:"thrown"`
	}
	if err := json.Unmarshal(f.meta, &c); err != nil {
		w.in.push(answer(f.id, map[string]any{"error": err.Error()}))
		return
	}
	x := w.find(c.RID)
	if x == nil {
		w.in.push(answer(f.id, map[string]any{"error": "the request ended"}))
		return
	}
	if c.Cleanup != 0 {
		if made, ok := x.take(c.Cleanup); ok {
			x.run(made, x.resolve(c.Thrown))
		}
		w.in.push(answer(f.id, map[string]any{}))
		return
	}
	ctx := x.ctx
	if c.Middleware != 0 {
		if in := x.inside(c.Middleware); in != nil {
			ctx = in.ctx
		}
	}
	fn := w.funcs[c.Fn]
	if c.Fn == goErrorFn {
		fn = x.onError
	}
	out, err := result(f.id, fn, func() (frame, error) {
		if fn.wrap != nil {
			return wrapped(f.id, fn, ctx, x, w)
		}
		return called(f.id, fn, ctx, x, f.body)
	})
	if err != nil {
		x.fail(f.id, err)
	}
	w.in.push(out)
}

func (w *worker) check(f frame) (out frame) {
	var c struct {
		Fn string `json:"fn"`
	}
	if err := json.Unmarshal(f.meta, &c); err != nil || w.funcs[c.Fn] == nil {
		return answer(0, map[string]any{"error": "no validator " + c.Fn})
	}
	fn := w.funcs[c.Fn]
	defer func() {
		if r := recover(); r != nil {
			slog.Error("fastapi: panic", "func", fn.name, "panic", r, "stack", string(debug.Stack()))
			out = answer(0, map[string]any{"error": "panic"})
		}
	}()
	v, err := fn.call(context.Background(), f.body)
	if err != nil {
		return answer(0, map[string]any{"errors": lineErrors(err)})
	}
	if _, ok := v.(unchanged); ok {
		return frame{kind: 'V', meta: []byte(`{"same":true}`)}
	}
	return frame{kind: 'V', meta: []byte("{}"), body: v.(jsontext.Value)}
}

func lineErrors(err error) []*ValidationError {
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		var all []*ValidationError
		for _, e := range j.Unwrap() {
			all = append(all, lineErrors(e)...)
		}
		return all
	}
	e, ok := errors.AsType[*ValidationError](err)
	if !ok {
		e = &ValidationError{Msg: err.Error()}
	}
	loc := e.Loc
	if loc == nil {
		loc = []any{}
	}
	return []*ValidationError{{loc, e.Msg, e.Type}}
}

func answer(id uint32, meta any) frame {
	b, err := json.Marshal(meta)
	if err != nil {
		b = []byte(`{"error":"unencodable error"}`)
	}
	return frame{kind: 'V', id: id, meta: b}
}

func result(id uint32, fn *function, run func() (frame, error)) (out frame, err error) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("fastapi: panic", "func", fn.name, "panic", r, "stack", string(debug.Stack()))
			out, err = answer(id, map[string]any{"error": "panic"}), fmt.Errorf("panic: %v", r)
		}
	}()
	return run()
}

func failed(id uint32, fn *function, what string, err error) (frame, error) {
	slog.Error("fastapi: "+what, "func", fn.name, "err", err)
	return answer(id, map[string]any{"error": err.Error()}), err
}

func wrapped(id uint32, fn *function, ctx context.Context, x *exchange, w *worker) (frame, error) {
	type outcome struct {
		raised bool
		err    error
	}
	var inside atomic.Pointer[outcome]
	res, err := fn.wrap(ctx, func(ctx context.Context) (*Response, error) {
		res, raised, err := x.next(ctx, w, id)
		inside.CompareAndSwap(nil, &outcome{raised, err})
		return res, err
	})
	if err != nil {
		if got := inside.Load(); got != nil && got.raised && errors.Is(err, got.err) && err.Error() == got.err.Error() {
			return answer(id, map[string]any{"reraise": true}), err
		}
		return failed(id, fn, "middleware error", err)
	}
	if res != nil && res.from == id {
		if res.Body == nil {
			return answer(id, map[string]any{"keep": map[string]any{"status": statusOf(res), "headers": pairs(res.Header)}}), nil
		}
		if res.encoding != "" && res.Header.Get("Content-Encoding") == res.encoding {
			return respond(id, fn, res, "Content-Encoding")
		}
	}
	return respond(id, fn, res)
}

func called(id uint32, fn *function, ctx context.Context, x *exchange, args []byte) (frame, error) {
	v, err := fn.call(ctx, args)
	if err != nil {
		if f := fn.errs.match(err); f != nil {
			x.onError = f
			return answer(id, map[string]any{"error": map[string]bool{"handled": true}}), err
		}
		if he, ok := errors.AsType[*HTTPError](err); ok {
			sent := *he
			sent.Header = make(map[string]string, len(he.Header))
			for k, v := range he.Header {
				sent.Header[k] = latin1(v)
			}
			x.fail(id, err)
			return answer(id, map[string]any{"http": sent}), nil
		}
		return failed(id, fn, "handler error", err)
	}
	made, deferring := v.(deferred)
	if deferring {
		v = made.value
	}
	out, err := encode(id, fn, v)
	switch {
	case made.cleanup == nil:
	case err != nil:
		made.cleanup(err)
	case !x.later(cleanup{id, fn, made.cleanup}):
		made.cleanup(errEnded)
	}
	return out, err
}

func encode(id uint32, fn *function, v any) (frame, error) {
	switch v := v.(type) {
	case None:
		return frame{kind: 'V', id: id, meta: []byte("{}")}, nil
	case Response:
		return respond(id, fn, &v)
	case *Response:
		return respond(id, fn, v)
	}
	body, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		return failed(id, fn, "encoding the result", err)
	}
	return frame{kind: 'V', id: id, meta: []byte("{}"), body: body}, nil
}

func respond(id uint32, fn *function, r *Response, drop ...string) (frame, error) {
	if r == nil {
		return failed(id, fn, "no response", errors.New("nil Response"))
	}
	headers := pairs(r.Header, append(drop, "Content-Length")...)
	f := answer(id, map[string]any{"raw": map[string]any{"status": statusOf(r), "headers": headers}})
	f.body = r.Body
	return f, nil
}

func statusOf(r *Response) int {
	if r.Status == 0 {
		return http.StatusOK
	}
	return r.Status
}

func pairs(h http.Header, drop ...string) [][2]string {
	out := [][2]string{}
	for k, vs := range h {
		if slices.Contains(drop, http.CanonicalHeaderKey(k)) {
			continue
		}
		for _, v := range vs {
			out = append(out, [2]string{k, latin1(v)})
		}
	}
	return out
}

type pool struct {
	spec    []byte
	funcs   map[string]*function
	workers []atomic.Pointer[worker]
	done    chan struct{}
	once    sync.Once
	keepers sync.WaitGroup
}

func newPool(n int, spec []byte, funcs map[string]*function) (*pool, error) {
	p := &pool{spec: spec, funcs: funcs, workers: make([]atomic.Pointer[worker], n), done: make(chan struct{})}
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			w, err := startWorker(spec, funcs)
			if errs[i] = err; err == nil {
				p.workers[i].Store(w)
				p.keepers.Go(func() { p.keep(i, w) })
			}
		})
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			p.close()
			return nil, err
		}
	}
	return p, nil
}

func (p *pool) keep(i int, w *worker) {
	for {
		select {
		case <-p.done:
			close(w.stop)
			<-w.dead
			return
		case <-w.dead:
		}
		p.workers[i].Store(nil)
		next, err := startWorker(p.spec, p.funcs)
		if err != nil {
			slog.Error("fastapi: restarting a worker", "err", err)
			select {
			case <-p.done:
				return
			case <-time.After(time.Second):
				continue
			}
		}
		w = next
		p.workers[i].Store(w)
	}
}

func (p *pool) pick() *worker {
	var best *worker
	for i := range p.workers {
		if w := p.workers[i].Load(); w != nil && (best == nil || w.load.Load() < best.load.Load()) {
			best = w
		}
	}
	return best
}

func (p *pool) close() {
	p.once.Do(func() { close(p.done) })
	p.keepers.Wait()
}

func (w *worker) add(id uint32, x *exchange) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return fmt.Errorf("fastapi: the worker ended")
	}
	w.open[id] = x
	return nil
}

func (w *worker) find(id uint32) *exchange {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.open[id]
}

func (w *worker) remove(id uint32) {
	w.mu.Lock()
	delete(w.open, id)
	w.mu.Unlock()
}
