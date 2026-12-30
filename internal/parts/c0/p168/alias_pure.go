//go:build !arm64 && !amd64

package p168

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "unsafe"
)
//go:linkname Fn1695 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p144.Fn1695
func Fn1695(*base.Module, int32) int32
//go:linkname Fn2435 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p151.Fn2435
func Fn2435(*base.Module, int32) int32
//go:linkname Fn9368 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p167.Fn9368
func Fn9368(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11218 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p167.Fn11218
func Fn11218(*base.Module, int32, int32, int32, int32)
//go:linkname Fn13036 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p171.Fn13036
func Fn13036(*base.Module, int32, int32, int32)
