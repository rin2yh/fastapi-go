//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn1802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p110.Fn1802
func Fn1802(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p97.Fn1806
func Fn1806(*base.Module, int32, int32, int32)
//go:linkname Fn1813 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p147.Fn1813
func Fn1813(*base.Module, int32) int32
//go:linkname Fn1841 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p147.Fn1841
func Fn1841(*base.Module, int32, int32) int32
//go:linkname Fn2072 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p132.Fn2072
func Fn2072(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2111 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p124.Fn2111
func Fn2111(*base.Module, int32, int32, int32) int32
//go:linkname Fn2159 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p106.Fn2159
func Fn2159(*base.Module, int32, int32) int32
//go:linkname Fn3024 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p97.Fn3024
func Fn3024(*base.Module, int32, int32, int32)
//go:linkname Fn3031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p147.Fn3031
func Fn3031(*base.Module, int32) int32
//go:linkname Fn3079 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p132.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4845 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p111.Fn4845
func Fn4845(*base.Module, int32, int32, int32) int32
//go:linkname Fn4855 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p147.Fn4855
func Fn4855(*base.Module, int32) int32
//go:linkname Fn4859 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p97.Fn4859
func Fn4859(*base.Module, int32, int32, int32)
//go:linkname Fn4959 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p132.Fn4959
func Fn4959(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5045 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p138.Fn5045
func Fn5045(*base.Module, int32) int32
//go:linkname Fn5046 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p134.Fn5046
func Fn5046(*base.Module, int32) int32
//go:linkname Fn8056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p112.Fn8056
func Fn8056(*base.Module, int32, int32, int32) int32
//go:linkname Fn8063 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p98.Fn8063
func Fn8063(*base.Module, int32, int32, int32)
//go:linkname Fn8070 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p147.Fn8070
func Fn8070(*base.Module, int32) int32
//go:linkname Fn8097 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p117.Fn8097
func Fn8097(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8248 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p132.Fn8248
func Fn8248(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p150.Fn8249
func Fn8249(*base.Module, int32, int32) int32
//go:linkname Fn8250 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p134.Fn8250
func Fn8250(*base.Module, int32, int32) int32
//go:linkname Fn8261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p134.Fn8261
func Fn8261(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8294 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p109.Fn8294
func Fn8294(*base.Module, int32, int32) int32
//go:linkname Fn8341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p136.Fn8341
func Fn8341(*base.Module, int32, int32) int32
//go:linkname Fn8423 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p139.Fn8423
func Fn8423(*base.Module, int32, int32) int32
//go:linkname Fn8424 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p139.Fn8424
func Fn8424(*base.Module, int32, int32) int32
//go:linkname Fn9890 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p98.Fn9890
func Fn9890(*base.Module, int32, int32, int32)
//go:linkname Fn9892 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p147.Fn9892
func Fn9892(*base.Module, int32) int32
//go:linkname Fn9893 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p112.Fn9893
func Fn9893(*base.Module, int32, int32, int32) int32
//go:linkname Fn9931 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p132.Fn9931
func Fn9931(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn10201 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p119.Fn10201
func Fn10201(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p98.Fn11625
func Fn11625(*base.Module, int32, int32, int32)
//go:linkname Fn11645 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p112.Fn11645
func Fn11645(*base.Module, int32, int32, int32) int32
//go:linkname Fn11665 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p133.Fn11665
func Fn11665(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11672 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p144.Fn11672
func Fn11672(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11776 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p146.Fn11776
func Fn11776(*base.Module, int32, int32) int32
//go:linkname Fn11777 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p144.Fn11777
func Fn11777(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11778 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p98.Fn11778
func Fn11778(*base.Module, int32, int32, int32)
//go:linkname Fn11786 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p141.Fn11786
func Fn11786(*base.Module, int32, int32) int32
//go:linkname Fn11805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p110.Fn11805
func Fn11805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11813 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p124.Fn11813
func Fn11813(*base.Module, int32, int32, int32)
//go:linkname Fn11892 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p130.Fn11892
func Fn11892(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11960 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p147.Fn11960
func Fn11960(*base.Module, int32) int32
