//go:build !arm64 && !amd64

package p61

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
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn380 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn380
func Fn380(*base.Module, int32) int32
//go:linkname Fn384 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn384
func Fn384(*base.Module, int32) int32
//go:linkname Fn387 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn387
func Fn387(*base.Module, int32) int32
//go:linkname Fn395 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn395
func Fn395(*base.Module, int32) int32
//go:linkname Fn398 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn398
func Fn398(*base.Module, int32) int32
//go:linkname Fn400 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn400
func Fn400(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn530 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn530
func Fn530(*base.Module, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn577 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn577
func Fn577(*base.Module, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn746 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn746
func Fn746(*base.Module, int32, int32) int32
//go:linkname Fn778 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn778
func Fn778(*base.Module, int32, int32)
//go:linkname Fn849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn867
func Fn867(*base.Module, int32, int32, int32) int32
//go:linkname Fn869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn869
func Fn869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn882 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn882
func Fn882(*base.Module, int32, int32) int32
//go:linkname Fn1120 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1120
func Fn1120(*base.Module, int32, int32) int32
//go:linkname Fn1124 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1124
func Fn1124(*base.Module, int32, int32) int32
//go:linkname Fn1127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn1127
func Fn1127(*base.Module, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1286 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1286
func Fn1286(*base.Module, int32) int32
//go:linkname Fn1288 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn1288
func Fn1288(*base.Module, int32, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1543 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1543
func Fn1543(*base.Module, int32, int32) int32
//go:linkname Fn1550 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1550
func Fn1550(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1575
func Fn1575(*base.Module, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1650
func Fn1650(*base.Module, int64) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1665
func Fn1665(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1671 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1671
func Fn1671(*base.Module, int32) int64
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1783 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn1783
func Fn1783(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1822 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1822
func Fn1822(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1902 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn1902
func Fn1902(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2159 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
//go:linkname Fn2161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn2161
func Fn2161(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2199 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2199
func Fn2199(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2236 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn2236
func Fn2236(*base.Module, int32)
//go:linkname Fn2253 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2253
func Fn2253(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2254 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn2254
func Fn2254(*base.Module, int32, int32)
//go:linkname Fn2283 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn2283
func Fn2283(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn2284 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn2284
func Fn2284(*base.Module, int32)
//go:linkname Fn2312 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn2312
func Fn2312(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2313 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn2313
func Fn2313(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2466 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn2466
func Fn2466(*base.Module, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2607 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2607
func Fn2607(*base.Module, int32, int32) int32
//go:linkname Fn2617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2617
func Fn2617(*base.Module, int32, int32) int32
//go:linkname Fn2619 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2619
func Fn2619(*base.Module, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2629 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn2629
func Fn2629(*base.Module, int32, int32, int32) int32
//go:linkname Fn2632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn2632
func Fn2632(*base.Module, int32, int32, int32) int32
//go:linkname Fn2667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25.Fn2667
func Fn2667(*base.Module, int32, int32, int32) int32
//go:linkname Fn2681 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn2681
func Fn2681(*base.Module, int32, int32)
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3057 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn3057
func Fn3057(*base.Module, int32, int32) int32
//go:linkname Fn3058 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn3058
func Fn3058(*base.Module, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3074 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn3074
func Fn3074(*base.Module, int32, int32) int32
//go:linkname Fn3101 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn3101
func Fn3101(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3115
func Fn3115(*base.Module, int32) int32
//go:linkname Fn3138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3138
func Fn3138(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn3139
func Fn3139(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3418 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3418
func Fn3418(*base.Module, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p1.Fn3728
func Fn3728(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4114
func Fn4114(*base.Module, int32)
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
//go:linkname Fn4121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32, int32) int32
//go:linkname Fn4122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4133 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4230 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn4230
func Fn4230(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4401 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn4401
func Fn4401(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4823 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4823
func Fn4823(*base.Module) int32
//go:linkname Fn4863 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4863
func Fn4863(*base.Module, int32) int64
//go:linkname Fn4867 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn4867
func Fn4867(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5246 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn5246
func Fn5246(*base.Module, int32, int32) int32
//go:linkname Fn5526 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn5526
func Fn5526(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6321 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn6321
func Fn6321(*base.Module, int32, int32, int32) int32
//go:linkname Fn6812 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn6812
func Fn6812(*base.Module, int32, int32) int32
//go:linkname Fn6964 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn6964
func Fn6964(*base.Module, int32, int32) int32
//go:linkname Fn6965 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6965
func Fn6965(*base.Module, int32, int32, int32) int32
//go:linkname Fn7435 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn7435
func Fn7435(*base.Module, int32, int32, int32) int32
//go:linkname Fn8251 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn8251
func Fn8251(*base.Module, int32) int32
//go:linkname Fn8252 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn8252
func Fn8252(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn8342
func Fn8342(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8345 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8345
func Fn8345(*base.Module, int32, int32)
//go:linkname Fn8346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn8346
func Fn8346(*base.Module, int32, int32, int32, int32, int32, int32, int32)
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
//go:linkname Fn8570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8570
func Fn8570(*base.Module, int32)
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8571
func Fn8571(*base.Module, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8595
func Fn8595(*base.Module, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8624
func Fn8624(*base.Module, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8648
func Fn8648(*base.Module, int32, int32) int32
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn8716 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8716
func Fn8716(*base.Module, int32) int32
//go:linkname Fn8824 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn8824
func Fn8824(*base.Module, int32) int32
//go:linkname Fn8829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8829
func Fn8829(*base.Module, int32, int32, int32)
//go:linkname Fn8835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn8835
func Fn8835(*base.Module, int32, int32)
//go:linkname Fn8971 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8971
func Fn8971(*base.Module, int32)
//go:linkname Fn8981 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn8981
func Fn8981(*base.Module, int32, int32)
//go:linkname Fn8982 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn8982
func Fn8982(*base.Module, int32, int32, int32)
//go:linkname Fn8991 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8991
func Fn8991(*base.Module, int32) int32
//go:linkname Fn9009 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9009
func Fn9009(*base.Module, int32)
//go:linkname Fn9145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn9145
func Fn9145(*base.Module, int32, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn9153
func Fn9153(*base.Module, int32, int32, int32)
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9357 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn9357
func Fn9357(*base.Module, int32)
//go:linkname Fn9358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9358
func Fn9358(*base.Module, int32)
//go:linkname Fn9402 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn9402
func Fn9402(*base.Module, int32, int32, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9641
func Fn9641(*base.Module, int32, int32)
//go:linkname Fn9643 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn9643
func Fn9643(*base.Module, int32, int32, int32)
//go:linkname Fn9645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9645
func Fn9645(*base.Module, int32)
//go:linkname Fn9795 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn9795
func Fn9795(*base.Module, int32)
//go:linkname Fn9796 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn9796
func Fn9796(*base.Module, int32)
//go:linkname Fn10104 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn10104
func Fn10104(*base.Module, int32, int32, int32)
//go:linkname Fn10166 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn10166
func Fn10166(*base.Module, int32, int32, int64, int32)
//go:linkname Fn10167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn10167
func Fn10167(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10249 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10249
func Fn10249(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10260 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn10260
func Fn10260(*base.Module, int32)
//go:linkname Fn10267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10267
func Fn10267(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10331 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn10331
func Fn10331(*base.Module, int32, int32)
//go:linkname Fn10332 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn10332
func Fn10332(*base.Module, int32, int32)
//go:linkname Fn10343 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn10343
func Fn10343(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn10346
func Fn10346(*base.Module, int32, int32) int32
//go:linkname Fn10380 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn10380
func Fn10380(*base.Module, int32, int32, int32)
//go:linkname Fn10400 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10400
func Fn10400(*base.Module, int32, int32)
//go:linkname Fn10460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10460
func Fn10460(*base.Module, int32, int32, int32)
//go:linkname Fn10559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn10559
func Fn10559(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10597
func Fn10597(*base.Module, int32, int32, int32) int32
//go:linkname Fn10742 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn10742
func Fn10742(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10779 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn10779
func Fn10779(*base.Module, int32) int32
//go:linkname Fn10835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn10835
func Fn10835(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10836 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn10836
func Fn10836(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10837 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn10837
func Fn10837(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10839 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p16.Fn10839
func Fn10839(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10840 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn10840
func Fn10840(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10841 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p21.Fn10841
func Fn10841(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10845 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn10845
func Fn10845(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10847 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10847
func Fn10847(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10848 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn10848
func Fn10848(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p29.Fn10849
func Fn10849(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p32.Fn10850
func Fn10850(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10855 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p40.Fn10855
func Fn10855(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10856 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn10856
func Fn10856(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10857 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10857
func Fn10857(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10858 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10858
func Fn10858(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn10860
func Fn10860(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10861 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn10861
func Fn10861(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn10862
func Fn10862(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10863 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn10863
func Fn10863(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10864 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn10864
func Fn10864(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn10868
func Fn10868(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn10870
func Fn10870(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10871 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn10871
func Fn10871(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn10873
func Fn10873(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10874 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn10874
func Fn10874(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10875 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p46.Fn10875
func Fn10875(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10876 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn10876
func Fn10876(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10878 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn10878
func Fn10878(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10883 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p15.Fn10883
func Fn10883(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10889 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn10889
func Fn10889(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10890 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn10890
func Fn10890(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10891 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p32.Fn10891
func Fn10891(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10892 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn10892
func Fn10892(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn10893
func Fn10893(*base.Module, int32, int32, int32)
//go:linkname Fn10894 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn10894
func Fn10894(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10895 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p15.Fn10895
func Fn10895(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10902 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p16.Fn10902
func Fn10902(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10904 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn10904
func Fn10904(*base.Module, int32, int32, int32)
//go:linkname Fn10905 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn10905
func Fn10905(*base.Module, int32, int32, int32)
//go:linkname Fn10909 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn10909
func Fn10909(*base.Module, int32, int32, int32)
//go:linkname Fn10910 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn10910
func Fn10910(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11297 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn11297
func Fn11297(*base.Module, int32)
//go:linkname Fn11346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn11346
func Fn11346(*base.Module, int32)
//go:linkname Fn11347 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn11347
func Fn11347(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11412 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11427 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn11427
func Fn11427(*base.Module, int32, int32, int32)
//go:linkname Fn11657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn11657
func Fn11657(*base.Module, int32)
//go:linkname Fn12063 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn12139
func Fn12139(*base.Module, int32)
//go:linkname Fn12141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn12141
func Fn12141(*base.Module, int32)
//go:linkname Fn12142 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn12142
func Fn12142(*base.Module, int32)
//go:linkname Fn12350 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12350
func Fn12350(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn12400 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12400
func Fn12400(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12595
func Fn12595(*base.Module, float64) float64
//go:linkname Fn12634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12689 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12689
func Fn12689(*base.Module, int32, int32, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12698
func Fn12698(*base.Module, int32, int32) int32
//go:linkname Fn12703 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12703
func Fn12703(*base.Module, int32, int32) int32
//go:linkname Fn12717 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn12717
func Fn12717(*base.Module, int32, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12735 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn12735
func Fn12735(*base.Module, int32, int64, int64, int64, int64, int32)
