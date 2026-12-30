//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn2057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p151.Fn2057
func Fn2057(*base.Module, int32, int32, int32) int32
