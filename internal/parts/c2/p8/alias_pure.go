//go:build !arm64 && !amd64

package p8

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn1201 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p136.Fn1201
func Fn1201(*base.Module, int32, int32, int32) int32
//go:linkname Fn1202 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p108.Fn1202
func Fn1202(*base.Module) int32
//go:linkname Fn1203 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn1203
func Fn1203(*base.Module) int32
//go:linkname Fn1204 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p155.Fn1204
func Fn1204(*base.Module) int32
//go:linkname Fn1205 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p132.Fn1205
func Fn1205(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1206 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p147.Fn1206
func Fn1206(*base.Module, int32, int32) int32
//go:linkname Fn1207 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p153.Fn1207
func Fn1207(*base.Module, int32) int32
//go:linkname Fn1208 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn1208
func Fn1208(*base.Module, int32, int32, int32) int32
//go:linkname Fn1209 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p123.Fn1209
func Fn1209(*base.Module, int32) int32
//go:linkname Fn1210 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn1210
func Fn1210(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1211 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p114.Fn1211
func Fn1211(*base.Module, int32, int32, int32)
