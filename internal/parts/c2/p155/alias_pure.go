//go:build !arm64 && !amd64

package p155

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn4944 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn4944
func Fn4944(*base.Module, int32, int32, int32)
//go:linkname Fn5289 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn5289
func Fn5289(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
