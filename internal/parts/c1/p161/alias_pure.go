//go:build !arm64 && !amd64

package p161

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn4183 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p171.Fn4183
func Fn4183(*base.Module, int32, int32, int32) int32
//go:linkname Fn4184 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p182.Fn4184
func Fn4184(*base.Module, int32)
//go:linkname Fn4185 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p173.Fn4185
func Fn4185(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4186 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p176.Fn4186
func Fn4186(*base.Module, int32, int32) int32
//go:linkname Fn4187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p167.Fn4187
func Fn4187(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4191 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p166.Fn4191
func Fn4191(*base.Module, int32, int32, int32)
//go:linkname Fn6235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p142.Fn6235
func Fn6235(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6255 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p129.Fn6255
func Fn6255(*base.Module, int32, int32, int32)
//go:linkname Fn6258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p180.Fn6258
func Fn6258(*base.Module, int32) int32
//go:linkname Fn9258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p129.Fn9258
func Fn9258(*base.Module, int32, int32, int32)
//go:linkname Fn9421 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p171.Fn9421
func Fn9421(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
