//go:build !arm64 && !amd64

package p165

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "unsafe"
)
//go:linkname Fn5327 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p132.Fn5327
func Fn5327(*base.Module, int32, int32, int32) int32
//go:linkname Fn8621 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p158.Fn8621
func Fn8621(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn10906 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p158.Fn10906
func Fn10906(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11425 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p177.Fn11425
func Fn11425(*base.Module, int32) int32
//go:linkname Fn11427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p167.Fn11427
func Fn11427(*base.Module, int32, int32) int32
