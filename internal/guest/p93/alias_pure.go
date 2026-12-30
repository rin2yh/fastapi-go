//go:build !arm64 && !amd64

package p93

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
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn257 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn257
func Fn257(*base.Module, int32)
//go:linkname Fn258 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn258
func Fn258(*base.Module, int32) int32
//go:linkname Fn281 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn281
func Fn281(*base.Module, int32)
//go:linkname Fn343 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn343
func Fn343(*base.Module, int32) int32
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn559
func Fn559(*base.Module, int32) int32
//go:linkname Fn565 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn565
func Fn565(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn577 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn577
func Fn577(*base.Module, int32, int32) int32
//go:linkname Fn583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn583
func Fn583(*base.Module, int32, int32) int32
//go:linkname Fn589 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn589
func Fn589(*base.Module, int32, int32, int32) int32
//go:linkname Fn640 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn640
func Fn640(*base.Module, int32, int32) int32
//go:linkname Fn643 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn643
func Fn643(*base.Module, int32, int32) int32
//go:linkname Fn644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn644
func Fn644(*base.Module, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn851 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn851
func Fn851(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn974 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn974
func Fn974(*base.Module, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1322 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1322
func Fn1322(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1414 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn1414
func Fn1414(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1575
func Fn1575(*base.Module, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn1661
func Fn1661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1684 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1684
func Fn1684(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1695
func Fn1695(*base.Module, int32, int32) float64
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
//go:linkname Fn1804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1804
func Fn1804(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1813
func Fn1813(*base.Module, int32, int32, int32) int32
//go:linkname Fn1819 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn1819
func Fn1819(*base.Module, int32)
//go:linkname Fn1822 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1822
func Fn1822(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn1835
func Fn1835(*base.Module, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1895 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1895
func Fn1895(*base.Module, int32, int32) int32
//go:linkname Fn1996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1996
func Fn1996(*base.Module, int32, int32) int32
//go:linkname Fn2005 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn2005
func Fn2005(*base.Module, int32, int32, int32) int32
//go:linkname Fn2068 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2068
func Fn2068(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2106
func Fn2106(*base.Module, int32) int32
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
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
//go:linkname Fn2179 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn2179
func Fn2179(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2199 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2199
func Fn2199(*base.Module, int32)
//go:linkname Fn2303 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn2303
func Fn2303(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2305 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn2305
func Fn2305(*base.Module, int32, int32, int32)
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
//go:linkname Fn2367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2367
func Fn2367(*base.Module, int32) int32
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2469 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2568
func Fn2568(*base.Module, int32) int32
//go:linkname Fn2574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2618
func Fn2618(*base.Module, int32)
//go:linkname Fn2619 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2619
func Fn2619(*base.Module, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2628 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2628
func Fn2628(*base.Module, int32, int32) int32
//go:linkname Fn2642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn2642
func Fn2642(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25.Fn2667
func Fn2667(*base.Module, int32, int32, int32) int32
//go:linkname Fn2674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2674
func Fn2674(*base.Module, int32, int32, int32)
//go:linkname Fn2678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2678
func Fn2678(*base.Module, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3003 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3003
func Fn3003(*base.Module, int32, int32) int32
//go:linkname Fn3006 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn3006
func Fn3006(*base.Module, int32, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3012 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3012
func Fn3012(*base.Module, int32) int32
//go:linkname Fn3039 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3039
func Fn3039(*base.Module, int32) int32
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
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3082 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn3082
func Fn3082(*base.Module, int32, int32, int32) int32
//go:linkname Fn3094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3094
func Fn3094(*base.Module, int32) int32
//go:linkname Fn3105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn3105
func Fn3105(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3126 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn3126
func Fn3126(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn3132
func Fn3132(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3135 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn3135
func Fn3135(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3207 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p0.Fn3207
func Fn3207(*base.Module)
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn3325
func Fn3325(*base.Module, int32, int32) int32
//go:linkname Fn3326 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn3326
func Fn3326(*base.Module, int32) int32
//go:linkname Fn3363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3363
func Fn3363(*base.Module, int32, int32) int32
//go:linkname Fn3415 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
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
//go:linkname Fn4141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4141
func Fn4141(*base.Module, int32) int32
//go:linkname Fn4143 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4143
func Fn4143(*base.Module, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn4235 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn4235
func Fn4235(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn4336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn4336
func Fn4336(*base.Module, int32, int32, int32) int32
//go:linkname Fn4337 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4337
func Fn4337(*base.Module, int32, int32) int32
//go:linkname Fn4339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4339
func Fn4339(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4395 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4789
func Fn4789(*base.Module, int32) int32
//go:linkname Fn4796 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4796
func Fn4796(*base.Module) int32
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn4835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn4835
func Fn4835(*base.Module, int32, int32, int32) int32
//go:linkname Fn4836 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn4836
func Fn4836(*base.Module, int32, int32)
//go:linkname Fn5121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn5121
func Fn5121(*base.Module) int32
//go:linkname Fn5122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5122
func Fn5122(*base.Module, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn5197
func Fn5197(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn5220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5220
func Fn5220(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5222
func Fn5222(*base.Module) int32
//go:linkname Fn5693 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn5693
func Fn5693(*base.Module, int32, int32, int32) int32
//go:linkname Fn6308 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn6308
func Fn6308(*base.Module, int32, int32) int32
//go:linkname Fn6333 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn6333
func Fn6333(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn6812 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn6812
func Fn6812(*base.Module, int32, int32) int32
//go:linkname Fn6924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn6957 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn6957
func Fn6957(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6988 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn6988
func Fn6988(*base.Module, int32) int32
//go:linkname Fn7045 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn7045
func Fn7045(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7046 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn7046
func Fn7046(*base.Module, int32, int32, int32) int32
//go:linkname Fn7208 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn7208
func Fn7208(*base.Module, int32, int32, int32) int32
//go:linkname Fn7212 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn7212
func Fn7212(*base.Module, int32, int32, int32) int32
//go:linkname Fn7221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn7221
func Fn7221(*base.Module, int32, int32) int32
//go:linkname Fn7407 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn7407
func Fn7407(*base.Module, int32) int64
//go:linkname Fn7437 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn7437
func Fn7437(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8070 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn8070
func Fn8070(*base.Module) int64
//go:linkname Fn8134 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn8134
func Fn8134(*base.Module, int32, int32)
//go:linkname Fn8194 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn8194
func Fn8194(*base.Module, int32, int32, int32) int32
//go:linkname Fn8207 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn8207
func Fn8207(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn8568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8568
func Fn8568(*base.Module, int32, int32, int32)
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
//go:linkname Fn8609 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn8609
func Fn8609(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8611
func Fn8611(*base.Module, int32, int32, int32)
//go:linkname Fn8616 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8616
func Fn8616(*base.Module, int32)
//go:linkname Fn8618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8618
func Fn8618(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8632
func Fn8632(*base.Module)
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
//go:linkname Fn8694 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn8694
func Fn8694(*base.Module, int32, int32, int32) int32
//go:linkname Fn8695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn8695
func Fn8695(*base.Module, int32, int32) int32
//go:linkname Fn8720 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn8720
func Fn8720(*base.Module, int32, int32, int32) int32
//go:linkname Fn8793 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn8793
func Fn8793(*base.Module, int32, int32, int32)
//go:linkname Fn8801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8801
func Fn8801(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8816 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8816
func Fn8816(*base.Module, int32)
//go:linkname Fn8838 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn8838
func Fn8838(*base.Module, int32, int32, int32)
//go:linkname Fn8900 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn8900
func Fn8900(*base.Module, int32, int32) int32
//go:linkname Fn8999 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn8999
func Fn8999(*base.Module, int32, int32)
//go:linkname Fn9023 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9023
func Fn9023(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9052
func Fn9052(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9094
func Fn9094(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9121
func Fn9121(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn9132
func Fn9132(*base.Module, int32, int32) int32
//go:linkname Fn9139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p21.Fn9139
func Fn9139(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn9162
func Fn9162(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn9165
func Fn9165(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9200 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn9200
func Fn9200(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9216
func Fn9216(*base.Module, int32, int32, int32) int32
//go:linkname Fn9221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn9221
func Fn9221(*base.Module, int32, int32) int32
//go:linkname Fn9276 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn9276
func Fn9276(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9300 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn9300
func Fn9300(*base.Module, int32, int32) int32
//go:linkname Fn9351 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn9351
func Fn9351(*base.Module, int32, int32, int32)
//go:linkname Fn9364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn9364
func Fn9364(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9433 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn9433
func Fn9433(*base.Module, int32, int32, int32)
//go:linkname Fn9596 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p21.Fn9596
func Fn9596(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9606 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p21.Fn9606
func Fn9606(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9613 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p22.Fn9613
func Fn9613(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9666 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p22.Fn9666
func Fn9666(*base.Module, int32, int32)
//go:linkname Fn9732 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn9732
func Fn9732(*base.Module, int32, int32) int32
//go:linkname Fn9804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9804
func Fn9804(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn9805
func Fn9805(*base.Module, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn11072 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn11072
func Fn11072(*base.Module, int32, int32) int32
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn11158
func Fn11158(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11242 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn11242
func Fn11242(*base.Module, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11530 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn11530
func Fn11530(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11531 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn11531
func Fn11531(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11551 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11551
func Fn11551(*base.Module, int32)
//go:linkname Fn11558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn11558
func Fn11558(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11593 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11593
func Fn11593(*base.Module, int32)
//go:linkname Fn11629 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn11629
func Fn11629(*base.Module, int32, int32)
//go:linkname Fn11854 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn11854
func Fn11854(*base.Module, int32, int32) int32
//go:linkname Fn11984 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn11984
func Fn11984(*base.Module, int32, int32) int32
//go:linkname Fn12050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12050
func Fn12050(*base.Module, int32, int32)
//go:linkname Fn12187 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn12187
func Fn12187(*base.Module, int32, int32)
//go:linkname Fn12188 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn12188
func Fn12188(*base.Module, int32, int32)
//go:linkname Fn12284 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn12284
func Fn12284(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12311 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn12311
func Fn12311(*base.Module, int32, int32, int32) int32
//go:linkname Fn12315 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12315
func Fn12315(*base.Module, int32)
//go:linkname Fn12319 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12319
func Fn12319(*base.Module, int32, int32) int32
//go:linkname Fn12324 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12342
func Fn12342(*base.Module, int32, int64, int32) int32
//go:linkname Fn12344 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn12344
func Fn12344(*base.Module, int32) int32
//go:linkname Fn12380 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p28.Fn12380
func Fn12380(*base.Module)
//go:linkname Fn12438 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn12438
func Fn12438(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12440 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn12440
func Fn12440(*base.Module)
//go:linkname Fn12453 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12453
func Fn12453(*base.Module, int32) int32
//go:linkname Fn12460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn12460
func Fn12460(*base.Module)
//go:linkname Fn12468 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn12468
func Fn12468(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12536 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12536
func Fn12536(*base.Module, int32, int32) int32
//go:linkname Fn12583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12583
func Fn12583(*base.Module, float64, int32) float64
//go:linkname Fn12614 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12614
func Fn12614(*base.Module, int32) int32
//go:linkname Fn12615 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12615
func Fn12615(*base.Module, int32)
//go:linkname Fn12621 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12621
func Fn12621(*base.Module)
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12638 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12638
func Fn12638(*base.Module, int32, int32) int32
//go:linkname Fn12639 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn12639
func Fn12639(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12661
func Fn12661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12676 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12676
func Fn12676(*base.Module, int32, int32, int32) int32
//go:linkname Fn12677 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn12677
func Fn12677(*base.Module, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12681 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23.Fn12681
func Fn12681(*base.Module, int32, int32) int32
//go:linkname Fn12683 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12683
func Fn12683(*base.Module, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12710 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12710
func Fn12710(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn12728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
//go:linkname Fn12731 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn12731
func Fn12731(*base.Module, int32, int32) int32
