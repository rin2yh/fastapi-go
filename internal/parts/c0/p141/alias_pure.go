//go:build !arm64 && !amd64

package p141

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "unsafe"
)
//go:linkname Fn1958 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn1958
func Fn1958(*base.Module, int32, int32, int32)
