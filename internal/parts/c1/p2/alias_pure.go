//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn9832 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p175.Fn9832
func Fn9832(*base.Module, int32) int32
//go:linkname Fn9833 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p178.Fn9833
func Fn9833(*base.Module, int32) int32
//go:linkname Fn9834 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p169.Fn9834
func Fn9834(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9835 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p155.Fn9835
func Fn9835(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p181.Fn9836
func Fn9836(*base.Module, int32) int32
