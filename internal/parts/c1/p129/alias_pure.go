//go:build !arm64 && !amd64

package p129

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn1333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p139.Fn1333
func Fn1333(*base.Module, int32, int32, int32) int32
//go:linkname Fn1334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p149.Fn1334
func Fn1334(*base.Module, int32)
//go:linkname Fn1335 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p141.Fn1335
func Fn1335(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p143.Fn1336
func Fn1336(*base.Module, int32, int32) int32
//go:linkname Fn1337 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p134.Fn1337
func Fn1337(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p134.Fn1341
func Fn1341(*base.Module, int32, int32, int32)
//go:linkname Fn5477 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p97.Fn5477
func Fn5477(*base.Module, int32, int32, int32)
//go:linkname Fn5639 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p139.Fn5639
func Fn5639(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
