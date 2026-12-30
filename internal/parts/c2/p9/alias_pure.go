//go:build !arm64 && !amd64

package p9

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn4421 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn4421
func Fn4421(*base.Module, int32, int32, int32) int32
//go:linkname Fn4422 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p119.Fn4422
func Fn4422(*base.Module) int32
//go:linkname Fn4423 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p91.Fn4423
func Fn4423(*base.Module) int32
//go:linkname Fn4424 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p178.Fn4424
func Fn4424(*base.Module) int32
//go:linkname Fn4425 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148.Fn4425
func Fn4425(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4426 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p168.Fn4426
func Fn4426(*base.Module, int32, int32) int32
//go:linkname Fn4427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn4427
func Fn4427(*base.Module, int32) int32
//go:linkname Fn4428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn4428
func Fn4428(*base.Module, int32, int32, int32) int32
//go:linkname Fn4429 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p137.Fn4429
func Fn4429(*base.Module, int32) int32
//go:linkname Fn4430 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p159.Fn4430
func Fn4430(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4431 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn4431
func Fn4431(*base.Module, int32, int32, int32)
