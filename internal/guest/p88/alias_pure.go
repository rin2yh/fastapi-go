//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn68 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn185 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn185
func Fn185(*base.Module, int32) int32
//go:linkname Fn186 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn186
func Fn186(*base.Module, int32) int32
//go:linkname Fn210 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn260 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn260
func Fn260(*base.Module, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn532 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn532
func Fn532(*base.Module, int32, int32) int32
//go:linkname Fn558 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn558
func Fn558(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn577 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn577
func Fn577(*base.Module, int32, int32) int32
//go:linkname Fn586 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn589 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn589
func Fn589(*base.Module, int32, int32, int32) int32
//go:linkname Fn853 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn853
func Fn853(*base.Module, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn924 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn924
func Fn924(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1395 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1395
func Fn1395(*base.Module, int32) int32
//go:linkname Fn1464 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1464
func Fn1464(*base.Module, int32, int32) int32
//go:linkname Fn1558 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1567 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1569 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1569
func Fn1569(*base.Module, int32, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn1574
func Fn1574(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1579 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn1579
func Fn1579(*base.Module, int32, int32) int32
//go:linkname Fn1580 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1580
func Fn1580(*base.Module, int32, int32) int32
//go:linkname Fn1583 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn1583
func Fn1583(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1650 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1650
func Fn1650(*base.Module, int64) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1656 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1669 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1695 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1695
func Fn1695(*base.Module, int32, int32) float64
//go:linkname Fn1704 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn1704
func Fn1704(*base.Module, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1791
func Fn1791(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1804 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1804
func Fn1804(*base.Module, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn1813
func Fn1813(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1831 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1831
func Fn1831(*base.Module, int32, int32) int32
//go:linkname Fn1838 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1838
func Fn1838(*base.Module, int32, int32, int32) int32
//go:linkname Fn1839 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1839
func Fn1839(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn2025 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn2025
func Fn2025(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2068 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2068
func Fn2068(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2096 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn2096
func Fn2096(*base.Module, int32, int32) int32
//go:linkname Fn2138 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn2138
func Fn2138(*base.Module, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2147 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2147
func Fn2147(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2153 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2170 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2174 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2174
func Fn2174(*base.Module, int32, int32) int32
//go:linkname Fn2179 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2179
func Fn2179(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2201 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2201
func Fn2201(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2224 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2224
func Fn2224(*base.Module, int32, int32)
//go:linkname Fn2237 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn2237
func Fn2237(*base.Module, int32) int32
//go:linkname Fn2274 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2274
func Fn2274(*base.Module, int32, int32) int32
//go:linkname Fn2275 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn2275
func Fn2275(*base.Module, int32, int32)
//go:linkname Fn2276 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn2276
func Fn2276(*base.Module, int32, int32)
//go:linkname Fn2277 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn2277
func Fn2277(*base.Module, int32, int32)
//go:linkname Fn2308 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn2308
func Fn2308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2366 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2366
func Fn2366(*base.Module, int32) int32
//go:linkname Fn2367 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2367
func Fn2367(*base.Module, int32) int32
//go:linkname Fn2372 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2436 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn2436
func Fn2436(*base.Module, int32, int32, int32) int32
//go:linkname Fn2442 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2452 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn2452
func Fn2452(*base.Module, int32, int32) int32
//go:linkname Fn2461 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2466 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn2466
func Fn2466(*base.Module, int32, int32) int32
//go:linkname Fn2468 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2468
func Fn2468(*base.Module, int32, int32) int32
//go:linkname Fn2469 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2497 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn2497
func Fn2497(*base.Module, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2572 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2572
func Fn2572(*base.Module, int32, int32) int32
//go:linkname Fn2573 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2573
func Fn2573(*base.Module, int32, int32) int32
//go:linkname Fn2574 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2591 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn2591
func Fn2591(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2625 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn2625
func Fn2625(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2696 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn2696
func Fn2696(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2994 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3011 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3029 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn3029
func Fn3029(*base.Module, int32, int32) int32
//go:linkname Fn3033 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3033
func Fn3033(*base.Module, int32) int32
//go:linkname Fn3034 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3034
func Fn3034(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3054 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3056 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3060 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn3060
func Fn3060(*base.Module, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3074 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn3074
func Fn3074(*base.Module, int32, int32) int32
//go:linkname Fn3078 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn3078
func Fn3078(*base.Module, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn3093
func Fn3093(*base.Module, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3128 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn3128
func Fn3128(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3200 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3200
func Fn3200(*base.Module, int32, int32, int32) int32
//go:linkname Fn3209 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3209
func Fn3209(*base.Module, int32, int32)
//go:linkname Fn3211 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3211
func Fn3211(*base.Module, int32) int32
//go:linkname Fn3363 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3363
func Fn3363(*base.Module, int32, int32) int32
//go:linkname Fn3366 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3366
func Fn3366(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3792 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn3792
func Fn3792(*base.Module, int32) int32
//go:linkname Fn3813 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn3813
func Fn3813(*base.Module, int32, int32)
//go:linkname Fn3828 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn4024 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4024
func Fn4024(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4028 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4028
func Fn4028(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4035 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4035
func Fn4035(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4109 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4109
func Fn4109(*base.Module, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4120 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4120
func Fn4120(*base.Module, int32, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4157 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn4157
func Fn4157(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4171 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4171
func Fn4171(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4187 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4187
func Fn4187(*base.Module, int32) int32
//go:linkname Fn4218 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4218
func Fn4218(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4246 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4246
func Fn4246(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4359 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn4359
func Fn4359(*base.Module, int32, int32) int32
//go:linkname Fn4396 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4485 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn4485
func Fn4485(*base.Module, int32)
//go:linkname Fn4501 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4501
func Fn4501(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4610 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4611 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4710 github.com/rin2yh/fastapi-go/internal/guest/p2.Fn4710
func Fn4710(*base.Module) int32
//go:linkname Fn4712 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4712
func Fn4712(*base.Module) int32
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4738 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4760 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4760
func Fn4760(*base.Module, int32)
//go:linkname Fn4763 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4763
func Fn4763(*base.Module, int32, int32, int32)
//go:linkname Fn4775 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4775
func Fn4775(*base.Module, int32) int32
//go:linkname Fn4796 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4796
func Fn4796(*base.Module) int32
//go:linkname Fn4966 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn4966
func Fn4966(*base.Module, int32, int32) int32
//go:linkname Fn4968 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn4968
func Fn4968(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4969 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn4969
func Fn4969(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5693 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn5693
func Fn5693(*base.Module, int32, int32, int32) int32
//go:linkname Fn6000 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6000
func Fn6000(*base.Module, int32, float64, float64)
//go:linkname Fn6333 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn6333
func Fn6333(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7792 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn7792
func Fn7792(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8170 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn8170
func Fn8170(*base.Module, int32, int32)
//go:linkname Fn8171 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8171
func Fn8171(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8540 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8540
func Fn8540(*base.Module, int32)
//go:linkname Fn8559 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8559
func Fn8559(*base.Module)
//go:linkname Fn8560 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8560
func Fn8560(*base.Module, int32)
//go:linkname Fn8561 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8561
func Fn8561(*base.Module, int32, int32)
//go:linkname Fn8562 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8562
func Fn8562(*base.Module, int32)
//go:linkname Fn8563 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8563
func Fn8563(*base.Module, int32, int32, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8567 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8567
func Fn8567(*base.Module, int32, int32)
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8591
func Fn8591(*base.Module, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8612 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8612
func Fn8612(*base.Module, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8675 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8675
func Fn8675(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8812 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8812
func Fn8812(*base.Module, int32, int32, int32) int32
//go:linkname Fn8813 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8813
func Fn8813(*base.Module, int32)
//go:linkname Fn8851 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn8851
func Fn8851(*base.Module, int32, int32)
//go:linkname Fn8852 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8852
func Fn8852(*base.Module, int32, int32) int32
//go:linkname Fn8853 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn8853
func Fn8853(*base.Module, int32, int32)
//go:linkname Fn8854 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn8854
func Fn8854(*base.Module, int32, int32)
//go:linkname Fn9157 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9157
func Fn9157(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9182 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9182
func Fn9182(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9213 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9213
func Fn9213(*base.Module, int32, int32, int32) int32
//go:linkname Fn9223 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9223
func Fn9223(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9298 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9298
func Fn9298(*base.Module, int32, int32) int32
//go:linkname Fn9306 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9306
func Fn9306(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9335 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9335
func Fn9335(*base.Module, int32, int32, int32)
//go:linkname Fn9354 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9354
func Fn9354(*base.Module, int32)
//go:linkname Fn9355 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9355
func Fn9355(*base.Module, int32)
//go:linkname Fn9387 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn9387
func Fn9387(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9428 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn9428
func Fn9428(*base.Module, int32, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9634
func Fn9634(*base.Module, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9638
func Fn9638(*base.Module, int32, int32)
//go:linkname Fn9642 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9642
func Fn9642(*base.Module, int32)
//go:linkname Fn9789 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn9789
func Fn9789(*base.Module, int32, int32)
//go:linkname Fn9801 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9801
func Fn9801(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9802 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9802
func Fn9802(*base.Module, int32, int32)
//go:linkname Fn9896 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9896
func Fn9896(*base.Module, int32, float64, int32) int32
//go:linkname Fn10157 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn10157
func Fn10157(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10248 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10248
func Fn10248(*base.Module, int32, int32)
//go:linkname Fn10264 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10264
func Fn10264(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10453 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10453
func Fn10453(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11122 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11122
func Fn11122(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn11147
func Fn11147(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn11390 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn11390
func Fn11390(*base.Module, int32) int32
//go:linkname Fn11395 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11395
func Fn11395(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11401 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11401
func Fn11401(*base.Module, int32)
//go:linkname Fn11402 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn11402
func Fn11402(*base.Module, int32)
//go:linkname Fn11403 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn11403
func Fn11403(*base.Module) int32
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11525 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11525
func Fn11525(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11548 github.com/rin2yh/fastapi-go/internal/guest/p20.Fn11548
func Fn11548(*base.Module, int32)
//go:linkname Fn11628 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn11628
func Fn11628(*base.Module, int32, int32)
//go:linkname Fn11715 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn11715
func Fn11715(*base.Module, int32, int32)
//go:linkname Fn12274 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12274
func Fn12274(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12278 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn12278
func Fn12278(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12291 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn12291
func Fn12291(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12314 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12314
func Fn12314(*base.Module) int32
//go:linkname Fn12315 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12315
func Fn12315(*base.Module, int32)
//go:linkname Fn12324 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12325 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn12325
func Fn12325(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12334 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12334
func Fn12334(*base.Module, int32) int32
//go:linkname Fn12373 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn12373
func Fn12373(*base.Module) int32
//go:linkname Fn12460 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12460
func Fn12460(*base.Module)
//go:linkname Fn12462 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12462
func Fn12462(*base.Module, int32)
//go:linkname Fn12557 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12557
func Fn12557(*base.Module, float64) float64
//go:linkname Fn12581 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12581
func Fn12581(*base.Module, float64, int32) float64
//go:linkname Fn12583 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12583
func Fn12583(*base.Module, float64, int32) float64
//go:linkname Fn12586 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn12586
func Fn12586(*base.Module, float64) float64
//go:linkname Fn12588 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12588
func Fn12588(*base.Module, float64) float64
//go:linkname Fn12621 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12621
func Fn12621(*base.Module)
//go:linkname Fn12634 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12646 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12692 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12698 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12698
func Fn12698(*base.Module, int32, int32) int32
//go:linkname Fn12717 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12717
func Fn12717(*base.Module, int32, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12728 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
//go:linkname Fn12731 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12731
func Fn12731(*base.Module, int32, int32) int32
