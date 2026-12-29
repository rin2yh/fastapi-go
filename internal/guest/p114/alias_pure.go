//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn69 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn69
func Fn69(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn142 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn145
func Fn145(*base.Module, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn191 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn191
func Fn191(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn261 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn261
func Fn261(*base.Module, int32) int32
//go:linkname Fn297 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn297
func Fn297(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn508 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn508
func Fn508(*base.Module, int32, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn514
func Fn514(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn559
func Fn559(*base.Module, int32) int32
//go:linkname Fn561 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn561
func Fn561(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn577 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn577
func Fn577(*base.Module, int32, int32) int32
//go:linkname Fn644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn644
func Fn644(*base.Module, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn851 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn851
func Fn851(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn974 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn974
func Fn974(*base.Module, int32) int32
//go:linkname Fn1104 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1104
func Fn1104(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1285 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn1285
func Fn1285(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1348 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1348
func Fn1348(*base.Module, int32, int32) int32
//go:linkname Fn1401 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn1401
func Fn1401(*base.Module, int32) int32
//go:linkname Fn1414 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn1414
func Fn1414(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1569 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1569
func Fn1569(*base.Module, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn1574
func Fn1574(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1670
func Fn1670(*base.Module, int32) int32
//go:linkname Fn1684 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1684
func Fn1684(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1719 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1719
func Fn1719(*base.Module, int32, int32, int32) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1786 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1786
func Fn1786(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1793 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1793
func Fn1793(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1804
func Fn1804(*base.Module, int32, int32, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1809
func Fn1809(*base.Module, int32, int32, int32) int32
//go:linkname Fn1821 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1821
func Fn1821(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1824 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn1824
func Fn1824(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1831 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1831
func Fn1831(*base.Module, int32, int32) int32
//go:linkname Fn1838 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1838
func Fn1838(*base.Module, int32, int32, int32) int32
//go:linkname Fn1844 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1844
func Fn1844(*base.Module, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn2001 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn2001
func Fn2001(*base.Module, int32, int32) int32
//go:linkname Fn2105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2106
func Fn2106(*base.Module, int32) int32
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2150 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn2150
func Fn2150(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2153 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2166 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2174 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2174
func Fn2174(*base.Module, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2199 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2199
func Fn2199(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2220
func Fn2220(*base.Module, int32)
//go:linkname Fn2221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2221
func Fn2221(*base.Module, int32)
//go:linkname Fn2222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn2222
func Fn2222(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2251 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn2251
func Fn2251(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn2358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32) int32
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
//go:linkname Fn2366 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2366
func Fn2366(*base.Module, int32) int32
//go:linkname Fn2367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2367
func Fn2367(*base.Module, int32) int32
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2375 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2375
func Fn2375(*base.Module, int32)
//go:linkname Fn2458 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn2458
func Fn2458(*base.Module, int32, int32) int32
//go:linkname Fn2468 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2468
func Fn2468(*base.Module, int32, int32) int32
//go:linkname Fn2494 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn2494
func Fn2494(*base.Module, int32, int32) int32
//go:linkname Fn2528 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2528
func Fn2528(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2588 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2588
func Fn2588(*base.Module, int32, int32) int32
//go:linkname Fn2610 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn2610
func Fn2610(*base.Module, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2629 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn2629
func Fn2629(*base.Module, int32, int32, int32) int32
//go:linkname Fn2635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2635
func Fn2635(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25.Fn2667
func Fn2667(*base.Module, int32, int32, int32) int32
//go:linkname Fn2720 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2720
func Fn2720(*base.Module, int32, int32, int32) int32
//go:linkname Fn2894 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn2894
func Fn2894(*base.Module, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3003 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3003
func Fn3003(*base.Module, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3043 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn3043
func Fn3043(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3047 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn3047
func Fn3047(*base.Module, int32, int32) int32
//go:linkname Fn3048 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn3048
func Fn3048(*base.Module, int32, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3059 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn3059
func Fn3059(*base.Module, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3069 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn3069
func Fn3069(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3070 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3070
func Fn3070(*base.Module, int32, int32) int32
//go:linkname Fn3081 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn3081
func Fn3081(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3082 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn3082
func Fn3082(*base.Module, int32, int32, int32) int32
//go:linkname Fn3099 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn3099
func Fn3099(*base.Module, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3115
func Fn3115(*base.Module, int32) int32
//go:linkname Fn3157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3157
func Fn3157(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn3161
func Fn3161(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn3367
func Fn3367(*base.Module, int32)
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3420 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn3420
func Fn3420(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3640 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn3640
func Fn3640(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn3726
func Fn3726(*base.Module, int32, int32, int32) int32
//go:linkname Fn3784 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3784
func Fn3784(*base.Module, int32, int32) int32
//go:linkname Fn3792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn3792
func Fn3792(*base.Module, int32) int32
//go:linkname Fn3828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3914 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn3914
func Fn3914(*base.Module, int32, int32) int32
//go:linkname Fn3916 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn3916
func Fn3916(*base.Module, int32, int32, int32) int32
//go:linkname Fn4035 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4035
func Fn4035(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4109 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4109
func Fn4109(*base.Module, int32)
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
//go:linkname Fn4139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4141
func Fn4141(*base.Module, int32) int32
//go:linkname Fn4143 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4143
func Fn4143(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn4157
func Fn4157(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4194 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4194
func Fn4194(*base.Module, int32, int32, int32) int32
//go:linkname Fn4196 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4196
func Fn4196(*base.Module, int32, int32, int32) int32
//go:linkname Fn4218 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4218
func Fn4218(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4230 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn4230
func Fn4230(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4235 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn4235
func Fn4235(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4237 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn4237
func Fn4237(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4279 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4279
func Fn4279(*base.Module) int32
//go:linkname Fn4337 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4337
func Fn4337(*base.Module, int32, int32) int32
//go:linkname Fn4395 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4398 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn4398
func Fn4398(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4400 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn4400
func Fn4400(*base.Module, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4600
func Fn4600(*base.Module, int32) int32
//go:linkname Fn4603 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn4603
func Fn4603(*base.Module, int32, int64, int32) int32
//go:linkname Fn4604 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4604
func Fn4604(*base.Module, int32, int32, int32) int32
//go:linkname Fn4606 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4606
func Fn4606(*base.Module, int32)
//go:linkname Fn4608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn4608
func Fn4608(*base.Module, int32)
//go:linkname Fn4610 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4623 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn4623
func Fn4623(*base.Module, int32) int32
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4663 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4663
func Fn4663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn4675
func Fn4675(*base.Module, int32)
//go:linkname Fn4690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4690
func Fn4690(*base.Module, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4710 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p2.Fn4710
func Fn4710(*base.Module) int32
//go:linkname Fn4717 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn4717
func Fn4717(*base.Module, int32, int32, int32)
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4754 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4754
func Fn4754(*base.Module, int32, int32)
//go:linkname Fn4763 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4763
func Fn4763(*base.Module, int32, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4780 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn4780
func Fn4780(*base.Module, int32, int32) int32
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4796 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4796
func Fn4796(*base.Module) int32
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4868
func Fn4868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn4873
func Fn4873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4896 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4896
func Fn4896(*base.Module, int64) int64
//go:linkname Fn4897 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn4897
func Fn4897(*base.Module, int64) int64
//go:linkname Fn4997 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4997
func Fn4997(*base.Module, int32, int32, int32) int32
//go:linkname Fn5019 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5019
func Fn5019(*base.Module, int32, int32, int32) int32
//go:linkname Fn5113 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5113
func Fn5113(*base.Module, int32) int32
//go:linkname Fn5114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn5114
func Fn5114(*base.Module) int64
//go:linkname Fn5242 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5242
func Fn5242(*base.Module, int32, int32, int32) int32
//go:linkname Fn5618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5618
func Fn5618(*base.Module, int32, int32, int32) int32
//go:linkname Fn5774 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn5774
func Fn5774(*base.Module, int32, int32, int32) int32
//go:linkname Fn5908 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn5908
func Fn5908(*base.Module, int32, int32, int32) int32
//go:linkname Fn5927 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn5927
func Fn5927(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn5996
func Fn5996(*base.Module, int32, int32) int32
//go:linkname Fn6548 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn6548
func Fn6548(*base.Module, int32, int32, int32) int32
//go:linkname Fn6712 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn6712
func Fn6712(*base.Module, int32) int32
//go:linkname Fn6717 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn6717
func Fn6717(*base.Module, int32, int32) int32
//go:linkname Fn6983 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn6983
func Fn6983(*base.Module, int32) int32
//go:linkname Fn7078 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn7078
func Fn7078(*base.Module, int32, int32, int64, int32, int32) int32
//go:linkname Fn7221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn7221
func Fn7221(*base.Module, int32, int32) int32
//go:linkname Fn8072 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn8072
func Fn8072(*base.Module, int32, int32, int32) int32
//go:linkname Fn8096 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn8096
func Fn8096(*base.Module, int32, int32, int32) int32
//go:linkname Fn8190 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8190
func Fn8190(*base.Module, int32, int32, int32, int32, int64, int32)
//go:linkname Fn8203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p32.Fn8203
func Fn8203(*base.Module, int32, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn8215
func Fn8215(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn8216
func Fn8216(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8217 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn8217
func Fn8217(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8218 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn8218
func Fn8218(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn8219
func Fn8219(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn8220
func Fn8220(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn8221
func Fn8221(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn8222
func Fn8222(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8223 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8223
func Fn8223(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8224 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn8224
func Fn8224(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8225 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn8225
func Fn8225(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8226 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn8226
func Fn8226(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8251 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn8251
func Fn8251(*base.Module, int32) int32
//go:linkname Fn8260 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8260
func Fn8260(*base.Module, int32, int32) int32
//go:linkname Fn8262 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn8262
func Fn8262(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8263 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn8263
func Fn8263(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8338 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8338
func Fn8338(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8349 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p28.Fn8349
func Fn8349(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p58.Fn8359
func Fn8359(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn8573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn8573
func Fn8573(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8595
func Fn8595(*base.Module, int32)
//go:linkname Fn8596 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8596
func Fn8596(*base.Module, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8611
func Fn8611(*base.Module, int32, int32, int32)
//go:linkname Fn8616 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8616
func Fn8616(*base.Module, int32)
//go:linkname Fn8618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8618
func Fn8618(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8634
func Fn8634(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8648
func Fn8648(*base.Module, int32, int32) int32
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn8694 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn8694
func Fn8694(*base.Module, int32, int32, int32) int32
//go:linkname Fn8695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn8695
func Fn8695(*base.Module, int32, int32) int32
//go:linkname Fn8696 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p15.Fn8696
func Fn8696(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8700 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8700
func Fn8700(*base.Module, int32, int32, int32)
//go:linkname Fn8868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8868
func Fn8868(*base.Module, int32)
//go:linkname Fn8996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p8.Fn8996
func Fn8996(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9011
func Fn9011(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9047 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9047
func Fn9047(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9074 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9074
func Fn9074(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9084 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn9084
func Fn9084(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9094
func Fn9094(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9102 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9102
func Fn9102(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9149 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9149
func Fn9149(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn9339
func Fn9339(*base.Module, int32, int32, int32)
//go:linkname Fn9357 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn9357
func Fn9357(*base.Module, int32)
//go:linkname Fn9409 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn9409
func Fn9409(*base.Module, int32, int32)
//go:linkname Fn9428 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn9428
func Fn9428(*base.Module, int32, int32, int32)
//go:linkname Fn9645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9645
func Fn9645(*base.Module, int32)
//go:linkname Fn9750 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9750
func Fn9750(*base.Module, int32)
//go:linkname Fn9752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9752
func Fn9752(*base.Module, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10249 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10249
func Fn10249(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10264 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn10264
func Fn10264(*base.Module, int32) int32
//go:linkname Fn10341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn10341
func Fn10341(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn10591
func Fn10591(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10592 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10592
func Fn10592(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn10743
func Fn10743(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10750 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn10750
func Fn10750(*base.Module, int32, int32)
//go:linkname Fn10751 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn10751
func Fn10751(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10753 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn10753
func Fn10753(*base.Module, int32, int32)
//go:linkname Fn11007 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn11007
func Fn11007(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11030 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn11030
func Fn11030(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11041 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11041
func Fn11041(*base.Module, int32, int32)
//go:linkname Fn11102 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11102
func Fn11102(*base.Module, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11390 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn11390
func Fn11390(*base.Module, int32) int32
//go:linkname Fn11391 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11391
func Fn11391(*base.Module, int32)
//go:linkname Fn11404 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn11404
func Fn11404(*base.Module, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn11405
func Fn11405(*base.Module, int32, int32)
//go:linkname Fn11408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11525 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11525
func Fn11525(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11538 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn11538
func Fn11538(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn11599
func Fn11599(*base.Module, int32)
//go:linkname Fn11600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11600
func Fn11600(*base.Module, int32)
//go:linkname Fn11651 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn11651
func Fn11651(*base.Module, int32)
//go:linkname Fn11700 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11700
func Fn11700(*base.Module, int32) int32
//go:linkname Fn12051 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn12051
func Fn12051(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn12054
func Fn12054(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12311 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn12311
func Fn12311(*base.Module, int32, int32, int32) int32
//go:linkname Fn12336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12336
func Fn12336(*base.Module, int32, int32, int32) int32
//go:linkname Fn12342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12342
func Fn12342(*base.Module, int32, int64, int32) int32
//go:linkname Fn12344 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn12344
func Fn12344(*base.Module, int32) int32
//go:linkname Fn12346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12346
func Fn12346(*base.Module, int32, int32) int32
//go:linkname Fn12347 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12347
func Fn12347(*base.Module, int32, int32) int32
//go:linkname Fn12351 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12351
func Fn12351(*base.Module, int32, int32, int32, int64, int32) int32
//go:linkname Fn12354 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12354
func Fn12354(*base.Module, int32, int32, int32, int64, int32) int32
//go:linkname Fn12375 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12375
func Fn12375(*base.Module, int32, int32, int32) int32
//go:linkname Fn12380 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p28.Fn12380
func Fn12380(*base.Module)
//go:linkname Fn12408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p11.Fn12408
func Fn12408(*base.Module)
//go:linkname Fn12440 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn12440
func Fn12440(*base.Module)
//go:linkname Fn12455 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p7.Fn12455
func Fn12455(*base.Module, int32, int32)
//go:linkname Fn12462 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12462
func Fn12462(*base.Module, int32)
//go:linkname Fn12477 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12477
func Fn12477(*base.Module, int32) int32
//go:linkname Fn12478 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12478
func Fn12478(*base.Module, int32, int32) int32
//go:linkname Fn12488 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12488
func Fn12488(*base.Module) int32
//go:linkname Fn12491 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12491
func Fn12491(*base.Module, int32, int32, int32)
//go:linkname Fn12492 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12492
func Fn12492(*base.Module, int32, int32, int32)
//go:linkname Fn12572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12572
func Fn12572(*base.Module, int32) float64
//go:linkname Fn12573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12573
func Fn12573(*base.Module, int32) float64
//go:linkname Fn12575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12575
func Fn12575(*base.Module, float64, int64, int64) float64
//go:linkname Fn12586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn12586
func Fn12586(*base.Module, float64) float64
//go:linkname Fn12614 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12614
func Fn12614(*base.Module, int32) int32
//go:linkname Fn12615 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12615
func Fn12615(*base.Module, int32)
//go:linkname Fn12620 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12620
func Fn12620(*base.Module, int32) int32
//go:linkname Fn12622 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12622
func Fn12622(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12637
func Fn12637(*base.Module, int32, int32) int32
//go:linkname Fn12638 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12638
func Fn12638(*base.Module, int32, int32) int32
//go:linkname Fn12646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12661
func Fn12661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12676 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12676
func Fn12676(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12681 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23.Fn12681
func Fn12681(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12687 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12687
func Fn12687(*base.Module, int32, int32, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12711 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12711
func Fn12711(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12712 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p24.Fn12712
func Fn12712(*base.Module, int32, int32, int32) int32
//go:linkname Fn12714 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12714
func Fn12714(*base.Module, int32) int32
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
//go:linkname Fn12728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
