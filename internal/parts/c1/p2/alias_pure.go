//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn9928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p176.Fn9928
func Fn9928(*base.Module, int32) int32
//go:linkname Fn9929 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p179.Fn9929
func Fn9929(*base.Module, int32) int32
//go:linkname Fn9930 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p170.Fn9930
func Fn9930(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9931 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p156.Fn9931
func Fn9931(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9932 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p163.Fn9932
func Fn9932(*base.Module, int32) int32
