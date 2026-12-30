//go:build !arm64 && !amd64

package p164

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "unsafe"
)
//go:linkname Fn2462 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn2462
func Fn2462(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3500 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn3500
func Fn3500(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4055 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn4055
func Fn4055(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn4469
func Fn4469(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5085 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn5085
func Fn5085(*base.Module, int32, int32, int32, int32) int32
