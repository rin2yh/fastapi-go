//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn9870 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p175.Fn9870
func Fn9870(*base.Module, int32) int32
//go:linkname Fn9871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p178.Fn9871
func Fn9871(*base.Module, int32) int32
//go:linkname Fn9872 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p169.Fn9872
func Fn9872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9873 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p155.Fn9873
func Fn9873(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9874 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p180.Fn9874
func Fn9874(*base.Module, int32) int32
