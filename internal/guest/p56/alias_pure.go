//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn68 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn97 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn97
func Fn97(*base.Module, int32, int32) int32
//go:linkname Fn118 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn119 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn119
func Fn119(*base.Module, int32, int32, int32) int32
//go:linkname Fn122 github.com/rin2yh/fastapi-go/internal/guest/p40.Fn122
func Fn122(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn332 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn332
func Fn332(*base.Module, int32) int32
//go:linkname Fn333 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn333
func Fn333(*base.Module, int32) int32
//go:linkname Fn334 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn334
func Fn334(*base.Module, int32) int32
//go:linkname Fn336 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn336
func Fn336(*base.Module, int32) int32
//go:linkname Fn337 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn337
func Fn337(*base.Module, int32) int32
//go:linkname Fn339 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn339
func Fn339(*base.Module, int32) int32
//go:linkname Fn340 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn340
func Fn340(*base.Module, int32) int32
//go:linkname Fn341 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn341
func Fn341(*base.Module, int32) int32
//go:linkname Fn342 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn342
func Fn342(*base.Module, int32) int32
//go:linkname Fn343 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn343
func Fn343(*base.Module, int32) int32
//go:linkname Fn344 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn344
func Fn344(*base.Module, int32) int32
//go:linkname Fn372 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn372
func Fn372(*base.Module, int32) int32
//go:linkname Fn380 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn380
func Fn380(*base.Module, int32) int32
//go:linkname Fn381 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn381
func Fn381(*base.Module, int32) int32
//go:linkname Fn382 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn382
func Fn382(*base.Module, int32) int32
//go:linkname Fn384 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn384
func Fn384(*base.Module, int32) int32
//go:linkname Fn385 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn385
func Fn385(*base.Module, int32) int32
//go:linkname Fn387 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn387
func Fn387(*base.Module, int32) int32
//go:linkname Fn388 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn388
func Fn388(*base.Module, int32) int32
//go:linkname Fn389 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn389
func Fn389(*base.Module, int32) int32
//go:linkname Fn390 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn390
func Fn390(*base.Module, int32) int32
//go:linkname Fn391 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn391
func Fn391(*base.Module, int32) int32
//go:linkname Fn395 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn395
func Fn395(*base.Module, int32) int32
//go:linkname Fn501 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn514
func Fn514(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn565 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn565
func Fn565(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn574 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn574
func Fn574(*base.Module, int32, int32) int32
//go:linkname Fn583 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn583
func Fn583(*base.Module, int32, int32) int32
//go:linkname Fn597 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn765 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn765
func Fn765(*base.Module, int32, int32) int32
//go:linkname Fn767 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn767
func Fn767(*base.Module, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn974 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn974
func Fn974(*base.Module, int32) int32
//go:linkname Fn1100 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1100
func Fn1100(*base.Module, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1320 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1320
func Fn1320(*base.Module, int32, int32, int32) int32
//go:linkname Fn1321 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn1321
func Fn1321(*base.Module, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1558 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1567 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1576 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn1576
func Fn1576(*base.Module, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1649 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1649
func Fn1649(*base.Module, int32) int32
//go:linkname Fn1650 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1650
func Fn1650(*base.Module, int64) int32
//go:linkname Fn1654 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1667 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1667
func Fn1667(*base.Module, int32) int32
//go:linkname Fn1669 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1684 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1684
func Fn1684(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1789 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn1789
func Fn1789(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1792 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1804 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1804
func Fn1804(*base.Module, int32, int32, int32) int32
//go:linkname Fn1805 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1830 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn1830
func Fn1830(*base.Module, int32, int32, int32) int32
//go:linkname Fn1835 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn1835
func Fn1835(*base.Module, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2153 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2159 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2171 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2208 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2208
func Fn2208(*base.Module, int32) int32
//go:linkname Fn2215 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2216 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn2216
func Fn2216(*base.Module, int32)
//go:linkname Fn2224 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2224
func Fn2224(*base.Module, int32, int32)
//go:linkname Fn2237 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn2237
func Fn2237(*base.Module, int32) int32
//go:linkname Fn2274 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2274
func Fn2274(*base.Module, int32, int32) int32
//go:linkname Fn2275 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn2275
func Fn2275(*base.Module, int32, int32)
//go:linkname Fn2277 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn2277
func Fn2277(*base.Module, int32, int32)
//go:linkname Fn2300 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn2300
func Fn2300(*base.Module, int32)
//go:linkname Fn2306 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn2306
func Fn2306(*base.Module, int32, int32) int32
//go:linkname Fn2308 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn2308
func Fn2308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2314 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn2314
func Fn2314(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2315 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn2315
func Fn2315(*base.Module, int32, int32, int32) int32
//go:linkname Fn2358 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32) int32
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2367 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2367
func Fn2367(*base.Module, int32) int32
//go:linkname Fn2368 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2368
func Fn2368(*base.Module, int32) int32
//go:linkname Fn2372 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2442 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2466 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn2466
func Fn2466(*base.Module, int32, int32) int32
//go:linkname Fn2470 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2608 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2621 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn2621
func Fn2621(*base.Module, int32) int32
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2626
func Fn2626(*base.Module, int32, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2980 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn2980
func Fn2980(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2985 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn2985
func Fn2985(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2986 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2986
func Fn2986(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3003 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3003
func Fn3003(*base.Module, int32, int32) int32
//go:linkname Fn3006 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3006
func Fn3006(*base.Module, int32, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3044 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3044
func Fn3044(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn3065 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3075 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3075
func Fn3075(*base.Module, int32) int32
//go:linkname Fn3112 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3112
func Fn3112(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3124 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3124
func Fn3124(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3163 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3163
func Fn3163(*base.Module, int32, int32, int32) int32
//go:linkname Fn3164 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn3164
func Fn3164(*base.Module, int32, int32, int32, int32)
//go:linkname Fn3182 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3539 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn3539
func Fn3539(*base.Module, int32, int32, int32) int32
//go:linkname Fn3540 github.com/rin2yh/fastapi-go/internal/guest/p27.Fn3540
func Fn3540(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3723 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3723
func Fn3723(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4122 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4123 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4123
func Fn4123(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn4154
func Fn4154(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4155 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4187 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4187
func Fn4187(*base.Module, int32) int32
//go:linkname Fn4215 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4215
func Fn4215(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4219
func Fn4219(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4222 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4225 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4225
func Fn4225(*base.Module, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4282 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4282
func Fn4282(*base.Module, int32) int32
//go:linkname Fn4396 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4415 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4415
func Fn4415(*base.Module, int32, int32) int32
//go:linkname Fn4460 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4460
func Fn4460(*base.Module, int32)
//go:linkname Fn4461 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4461
func Fn4461(*base.Module, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4604 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4604
func Fn4604(*base.Module, int32, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4685 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4685
func Fn4685(*base.Module, int32, int32, int32)
//go:linkname Fn4723 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4754 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4754
func Fn4754(*base.Module, int32, int32)
//go:linkname Fn4796 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4796
func Fn4796(*base.Module) int32
//go:linkname Fn4805 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5140 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn5140
func Fn5140(*base.Module, int32, int32, int32) int32
//go:linkname Fn5197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn5197
func Fn5197(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn5223 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5223
func Fn5223(*base.Module)
//go:linkname Fn5225 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn5225
func Fn5225(*base.Module, int32, int32) int32
//go:linkname Fn5255 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn5255
func Fn5255(*base.Module, int32, int32, int32) int32
//go:linkname Fn6924 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn7645 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn7645
func Fn7645(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7666 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn7666
func Fn7666(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7670 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn7670
func Fn7670(*base.Module, int32, int32) int32
//go:linkname Fn7692 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn7692
func Fn7692(*base.Module, int32, int32) int32
//go:linkname Fn8444 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8444
func Fn8444(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8446 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn8446
func Fn8446(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8447 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn8447
func Fn8447(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8448 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8448
func Fn8448(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8450 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn8450
func Fn8450(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8511 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn8511
func Fn8511(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8533 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8533
func Fn8533(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn8569 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8569
func Fn8569(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8596
func Fn8596(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8605 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn8605
func Fn8605(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8607 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8607
func Fn8607(*base.Module, int32, int32, int32)
//go:linkname Fn8620 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8620
func Fn8620(*base.Module, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8638 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8638
func Fn8638(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8645 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8645
func Fn8645(*base.Module, int32, int32) int32
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8694 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn8694
func Fn8694(*base.Module, int32, int32)
//go:linkname Fn8722 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8722
func Fn8722(*base.Module, int32, int32)
//go:linkname Fn8787 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn8787
func Fn8787(*base.Module, int32, int32, int32)
//go:linkname Fn8795 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8795
func Fn8795(*base.Module, int32)
//go:linkname Fn8812 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8812
func Fn8812(*base.Module, int32, int32, int32) int32
//go:linkname Fn8825 github.com/rin2yh/fastapi-go/internal/guest/p2.Fn8825
func Fn8825(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8827 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8827
func Fn8827(*base.Module, int32, int32, int32)
//go:linkname Fn8832 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn8832
func Fn8832(*base.Module, int32, int32)
//go:linkname Fn8892 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn8892
func Fn8892(*base.Module, int32, int32)
//go:linkname Fn8985 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8985
func Fn8985(*base.Module, int32)
//go:linkname Fn8988 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8988
func Fn8988(*base.Module, int32) int32
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9142
func Fn9142(*base.Module, int32, int32, int32)
//go:linkname Fn9187 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn9187
func Fn9187(*base.Module, int32, int32, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9634
func Fn9634(*base.Module, int32)
//go:linkname Fn9703 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9703
func Fn9703(*base.Module, int32, int32)
//go:linkname Fn10095 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn10095
func Fn10095(*base.Module, int32, int32) int32
//go:linkname Fn10173 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10173
func Fn10173(*base.Module, int32) int32
//go:linkname Fn10187 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10187
func Fn10187(*base.Module, int32, int32, int32)
//go:linkname Fn10188 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn10188
func Fn10188(*base.Module, int32, int32)
//go:linkname Fn10200 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10200
func Fn10200(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10379 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn10379
func Fn10379(*base.Module, int32, int32, int32)
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10578 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn10578
func Fn10578(*base.Module, int32, int32, int32)
//go:linkname Fn10579 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn10579
func Fn10579(*base.Module, int32, int32, float64)
//go:linkname Fn10580 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn10580
func Fn10580(*base.Module, int32, int32, int32)
//go:linkname Fn10721 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn10721
func Fn10721(*base.Module, int32, int32, int32)
//go:linkname Fn10901 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn10901
func Fn10901(*base.Module, int32, int32, int32)
//go:linkname Fn11025 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11025
func Fn11025(*base.Module, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn12314 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12314
func Fn12314(*base.Module) int32
//go:linkname Fn12334 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12334
func Fn12334(*base.Module, int32) int32
//go:linkname Fn12408 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn12408
func Fn12408(*base.Module)
//go:linkname Fn12453 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12453
func Fn12453(*base.Module, int32) int32
//go:linkname Fn12456 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12456
func Fn12456(*base.Module, int32, int32, int32) int32
//go:linkname Fn12545 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12545
func Fn12545(*base.Module, int32) int32
//go:linkname Fn12546 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12546
func Fn12546(*base.Module) int32
//go:linkname Fn12550 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn12550
func Fn12550(*base.Module, int32, int32) int32
//go:linkname Fn12596 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12596
func Fn12596(*base.Module, float64, int32) float64
//go:linkname Fn12620 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12620
func Fn12620(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12646 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12657 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12687 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12687
func Fn12687(*base.Module, int32, int32, int32) int32
//go:linkname Fn12692 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
