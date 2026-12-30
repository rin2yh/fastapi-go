//go:build !arm64 && !amd64

package p128

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "unsafe"
)
//go:linkname Fn3161 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p127.Fn3161
func Fn3161(*base.Module, int32, int32, int32)
//go:linkname Fn3268 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p162.Fn3268
func Fn3268(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
