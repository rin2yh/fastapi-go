//go:build !arm64 && !amd64

package p145

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "unsafe"
)
//go:linkname Fn387 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn387
func Fn387(*base.Module, int32, int32, int32) int32
//go:linkname Fn789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn789
func Fn789(*base.Module, int32, int32, int32) int32
//go:linkname Fn818 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p133.Fn818
func Fn818(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn949 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p120.Fn949
func Fn949(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn974 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn974
func Fn974(*base.Module, int32, int32, int32) int32
//go:linkname Fn1006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p133.Fn1006
func Fn1006(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1134 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p138.Fn1134
func Fn1134(*base.Module, int32) int32
//go:linkname Fn1245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn1245
func Fn1245(*base.Module, int32, int32, int32) int32
//go:linkname Fn1500 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn1500
func Fn1500(*base.Module, int32, int32, int32) int32
//go:linkname Fn1592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn1592
func Fn1592(*base.Module, int32, int32, int32) int32
//go:linkname Fn1816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn1816
func Fn1816(*base.Module, int32, int32, int32) int32
//go:linkname Fn2183 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p154.Fn2183
func Fn2183(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn2235
func Fn2235(*base.Module, int32, int32, int32) int32
//go:linkname Fn2267 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p133.Fn2267
func Fn2267(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2517 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p121.Fn2517
func Fn2517(*base.Module, int32, int32, int32) int32
//go:linkname Fn2605 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p136.Fn2605
func Fn2605(*base.Module) int32
//go:linkname Fn2728 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p154.Fn2728
func Fn2728(*base.Module, int32)
//go:linkname Fn2741 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p121.Fn2741
func Fn2741(*base.Module, int32, int32, int32) int32
//go:linkname Fn2755 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p109.Fn2755
func Fn2755(*base.Module, int32, int32, int32)
//go:linkname Fn2771 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn2771
func Fn2771(*base.Module, int32, int32, int32) int32
//go:linkname Fn2914 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p136.Fn2914
func Fn2914(*base.Module) int32
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p121.Fn3324
func Fn3324(*base.Module, int32, int32, int32) int32
//go:linkname Fn3352 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn3352
func Fn3352(*base.Module, int32, int32, int32) int32
//go:linkname Fn3446 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p136.Fn3446
func Fn3446(*base.Module) int32
//go:linkname Fn3459 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p154.Fn3459
func Fn3459(*base.Module, int32)
//go:linkname Fn3477 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p109.Fn3477
func Fn3477(*base.Module, int32, int32, int32)
//go:linkname Fn3502 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p120.Fn3502
func Fn3502(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3515 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn3515
func Fn3515(*base.Module, int32, int32, int32) int32
//go:linkname Fn3696 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p135.Fn3696
func Fn3696(*base.Module) int32
//go:linkname Fn3791 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn3791
func Fn3791(*base.Module, int32, int32, int32) int32
//go:linkname Fn4172 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn4172
func Fn4172(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn4316
func Fn4316(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4441 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn4441
func Fn4441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4670 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn4670
func Fn4670(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5039 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn5039
func Fn5039(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn5281
func Fn5281(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5321 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p133.Fn5321
func Fn5321(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5440 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn5440
func Fn5440(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p133.Fn5480
func Fn5480(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn5583
func Fn5583(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5739 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn5739
func Fn5739(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5875 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p109.Fn5875
func Fn5875(*base.Module, int32, int32, int32)
//go:linkname Fn5894 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn5894
func Fn5894(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5937 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p133.Fn5937
func Fn5937(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6084 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn6084
func Fn6084(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6123 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p133.Fn6123
func Fn6123(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn6199
func Fn6199(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p133.Fn6239
func Fn6239(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6349 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn6349
func Fn6349(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6391 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p133.Fn6391
func Fn6391(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6699 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn6699
func Fn6699(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6739 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p133.Fn6739
func Fn6739(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6956 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn6956
func Fn6956(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6996 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p136.Fn6996
func Fn6996(*base.Module, int32) int32
//go:linkname Fn7474 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p154.Fn7474
func Fn7474(*base.Module, int32)
//go:linkname Fn7527 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn7527
func Fn7527(*base.Module, int32, int32, int32) int32
//go:linkname Fn7762 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p121.Fn7762
func Fn7762(*base.Module, int32, int32, int32) int32
//go:linkname Fn7780 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn7780
func Fn7780(*base.Module, int32, int32, int32) int32
//go:linkname Fn7872 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p136.Fn7872
func Fn7872(*base.Module) int32
//go:linkname Fn8311 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn8311
func Fn8311(*base.Module, int32, int32, int32) int32
//go:linkname Fn8545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p122.Fn8545
func Fn8545(*base.Module, int32, int32, int32) int32
//go:linkname Fn8555 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p110.Fn8555
func Fn8555(*base.Module, int32, int32, int32)
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn8571
func Fn8571(*base.Module, int32, int32, int32) int32
//go:linkname Fn8602 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p133.Fn8602
func Fn8602(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8780 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p135.Fn8780
func Fn8780(*base.Module) int32
//go:linkname Fn8850 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p122.Fn8850
func Fn8850(*base.Module, int32, int32, int32) int32
//go:linkname Fn8860 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p110.Fn8860
func Fn8860(*base.Module, int32, int32, int32)
//go:linkname Fn8881 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn8881
func Fn8881(*base.Module, int32, int32, int32) int32
//go:linkname Fn9098 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p136.Fn9098
func Fn9098(*base.Module) int32
//go:linkname Fn9204 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p120.Fn9204
func Fn9204(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9222 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn9222
func Fn9222(*base.Module, int32, int32, int32) int32
//go:linkname Fn9254 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p133.Fn9254
func Fn9254(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9441 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p135.Fn9441
func Fn9441(*base.Module) int32
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn9501
func Fn9501(*base.Module, int32, int32, int32) int32
//go:linkname Fn9888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn9888
func Fn9888(*base.Module, int32, int32, int32) int32
//go:linkname Fn10121 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn10121
func Fn10121(*base.Module, int32, int32, int32) int32
//go:linkname Fn10311 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn10311
func Fn10311(*base.Module, int32, int32, int32) int32
//go:linkname Fn10456 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn10456
func Fn10456(*base.Module, int32, int32, int32) int32
