//go:build !arm64 && !amd64

package p111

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
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn119 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn119
func Fn119(*base.Module, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn318 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn318
func Fn318(*base.Module, int32) int32
//go:linkname Fn334 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn334
func Fn334(*base.Module, int32) int32
//go:linkname Fn344 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn344
func Fn344(*base.Module, int32) int32
//go:linkname Fn352 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn352
func Fn352(*base.Module, int32) int32
//go:linkname Fn382 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn382
func Fn382(*base.Module, int32) int32
//go:linkname Fn390 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn390
func Fn390(*base.Module, int32) int32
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
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn529 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn529
func Fn529(*base.Module, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn536 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn536
func Fn536(*base.Module, int32, int32) int32
//go:linkname Fn559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn559
func Fn559(*base.Module, int32) int32
//go:linkname Fn561 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn561
func Fn561(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn575
func Fn575(*base.Module, int32, int32, int32) int32
//go:linkname Fn577 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn577
func Fn577(*base.Module, int32, int32) int32
//go:linkname Fn583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn583
func Fn583(*base.Module, int32, int32) int32
//go:linkname Fn586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn858 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn858
func Fn858(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn867
func Fn867(*base.Module, int32, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn882 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn882
func Fn882(*base.Module, int32, int32) int32
//go:linkname Fn974 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn974
func Fn974(*base.Module, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1322 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1322
func Fn1322(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1569 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1569
func Fn1569(*base.Module, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn1574
func Fn1574(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn1586
func Fn1586(*base.Module, int32, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1650
func Fn1650(*base.Module, int64) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1657
func Fn1657(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1665
func Fn1665(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1671 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1671
func Fn1671(*base.Module, int32) int64
//go:linkname Fn1673 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1673
func Fn1673(*base.Module, int32, int32) int64
//go:linkname Fn1684 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1684
func Fn1684(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1719 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1719
func Fn1719(*base.Module, int32, int32, int32) int32
//go:linkname Fn1742 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn1742
func Fn1742(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1819 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn1819
func Fn1819(*base.Module, int32)
//go:linkname Fn1822 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1822
func Fn1822(*base.Module, int32, int32, int32) int32
//go:linkname Fn1831 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1831
func Fn1831(*base.Module, int32, int32) int32
//go:linkname Fn1837 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn1837
func Fn1837(*base.Module, int32) int32
//go:linkname Fn1844 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1844
func Fn1844(*base.Module, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1897 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn1897
func Fn1897(*base.Module, int32, int32, int32) int32
//go:linkname Fn1899 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn1899
func Fn1899(*base.Module, int32, int32) int32
//go:linkname Fn1900 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn1900
func Fn1900(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1913 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn1913
func Fn1913(*base.Module, int32) int32
//go:linkname Fn1969 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn1969
func Fn1969(*base.Module, int32, int32) int32
//go:linkname Fn1996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1996
func Fn1996(*base.Module, int32, int32) int32
//go:linkname Fn2001 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn2001
func Fn2001(*base.Module, int32, int32) int32
//go:linkname Fn2068 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2068
func Fn2068(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2091 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2091
func Fn2091(*base.Module, int32) int32
//go:linkname Fn2097 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2097
func Fn2097(*base.Module, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2147
func Fn2147(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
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
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2170 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2185
func Fn2185(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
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
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2375 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2375
func Fn2375(*base.Module, int32)
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2461 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2470 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2476 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn2476
func Fn2476(*base.Module, int32, int32) int32
//go:linkname Fn2484 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2484
func Fn2484(*base.Module, int32, int32) int32
//go:linkname Fn2492 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn2492
func Fn2492(*base.Module, int32, int32)
//go:linkname Fn2617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2617
func Fn2617(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2629 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn2629
func Fn2629(*base.Module, int32, int32, int32) int32
//go:linkname Fn2632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn2632
func Fn2632(*base.Module, int32, int32, int32) int32
//go:linkname Fn2642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn2642
func Fn2642(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2703 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2703
func Fn2703(*base.Module, int32, int32) int32
//go:linkname Fn2720 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2720
func Fn2720(*base.Module, int32, int32, int32) int32
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn3003 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3003
func Fn3003(*base.Module, int32, int32) int32
//go:linkname Fn3004 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3004
func Fn3004(*base.Module, int32, int32) int32
//go:linkname Fn3006 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn3006
func Fn3006(*base.Module, int32, int32, int32) int32
//go:linkname Fn3010 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3010
func Fn3010(*base.Module, int32, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3056 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3070 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3070
func Fn3070(*base.Module, int32, int32) int32
//go:linkname Fn3109 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn3109
func Fn3109(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3115
func Fn3115(*base.Module, int32) int32
//go:linkname Fn3165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn3165
func Fn3165(*base.Module, int32, int32) int32
//go:linkname Fn3169 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn3169
func Fn3169(*base.Module, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn3184
func Fn3184(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3311 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn3311
func Fn3311(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3603 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3603
func Fn3603(*base.Module, int32, int32) int32
//go:linkname Fn3648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn3648
func Fn3648(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3914 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn3914
func Fn3914(*base.Module, int32, int32) int32
//go:linkname Fn3940 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3940
func Fn3940(*base.Module, int32, int32) int32
//go:linkname Fn3941 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3941
func Fn3941(*base.Module, int32) int32
//go:linkname Fn4009 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn4009
func Fn4009(*base.Module, int32)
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
//go:linkname Fn4121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32, int32) int32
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
//go:linkname Fn4139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4141
func Fn4141(*base.Module, int32) int32
//go:linkname Fn4145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4145
func Fn4145(*base.Module, int32, int32, int32) int32
//go:linkname Fn4146 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4146
func Fn4146(*base.Module, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn4161
func Fn4161(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4186 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4186
func Fn4186(*base.Module, int32, int32, int32) int32
//go:linkname Fn4219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4219
func Fn4219(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4225 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4225
func Fn4225(*base.Module, int32) int32
//go:linkname Fn4230 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn4230
func Fn4230(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4235 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn4235
func Fn4235(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4269 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4269
func Fn4269(*base.Module, int32, int32, int32)
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4282 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4282
func Fn4282(*base.Module, int32) int32
//go:linkname Fn4337 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4337
func Fn4337(*base.Module, int32, int32) int32
//go:linkname Fn4343 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4343
func Fn4343(*base.Module, int32)
//go:linkname Fn4346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4346
func Fn4346(*base.Module, int32) int32
//go:linkname Fn4500 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn4500
func Fn4500(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4542 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4542
func Fn4542(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4610 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4733 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4733
func Fn4733(*base.Module, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4770 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4770
func Fn4770(*base.Module, int32) int32
//go:linkname Fn4771 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4771
func Fn4771(*base.Module, int32) int32
//go:linkname Fn4780 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn4780
func Fn4780(*base.Module, int32, int32) int32
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4784 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4784
func Fn4784(*base.Module) int32
//go:linkname Fn4786 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4786
func Fn4786(*base.Module, int32) int32
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn4957 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p58.Fn4957
func Fn4957(*base.Module, int32, int32, int32) int32
//go:linkname Fn5021 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn5021
func Fn5021(*base.Module, int32) int32
//go:linkname Fn5115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn5115
func Fn5115(*base.Module) int32
//go:linkname Fn5124 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5124
func Fn5124(*base.Module, int32)
//go:linkname Fn5125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5172 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn5172
func Fn5172(*base.Module) int32
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn5197
func Fn5197(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn5203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn5203
func Fn5203(*base.Module, int32, int32, int32) int32
//go:linkname Fn5205 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn5205
func Fn5205(*base.Module, int32, int32) int32
//go:linkname Fn5359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5359
func Fn5359(*base.Module, int32, int32, int64) int32
//go:linkname Fn5559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn5559
func Fn5559(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5747 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn5747
func Fn5747(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5898 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn5898
func Fn5898(*base.Module, int32, int32) int32
//go:linkname Fn5904 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn5904
func Fn5904(*base.Module, int32, int32, int32) int32
//go:linkname Fn6003 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn6003
func Fn6003(*base.Module, int32, float64, float64)
//go:linkname Fn6006 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn6006
func Fn6006(*base.Module, int32, int32)
//go:linkname Fn6009 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn6009
func Fn6009(*base.Module, int32, float64, float64)
//go:linkname Fn6023 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn6023
func Fn6023(*base.Module, int32, float64, float64)
//go:linkname Fn6206 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn6206
func Fn6206(*base.Module, int32, int32, int32) int32
//go:linkname Fn6548 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn6548
func Fn6548(*base.Module, int32, int32, int32) int32
//go:linkname Fn6923 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn6923
func Fn6923(*base.Module) int32
//go:linkname Fn6924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn6953 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6954 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn6954
func Fn6954(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7029 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn7029
func Fn7029(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7031 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn7031
func Fn7031(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7260 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn7260
func Fn7260(*base.Module, int32, int32) int64
//go:linkname Fn7515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn7515
func Fn7515(*base.Module, int32, int32) int32
//go:linkname Fn7731 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn7731
func Fn7731(*base.Module, int32) int32
//go:linkname Fn8062 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8062
func Fn8062(*base.Module, int32, int32) int32
//go:linkname Fn8093 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8093
func Fn8093(*base.Module, int32, int32) int32
//go:linkname Fn8251 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn8251
func Fn8251(*base.Module, int32) int32
//go:linkname Fn8254 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn8254
func Fn8254(*base.Module, int32, int32) int32
//go:linkname Fn8300 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8300
func Fn8300(*base.Module, int32, int32) int32
//go:linkname Fn8301 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn8301
func Fn8301(*base.Module, int32, int32, int32) int32
//go:linkname Fn8309 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8309
func Fn8309(*base.Module, int32) int64
//go:linkname Fn8311 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8311
func Fn8311(*base.Module, int32) int64
//go:linkname Fn8315 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8315
func Fn8315(*base.Module, int32) int32
//go:linkname Fn8335 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8335
func Fn8335(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8543 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn8543
func Fn8543(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn8593 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8593
func Fn8593(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8596
func Fn8596(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8607 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p28.Fn8607
func Fn8607(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8618
func Fn8618(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8678
func Fn8678(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8801
func Fn8801(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8944 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn8944
func Fn8944(*base.Module, int32, int32)
//go:linkname Fn8997 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p10.Fn8997
func Fn8997(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn8998
func Fn8998(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9023 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9023
func Fn9023(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9052
func Fn9052(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9094
func Fn9094(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9121
func Fn9121(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9150 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn9150
func Fn9150(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9199 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn9199
func Fn9199(*base.Module, float64, int32) int32
//go:linkname Fn9323 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9323
func Fn9323(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9357 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn9357
func Fn9357(*base.Module, int32)
//go:linkname Fn9597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn9597
func Fn9597(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9646
func Fn9646(*base.Module, int32)
//go:linkname Fn9647 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9647
func Fn9647(*base.Module, int32)
//go:linkname Fn9750 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9750
func Fn9750(*base.Module, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn10563
func Fn10563(*base.Module, int32, int32)
//go:linkname Fn10725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn10725
func Fn10725(*base.Module, int32, int32, int32)
//go:linkname Fn10905 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn10905
func Fn10905(*base.Module, int32, int32, int32)
//go:linkname Fn11010 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn11010
func Fn11010(*base.Module, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn11158
func Fn11158(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11378 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn11378
func Fn11378(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11505
func Fn11505(*base.Module, int32, int32)
//go:linkname Fn11530 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn11530
func Fn11530(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11531 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn11531
func Fn11531(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11584 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn11584
func Fn11584(*base.Module, int32)
//go:linkname Fn11676 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn11676
func Fn11676(*base.Module, int32)
//go:linkname Fn11847 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11847
func Fn11847(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12063 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12321 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12321
func Fn12321(*base.Module, int32, int32) int32
//go:linkname Fn12324 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12336
func Fn12336(*base.Module, int32, int32, int32) int32
//go:linkname Fn12342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12342
func Fn12342(*base.Module, int32, int64, int32) int32
//go:linkname Fn12345 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12345
func Fn12345(*base.Module, int32) int32
//go:linkname Fn12352 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12352
func Fn12352(*base.Module, int32, int32) int32
//go:linkname Fn12353 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12353
func Fn12353(*base.Module, int32, int32, int32) int32
//go:linkname Fn12358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12358
func Fn12358(*base.Module, int32) int32
//go:linkname Fn12372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn12372
func Fn12372(*base.Module, int32)
//go:linkname Fn12453 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12453
func Fn12453(*base.Module, int32) int32
//go:linkname Fn12466 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn12466
func Fn12466(*base.Module, int32, int32) int32
//go:linkname Fn12480 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12480
func Fn12480(*base.Module, int32) int32
//go:linkname Fn12481 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12481
func Fn12481(*base.Module, int32) int32
//go:linkname Fn12523 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12523
func Fn12523(*base.Module, int32, int32) int32
//go:linkname Fn12561 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12561
func Fn12561(*base.Module, float64, float64) float64
//go:linkname Fn12563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn12563
func Fn12563(*base.Module, float64, int32) int32
//go:linkname Fn12564 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12564
func Fn12564(*base.Module, float64, float64, int32) float64
//go:linkname Fn12586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn12586
func Fn12586(*base.Module, float64) float64
//go:linkname Fn12588 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12588
func Fn12588(*base.Module, float64) float64
//go:linkname Fn12590 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12590
func Fn12590(*base.Module, float64, int32) float64
//go:linkname Fn12595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12595
func Fn12595(*base.Module, float64) float64
//go:linkname Fn12614 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12614
func Fn12614(*base.Module, int32) int32
//go:linkname Fn12615 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12615
func Fn12615(*base.Module, int32)
//go:linkname Fn12622 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12622
func Fn12622(*base.Module, int32) int32
//go:linkname Fn12623 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12623
func Fn12623(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12641
func Fn12641(*base.Module, int32)
//go:linkname Fn12642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12642
func Fn12642(*base.Module, int32, int32)
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12661
func Fn12661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12668 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12668
func Fn12668(*base.Module, int32, int32, int32) int32
//go:linkname Fn12683 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12683
func Fn12683(*base.Module, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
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
//go:linkname Fn12731 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn12731
func Fn12731(*base.Module, int32, int32) int32
