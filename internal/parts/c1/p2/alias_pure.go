//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn9960 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p176.Fn9960
func Fn9960(*base.Module, int32) int32
//go:linkname Fn9961 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p179.Fn9961
func Fn9961(*base.Module, int32) int32
//go:linkname Fn9962 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p171.Fn9962
func Fn9962(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9963 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p156.Fn9963
func Fn9963(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9964 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p183.Fn9964
func Fn9964(*base.Module, int32) int32
