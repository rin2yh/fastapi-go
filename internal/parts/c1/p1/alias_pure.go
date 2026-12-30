//go:build !arm64 && !amd64

package p1

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn6176 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p144.Fn6176
func Fn6176(*base.Module, int32) int32
//go:linkname Fn6177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p147.Fn6177
func Fn6177(*base.Module, int32) int32
//go:linkname Fn6178 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p139.Fn6178
func Fn6178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6179 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p124.Fn6179
func Fn6179(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6180 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p150.Fn6180
func Fn6180(*base.Module, int32) int32
