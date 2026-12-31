//go:build !arm64 && !amd64

package p160

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn408 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p181.Fn408
func Fn408(*base.Module, int32, int32) int32
//go:linkname Fn4183 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p170.Fn4183
func Fn4183(*base.Module, int32, int32, int32) int32
//go:linkname Fn4184 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p181.Fn4184
func Fn4184(*base.Module, int32)
//go:linkname Fn4185 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p172.Fn4185
func Fn4185(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4186 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p175.Fn4186
func Fn4186(*base.Module, int32, int32) int32
//go:linkname Fn4187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p166.Fn4187
func Fn4187(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4191 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p165.Fn4191
func Fn4191(*base.Module, int32, int32, int32)
//go:linkname Fn6235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p141.Fn6235
func Fn6235(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6255 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p128.Fn6255
func Fn6255(*base.Module, int32, int32, int32)
//go:linkname Fn6258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p179.Fn6258
func Fn6258(*base.Module, int32) int32
//go:linkname Fn9199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p128.Fn9199
func Fn9199(*base.Module, int32, int32, int32)
//go:linkname Fn9362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p170.Fn9362
func Fn9362(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
