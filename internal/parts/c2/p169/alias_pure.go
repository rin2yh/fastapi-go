//go:build !arm64 && !amd64

package p169

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn1097 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn1097
func Fn1097(*base.Module, int32, int32, int32)
//go:linkname Fn1099 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn1099
func Fn1099(*base.Module, int32) int32
//go:linkname Fn4290 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn4290
func Fn4290(*base.Module, int32, int32) int32
//go:linkname Fn4677 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn4677
func Fn4677(*base.Module, int32, int32) int32
//go:linkname Fn6748 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn6748
func Fn6748(*base.Module, int32, int32) int32
//go:linkname Fn10795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn10795
func Fn10795(*base.Module, int32, int32) int32
