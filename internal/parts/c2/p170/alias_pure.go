//go:build !arm64 && !amd64

package p170

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn275 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn275
func Fn275(*base.Module, int32, int32) int32
//go:linkname Fn895 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn895
func Fn895(*base.Module, int32, int32) int32
//go:linkname Fn1372 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn1372
func Fn1372(*base.Module, int32, int32) int32
//go:linkname Fn2132 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p135.Fn2132
func Fn2132(*base.Module, int32, int32) int32
//go:linkname Fn4812 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn4812
func Fn4812(*base.Module, int32, int32) int32
