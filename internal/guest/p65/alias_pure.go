//go:build !arm64 && !amd64

package p65

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn68 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn90 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn90
func Fn90(*base.Module, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn149 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn149
func Fn149(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn296 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn296
func Fn296(*base.Module, int32) int32
//go:linkname Fn332 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn332
func Fn332(*base.Module, int32) int32
//go:linkname Fn336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn336
func Fn336(*base.Module, int32) int32
//go:linkname Fn339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn339
func Fn339(*base.Module, int32) int32
//go:linkname Fn372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn372
func Fn372(*base.Module, int32) int32
//go:linkname Fn377 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn377
func Fn377(*base.Module, int32) int32
//go:linkname Fn442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn442
func Fn442(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn577 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn577
func Fn577(*base.Module, int32, int32) int32
//go:linkname Fn588 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn588
func Fn588(*base.Module, int32, int32) int32
//go:linkname Fn589 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn589
func Fn589(*base.Module, int32, int32, int32) int32
//go:linkname Fn637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn637
func Fn637(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn638 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn638
func Fn638(*base.Module, int32, int32, int32)
//go:linkname Fn639 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn639
func Fn639(*base.Module, int32, int32, int32) int32
//go:linkname Fn734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn734
func Fn734(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn735 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn735
func Fn735(*base.Module, int32, int32, int32)
//go:linkname Fn736 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn736
func Fn736(*base.Module, int32, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn790 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn790
func Fn790(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn791 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn791
func Fn791(*base.Module, int32, int32, int32)
//go:linkname Fn792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn792
func Fn792(*base.Module, int32, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn869
func Fn869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1320 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1320
func Fn1320(*base.Module, int32, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1446 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1446
func Fn1446(*base.Module, int32) int32
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn1563
func Fn1563(*base.Module, int32, int32, int32) int32
//go:linkname Fn1575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1575
func Fn1575(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1665
func Fn1665(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1907 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn1907
func Fn1907(*base.Module, int32)
//go:linkname Fn2068 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2068
func Fn2068(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2150 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn2150
func Fn2150(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2461 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2466 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn2466
func Fn2466(*base.Module, int32, int32) int32
//go:linkname Fn2469 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2471 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2471
func Fn2471(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2607 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2607
func Fn2607(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2629 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn2629
func Fn2629(*base.Module, int32, int32, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3047 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn3047
func Fn3047(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3056 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3057 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn3057
func Fn3057(*base.Module, int32, int32) int32
//go:linkname Fn3058 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn3058
func Fn3058(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3228 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn3228
func Fn3228(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3229 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn3229
func Fn3229(*base.Module, int32, int32, int32)
//go:linkname Fn3230 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn3230
func Fn3230(*base.Module, int32, int32, int32) int32
//go:linkname Fn3353 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn3353
func Fn3353(*base.Module, int32, int32, int32) int32
//go:linkname Fn3363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3363
func Fn3363(*base.Module, int32, int32) int32
//go:linkname Fn3366 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3366
func Fn3366(*base.Module, int32, int32) int32
//go:linkname Fn3504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3504
func Fn3504(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3506
func Fn3506(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3517 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3517
func Fn3517(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn3726
func Fn3726(*base.Module, int32, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4111 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4111
func Fn4111(*base.Module, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4120 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn4120
func Fn4120(*base.Module, int32, int32, int32)
//go:linkname Fn4121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32, int32) int32
//go:linkname Fn4122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4219
func Fn4219(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4282 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4282
func Fn4282(*base.Module, int32) int32
//go:linkname Fn4345 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4345
func Fn4345(*base.Module, int32) int32
//go:linkname Fn4353 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn4353
func Fn4353(*base.Module, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4473 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn4473
func Fn4473(*base.Module, int32, int32, int32) int32
//go:linkname Fn4475 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn4475
func Fn4475(*base.Module, int32, int32) int32
//go:linkname Fn4621 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn4621
func Fn4621(*base.Module, int32) int32
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4677 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn4677
func Fn4677(*base.Module, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4699 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4699
func Fn4699(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4735 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn4735
func Fn4735(*base.Module, int32) int32
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4822 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4822
func Fn4822(*base.Module, int32) int32
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn4873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn4873
func Fn4873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4879 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn4879
func Fn4879(*base.Module, int64, int32, int32, int32)
//go:linkname Fn5139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn5139
func Fn5139(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5225 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn5225
func Fn5225(*base.Module, int32, int32) int32
//go:linkname Fn5259 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5259
func Fn5259(*base.Module, int32) int32
//go:linkname Fn6040 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn6040
func Fn6040(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn6586
func Fn6586(*base.Module, int32, int32, int32) int32
//go:linkname Fn6607 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn6607
func Fn6607(*base.Module, int32, int32, int32) int32
//go:linkname Fn6924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn6954 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn6954
func Fn6954(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6965 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6965
func Fn6965(*base.Module, int32, int32, int32) int32
//go:linkname Fn7098 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn7098
func Fn7098(*base.Module, int64) int32
//go:linkname Fn7099 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn7099
func Fn7099(*base.Module, int32) int32
//go:linkname Fn7103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn7103
func Fn7103(*base.Module, int64) int64
//go:linkname Fn7845 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn7845
func Fn7845(*base.Module, int32, int32) int32
//go:linkname Fn8083 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn8083
func Fn8083(*base.Module, int32)
//go:linkname Fn8105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn8105
func Fn8105(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8190 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8190
func Fn8190(*base.Module, int32, int32, int32, int32, int64, int32)
//go:linkname Fn8200 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn8200
func Fn8200(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8214 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8214
func Fn8214(*base.Module, int32, int64)
//go:linkname Fn8544 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8544
func Fn8544(*base.Module, int32)
//go:linkname Fn8563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn8563
func Fn8563(*base.Module)
//go:linkname Fn8564 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8564
func Fn8564(*base.Module, int32)
//go:linkname Fn8565 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8565
func Fn8565(*base.Module, int32, int32)
//go:linkname Fn8566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn8567
func Fn8567(*base.Module, int32, int32, int32)
//go:linkname Fn8570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8570
func Fn8570(*base.Module, int32)
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8571
func Fn8571(*base.Module, int32, int32)
//go:linkname Fn8573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn8573
func Fn8573(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8599
func Fn8599(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8624
func Fn8624(*base.Module, int32)
//go:linkname Fn8626 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn8626
func Fn8626(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8634
func Fn8634(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn8641
func Fn8641(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn8744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn8744
func Fn8744(*base.Module, int32, int32, int32)
//go:linkname Fn8789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn8789
func Fn8789(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8796 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8796
func Fn8796(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8814 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8814
func Fn8814(*base.Module, int32, int32) int32
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn8835
func Fn8835(*base.Module, int32, int32)
//go:linkname Fn8985 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn8985
func Fn8985(*base.Module, int32, int32, int32) int32
//go:linkname Fn9135 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn9135
func Fn9135(*base.Module, int32, int32) int32
//go:linkname Fn9156 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9156
func Fn9156(*base.Module, int32, int32) int32
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn9162
func Fn9162(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn9165
func Fn9165(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9185
func Fn9185(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9216
func Fn9216(*base.Module, int32, int32, int32) int32
//go:linkname Fn9289 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn9289
func Fn9289(*base.Module, int64, int32) int32
//go:linkname Fn9390 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p32.Fn9390
func Fn9390(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn9634
func Fn9634(*base.Module, int32, int32)
//go:linkname Fn9635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn9635
func Fn9635(*base.Module, int32, int32)
//go:linkname Fn9636 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn9636
func Fn9636(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9638 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p29.Fn9638
func Fn9638(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9720 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn9720
func Fn9720(*base.Module, int32) int32
//go:linkname Fn9899 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9899
func Fn9899(*base.Module, int32, float64, int32) int32
//go:linkname Fn10162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn10162
func Fn10162(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10478 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn10478
func Fn10478(*base.Module, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn10586
func Fn10586(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10587 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10587
func Fn10587(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11262 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn11262
func Fn11262(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11270 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn11270
func Fn11270(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn11364
func Fn11364(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11390 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn11390
func Fn11390(*base.Module, int32) int32
//go:linkname Fn11391 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11391
func Fn11391(*base.Module, int32)
//go:linkname Fn11404 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn11404
func Fn11404(*base.Module, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn11405
func Fn11405(*base.Module, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11533 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn11533
func Fn11533(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11534 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p24.Fn11534
func Fn11534(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn11567
func Fn11567(*base.Module, int32)
//go:linkname Fn11568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn11568
func Fn11568(*base.Module, int32) int32
//go:linkname Fn11702 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn11702
func Fn11702(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11704 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn11704
func Fn11704(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11706 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn11706
func Fn11706(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12063 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12317 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn12317
func Fn12317(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn12324 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12453 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12453
func Fn12453(*base.Module, int32) int32
//go:linkname Fn12457 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12457
func Fn12457(*base.Module, int32) int32
//go:linkname Fn12480 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12480
func Fn12480(*base.Module, int32) int32
//go:linkname Fn12491 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12491
func Fn12491(*base.Module, int32, int32, int32)
//go:linkname Fn12497 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p31.Fn12497
func Fn12497(*base.Module)
//go:linkname Fn12505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn12505
func Fn12505(*base.Module, int32, int32) int32
//go:linkname Fn12646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12661
func Fn12661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12711 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12711
func Fn12711(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12712 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p24.Fn12712
func Fn12712(*base.Module, int32, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
