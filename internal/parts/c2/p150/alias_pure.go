//go:build !arm64 && !amd64

package p150

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn761 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p126.Fn761
func Fn761(*base.Module, int32, int32, int32)
//go:linkname Fn2311 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn2311
func Fn2311(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4224 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p168.Fn4224
func Fn4224(*base.Module, int32, int32) int32
//go:linkname Fn4227 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p168.Fn4227
func Fn4227(*base.Module, int32, int32) int32
//go:linkname Fn4233 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn4233
func Fn4233(*base.Module, int32, int32) int32
//go:linkname Fn4234 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn4234
func Fn4234(*base.Module, int32, int32) int32
//go:linkname Fn4235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn4235
func Fn4235(*base.Module, int32, int32) int32
//go:linkname Fn4236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn4236
func Fn4236(*base.Module, int32, int32) int32
