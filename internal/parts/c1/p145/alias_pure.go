//go:build !arm64 && !amd64

package p145

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn1377 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p130.Fn1377
func Fn1377(*base.Module, int32) int32
//go:linkname Fn1868 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p130.Fn1868
func Fn1868(*base.Module, int32) int32
