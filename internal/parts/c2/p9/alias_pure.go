//go:build !arm64 && !amd64

package p9

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn4437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn4437
func Fn4437(*base.Module, int32, int32, int32) int32
//go:linkname Fn4438 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p53.Fn4438
func Fn4438(*base.Module) int32
//go:linkname Fn4439 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn4439
func Fn4439(*base.Module) int32
//go:linkname Fn4440 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn4440
func Fn4440(*base.Module) int32
//go:linkname Fn4441 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p149.Fn4441
func Fn4441(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4442 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn4442
func Fn4442(*base.Module, int32, int32) int32
//go:linkname Fn4443 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn4443
func Fn4443(*base.Module, int32) int32
//go:linkname Fn4444 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn4444
func Fn4444(*base.Module, int32, int32, int32) int32
//go:linkname Fn4445 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p138.Fn4445
func Fn4445(*base.Module, int32) int32
//go:linkname Fn4446 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn4446
func Fn4446(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4447 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn4447
func Fn4447(*base.Module, int32, int32, int32)
