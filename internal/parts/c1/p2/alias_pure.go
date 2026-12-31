//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn9891 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p175.Fn9891
func Fn9891(*base.Module, int32) int32
//go:linkname Fn9892 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p178.Fn9892
func Fn9892(*base.Module, int32) int32
//go:linkname Fn9893 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p170.Fn9893
func Fn9893(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9894 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p155.Fn9894
func Fn9894(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9895 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p181.Fn9895
func Fn9895(*base.Module, int32) int32
