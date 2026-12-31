//go:build !arm64 && !amd64

package p160

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn4228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p161.Fn4228
func Fn4228(*base.Module, int32) int32
//go:linkname Fn6235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p141.Fn6235
func Fn6235(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6255 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p128.Fn6255
func Fn6255(*base.Module, int32, int32, int32)
//go:linkname Fn6258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p179.Fn6258
func Fn6258(*base.Module, int32) int32
//go:linkname Fn9206 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p128.Fn9206
func Fn9206(*base.Module, int32, int32, int32)
//go:linkname Fn9369 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p170.Fn9369
func Fn9369(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
