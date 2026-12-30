//go:build !arm64 && !amd64

package p92

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "unsafe"
)
//go:linkname Fn384 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p143.Fn384
func Fn384(*base.Module, int32, int32, int32) int32
//go:linkname Fn386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p161.Fn386
func Fn386(*base.Module, int32, int32) int32
//go:linkname Fn389 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p114.Fn389
func Fn389(*base.Module, int32, int32, int32)
//go:linkname Fn400 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p133.Fn400
func Fn400(*base.Module, int32, int32, int32) int32
//go:linkname Fn402 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn402
func Fn402(*base.Module, int32, int32, int32)
//go:linkname Fn411 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn411
func Fn411(*base.Module, int32) int32
//go:linkname Fn526 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p144.Fn526
func Fn526(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn553 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p157.Fn553
func Fn553(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn799
func Fn799(*base.Module, int32, int32) int32
//go:linkname Fn1876 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn1876
func Fn1876(*base.Module, int32) int32
//go:linkname Fn1883 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p133.Fn1883
func Fn1883(*base.Module, int32, int32, int32) int32
//go:linkname Fn1884 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p114.Fn1884
func Fn1884(*base.Module, int32, int32, int32)
//go:linkname Fn1887 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn1887
func Fn1887(*base.Module, int32) int32
//go:linkname Fn1897 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn1897
func Fn1897(*base.Module, int32)
//go:linkname Fn1918 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn1918
func Fn1918(*base.Module, int32, int32, int32)
//go:linkname Fn1992 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p147.Fn1992
func Fn1992(*base.Module, int32, int32, int32) int32
//go:linkname Fn2000 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p128.Fn2000
func Fn2000(*base.Module, int32, int32, int32) int32
//go:linkname Fn2001 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn2001
func Fn2001(*base.Module)
//go:linkname Fn2382 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p114.Fn2382
func Fn2382(*base.Module, int32, int32, int32)
//go:linkname Fn2385 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn2385
func Fn2385(*base.Module, int32) int32
//go:linkname Fn2395 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn2395
func Fn2395(*base.Module, int32)
//go:linkname Fn2878 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn2878
func Fn2878(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p124.Fn2889
func Fn2889(*base.Module, int32, int32, int32) int32
//go:linkname Fn2890 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn2890
func Fn2890(*base.Module, int32)
//go:linkname Fn2895 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p162.Fn2895
func Fn2895(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4009 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn4009
func Fn4009(*base.Module, int32, int32, int32)
//go:linkname Fn4020 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn4020
func Fn4020(*base.Module, int32)
//go:linkname Fn4235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn4235
func Fn4235(*base.Module)
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p128.Fn4244
func Fn4244(*base.Module, int32, int32, int32) int32
//go:linkname Fn4580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p177.Fn4580
func Fn4580(*base.Module, int32)
//go:linkname Fn4633 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn4633
func Fn4633(*base.Module, int32, int32, int32)
//go:linkname Fn4646 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn4646
func Fn4646(*base.Module, int32)
//go:linkname Fn4656 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p177.Fn4656
func Fn4656(*base.Module, int32)
//go:linkname Fn4894 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn4894
func Fn4894(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4904 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p128.Fn4904
func Fn4904(*base.Module, int32, int32, int32) int32
//go:linkname Fn4905 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn4905
func Fn4905(*base.Module)
//go:linkname Fn4927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p174.Fn4927
func Fn4927(*base.Module, int32, int32) int32
//go:linkname Fn4928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p174.Fn4928
func Fn4928(*base.Module, int32, int32) int32
//go:linkname Fn4929 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p174.Fn4929
func Fn4929(*base.Module, int32, int32) int32
//go:linkname Fn4930 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p174.Fn4930
func Fn4930(*base.Module, int32, int32) int32
//go:linkname Fn7787 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p134.Fn7787
func Fn7787(*base.Module, int32, int32, int32) int32
//go:linkname Fn7794 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn7794
func Fn7794(*base.Module, int32, int32, int32)
//go:linkname Fn7797 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn7797
func Fn7797(*base.Module, int32) int32
//go:linkname Fn7905 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn7905
func Fn7905(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7907 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p157.Fn7907
func Fn7907(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8751 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn8751
func Fn8751(*base.Module, int32, int32, int32)
//go:linkname Fn8838 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p153.Fn8838
func Fn8838(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8839 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn8839
func Fn8839(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9145 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p177.Fn9145
func Fn9145(*base.Module, int32)
//go:linkname Fn9193 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn9193
func Fn9193(*base.Module, int32, int32, int32)
//go:linkname Fn9203 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p131.Fn9203
func Fn9203(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p153.Fn9492
func Fn9492(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9518 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p162.Fn9518
func Fn9518(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p157.Fn9547
func Fn9547(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10269 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p134.Fn10269
func Fn10269(*base.Module, int32, int32, int32) int32
//go:linkname Fn10270 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn10270
func Fn10270(*base.Module, int32, int32, int32)
//go:linkname Fn10303 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn10303
func Fn10303(*base.Module, int32, int32, int32)
//go:linkname Fn10443 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn10443
func Fn10443(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn10485 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p161.Fn10485
func Fn10485(*base.Module, int32, int32) int32
//go:linkname Fn10501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p175.Fn10501
func Fn10501(*base.Module, int32, int32) int32
//go:linkname Fn10502 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p175.Fn10502
func Fn10502(*base.Module, int32, int32) int32
//go:linkname Fn10503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p175.Fn10503
func Fn10503(*base.Module, int32, int32) int32
//go:linkname Fn11032 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn11032
func Fn11032(*base.Module, int32, int32, int32)
//go:linkname Fn11037 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p134.Fn11037
func Fn11037(*base.Module, int32, int32, int32) int32
//go:linkname Fn11053 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn11053
func Fn11053(*base.Module, int32) int32
//go:linkname Fn11199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn11199
func Fn11199(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11237 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p177.Fn11237
func Fn11237(*base.Module, int32, int32) int32
//go:linkname Fn11585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn11585
func Fn11585(*base.Module, int32, int32, int32)
//go:linkname Fn11713 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p153.Fn11713
func Fn11713(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11940 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p131.Fn11940
func Fn11940(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11952 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p116.Fn11952
func Fn11952(*base.Module, int32, int32, int32)
//go:linkname Fn11955 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn11955
func Fn11955(*base.Module, int32) int32
//go:linkname Fn11986 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p139.Fn11986
func Fn11986(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12121 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p153.Fn12121
func Fn12121(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn12131 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p177.Fn12131
func Fn12131(*base.Module, int32, int32) int32
//go:linkname Fn12158 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p157.Fn12158
func Fn12158(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn13451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p134.Fn13451
func Fn13451(*base.Module, int32, int32, int32) int32
//go:linkname Fn13461 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p116.Fn13461
func Fn13461(*base.Module, int32, int32, int32)
//go:linkname Fn13464 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn13464
func Fn13464(*base.Module, int32) int32
//go:linkname Fn13583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn13583
func Fn13583(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn14474 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p116.Fn14474
func Fn14474(*base.Module, int32, int32, int32)
//go:linkname Fn14476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p131.Fn14476
func Fn14476(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn14522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p153.Fn14522
func Fn14522(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn14538 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p174.Fn14538
func Fn14538(*base.Module, int32, int32) int32
