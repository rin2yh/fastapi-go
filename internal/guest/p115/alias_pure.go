//go:build !arm64 && !amd64

package p115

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
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn119 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn119
func Fn119(*base.Module, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn246 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn246
func Fn246(*base.Module, int32) int32
//go:linkname Fn257 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn257
func Fn257(*base.Module, int32)
//go:linkname Fn258 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn258
func Fn258(*base.Module, int32) int32
//go:linkname Fn334 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn334
func Fn334(*base.Module, int32) int32
//go:linkname Fn343 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn343
func Fn343(*base.Module, int32) int32
//go:linkname Fn344 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn344
func Fn344(*base.Module, int32) int32
//go:linkname Fn372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn372
func Fn372(*base.Module, int32) int32
//go:linkname Fn382 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn382
func Fn382(*base.Module, int32) int32
//go:linkname Fn385 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn385
func Fn385(*base.Module, int32) int32
//go:linkname Fn390 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn390
func Fn390(*base.Module, int32) int32
//go:linkname Fn395 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn395
func Fn395(*base.Module, int32) int32
//go:linkname Fn445 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn445
func Fn445(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn508 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn508
func Fn508(*base.Module, int32, int32, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn512 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn512
func Fn512(*base.Module, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn559
func Fn559(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn638 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn638
func Fn638(*base.Module, int32, int32, int32)
//go:linkname Fn644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn644
func Fn644(*base.Module, int32, int32) int32
//go:linkname Fn735 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn735
func Fn735(*base.Module, int32, int32, int32)
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn762 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn762
func Fn762(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn791 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn791
func Fn791(*base.Module, int32, int32, int32)
//go:linkname Fn849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn851 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn851
func Fn851(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn870
func Fn870(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn974 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn974
func Fn974(*base.Module, int32) int32
//go:linkname Fn1102 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1102
func Fn1102(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1285 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn1285
func Fn1285(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1320 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1320
func Fn1320(*base.Module, int32, int32, int32) int32
//go:linkname Fn1322 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1322
func Fn1322(*base.Module, int32) int32
//go:linkname Fn1326 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn1326
func Fn1326(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1353 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn1353
func Fn1353(*base.Module, float64, int32, int32) int32
//go:linkname Fn1401 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn1401
func Fn1401(*base.Module, int32) int32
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
//go:linkname Fn1649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1649
func Fn1649(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1657
func Fn1657(*base.Module, int32) int32
//go:linkname Fn1661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn1661
func Fn1661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1670
func Fn1670(*base.Module, int32) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1778 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn1778
func Fn1778(*base.Module, int32, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1813
func Fn1813(*base.Module, int32, int32, int32) int32
//go:linkname Fn1819 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn1819
func Fn1819(*base.Module, int32)
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1837 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn1837
func Fn1837(*base.Module, int32) int32
//go:linkname Fn1869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1969 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn1969
func Fn1969(*base.Module, int32, int32) int32
//go:linkname Fn1971 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn1971
func Fn1971(*base.Module, int32, int32) int32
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
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2157
func Fn2157(*base.Module, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2170 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2180 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn2180
func Fn2180(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2251 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn2251
func Fn2251(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32) int32
//go:linkname Fn2361 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2366 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2366
func Fn2366(*base.Module, int32) int32
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2375 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2375
func Fn2375(*base.Module, int32)
//go:linkname Fn2380 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn2380
func Fn2380(*base.Module, int32)
//go:linkname Fn2436 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn2436
func Fn2436(*base.Module, int32, int32, int32) int32
//go:linkname Fn2437 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn2437
func Fn2437(*base.Module, int32, int32) int32
//go:linkname Fn2470 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2476 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn2476
func Fn2476(*base.Module, int32, int32) int32
//go:linkname Fn2484 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2484
func Fn2484(*base.Module, int32, int32) int32
//go:linkname Fn2486 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2486
func Fn2486(*base.Module, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2617
func Fn2617(*base.Module, int32, int32) int32
//go:linkname Fn2619 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2619
func Fn2619(*base.Module, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn2632
func Fn2632(*base.Module, int32, int32, int32) int32
//go:linkname Fn2634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn2634
func Fn2634(*base.Module, int32, int32, int32) int32
//go:linkname Fn2642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn2642
func Fn2642(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2661
func Fn2661(*base.Module, int32) int32
//go:linkname Fn2678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2678
func Fn2678(*base.Module, int32) int32
//go:linkname Fn2738 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn2738
func Fn2738(*base.Module, int32, int32, int32) int32
//go:linkname Fn2979 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn2979
func Fn2979(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2980 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn2980
func Fn2980(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2983 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn2983
func Fn2983(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2987 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn2987
func Fn2987(*base.Module, int32, int32, int32) int32
//go:linkname Fn2990 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn2990
func Fn2990(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3003 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3003
func Fn3003(*base.Module, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3036 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3036
func Fn3036(*base.Module) int32
//go:linkname Fn3040 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn3040
func Fn3040(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn3041
func Fn3041(*base.Module, int32, int32) int32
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
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn3110
func Fn3110(*base.Module, int32, int32) int32
//go:linkname Fn3112 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3112
func Fn3112(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3126 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn3126
func Fn3126(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn3165
func Fn3165(*base.Module, int32, int32) int32
//go:linkname Fn3171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn3171
func Fn3171(*base.Module, int32, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn3181
func Fn3181(*base.Module, int32, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3229 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn3229
func Fn3229(*base.Module, int32, int32, int32)
//go:linkname Fn3234 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn3234
func Fn3234(*base.Module, int32, int32, int32)
//go:linkname Fn3239 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn3239
func Fn3239(*base.Module, int32, int32, int32)
//go:linkname Fn3253 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn3253
func Fn3253(*base.Module, int32, int32) int32
//go:linkname Fn3367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn3367
func Fn3367(*base.Module, int32)
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3419 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn3419
func Fn3419(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3498 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3498
func Fn3498(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3499 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3499
func Fn3499(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3630 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p44.Fn3630
func Fn3630(*base.Module, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn4011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4011
func Fn4011(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4109 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4109
func Fn4109(*base.Module, int32)
//go:linkname Fn4110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32) int32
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
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4130 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4130
func Fn4130(*base.Module, int32, int32)
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4138
func Fn4138(*base.Module, int32, int32) int32
//go:linkname Fn4139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4141
func Fn4141(*base.Module, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn4161
func Fn4161(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4197
func Fn4197(*base.Module, int32, int32) int32
//go:linkname Fn4215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4215
func Fn4215(*base.Module, int32)
//go:linkname Fn4217 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4217
func Fn4217(*base.Module, int32) int32
//go:linkname Fn4218 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4218
func Fn4218(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4219
func Fn4219(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4230 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn4230
func Fn4230(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4278 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn4278
func Fn4278(*base.Module, int32, int32) int32
//go:linkname Fn4282 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4282
func Fn4282(*base.Module, int32) int32
//go:linkname Fn4343 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4343
func Fn4343(*base.Module, int32)
//go:linkname Fn4353 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn4353
func Fn4353(*base.Module, int32) int32
//go:linkname Fn4359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4359
func Fn4359(*base.Module, int32, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4500 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn4500
func Fn4500(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4512 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4512
func Fn4512(*base.Module, int32, int32, int32) int32
//go:linkname Fn4513 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn4513
func Fn4513(*base.Module, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4610 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4621 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn4621
func Fn4621(*base.Module, int32) int32
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn4653
func Fn4653(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4696 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4696
func Fn4696(*base.Module) int32
//go:linkname Fn4697 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4697
func Fn4697(*base.Module, int32)
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4738 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4803 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4803
func Fn4803(*base.Module, int32)
//go:linkname Fn4804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4804
func Fn4804(*base.Module, int32)
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn4836 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn4836
func Fn4836(*base.Module, int32, int32)
//go:linkname Fn4839 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn4839
func Fn4839(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn4850
func Fn4850(*base.Module, int32, int32) int32
//go:linkname Fn4873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn4873
func Fn4873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5016 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn5016
func Fn5016(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5019 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5019
func Fn5019(*base.Module, int32, int32, int32) int32
//go:linkname Fn5115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn5115
func Fn5115(*base.Module) int32
//go:linkname Fn5173 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn5173
func Fn5173(*base.Module)
//go:linkname Fn5220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5220
func Fn5220(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5222
func Fn5222(*base.Module) int32
//go:linkname Fn5264 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5264
func Fn5264(*base.Module, int32, int32, int32) int32
//go:linkname Fn5559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn5559
func Fn5559(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6696 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn6696
func Fn6696(*base.Module, int32, int32, int32) int32
//go:linkname Fn6901 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn6901
func Fn6901(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6909 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn6909
func Fn6909(*base.Module, int32, int32, int32) int32
//go:linkname Fn6923 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn6923
func Fn6923(*base.Module) int32
//go:linkname Fn6924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn6965 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6965
func Fn6965(*base.Module, int32, int32, int32) int32
//go:linkname Fn7113 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn7113
func Fn7113(*base.Module, int32) int32
//go:linkname Fn7403 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn7403
func Fn7403(*base.Module, int32, int32, int32) int32
//go:linkname Fn7645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn7645
func Fn7645(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8373 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn8373
func Fn8373(*base.Module, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn8596 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8596
func Fn8596(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8632
func Fn8632(*base.Module)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn8657
func Fn8657(*base.Module, int32, int32, int32)
//go:linkname Fn8671 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn8671
func Fn8671(*base.Module, int32, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8694 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn8694
func Fn8694(*base.Module, int32, int32, int32) int32
//go:linkname Fn8695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn8695
func Fn8695(*base.Module, int32, int32) int32
//go:linkname Fn8801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8801
func Fn8801(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8814 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8814
func Fn8814(*base.Module, int32, int32) int32
//go:linkname Fn8926 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8926
func Fn8926(*base.Module, int32)
//go:linkname Fn9074 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9074
func Fn9074(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9084 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn9084
func Fn9084(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn9144
func Fn9144(*base.Module, int32)
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn9165
func Fn9165(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9314 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn9314
func Fn9314(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn9339
func Fn9339(*base.Module, int32, int32, int32)
//go:linkname Fn9525 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9525
func Fn9525(*base.Module, int32, int32, int32)
//go:linkname Fn9646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9646
func Fn9646(*base.Module, int32)
//go:linkname Fn9647 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9647
func Fn9647(*base.Module, int32)
//go:linkname Fn9788 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn9788
func Fn9788(*base.Module, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn10764
func Fn10764(*base.Module, int32, int32, int32)
//go:linkname Fn11030 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn11030
func Fn11030(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11041 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11041
func Fn11041(*base.Module, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11270 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn11270
func Fn11270(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11307 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn11307
func Fn11307(*base.Module, int32)
//go:linkname Fn11349 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn11349
func Fn11349(*base.Module, int32)
//go:linkname Fn12311 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn12311
func Fn12311(*base.Module, int32, int32, int32) int32
//go:linkname Fn12338 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn12338
func Fn12338(*base.Module, int32) int32
//go:linkname Fn12342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12342
func Fn12342(*base.Module, int32, int64, int32) int32
//go:linkname Fn12346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12346
func Fn12346(*base.Module, int32, int32) int32
//go:linkname Fn12355 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12355
func Fn12355(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12356 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12356
func Fn12356(*base.Module, int32, int32, int32, int64, int32) int32
//go:linkname Fn12360 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12360
func Fn12360(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12361 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12361
func Fn12361(*base.Module, int32, int32) int32
//go:linkname Fn12362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12362
func Fn12362(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12363
func Fn12363(*base.Module, int32, int32, int32, int64, int64, int32) int32
//go:linkname Fn12365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12365
func Fn12365(*base.Module, int32, int32, int32, int32, int64, int64, int32, int32) int32
//go:linkname Fn12366 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12366
func Fn12366(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12367
func Fn12367(*base.Module, int32, int32) int32
//go:linkname Fn12368 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12368
func Fn12368(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12369 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12369
func Fn12369(*base.Module, int32, int32, int32) int32
//go:linkname Fn12370 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12370
func Fn12370(*base.Module, int32, int32) int32
//go:linkname Fn12375 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12375
func Fn12375(*base.Module, int32, int32, int32) int32
//go:linkname Fn12381 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn12381
func Fn12381(*base.Module, int32, int32, int32) int32
//go:linkname Fn12408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p11.Fn12408
func Fn12408(*base.Module)
//go:linkname Fn12443 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn12443
func Fn12443(*base.Module, int32, int32, int32) int32
//go:linkname Fn12458 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12458
func Fn12458(*base.Module, int32) int32
//go:linkname Fn12485 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12485
func Fn12485(*base.Module, int32) int32
//go:linkname Fn12509 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12509
func Fn12509(*base.Module, int32) int32
//go:linkname Fn12512 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12512
func Fn12512(*base.Module, int32) int32
//go:linkname Fn12543 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12543
func Fn12543(*base.Module, int32) int32
//go:linkname Fn12544 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn12544
func Fn12544(*base.Module, int32, int32) int32
//go:linkname Fn12563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn12563
func Fn12563(*base.Module, float64, int32) int32
//go:linkname Fn12572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12572
func Fn12572(*base.Module, int32) float64
//go:linkname Fn12573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12573
func Fn12573(*base.Module, int32) float64
//go:linkname Fn12574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12574
func Fn12574(*base.Module, float64) float64
//go:linkname Fn12586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn12586
func Fn12586(*base.Module, float64) float64
//go:linkname Fn12588 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12588
func Fn12588(*base.Module, float64) float64
//go:linkname Fn12614 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12614
func Fn12614(*base.Module, int32) int32
//go:linkname Fn12615 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12615
func Fn12615(*base.Module, int32)
//go:linkname Fn12617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn12617
func Fn12617(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12628 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12628
func Fn12628(*base.Module, int32, int32) int32
//go:linkname Fn12645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12645
func Fn12645(*base.Module, int32, int32, int32) int32
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12661
func Fn12661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12677 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn12677
func Fn12677(*base.Module, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12681 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23.Fn12681
func Fn12681(*base.Module, int32, int32) int32
//go:linkname Fn12683 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12683
func Fn12683(*base.Module, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12687 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12687
func Fn12687(*base.Module, int32, int32, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12695
func Fn12695(*base.Module, int32, int32) int32
//go:linkname Fn12696 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn12696
func Fn12696(*base.Module, int32, int32) int32
//go:linkname Fn12710 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12710
func Fn12710(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn12731 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn12731
func Fn12731(*base.Module, int32, int32) int32
//go:linkname Fn12735 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn12735
func Fn12735(*base.Module, int32, int64, int64, int64, int64, int32)
//go:linkname Fn12738 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn12738
func Fn12738(*base.Module, int32, int64, int64, int64, int64, int32)
