//go:build !arm64 && !amd64

package p83

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn142 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn257 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn257
func Fn257(*base.Module, int32)
//go:linkname Fn258 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn258
func Fn258(*base.Module, int32) int32
//go:linkname Fn345 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn345
func Fn345(*base.Module, int32) int32
//go:linkname Fn503 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn565 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn565
func Fn565(*base.Module, int32) int32
//go:linkname Fn566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn566
func Fn566(*base.Module, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn939 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn939
func Fn939(*base.Module, int32) int32
//go:linkname Fn940 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn940
func Fn940(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1696 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1696
func Fn1696(*base.Module, int32) float64
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1808 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn1808
func Fn1808(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1814 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1814
func Fn1814(*base.Module, int32, int32, int32) int32
//go:linkname Fn1843 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1843
func Fn1843(*base.Module, int32) int32
//go:linkname Fn1844 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1844
func Fn1844(*base.Module, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1960 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1960
func Fn1960(*base.Module, int32, int32, int32) int32
//go:linkname Fn2096 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn2096
func Fn2096(*base.Module, int32, int32) int32
//go:linkname Fn2101 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn2101
func Fn2101(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2103
func Fn2103(*base.Module, int32) int32
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2147
func Fn2147(*base.Module, int32) int32
//go:linkname Fn2153 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn2216
func Fn2216(*base.Module, int32)
//go:linkname Fn2220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2220
func Fn2220(*base.Module, int32)
//go:linkname Fn2221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2221
func Fn2221(*base.Module, int32)
//go:linkname Fn2222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn2222
func Fn2222(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2226 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn2226
func Fn2226(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2243
func Fn2243(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2249 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn2249
func Fn2249(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2250 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn2250
func Fn2250(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2251 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn2251
func Fn2251(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2252 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn2252
func Fn2252(*base.Module, int32, int32)
//go:linkname Fn2262 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn2262
func Fn2262(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2273
func Fn2273(*base.Module, int32, int32)
//go:linkname Fn2274 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn2274
func Fn2274(*base.Module, int32, int32) int32
//go:linkname Fn2275 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn2275
func Fn2275(*base.Module, int32, int32)
//go:linkname Fn2276 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn2276
func Fn2276(*base.Module, int32, int32)
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn2277
func Fn2277(*base.Module, int32, int32)
//go:linkname Fn2359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2359
func Fn2359(*base.Module, int32, int32) int32
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2437 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn2437
func Fn2437(*base.Module, int32, int32) int32
//go:linkname Fn2460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn2575
func Fn2575(*base.Module, int32, int32) int32
//go:linkname Fn2591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn2591
func Fn2591(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn3012 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3012
func Fn3012(*base.Module, int32) int32
//go:linkname Fn3044 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3044
func Fn3044(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3061 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3061
func Fn3061(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn3185
func Fn3185(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3234 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn3234
func Fn3234(*base.Module, int32, int32, int32)
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3418 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3418
func Fn3418(*base.Module, int32, int32, int32) int32
//go:linkname Fn3498 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3498
func Fn3498(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3499 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3499
func Fn3499(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3914 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn3914
func Fn3914(*base.Module, int32, int32) int32
//go:linkname Fn3916 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn3916
func Fn3916(*base.Module, int32, int32, int32) int32
//go:linkname Fn3928 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn3928
func Fn3928(*base.Module, int32, int32) int32
//go:linkname Fn4100 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4100
func Fn4100(*base.Module, int32, int32)
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32) int32
//go:linkname Fn4111 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4111
func Fn4111(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4131 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4131
func Fn4131(*base.Module, int32)
//go:linkname Fn4133 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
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
//go:linkname Fn4370 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn4370
func Fn4370(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4462 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn4462
func Fn4462(*base.Module, int32, int32, int32) int32
//go:linkname Fn4500 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn4500
func Fn4500(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4517 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn4517
func Fn4517(*base.Module) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4604 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4604
func Fn4604(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5029 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn5029
func Fn5029(*base.Module, int32, int32, int32)
//go:linkname Fn6812 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn6812
func Fn6812(*base.Module, int32, int32) int32
//go:linkname Fn7208 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn7208
func Fn7208(*base.Module, int32, int32, int32) int32
//go:linkname Fn7435 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn7435
func Fn7435(*base.Module, int32, int32, int32) int32
//go:linkname Fn8114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn8114
func Fn8114(*base.Module, int32, int32, int32)
//go:linkname Fn8124 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn8124
func Fn8124(*base.Module, int32, int32, int32)
//go:linkname Fn8153 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8153
func Fn8153(*base.Module, int32, int32, int32) int32
//go:linkname Fn8170 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn8170
func Fn8170(*base.Module, int32, int32)
//go:linkname Fn8171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn8171
func Fn8171(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8187 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn8187
func Fn8187(*base.Module, int32, int32, int32)
//go:linkname Fn8243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8243
func Fn8243(*base.Module, int32, int32, int32) int32
//go:linkname Fn8338 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8338
func Fn8338(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8352 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn8352
func Fn8352(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn8568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8568
func Fn8568(*base.Module, int32, int32, int32)
//go:linkname Fn8570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8570
func Fn8570(*base.Module, int32)
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8571
func Fn8571(*base.Module, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8631 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8634
func Fn8634(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8678
func Fn8678(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8720 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn8720
func Fn8720(*base.Module, int32, int32, int32) int32
//go:linkname Fn8793 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn8793
func Fn8793(*base.Module, int32, int32, int32)
//go:linkname Fn8814 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8814
func Fn8814(*base.Module, int32, int32) int32
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn8835
func Fn8835(*base.Module, int32, int32)
//go:linkname Fn8838 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn8838
func Fn8838(*base.Module, int32, int32, int32)
//go:linkname Fn8848 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn8848
func Fn8848(*base.Module, int32, int32)
//go:linkname Fn8850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn8850
func Fn8850(*base.Module, int32, int32) int32
//go:linkname Fn8853 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn8853
func Fn8853(*base.Module, int32, int32)
//go:linkname Fn8854 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn8854
func Fn8854(*base.Module, int32, int32)
//go:linkname Fn8855 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn8855
func Fn8855(*base.Module, int32, int32) int32
//go:linkname Fn8857 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn8857
func Fn8857(*base.Module, int32, int32)
//go:linkname Fn8891 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn8891
func Fn8891(*base.Module, int32, int32) int32
//go:linkname Fn8921 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn8921
func Fn8921(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p7.Fn8994
func Fn8994(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p8.Fn8996
func Fn8996(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8999 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn8999
func Fn8999(*base.Module, int32, int32)
//go:linkname Fn9002 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn9002
func Fn9002(*base.Module, int32, int32)
//go:linkname Fn9023 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9023
func Fn9023(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9052
func Fn9052(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9094
func Fn9094(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9121
func Fn9121(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn9162
func Fn9162(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn9165
func Fn9165(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9185
func Fn9185(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9199 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn9199
func Fn9199(*base.Module, float64, int32) int32
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9216
func Fn9216(*base.Module, int32, int32, int32) int32
//go:linkname Fn9276 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn9276
func Fn9276(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9750 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9750
func Fn9750(*base.Module, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn10243
func Fn10243(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10249 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10249
func Fn10249(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10252 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10252
func Fn10252(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10267
func Fn10267(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10416
func Fn10416(*base.Module, int32, int32, int32)
//go:linkname Fn10417 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn10417
func Fn10417(*base.Module, int32, int32, int32)
//go:linkname Fn10570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn10570
func Fn10570(*base.Module, int32, int32, int32)
//go:linkname Fn10592 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10592
func Fn10592(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn10594
func Fn10594(*base.Module, int32, int32, int32)
//go:linkname Fn10727 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn10727
func Fn10727(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10775 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn10775
func Fn10775(*base.Module, int32) int32
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn11158
func Fn11158(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11262 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn11262
func Fn11262(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11533 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn11533
func Fn11533(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11534 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p24.Fn11534
func Fn11534(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11557 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn11557
func Fn11557(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn11558
func Fn11558(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn11568
func Fn11568(*base.Module, int32) int32
//go:linkname Fn11583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn11583
func Fn11583(*base.Module, int32)
//go:linkname Fn11588 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn11588
func Fn11588(*base.Module, int32, int32)
//go:linkname Fn11591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn11591
func Fn11591(*base.Module, int32, int32)
//go:linkname Fn11704 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn11704
func Fn11704(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11706 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn11706
func Fn11706(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11710 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn11710
func Fn11710(*base.Module, int32, int32, int32) int32
//go:linkname Fn12274 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn12274
func Fn12274(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12284 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn12284
func Fn12284(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12324 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12342
func Fn12342(*base.Module, int32, int64, int32) int32
//go:linkname Fn12462 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12462
func Fn12462(*base.Module, int32)
//go:linkname Fn12592 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn12592
func Fn12592(*base.Module, float64, float64) float64
//go:linkname Fn12614 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12614
func Fn12614(*base.Module, int32) int32
//go:linkname Fn12615 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12615
func Fn12615(*base.Module, int32)
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12676 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12676
func Fn12676(*base.Module, int32, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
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
//go:linkname Fn12727 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
