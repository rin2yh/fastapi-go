//go:build !arm64 && !amd64

package p176

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn280 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p164.Fn280
func Fn280(*base.Module, int32) int32
//go:linkname Fn8677 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p179.Fn8677
func Fn8677(*base.Module, int32) int32
//go:linkname Fn11997 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p179.Fn11997
func Fn11997(*base.Module, int32) int32
