//go:build !arm64 && !amd64

package p167

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn6273 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p170.Fn6273
func Fn6273(*base.Module, int32, int32, int32) int32
//go:linkname Fn6290 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p148.Fn6290
func Fn6290(*base.Module, int32, int32) int32
//go:linkname Fn6867 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p179.Fn6867
func Fn6867(*base.Module, int32)
//go:linkname Fn9681 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p182.Fn9681
func Fn9681(*base.Module, int32)
//go:linkname Fn9695 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p128.Fn9695
func Fn9695(*base.Module, int32, int32, int32)
//go:linkname Fn9720 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p158.Fn9720
func Fn9720(*base.Module, int32)
//go:linkname Fn9795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p164.Fn9795
func Fn9795(*base.Module)
//go:linkname Fn10143 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p179.Fn10143
func Fn10143(*base.Module, int32) int32
//go:linkname Fn10179 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p169.Fn10179
func Fn10179(*base.Module, int32, int32) int32
