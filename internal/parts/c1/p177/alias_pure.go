//go:build !arm64 && !amd64

package p177

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn300 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p164.Fn300
func Fn300(*base.Module, int32, int32, int32)
//go:linkname Fn303 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p169.Fn303
func Fn303(*base.Module, int32, int32, int32) int32
//go:linkname Fn4228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p162.Fn4228
func Fn4228(*base.Module, int32) int32
//go:linkname Fn4722 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p162.Fn4722
func Fn4722(*base.Module, int32) int32
//go:linkname Fn6320 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p162.Fn6320
func Fn6320(*base.Module, int32) int32
//go:linkname Fn8733 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p176.Fn8733
func Fn8733(*base.Module, int32, int32, int32, int32)
