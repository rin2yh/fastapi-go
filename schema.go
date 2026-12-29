package fastapi

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"time"
)

type typeSpec struct {
	Kind string    `json:"k"`
	Elem *typeSpec `json:"e,omitempty"`
	Name string    `json:"n,omitempty"`
	Enum []any     `json:"v,omitempty"`
}
type fieldSpec struct {
	Name string         `json:"name"`
	Type *typeSpec      `json:"type"`
	Opts map[string]any `json:"opts"`
}
type modelSpec struct {
	Fields []fieldSpec `json:"fields"`
}
type paramSpec struct {
	In     string         `json:"in"`
	Name   string         `json:"name,omitempty"`
	Type   *typeSpec      `json:"type,omitempty"`
	Opts   map[string]any `json:"opts"`
	Fn     string         `json:"fn,omitempty"`
	Scheme string         `json:"scheme,omitempty"`
}
type funcSpec struct {
	Name   string      `json:"name"`
	Params []paramSpec `json:"params"`
}
type routeSpec struct {
	Method       string         `json:"method"`
	Path         string         `json:"path"`
	Fn           string         `json:"fn"`
	Opts         map[string]any `json:"opts"`
	Response     *typeSpec      `json:"response,omitempty"`
	Dependencies []string       `json:"dependencies"`
}
type schemeSpec struct {
	Class string         `json:"class"`
	Args  map[string]any `json:"args"`
}
type middlewareSpec struct {
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}
type appSpec struct {
	App        map[string]any        `json:"app"`
	Models     map[string]*modelSpec `json:"models"`
	Schemes    map[string]schemeSpec `json:"schemes"`
	Functions  map[string]funcSpec   `json:"functions"`
	Routes     []routeSpec           `json:"routes"`
	Middleware []middlewareSpec      `json:"middleware"`
	Errors     map[string]string     `json:"errors"`
}

type schema struct {
	models map[string]*modelSpec
	names  map[reflect.Type]string
}

func newSchema() schema {
	return schema{map[string]*modelSpec{}, map[reflect.Type]string{}}
}

func (s schema) of(t reflect.Type) (*typeSpec, error) {
	switch t {
	case reflect.TypeFor[time.Time]():
		return &typeSpec{Kind: "datetime"}, nil
	case reflect.TypeFor[jsonv1.RawMessage]():
		return &typeSpec{Kind: "any"}, nil
	}
	elem := func(kind string) (*typeSpec, error) {
		e, err := s.of(t.Elem())
		return &typeSpec{Kind: kind, Elem: e}, err
	}
	switch t.Kind() {
	case reflect.String:
		return &typeSpec{Kind: "str"}, nil
	case reflect.Bool:
		return &typeSpec{Kind: "bool"}, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return &typeSpec{Kind: "int"}, nil
	case reflect.Float32, reflect.Float64:
		return &typeSpec{Kind: "float"}, nil
	case reflect.Interface:
		return &typeSpec{Kind: "any"}, nil
	case reflect.Pointer:
		return elem("opt")
	case reflect.Slice:
		if t.Elem().Kind() != reflect.Uint8 {
			return elem("list")
		}
	case reflect.Map:
		if t.Key().Kind() == reflect.String {
			return elem("dict")
		}
	case reflect.Struct:
		return s.model(t)
	}
	return nil, fmt.Errorf("type %s is unsupported", t)
}

func (s schema) model(t reflect.Type) (*typeSpec, error) {
	if name, ok := s.names[t]; ok {
		return &typeSpec{Kind: "model", Name: name}, nil
	}
	base := strings.Trim(strings.Map(func(r rune) rune {
		if r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			return r
		}
		return '_'
	}, t.Name()), "_")
	if base == "" {
		base = "Model"
	}
	name := base
	for i := 2; s.models[name] != nil; i++ {
		name = fmt.Sprintf("%s%d", base, i)
	}
	m := &modelSpec{Fields: []fieldSpec{}}
	s.names[t], s.models[name] = name, m
	for _, f := range reflect.VisibleFields(t) {
		tag, tail, _ := strings.Cut(f.Tag.Get("json"), ",")
		if !f.IsExported() || tag == "-" || f.Anonymous && tag == "" && f.Type.Kind() == reflect.Struct {
			continue
		}
		if tag == "" {
			tag = f.Name
		}
		ft, opts, err := s.field(f)
		if err != nil {
			return nil, fmt.Errorf("%s.%s: %w", t, f.Name, err)
		}
		if _, ok := opts["default"]; !ok && (strings.Contains(tail, "omitempty") || strings.Contains(tail, "omitzero")) {
			opts["default"] = reflect.Zero(f.Type).Interface()
		}
		if d, ok := opts["default"]; ok && d != nil {
			opts["validate_default"] = true // it arrives as JSON: a time is a string until then
		}
		m.Fields = append(m.Fields, fieldSpec{tag, ft, opts})
	}
	return &typeSpec{Kind: "model", Name: name}, nil
}

// The struct tags that become arguments of pydantic's Field, or of Query, Path and their kin.
var textTags = []string{"title", "description", "pattern"}
var jsonTags = []string{"gt", "ge", "lt", "le", "multiple_of", "min_length", "max_length", "deprecated", "examples"}

func (s schema) field(f reflect.StructField) (*typeSpec, map[string]any, error) {
	t, err := s.of(f.Type)
	if err != nil {
		return nil, nil, err
	}
	opts := map[string]any{}
	for _, k := range textTags {
		if v, ok := f.Tag.Lookup(k); ok {
			opts[k] = v
		}
	}
	for _, k := range jsonTags {
		if v, ok := f.Tag.Lookup(k); ok {
			var x any
			if err := json.Unmarshal([]byte(v), &x); err != nil {
				return nil, nil, fmt.Errorf("tag %s:%q: %w", k, v, err)
			}
			opts[k] = jsonv1.RawMessage(v)
		}
	}
	value := func(text string) (any, error) {
		base := f.Type
		if base.Kind() == reflect.Pointer {
			base = base.Elem()
		}
		if base.Kind() == reflect.String {
			return text, nil
		}
		v := reflect.New(base)
		if err := json.Unmarshal([]byte(text), v.Interface()); err != nil {
			return nil, err
		}
		return v.Elem().Interface(), nil
	}
	if v, ok := f.Tag.Lookup("enum"); ok {
		e := &typeSpec{Kind: "enum"}
		for _, part := range strings.Split(v, ",") {
			x, err := value(part)
			if err != nil {
				return nil, nil, fmt.Errorf("tag enum:%q: %w", v, err)
			}
			e.Enum = append(e.Enum, x)
		}
		if t.Kind == "opt" {
			e = &typeSpec{Kind: "opt", Elem: e}
		}
		t = e
	}
	if v, ok := f.Tag.Lookup("default"); ok {
		x, err := value(v)
		if err != nil {
			return nil, nil, fmt.Errorf("tag default:%q: %w", v, err)
		}
		opts["default"] = x
	} else if f.Type.Kind() == reflect.Pointer {
		opts["default"] = nil
	}
	return t, opts, nil
}

var sources = []string{"path", "query", "header", "cookie", "body", "form", "depends", "security"}

// inputs reads a handler's input struct: one parameter for each tagged field.
func (a *App) inputs(t reflect.Type) ([]paramSpec, [][]int, error) {
	params, fields := []paramSpec{}, [][]int{}
	if t.Kind() != reflect.Struct {
		return nil, nil, fmt.Errorf("the input is %s; use a struct, or fastapi.None", t)
	}
	for _, f := range reflect.VisibleFields(t) {
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			continue // its fields follow
		}
		var in, name string
		for _, s := range sources {
			if v, ok := f.Tag.Lookup(s); ok {
				in, name = s, v
				break
			}
		}
		if in == "" || !f.IsExported() {
			return nil, nil, fmt.Errorf("field %s needs to be exported and tagged with one of %s", f.Name, strings.Join(sources, ", "))
		}
		p := paramSpec{In: in, Opts: map[string]any{}}
		switch in {
		case "depends":
			dep, ok := a.deps[name]
			if !ok {
				return nil, nil, fmt.Errorf("field %s: no dependency named %q", f.Name, name)
			}
			p.Fn = dep.id
		case "security":
			if _, ok := a.schemes[name]; !ok {
				return nil, nil, fmt.Errorf("field %s: no security scheme named %q", f.Name, name)
			}
			p.Scheme = name
		default:
			if name == "" {
				name = snake(f.Name)
			}
			ts, opts, err := a.types.field(f)
			if err != nil {
				return nil, nil, fmt.Errorf("field %s: %w", f.Name, err)
			}
			p.Name, p.Type, p.Opts = name, ts, opts
		}
		params, fields = append(params, p), append(fields, f.Index)
	}
	return params, fields, nil
}

func decodeInput(in reflect.Value, params []paramSpec, fields [][]int, args []byte) error {
	var raw map[string]jsonv1.RawMessage
	if err := json.Unmarshal(args, &raw); err != nil {
		return err
	}
	for i, index := range fields {
		v, ok := raw[fmt.Sprintf("p%d", i)]
		if !ok {
			continue
		}
		field := in.FieldByIndex(index)
		if err := json.Unmarshal(v, field.Addr().Interface()); err != nil {
			// pydantic accepted a value the Go type cannot hold, such as an int past 64 bits.
			answer := &HTTPError{Status: http.StatusUnprocessableEntity, Detail: err.Error()}
			p := params[i]
			loc := []any{p.In, p.Name}
			switch p.In {
			case "depends", "security":
				return answer // the request itself holds no such value
			case "form":
				loc[0] = "body"
			case "body":
				loc = loc[:1] // FastAPI decides whether the name is part of the body
			}
			// A handler for *ValidationError takes the first; without one, the second is the answer.
			return errors.Join(
				&ValidationError{[]ValidationDetail{{Type: "value_error", Loc: loc, Msg: err.Error(), Input: v}}}, answer)
		}
	}
	return nil
}
