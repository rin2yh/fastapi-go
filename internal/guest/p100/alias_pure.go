//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn219
func Fn219(*base.Module, int32) int32
//go:linkname Fn395 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn395
func Fn395(*base.Module, int32) int32
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn511 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn511
func Fn511(*base.Module, int32, int32, int32) int32
//go:linkname Fn513 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn513
func Fn513(*base.Module, int32, int32) int32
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
//go:linkname Fn535 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn535
func Fn535(*base.Module, int32, int32) int32
//go:linkname Fn555 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn555
func Fn555(*base.Module, int32) int32
//go:linkname Fn556 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn556
func Fn556(*base.Module, int32) int32
//go:linkname Fn557 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn557
func Fn557(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn577 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn577
func Fn577(*base.Module, int32, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn644
func Fn644(*base.Module, int32, int32) int32
//go:linkname Fn742 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn742
func Fn742(*base.Module, int32) int32
//go:linkname Fn743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn780 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn780
func Fn780(*base.Module, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn867
func Fn867(*base.Module, int32, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn869
func Fn869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn880 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn880
func Fn880(*base.Module, int32, int32) int32
//go:linkname Fn882 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn882
func Fn882(*base.Module, int32, int32) int32
//go:linkname Fn1100 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1100
func Fn1100(*base.Module, int32, int32) int32
//go:linkname Fn1104 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1104
func Fn1104(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1146 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn1146
func Fn1146(*base.Module, int32, int32) int32
//go:linkname Fn1193 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn1193
func Fn1193(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1569 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1569
func Fn1569(*base.Module, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn1574
func Fn1574(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1575
func Fn1575(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1649
func Fn1649(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1665
func Fn1665(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn1789
func Fn1789(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1808 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn1808
func Fn1808(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1814 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1814
func Fn1814(*base.Module, int32, int32, int32) int32
//go:linkname Fn1821 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1821
func Fn1821(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1844 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1844
func Fn1844(*base.Module, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1899 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn1899
func Fn1899(*base.Module, int32, int32) int32
//go:linkname Fn1960 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1960
func Fn1960(*base.Module, int32, int32, int32) int32
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2153 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2159 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn2183 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2183
func Fn2183(*base.Module, int32) int32
//go:linkname Fn2184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2274 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn2274
func Fn2274(*base.Module, int32, int32) int32
//go:linkname Fn2284 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn2284
func Fn2284(*base.Module, int32)
//go:linkname Fn2295 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25.Fn2295
func Fn2295(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2297 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn2297
func Fn2297(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn2476 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn2476
func Fn2476(*base.Module, int32, int32) int32
//go:linkname Fn2477 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn2477
func Fn2477(*base.Module, int32, int32) int32
//go:linkname Fn2478 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2478
func Fn2478(*base.Module, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2617
func Fn2617(*base.Module, int32, int32) int32
//go:linkname Fn2618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2618
func Fn2618(*base.Module, int32)
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2626
func Fn2626(*base.Module, int32, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn2632
func Fn2632(*base.Module, int32, int32, int32) int32
//go:linkname Fn2663 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2663
func Fn2663(*base.Module, int32, int32) int32
//go:linkname Fn2680 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn2680
func Fn2680(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2730 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2730
func Fn2730(*base.Module, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2995 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn2995
func Fn2995(*base.Module, int32) int32
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3004 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3004
func Fn3004(*base.Module, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3012 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3012
func Fn3012(*base.Module, int32) int32
//go:linkname Fn3029 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn3029
func Fn3029(*base.Module, int32, int32) int32
//go:linkname Fn3033 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3033
func Fn3033(*base.Module, int32) int32
//go:linkname Fn3034 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3034
func Fn3034(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3057 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn3057
func Fn3057(*base.Module, int32, int32) int32
//go:linkname Fn3058 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn3058
func Fn3058(*base.Module, int32, int32) int32
//go:linkname Fn3061 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3061
func Fn3061(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3062 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn3062
func Fn3062(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3074 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn3074
func Fn3074(*base.Module, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3092 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn3092
func Fn3092(*base.Module, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn3093
func Fn3093(*base.Module, int32, int32, int32) int32
//go:linkname Fn3094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3094
func Fn3094(*base.Module, int32) int32
//go:linkname Fn3105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn3105
func Fn3105(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3172 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3172
func Fn3172(*base.Module, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3366 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3366
func Fn3366(*base.Module, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3420 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn3420
func Fn3420(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3442
func Fn3442(*base.Module, int32, int32) int32
//go:linkname Fn3445 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3445
func Fn3445(*base.Module, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3516
func Fn3516(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3628 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn3628
func Fn3628(*base.Module, int32, int32, int32) int32
//go:linkname Fn3629 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn3629
func Fn3629(*base.Module, int32, int32, int32) int32
//go:linkname Fn3630 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p44.Fn3630
func Fn3630(*base.Module, int32, int32, int32) int32
//go:linkname Fn3638 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3638
func Fn3638(*base.Module, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3806
func Fn3806(*base.Module, int32) int32
//go:linkname Fn3826 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3826
func Fn3826(*base.Module, int32, int32, int32) int32
//go:linkname Fn3827 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3827
func Fn3827(*base.Module, int32)
//go:linkname Fn3828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3913 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn3913
func Fn3913(*base.Module, int32) int32
//go:linkname Fn3917 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn3917
func Fn3917(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3919 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn3919
func Fn3919(*base.Module, int32)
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
//go:linkname Fn4131 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4131
func Fn4131(*base.Module, int32)
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4141
func Fn4141(*base.Module, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4171
func Fn4171(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4187 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4187
func Fn4187(*base.Module, int32) int32
//go:linkname Fn4191 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn4191
func Fn4191(*base.Module, int32, int32, int32) int32
//go:linkname Fn4217 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4217
func Fn4217(*base.Module, int32) int32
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
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4353 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn4353
func Fn4353(*base.Module, int32) int32
//go:linkname Fn4395 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4415 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4415
func Fn4415(*base.Module, int32, int32) int32
//go:linkname Fn4462 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn4462
func Fn4462(*base.Module, int32, int32, int32) int32
//go:linkname Fn4512 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4512
func Fn4512(*base.Module, int32, int32, int32) int32
//go:linkname Fn4546 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4546
func Fn4546(*base.Module, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4623 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn4623
func Fn4623(*base.Module, int32) int32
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
//go:linkname Fn4699 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4699
func Fn4699(*base.Module, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4775 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4775
func Fn4775(*base.Module, int32) int32
//go:linkname Fn4784 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4784
func Fn4784(*base.Module) int32
//go:linkname Fn4789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4789
func Fn4789(*base.Module, int32) int32
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4961 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn4961
func Fn4961(*base.Module, int32, int32, int32) int32
//go:linkname Fn4962 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4962
func Fn4962(*base.Module, int32)
//go:linkname Fn4994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4994
func Fn4994(*base.Module, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5019 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5019
func Fn5019(*base.Module, int32, int32, int32) int32
//go:linkname Fn5114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn5114
func Fn5114(*base.Module) int64
//go:linkname Fn5224 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn5224
func Fn5224(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5227 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5227
func Fn5227(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5666 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn5666
func Fn5666(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn5667
func Fn5667(*base.Module, int32, int32) int32
//go:linkname Fn5774 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn5774
func Fn5774(*base.Module, int32, int32, int32) int32
//go:linkname Fn5785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5785
func Fn5785(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6399 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn6399
func Fn6399(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn6519 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn6519
func Fn6519(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6582 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn6582
func Fn6582(*base.Module, int32, int32, int32) int32
//go:linkname Fn6806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn6806
func Fn6806(*base.Module, int32) int32
//go:linkname Fn6923 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn6923
func Fn6923(*base.Module) int32
//go:linkname Fn6965 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6965
func Fn6965(*base.Module, int32, int32, int32) int32
//go:linkname Fn6978 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn6978
func Fn6978(*base.Module, int32, int32) int32
//go:linkname Fn6983 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn6983
func Fn6983(*base.Module, int32) int32
//go:linkname Fn7070 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn7070
func Fn7070(*base.Module, int32, int32) int32
//go:linkname Fn7103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn7103
func Fn7103(*base.Module, int64) int64
//go:linkname Fn7187 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn7187
func Fn7187(*base.Module, int32) int32
//go:linkname Fn7193 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn7193
func Fn7193(*base.Module, int32, int32) int32
//go:linkname Fn7207 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn7207
func Fn7207(*base.Module, int32) int32
//go:linkname Fn7212 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn7212
func Fn7212(*base.Module, int32, int32, int32) int32
//go:linkname Fn7221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn7221
func Fn7221(*base.Module, int32, int32) int32
//go:linkname Fn7313 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn7313
func Fn7313(*base.Module, int32, int32) int32
//go:linkname Fn7381 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn7381
func Fn7381(*base.Module, int32, int32) int32
//go:linkname Fn7437 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn7437
func Fn7437(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8036 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn8036
func Fn8036(*base.Module, int32, int32, int32)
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
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8624
func Fn8624(*base.Module, int32)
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
//go:linkname Fn8671 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn8671
func Fn8671(*base.Module, int32, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8852 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn8852
func Fn8852(*base.Module, int32, int32)
//go:linkname Fn8997 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p10.Fn8997
func Fn8997(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn8998
func Fn8998(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn9132
func Fn9132(*base.Module, int32, int32) int32
//go:linkname Fn9135 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn9135
func Fn9135(*base.Module, int32, int32) int32
//go:linkname Fn9136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn9136
func Fn9136(*base.Module, int32, int32, int32)
//go:linkname Fn9137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9137
func Fn9137(*base.Module, int32, int32)
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn9165
func Fn9165(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9706 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9706
func Fn9706(*base.Module, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10249 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10249
func Fn10249(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10252 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10252
func Fn10252(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10267
func Fn10267(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10592 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10592
func Fn10592(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11209 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11209
func Fn11209(*base.Module, int32, int32) int32
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn11567
func Fn11567(*base.Module, int32)
//go:linkname Fn11568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn11568
func Fn11568(*base.Module, int32) int32
//go:linkname Fn12180 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn12180
func Fn12180(*base.Module, int32, int32, int32)
//go:linkname Fn12181 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn12181
func Fn12181(*base.Module, int32, int32, int32)
//go:linkname Fn12214 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn12214
func Fn12214(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12222
func Fn12222(*base.Module)
//go:linkname Fn12240 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn12240
func Fn12240(*base.Module) int32
//go:linkname Fn12319 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12319
func Fn12319(*base.Module, int32, int32) int32
//go:linkname Fn12333 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12333
func Fn12333(*base.Module, int32, int32, int32) int32
//go:linkname Fn12388 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12388
func Fn12388(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12435 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12435
func Fn12435(*base.Module, int32, int32, int32) int32
//go:linkname Fn12443 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn12443
func Fn12443(*base.Module, int32, int32, int32) int32
//go:linkname Fn12453 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12453
func Fn12453(*base.Module, int32) int32
//go:linkname Fn12480 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12480
func Fn12480(*base.Module, int32) int32
//go:linkname Fn12491 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12491
func Fn12491(*base.Module, int32, int32, int32)
//go:linkname Fn12492 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12492
func Fn12492(*base.Module, int32, int32, int32)
//go:linkname Fn12614 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12614
func Fn12614(*base.Module, int32) int32
//go:linkname Fn12615 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12615
func Fn12615(*base.Module, int32)
//go:linkname Fn12623 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12623
func Fn12623(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12636 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12636
func Fn12636(*base.Module, int32, int32) int32
//go:linkname Fn12639 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn12639
func Fn12639(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12661
func Fn12661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12681 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23.Fn12681
func Fn12681(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12697 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12697
func Fn12697(*base.Module, int32, int32) int32
//go:linkname Fn12698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12698
func Fn12698(*base.Module, int32, int32) int32
//go:linkname Fn12700 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12700
func Fn12700(*base.Module, int32) int32
//go:linkname Fn12701 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12701
func Fn12701(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn12731 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn12731
func Fn12731(*base.Module, int32, int32) int32
//go:linkname Fn12738 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn12738
func Fn12738(*base.Module, int32, int64, int64, int64, int64, int32)
