//go:build !arm64 && !amd64

package p174

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "unsafe"
)
//go:linkname Fn3805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p173.Fn3805
func Fn3805(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4212 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p176.Fn4212
func Fn4212(*base.Module, int32, int32, int32)
//go:linkname Fn5309 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p159.Fn5309
func Fn5309(*base.Module, int32) int32
//go:linkname Fn11455 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p173.Fn11455
func Fn11455(*base.Module, int32, int32, int32, int32)
