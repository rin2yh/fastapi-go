//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn9901 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p175.Fn9901
func Fn9901(*base.Module, int32) int32
//go:linkname Fn9902 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p178.Fn9902
func Fn9902(*base.Module, int32) int32
//go:linkname Fn9903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p170.Fn9903
func Fn9903(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9904 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p155.Fn9904
func Fn9904(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9905 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p182.Fn9905
func Fn9905(*base.Module, int32) int32
