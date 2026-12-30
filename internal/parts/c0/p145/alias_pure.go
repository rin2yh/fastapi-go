//go:build !arm64 && !amd64

package p145

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "unsafe"
)
//go:linkname Fn256 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn256
func Fn256(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn257 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn257
func Fn257(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn499 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn499
func Fn499(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn500 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn500
func Fn500(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn527 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p153.Fn527
func Fn527(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1046 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn1046
func Fn1046(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1047 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn1047
func Fn1047(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn1157
func Fn1157(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1158 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn1158
func Fn1158(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1285 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn1285
func Fn1285(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1286 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn1286
func Fn1286(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1344 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p158.Fn1344
func Fn1344(*base.Module, int32)
//go:linkname Fn1473 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn1473
func Fn1473(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1474 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn1474
func Fn1474(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1730 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn1730
func Fn1730(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1731 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn1731
func Fn1731(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1875 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn1875
func Fn1875(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1876 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn1876
func Fn1876(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1992 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn1992
func Fn1992(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1993 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p152.Fn1993
func Fn1993(*base.Module, int32, int32) int32
//go:linkname Fn2010 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn2010
func Fn2010(*base.Module, int32, int32, int32)
//go:linkname Fn2229 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn2229
func Fn2229(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2230 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn2230
func Fn2230(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2513 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn2513
func Fn2513(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2514 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn2514
func Fn2514(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2604 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn2604
func Fn2604(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2605 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p152.Fn2605
func Fn2605(*base.Module, int32, int32) int32
//go:linkname Fn2622 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn2622
func Fn2622(*base.Module, int32, int32, int32)
//go:linkname Fn2669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn2669
func Fn2669(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2670 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn2670
func Fn2670(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn2799
func Fn2799(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn2800
func Fn2800(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2856 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p158.Fn2856
func Fn2856(*base.Module, int32)
//go:linkname Fn2880 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn2880
func Fn2880(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2881 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn2881
func Fn2881(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2960 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn2960
func Fn2960(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2961 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn2961
func Fn2961(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p152.Fn3051
func Fn3051(*base.Module, int32, int32) int32
//go:linkname Fn3068 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn3068
func Fn3068(*base.Module, int32, int32, int32)
//go:linkname Fn3178 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn3178
func Fn3178(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3179 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn3179
func Fn3179(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn3333
func Fn3333(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn3334
func Fn3334(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3398 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn3398
func Fn3398(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3399 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn3399
func Fn3399(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3487 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn3487
func Fn3487(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3488 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p152.Fn3488
func Fn3488(*base.Module, int32, int32) int32
//go:linkname Fn3504 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn3504
func Fn3504(*base.Module, int32, int32, int32)
//go:linkname Fn3549 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn3549
func Fn3549(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3550 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn3550
func Fn3550(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3666 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn3666
func Fn3666(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3667 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p152.Fn3667
func Fn3667(*base.Module, int32, int32) int32
//go:linkname Fn3683 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn3683
func Fn3683(*base.Module, int32, int32, int32)
//go:linkname Fn3710 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn3710
func Fn3710(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3711 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn3711
func Fn3711(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3827 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn3827
func Fn3827(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3828 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p152.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3844 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn3844
func Fn3844(*base.Module, int32, int32, int32)
//go:linkname Fn3931 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn3931
func Fn3931(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3932 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn3932
func Fn3932(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4158 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn4158
func Fn4158(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4159 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn4159
func Fn4159(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4317 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p158.Fn4317
func Fn4317(*base.Module, int32)
//go:linkname Fn4344 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn4344
func Fn4344(*base.Module, int32, int32, int32)
//go:linkname Fn4361 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn4361
func Fn4361(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p152.Fn4362
func Fn4362(*base.Module, int32, int32) int32
//go:linkname Fn4379 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn4379
func Fn4379(*base.Module, int32, int32, int32)
//go:linkname Fn4444 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn4444
func Fn4444(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4445 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn4445
func Fn4445(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4554 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn4554
func Fn4554(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4555 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p152.Fn4555
func Fn4555(*base.Module, int32, int32) int32
//go:linkname Fn4572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn4572
func Fn4572(*base.Module, int32, int32, int32)
//go:linkname Fn4612 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn4612
func Fn4612(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4613 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn4613
func Fn4613(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn4709
func Fn4709(*base.Module, int32, int32, int32)
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p139.Fn4723
func Fn4723(*base.Module, int32)
//go:linkname Fn4729 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn4729
func Fn4729(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4730 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p152.Fn4730
func Fn4730(*base.Module, int32, int32) int32
//go:linkname Fn4746 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn4746
func Fn4746(*base.Module, int32, int32, int32)
//go:linkname Fn4850 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn4850
func Fn4850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4851 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn4851
func Fn4851(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4921 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p148.Fn4921
func Fn4921(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4924 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p124.Fn4924
func Fn4924(*base.Module, int32, int32, int32) int32
//go:linkname Fn4925 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p144.Fn4925
func Fn4925(*base.Module)
//go:linkname Fn5010 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn5010
func Fn5010(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5011 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p152.Fn5011
func Fn5011(*base.Module, int32, int32) int32
//go:linkname Fn5027 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn5027
func Fn5027(*base.Module, int32, int32, int32)
//go:linkname Fn5055 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn5055
func Fn5055(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn5056
func Fn5056(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5123 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn5123
func Fn5123(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5124 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p128.Fn5124
func Fn5124(*base.Module, int32, int32) int32
//go:linkname Fn5140 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn5140
func Fn5140(*base.Module, int32, int32, int32)
//go:linkname Fn5173 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn5173
func Fn5173(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5174 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn5174
func Fn5174(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn5261
func Fn5261(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5262 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn5262
func Fn5262(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5346 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p158.Fn5346
func Fn5346(*base.Module, int32)
//go:linkname Fn5370 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn5370
func Fn5370(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5371 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn5371
func Fn5371(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5473 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn5473
func Fn5473(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5474 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p152.Fn5474
func Fn5474(*base.Module, int32, int32) int32
//go:linkname Fn5490 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn5490
func Fn5490(*base.Module, int32, int32, int32)
//go:linkname Fn5547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn5547
func Fn5547(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5548 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn5548
func Fn5548(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5707 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p158.Fn5707
func Fn5707(*base.Module, int32)
//go:linkname Fn5744 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn5744
func Fn5744(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5745 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn5745
func Fn5745(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5856 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn5856
func Fn5856(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn5857
func Fn5857(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p158.Fn5910
func Fn5910(*base.Module, int32)
//go:linkname Fn5939 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn5939
func Fn5939(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5940 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn5940
func Fn5940(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6011 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn6011
func Fn6011(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn6012 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn6012
func Fn6012(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6047 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn6047
func Fn6047(*base.Module, int32, int32, int32)
//go:linkname Fn6080 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p158.Fn6080
func Fn6080(*base.Module, int32)
//go:linkname Fn6117 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p135.Fn6117
func Fn6117(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn6118 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p141.Fn6118
func Fn6118(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6815 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p127.Fn6815
func Fn6815(*base.Module, int32, int32, int32) int32
//go:linkname Fn6855 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p154.Fn6855
func Fn6855(*base.Module, int32, int32, int32)
//go:linkname Fn8499 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p158.Fn8499
func Fn8499(*base.Module, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn8601
func Fn8601(*base.Module) int32
//go:linkname Fn8604 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn8604
func Fn8604(*base.Module, int32) int32
//go:linkname Fn8828 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p158.Fn8828
func Fn8828(*base.Module, int32)
//go:linkname Fn8922 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn8922
func Fn8922(*base.Module) int32
//go:linkname Fn8925 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn8925
func Fn8925(*base.Module, int32) int32
