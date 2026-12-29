// Package fastapi is the real FastAPI, usable from Go.
//
// FastAPI, pydantic and CPython are compiled to WebAssembly and translated to Go by goccy/wasm2go,
// so routing, validation, dependency injection and OpenAPI are FastAPI's own. Handlers, dependencies
// and models are Go functions and structs.
package fastapi

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"unicode"
)

// None is the input of a handler that takes nothing, and the output of one that returns nothing.
type None = struct{}

// HTTPError becomes FastAPI's HTTPException when a handler or dependency returns it.
type HTTPError struct {
	Status int               `json:"status"`
	Detail any               `json:"detail"`
	Header map[string]string `json:"headers,omitempty"`
}

func (e *HTTPError) Error() string { return fmt.Sprintf("%d: %v", e.Status, e.Detail) }

// Response, returned by a handler, is sent as it is, without a response model.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

type function struct {
	id   string
	name string
	call func(ctx context.Context, args []byte) (any, error)
	wrap Middleware // set instead of call
	spec funcSpec
}

// App is a FastAPI application and an http.Handler.
type App struct {
	*Router
	Workers int // interpreters to run, GOMAXPROCS if 0
	args    map[string]any
	schemes map[string]schemeSpec
	deps    map[string]*function
	funcs   map[string]*function
	routes  []routeSpec
	middle  []middlewareSpec
	types   schema
	start   sync.Once
	err     error
	pool    *pool
}

// Option sets one argument of FastAPI(...).
type Option func(map[string]any)

// Arg passes any keyword argument of FastAPI(...) whose value is plain JSON.
func Arg(name string, value any) Option { return func(a map[string]any) { a[name] = value } }

func Title(s string) Option       { return Arg("title", s) }
func Version(s string) Option     { return Arg("version", s) }
func Description(s string) Option { return Arg("description", s) }

func New(opts ...Option) *App {
	a := &App{
		args: map[string]any{}, schemes: map[string]schemeSpec{}, deps: map[string]*function{},
		funcs: map[string]*function{}, types: newSchema(),
	}
	a.Router = &Router{app: a}
	for _, o := range opts {
		o(a.args)
	}
	return a
}

// Router registers routes under a prefix, with shared options.
type Router struct {
	app    *App
	prefix string
	opts   []RouteOption
}

// Group returns a router below r, as FastAPI's APIRouter.
func (r *Router) Group(prefix string, opts ...RouteOption) *Router {
	return &Router{app: r.app, prefix: r.prefix + prefix, opts: append(append([]RouteOption{}, r.opts...), opts...)}
}

type routeOptions struct {
	args map[string]any
	deps []string
}

// RouteOption sets one argument of a path operation.
type RouteOption func(*routeOptions)

// RouteArg passes any keyword argument of a path operation whose value is plain JSON.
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

// Require runs the named dependencies before the handler, without passing their values.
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

// Handle registers h. It panics on an input or output type that has no FastAPI counterpart.
func (r *Router) Handle[In, Out any](method, path string, h Handler[In, Out], opts ...RouteOption) {
	a := r.app
	path = r.prefix + path
	o := &routeOptions{args: map[string]any{}}
	for _, opt := range append(append([]RouteOption{}, r.opts...), opts...) {
		opt(o)
	}
	f := register(a, h, method+" "+path)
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

// Depends names a Go function as a dependency, used by an input field tagged depends:"name".
// FastAPI resolves it, once per request. Register it before the routes that use it.
func (a *App) Depends[In, Out any](name string, h Handler[In, Out]) {
	if _, ok := a.deps[name]; ok {
		panic("fastapi: dependency " + name + " registered twice")
	}
	a.deps[name] = register(a, h, name)
}

func (a *App) dependency(name string) *function {
	f, ok := a.deps[name]
	if !ok {
		panic("fastapi: no dependency named " + name)
	}
	return f
}

func register[In, Out any](a *App, h Handler[In, Out], label string) *function {
	params, fields, err := a.inputs(reflect.TypeFor[In]())
	if err != nil {
		panic(fmt.Sprintf("fastapi: %s: %v", label, err))
	}
	f := &function{id: fmt.Sprintf("f%d", len(a.funcs)+1), name: funcName(h, label)}
	f.spec = funcSpec{Name: f.name, Params: params}
	f.call = func(ctx context.Context, args []byte) (any, error) {
		var in In
		if err := decodeInput(reflect.ValueOf(&in).Elem(), fields, args); err != nil {
			return nil, err
		}
		return h(ctx, in)
	}
	a.funcs[f.id] = f
	return f
}

// funcName turns createItem into create_item, from which FastAPI makes the summary and operation id.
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

// Request returns the HTTP request a handler or dependency serves. Its body belongs to FastAPI.
func Request(ctx context.Context) *http.Request {
	r, _ := ctx.Value(requestKey{}).(*http.Request)
	return r
}

// Next runs the rest of the application and returns its response. Handlers, dependencies and inner
// middleware get ctx, so it can carry values to them. A middleware can call it once.
//
// The response's body stays with FastAPI, so Body is nil. The error is the one a handler returned,
// unless it was an *HTTPError, which is already a response.
type Next func(ctx context.Context) (*Response, error)

// Middleware is a function of FastAPI's @app.middleware("http"). Request(ctx) is the request.
//
// Returning the response of next sends it with its original body, and with the Status and Header it
// now has. A non-nil Body replaces the original, and the original's Content-Encoding goes with it. Any other Response is sent as it is.
// An error is a 500, also an *HTTPError: as in FastAPI, exception handlers run inside middleware.
type Middleware func(ctx context.Context, next Next) (*Response, error)

// Middleware adds m around the application. As in FastAPI, the last one added, CORS and the others
// included, is the outermost.
func (a *App) Middleware(m Middleware) {
	f := &function{id: fmt.Sprintf("f%d", len(a.funcs)+1), name: funcName(m, "middleware"), wrap: m}
	f.spec = funcSpec{Name: f.name, Params: []paramSpec{}}
	a.funcs[f.id] = f
	a.middle = append(a.middle, middlewareSpec{Name: "http", Args: map[string]any{}, Fn: f.id})
}

// CORS adds Starlette's CORSMiddleware; args are its keyword arguments.
func (a *App) CORS(args map[string]any) { a.use("cors", args) }

// GZip adds Starlette's GZipMiddleware; args are its keyword arguments.
func (a *App) GZip(args map[string]any) { a.use("gzip", args) }

// TrustedHost adds Starlette's TrustedHostMiddleware; args are its keyword arguments.
func (a *App) TrustedHost(args map[string]any) { a.use("trustedhost", args) }

// HTTPSRedirect adds Starlette's HTTPSRedirectMiddleware. It redirects every request that reached
// this server without TLS, so leave the redirect to the proxy if one terminates TLS.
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

// Security names a scheme of fastapi.security, used by an input field tagged security:"name".
func (a *App) Security(name string, s Scheme) { a.schemes[name] = schemeSpec(s) }

type Scheme schemeSpec

// HTTPCredentials is the value of HTTPBearer.
type HTTPCredentials struct {
	Scheme      string `json:"scheme"`
	Credentials string `json:"credentials"`
}

// BasicCredentials is the value of HTTPBasic.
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

// Start builds the application in every worker. ServeHTTP does it on the first request.
func (a *App) Start() error {
	a.start.Do(func() {
		funcs := map[string]funcSpec{}
		for id, f := range a.funcs {
			funcs[id] = f.spec
		}
		spec, err := json.Marshal(appSpec{a.args, a.types.models, a.schemes, funcs, a.routes, a.middle})
		if err != nil {
			a.err = err
			return
		}
		n := a.Workers
		if n <= 0 {
			n = runtime.GOMAXPROCS(0)
		}
		a.pool, a.err = newPool(n, spec, a.funcs)
	})
	return a.err
}

// Close stops the workers. Requests in flight are cancelled.
func (a *App) Close() error {
	a.start.Do(func() { a.err = errors.New("fastapi: closed") })
	if a.pool != nil {
		a.pool.close()
	}
	return nil
}
