//go:build !arm64 && !amd64

package p128

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn5296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn5296
func Fn5296(*base.Module, int32, int32, int32) int32
