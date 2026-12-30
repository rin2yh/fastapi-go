//go:build !arm64 && !amd64

package p170

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "unsafe"
)
//go:linkname Fn9615 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p169.Fn9615
func Fn9615(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11470 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p169.Fn11470
func Fn11470(*base.Module, int32, int32, int32, int32)
//go:linkname Fn13294 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn13294
func Fn13294(*base.Module, int32, int32, int32)
