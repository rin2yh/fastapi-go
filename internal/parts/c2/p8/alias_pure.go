//go:build !arm64 && !amd64

package p8

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn3685 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p150.Fn3685
func Fn3685(*base.Module, int32, int32, int32) int32
//go:linkname Fn3686 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p52.Fn3686
func Fn3686(*base.Module) int32
//go:linkname Fn3687 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p157.Fn3687
func Fn3687(*base.Module) int32
//go:linkname Fn3688 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn3688
func Fn3688(*base.Module) int32
//go:linkname Fn3689 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p145.Fn3689
func Fn3689(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3690 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn3690
func Fn3690(*base.Module, int32, int32) int32
//go:linkname Fn3691 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p171.Fn3691
func Fn3691(*base.Module, int32) int32
//go:linkname Fn3692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn3692
func Fn3692(*base.Module, int32, int32, int32) int32
//go:linkname Fn3693 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p134.Fn3693
func Fn3693(*base.Module, int32) int32
//go:linkname Fn3694 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p155.Fn3694
func Fn3694(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3695 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn3695
func Fn3695(*base.Module, int32, int32, int32)
