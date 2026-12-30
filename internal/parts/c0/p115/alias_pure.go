//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "unsafe"
)
//go:linkname Fn6098 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p133.Fn6098
func Fn6098(*base.Module, int32, int32, int32, int32, int32, int32) int32
