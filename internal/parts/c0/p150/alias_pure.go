//go:build !arm64 && !amd64

package p150

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "unsafe"
)
//go:linkname Fn5495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p114.Fn5495
func Fn5495(*base.Module, int32, int32, int32)
//go:linkname Fn5660 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p144.Fn5660
func Fn5660(*base.Module, int32, int32, int32) int32
//go:linkname Fn8947 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p114.Fn8947
func Fn8947(*base.Module, int32, int32, int32)
