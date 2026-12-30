//go:build !arm64 && !amd64

package p125

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn4541 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn4541
func Fn4541(*base.Module, int32, int32, int32) int32
