//go:build !arm64 && !amd64

package p127

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn5277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn5277
func Fn5277(*base.Module, int32, int32, int32) int32
