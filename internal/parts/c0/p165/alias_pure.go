//go:build !arm64 && !amd64

package p165

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "unsafe"
)
//go:linkname Fn423 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p168.Fn423
func Fn423(*base.Module, int32) int32
//go:linkname Fn13036 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p168.Fn13036
func Fn13036(*base.Module, int32, int32, int32)
//go:linkname Fn13817 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p142.Fn13817
func Fn13817(*base.Module, int32)
//go:linkname Fn13822 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p157.Fn13822
func Fn13822(*base.Module, int32, int32, int32) int32
//go:linkname Fn13829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p153.Fn13829
func Fn13829(*base.Module, int32, int32, int32)
