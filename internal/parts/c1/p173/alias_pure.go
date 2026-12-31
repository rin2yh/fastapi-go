//go:build !arm64 && !amd64

package p173

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p146.Fn310
func Fn310(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p157.Fn829
func Fn829(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4749 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p157.Fn4749
func Fn4749(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5718 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p143.Fn5718
func Fn5718(*base.Module, int32, int32, int32) int32
//go:linkname Fn5828 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p162.Fn5828
func Fn5828(*base.Module, int32) int32
//go:linkname Fn6347 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p157.Fn6347
func Fn6347(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8221 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p157.Fn8221
func Fn8221(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8893 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p157.Fn8893
func Fn8893(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10775 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p157.Fn10775
func Fn10775(*base.Module, int32, int32, int32, int32) int32
