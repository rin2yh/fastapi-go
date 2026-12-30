//go:build !arm64 && !amd64

package p175

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn307 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p149.Fn307
func Fn307(*base.Module, int32, int32, int32, int32) int32
