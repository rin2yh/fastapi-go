//go:build !arm64 && !amd64

package p150

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "unsafe"
)
//go:linkname Fn2729 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p127.Fn2729
func Fn2729(*base.Module, int32, int32, int32)
//go:linkname Fn2834 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p159.Fn2834
func Fn2834(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
