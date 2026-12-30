//go:build !arm64 && !amd64

package p147

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "unsafe"
)
//go:linkname Fn8478 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p171.Fn8478
func Fn8478(*base.Module, int32, int32, int32) int32
//go:linkname Fn8479 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p171.Fn8479
func Fn8479(*base.Module, int32, int32) int32
//go:linkname Fn8947 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p112.Fn8947
func Fn8947(*base.Module, int32, int32, int32)
//go:linkname Fn11015 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p171.Fn11015
func Fn11015(*base.Module, int32, int32) int32
//go:linkname Fn11016 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p171.Fn11016
func Fn11016(*base.Module, int32, int32, int32) int32
//go:linkname Fn12813 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p171.Fn12813
func Fn12813(*base.Module, int32, int32) int32
//go:linkname Fn12814 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p171.Fn12814
func Fn12814(*base.Module, int32, int32, int32) int32
