//go:build !arm64 && !amd64

package p128

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn10355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p144.Fn10355
func Fn10355(*base.Module, int32, int32, int32) int32
//go:linkname Fn10356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p180.Fn10356
func Fn10356(*base.Module, int32) int32
//go:linkname Fn10363 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p129.Fn10363
func Fn10363(*base.Module, int32, int32, int32)
//go:linkname Fn10455 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p165.Fn10455
func Fn10455(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
