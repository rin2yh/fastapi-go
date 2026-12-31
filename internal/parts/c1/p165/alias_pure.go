//go:build !arm64 && !amd64

package p165

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn803 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p148.Fn803
func Fn803(*base.Module, int32, int32) int32
//go:linkname Fn4053 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p150.Fn4053
func Fn4053(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4163 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p143.Fn4163
func Fn4163(*base.Module, int32, int32, int32) int32
//go:linkname Fn4655 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p141.Fn4655
func Fn4655(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p141.Fn6235
func Fn6235(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p182.Fn8030
func Fn8030(*base.Module, int32)
//go:linkname Fn8042 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p128.Fn8042
func Fn8042(*base.Module, int32, int32, int32)
//go:linkname Fn8684 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p176.Fn8684
func Fn8684(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9685 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p128.Fn9685
func Fn9685(*base.Module, int32, int32, int32)
//go:linkname Fn9701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p170.Fn9701
func Fn9701(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn10013 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p128.Fn10013
func Fn10013(*base.Module, int32, int32, int32)
