package fastapi

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
)

type requestMeta struct {
	Method      string      `json:"method"`
	Path        string      `json:"path"`
	RawPath     string      `json:"raw_path"`
	Query       string      `json:"query"`
	HTTPVersion string      `json:"http_version"`
	Scheme      string      `json:"scheme"`
	Headers     [][2]string `json:"headers"`
	Client      any         `json:"client"`
	Server      any         `json:"server"`
	More        bool        `json:"more"`
}

var requestIDs atomic.Uint32

const bodyChunk = 64 << 10

func (a *App) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	fail := func(status int, err error) {
		slog.Error("fastapi: request failed", "method", r.Method, "path", r.URL.Path, "err", err)
		http.Error(rw, http.StatusText(status), status)
	}
	if err := a.Start(); err != nil {
		fail(http.StatusInternalServerError, err)
		return
	}
	w := a.pool.pick()
	if w == nil {
		fail(http.StatusServiceUnavailable, errors.New("no worker is running"))
		return
	}
	w.load.Add(1)
	defer w.load.Add(-1)

	first, more, err := readChunk(r.Body)
	if err != nil {
		http.Error(rw, "Bad Request", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithCancel(context.WithValue(r.Context(), requestKey{}, r))
	defer cancel()
	id := requestIDs.Add(1)
	x := &exchange{ctx: ctx, out: newQueue(), cleaned: make(chan struct{}, 1)}
	if err := w.add(id, x); err != nil {
		fail(http.StatusServiceUnavailable, err)
		return
	}
	defer w.remove(id)
	rc := http.NewResponseController(rw)
	started := false
	defer x.settle(w.dead, func() {
		if started {
			_ = rc.Flush()
		}
	})
	meta, err := json.Marshal(describe(r, more))
	if err != nil {
		http.Error(rw, "Bad Request", http.StatusBadRequest)
		return
	}
	w.in.push(frame{'R', id, meta, first})
	if more {
		_ = rc.EnableFullDuplex()
		go w.pump(id, r.Body)
	}

	for {
		f, ok := x.out.pop()
		if !ok {
			if started {
				_ = rc.Flush()
			}
			select {
			case <-x.out.signal:
			case <-ctx.Done():
				w.in.push(frame{kind: 'X', id: id})
				return
			case <-w.dead:
				if started {
					panic(http.ErrAbortHandler)
				}
				fail(http.StatusInternalServerError, errors.New("the interpreter ended"))
				return
			}
			continue
		}
		switch f.kind {
		case 'S':
			var s struct {
				Status  int         `json:"status"`
				Headers [][2]string `json:"headers"`
			}
			if err := json.Unmarshal(f.meta, &s); err != nil {
				fail(http.StatusInternalServerError, err)
				return
			}
			maps.Copy(rw.Header(), headerOf(s.Headers))
			rw.WriteHeader(s.Status)
			started = true
		case 'D':
			if _, err := rw.Write(f.body); err != nil {
				w.in.push(frame{kind: 'X', id: id})
				return
			}
		case 'E':
			return
		case 'F':
			if started {
				panic(http.ErrAbortHandler)
			}
			fail(http.StatusInternalServerError, errors.New("the application sent no response"))
			return
		}
	}
}

func readChunk(r io.Reader) ([]byte, bool, error) {
	b, err := io.ReadAll(io.LimitReader(r, bodyChunk))
	return b, len(b) == bodyChunk, err
}

func (w *worker) pump(id uint32, body io.Reader) {
	for more := true; more; {
		var chunk []byte
		var err error
		if chunk, more, err = readChunk(body); err != nil {
			w.in.push(frame{kind: 'X', id: id})
			return
		}
		meta := `{"more":false}`
		if more {
			meta = `{"more":true}`
		}
		w.in.push(frame{'B', id, []byte(meta), chunk})
	}
}

func describe(r *http.Request, more bool) requestMeta {
	m := requestMeta{
		Method: r.Method, Path: r.URL.Path, RawPath: r.URL.EscapedPath(), Query: r.URL.RawQuery,
		HTTPVersion: strconv.Itoa(r.ProtoMajor) + "." + strconv.Itoa(r.ProtoMinor),
		Scheme:      "http", Headers: [][2]string{{"host", r.Host}}, More: more,
	}
	if r.ProtoMajor >= 2 {
		m.HTTPVersion = strconv.Itoa(r.ProtoMajor)
	}
	if r.TLS != nil {
		m.Scheme = "https"
	}
	for k, vs := range r.Header {
		for _, v := range vs {
			m.Headers = append(m.Headers, [2]string{strings.ToLower(k), latin1(v)})
		}
	}
	m.Client = address(r.RemoteAddr)
	if a, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
		m.Server = address(a.String())
	}
	return m
}

func latin1(s string) string {
	for i := range len(s) {
		if s[i] >= 0x80 {
			rs := make([]rune, len(s))
			for j := range len(s) {
				rs[j] = rune(s[j])
			}
			return string(rs)
		}
	}
	return s
}

func headerOf(pairs [][2]string) http.Header {
	h := http.Header{}
	for _, p := range pairs {
		h.Add(p[0], fromLatin1(p[1]))
	}
	return h
}

func fromLatin1(s string) string {
	if strings.IndexFunc(s, func(r rune) bool { return r >= 0x80 }) < 0 {
		return s
	}
	b := make([]byte, 0, len(s))
	for _, r := range s {
		b = append(b, byte(r))
	}
	return string(b)
}

func address(s string) any {
	host, port, err := net.SplitHostPort(s)
	if err != nil {
		return nil
	}
	n, _ := strconv.Atoi(port)
	return []any{host, n}
}
