//go:build !arm64 && !amd64

package p1

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn8977 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p167.Fn8977
func Fn8977(*base.Module, int32) int32
//go:linkname Fn8978 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p170.Fn8978
func Fn8978(*base.Module, int32) int32
//go:linkname Fn8979 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p161.Fn8979
func Fn8979(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8980 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p147.Fn8980
func Fn8980(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8981 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p173.Fn8981
func Fn8981(*base.Module, int32) int32
