//go:build !arm64 && !amd64

package p122

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "unsafe"
)
//go:linkname Fn1802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p136.Fn1802
func Fn1802(*base.Module, int32, int32, int32) int32
//go:linkname Fn1809 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p170.Fn1809
func Fn1809(*base.Module, int32) int32
//go:linkname Fn1843 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p148.Fn1843
func Fn1843(*base.Module, int32, int32, int32)
//go:linkname Fn1933 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p155.Fn1933
func Fn1933(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9935 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p173.Fn9935
func Fn9935(*base.Module, int32)
//go:linkname Fn9973 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p123.Fn9973
func Fn9973(*base.Module, int32, int32, int32)
//go:linkname Fn10103 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p153.Fn10103
func Fn10103(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn10127 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p148.Fn10127
func Fn10127(*base.Module, int32, int32, int32) int32
//go:linkname Fn11290 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p123.Fn11290
func Fn11290(*base.Module, int32, int32, int32)
//go:linkname Fn11373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p153.Fn11373
func Fn11373(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
