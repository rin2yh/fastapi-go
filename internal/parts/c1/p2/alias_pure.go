//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn9908 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p175.Fn9908
func Fn9908(*base.Module, int32) int32
//go:linkname Fn9909 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p178.Fn9909
func Fn9909(*base.Module, int32) int32
//go:linkname Fn9910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p170.Fn9910
func Fn9910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9911 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p155.Fn9911
func Fn9911(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9912 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p182.Fn9912
func Fn9912(*base.Module, int32) int32
