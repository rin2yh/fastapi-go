//go:build !arm64 && !amd64

package p166

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "unsafe"
)
//go:linkname Fn2472 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p148.Fn2472
func Fn2472(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3513 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p148.Fn3513
func Fn3513(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4070 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p148.Fn4070
func Fn4070(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn10331
func Fn10331(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11111 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn11111
func Fn11111(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11840 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn11840
func Fn11840(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn13510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn13510
func Fn13510(*base.Module, int32, int32, int32, int32) int32
