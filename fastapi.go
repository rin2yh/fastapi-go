package fastapi

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"
)

type None = struct{}

type HTTPError struct {
	Status int               `json:"status"`
	Detail any               `json:"detail"`
	Header map[string]string `json:"headers,omitempty"`
}

func (e *HTTPError) Error() string { return fmt.Sprintf("%d: %v", e.Status, e.Detail) }

type ValidationError struct {
	Loc  []any  `json:"loc"`
	Msg  string `json:"msg"`
	Type string `json:"type,omitempty"`
}

func (e *ValidationError) Error() string { return e.Msg }

type unchanged struct{}

type Response struct {
	Status int
	Header http.Header
	Body   []byte

	from     uint32
	encoding string
}

type function struct {
	id   string
	name string
	call func(ctx context.Context, args []byte) (any, error)
	wrap Middleware
	spec funcSpec
	errs *errorHandlers
}

type App struct {
	*Router
	Workers int
	args    map[string]any
	schemes map[string]schemeSpec
	deps    map[string]*function
	funcs   map[string]*function
	routes  []routeSpec
	middle  []middlewareSpec
	types   schema
	errors  *errorHandlers
	start   sync.Once
	started atomic.Bool
	err     error
	pool    *pool
}

type Option func(map[string]any)

func Arg(name string, value any) Option { return func(a map[string]any) { a[name] = value } }

func Title(s string) Option       { return Arg("title", s) }
func Version(s string) Option     { return Arg("version", s) }
func Description(s string) Option { return Arg("description", s) }

func New(opts ...Option) *App {
	a := &App{
		args: map[string]any{}, schemes: map[string]schemeSpec{}, deps: map[string]*function{},
		funcs: map[string]*function{}, types: newSchema(),
		errors: &errorHandlers{spec: map[string]string{}, seen: map[reflect.Type]bool{}},
	}
	a.Router = &Router{app: a}
	for _, o := range opts {
		o(a.args)
	}
	return a
}

type Router struct {
	app    *App
	prefix string
	opts   []RouteOption
}

func (r *Router) Group(prefix string, opts ...RouteOption) *Router {
	return &Router{app: r.app, prefix: r.prefix + prefix, opts: append(append([]RouteOption{}, r.opts...), opts...)}
}

type routeOptions struct {
	args map[string]any
	deps []string
}

type RouteOption func(*routeOptions)

func RouteArg(name string, value any) RouteOption {
	return func(o *routeOptions) { o.args[name] = value }
}

func Status(code int) RouteOption      { return RouteArg("status_code", code) }
func Summary(s string) RouteOption     { return RouteArg("summary", s) }
func Doc(s string) RouteOption         { return RouteArg("description", s) }
func OperationID(s string) RouteOption { return RouteArg("operation_id", s) }
func Deprecated() RouteOption          { return RouteArg("deprecated", true) }
func Tags(tags ...string) RouteOption {
	return func(o *routeOptions) {
		had, _ := o.args["tags"].([]string)
		o.args["tags"] = append(append([]string{}, had...), tags...)
	}
}

func Require(names ...string) RouteOption {
	return func(o *routeOptions) { o.deps = append(o.deps, names...) }
}

type Handler[In, Out any] = func(ctx context.Context, in In) (Out, error)

func (r *Router) Get[In, Out any](path string, h Handler[In, Out], opts ...RouteOption) {
	r.Handle(http.MethodGet, path, h, opts...)
}
func (r *Router) Post[In, Out any](path string, h Handler[In, Out], opts ...RouteOption) {
	r.Handle(http.MethodPost, path, h, opts...)
}
func (r *Router) Put[In, Out any](path string, h Handler[In, Out], opts ...RouteOption) {
	r.Handle(http.MethodPut, path, h, opts...)
}
func (r *Router) Patch[In, Out any](path string, h Handler[In, Out], opts ...RouteOption) {
	r.Handle(http.MethodPatch, path, h, opts...)
}
func (r *Router) Delete[In, Out any](path string, h Handler[In, Out], opts ...RouteOption) {
	r.Handle(http.MethodDelete, path, h, opts...)
}

func (r *Router) Handle[In, Out any](method, path string, h Handler[In, Out], opts ...RouteOption) {
	a := r.app
	path = r.prefix + path
	o := &routeOptions{args: map[string]any{}}
	for _, opt := range append(append([]RouteOption{}, r.opts...), opts...) {
		opt(o)
	}
	label := method + " " + path
	f := register(a, h, funcName(h, label), label)
	route := routeSpec{Method: method, Path: path, Fn: f.id, Opts: o.args, Dependencies: []string{}}
	for _, name := range o.deps {
		route.Dependencies = append(route.Dependencies, a.dependency(name).id)
	}
	switch out := reflect.TypeFor[Out](); out {
	case reflect.TypeFor[None](), reflect.TypeFor[Response](), reflect.TypeFor[*Response]():
	default:
		t, err := a.types.of(out)
		if err != nil {
			panic(fmt.Sprintf("fastapi: %s %s: response: %v", method, path, err))
		}
		route.Response = t
	}
	a.routes = append(a.routes, route)
}

func (a *App) Depends[In, Out any](name string, h Handler[In, Out]) {
	depend(a, name, h, funcName(h, name))
}

func (a *App) DependsCleanup[In, Out any](name string, h func(ctx context.Context, in In) (Out, func(err error), error)) {
	f := depend(a, name, func(ctx context.Context, in In) (deferred, error) {
		out, cleanup, err := h(ctx, in)
		return deferred{out, cleanup}, err
	}, funcName(h, name))
	f.spec.Cleanup = true
}

type deferred struct {
	value   any
	cleanup func(err error)
}

func depend[In, Out any](a *App, name string, h Handler[In, Out], fn string) *function {
	if _, ok := a.deps[name]; ok {
		panic("fastapi: dependency " + name + " registered twice")
	}
	f := register(a, h, fn, name)
	a.deps[name] = f
	return f
}

func (a *App) Validator[T any](name string, fn func(T) (T, error)) {
	if _, ok := a.types.named[name]; ok {
		panic("fastapi: validator " + name + " registered twice")
	}
	f := a.types.add("v", name, func(args []byte) (any, error) {
		var in T
		if err := json.Unmarshal(args, &in); err != nil {
			return nil, err
		}
		before, err := json.Marshal(in, json.Deterministic(true))
		if err != nil {
			return nil, err
		}
		out, err := fn(in)
		if err != nil {
			return nil, err
		}
		after, err := json.Marshal(out, json.Deterministic(true))
		if err != nil || bytes.Equal(before, after) {
			return unchanged{}, err
		}
		return jsontext.Value(after), nil
	})
	a.types.named[name] = &check{f, reflect.TypeFor[T]()}
}

func (a *App) dependency(name string) *function {
	f, ok := a.deps[name]
	if !ok {
		panic("fastapi: no dependency named " + name)
	}
	return f
}

func register[In, Out any](a *App, h Handler[In, Out], name, label string) *function {
	params, fields, locs, err := a.inputs(reflect.TypeFor[In]())
	if err != nil {
		panic(fmt.Sprintf("fastapi: %s: %v", label, err))
	}
	f := a.add(name, params)
	f.errs = a.errors
	f.call = func(ctx context.Context, args []byte) (any, error) {
		var in In
		if err := decodeInput(reflect.ValueOf(&in).Elem(), fields, locs, args); err != nil {
			return nil, err
		}
		return h(ctx, in)
	}
	return f
}

func (a *App) add(name string, params []paramSpec) *function {
	f := &function{id: fmt.Sprintf("f%d", len(a.funcs)+1), name: name}
	f.spec = funcSpec{Name: name, Params: params}
	a.funcs[f.id] = f
	return f
}

func funcName(h any, label string) string {
	name := runtime.FuncForPC(reflect.ValueOf(h).Pointer()).Name()
	name = strings.TrimSuffix(name[strings.LastIndexByte(name, '.')+1:], "-fm")
	if strings.HasPrefix(name, "func") && strings.Trim(name[4:], "0123456789") == "" {
		name = label
	}
	return snake(name)
}

func snake(s string) string {
	var b strings.Builder
	rs := []rune(s)
	for i, r := range rs {
		switch {
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			if n := b.String(); n != "" && !strings.HasSuffix(n, "_") {
				b.WriteByte('_')
			}
			continue
		case unicode.IsUpper(r) && i > 0 && (unicode.IsLower(rs[i-1]) || i+1 < len(rs) && unicode.IsLower(rs[i+1]) && unicode.IsUpper(rs[i-1])):
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return strings.Trim(b.String(), "_")
}

type requestKey struct{}

func Request(ctx context.Context) *http.Request {
	r, _ := ctx.Value(requestKey{}).(*http.Request)
	return r
}

type Next func(ctx context.Context) (*Response, error)

type Middleware func(ctx context.Context, next Next) (*Response, error)

func (a *App) Middleware(m Middleware) {
	f := a.add(funcName(m, "middleware"), []paramSpec{})
	f.wrap = m
	a.middle = append(a.middle, middlewareSpec{Name: "http", Args: map[string]any{}, Fn: f.id})
}

func (a *App) CORS(args map[string]any) { a.use("cors", args) }

func (a *App) GZip(args map[string]any) { a.use("gzip", args) }

func (a *App) TrustedHost(args map[string]any) { a.use("trustedhost", args) }

func (a *App) HTTPSRedirect() { a.use("httpsredirect", nil) }

func (a *App) use(name string, args map[string]any) {
	a.middle = append(a.middle, middlewareSpec{Name: name, Args: maps.Clone(orEmpty(args))})
}

func orEmpty(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

func (a *App) Security(name string, s Scheme) { a.schemes[name] = schemeSpec(s) }

type Scheme schemeSpec

type HTTPCredentials struct {
	Scheme      string `json:"scheme"`
	Credentials string `json:"credentials"`
}

type BasicCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func HTTPBearer() Scheme { return Scheme{"HTTPBearer", map[string]any{}} }
func HTTPBasic() Scheme  { return Scheme{"HTTPBasic", map[string]any{}} }
func APIKeyHeader(header string) Scheme {
	return Scheme{"APIKeyHeader", map[string]any{"name": header}}
}
func OAuth2PasswordBearer(tokenURL string) Scheme {
	return Scheme{"OAuth2PasswordBearer", map[string]any{"tokenUrl": tokenURL}}
}

func (a *App) Start() error {
	a.start.Do(func() {
		a.started.Store(true)
		funcs := map[string]funcSpec{}
		for id, f := range a.funcs {
			funcs[id] = f.spec
		}
		spec, err := json.Marshal(appSpec{a.args, a.types.models, a.schemes, funcs, a.routes, a.middle, a.errors.spec})
		if err != nil {
			a.err = err
			return
		}
		n := a.Workers
		if n <= 0 {
			n = runtime.GOMAXPROCS(0)
		}
		all := maps.Clone(a.funcs)
		maps.Copy(all, a.types.checks)
		a.pool, a.err = newPool(n, spec, all)
	})
	return a.err
}

func (a *App) Close() error {
	a.start.Do(func() { a.err = errors.New("fastapi: closed") })
	if a.pool != nil {
		a.pool.close()
	}
	return nil
}
