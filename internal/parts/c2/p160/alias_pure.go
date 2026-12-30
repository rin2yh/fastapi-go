//go:build !arm64 && !amd64

package p160

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn2197
func Fn2197(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p167.Fn2198
func Fn2198(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p159.Fn2199
func Fn2199(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
