//go:build !arm64 && !amd64

package p168

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn4178 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p153.Fn4178
func Fn4178(*base.Module, int32) int32
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p153.Fn4669
func Fn4669(*base.Module, int32) int32
