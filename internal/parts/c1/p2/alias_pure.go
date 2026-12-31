//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn9940 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p176.Fn9940
func Fn9940(*base.Module, int32) int32
//go:linkname Fn9941 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p179.Fn9941
func Fn9941(*base.Module, int32) int32
//go:linkname Fn9942 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p170.Fn9942
func Fn9942(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9943 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p156.Fn9943
func Fn9943(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9944 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p182.Fn9944
func Fn9944(*base.Module, int32) int32
