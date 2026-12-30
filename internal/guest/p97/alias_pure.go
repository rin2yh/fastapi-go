//go:build !arm64 && !amd64

package p97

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
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn123 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn123
func Fn123(*base.Module, int32) int32
//go:linkname Fn140 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn140
func Fn140(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn213 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn213
func Fn213(*base.Module, int32) int32
//go:linkname Fn219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn219
func Fn219(*base.Module, int32) int32
//go:linkname Fn233 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn233
func Fn233(*base.Module, int32) int32
//go:linkname Fn289 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn289
func Fn289(*base.Module, int32) int32
//go:linkname Fn308 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn308
func Fn308(*base.Module, int32)
//go:linkname Fn309 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn309
func Fn309(*base.Module, int32)
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn559
func Fn559(*base.Module, int32) int32
//go:linkname Fn565 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn565
func Fn565(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn756 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn756
func Fn756(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn874
func Fn874(*base.Module, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn882 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn882
func Fn882(*base.Module, int32, int32) int32
//go:linkname Fn1100 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1100
func Fn1100(*base.Module, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1576 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn1576
func Fn1576(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1650
func Fn1650(*base.Module, int64) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1665
func Fn1665(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1671 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1671
func Fn1671(*base.Module, int32) int64
//go:linkname Fn1673 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1673
func Fn1673(*base.Module, int32, int32) int64
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn1789
func Fn1789(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1790 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn1790
func Fn1790(*base.Module, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn1815
func Fn1815(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1821 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1821
func Fn1821(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1844 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1844
func Fn1844(*base.Module, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1904 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn1904
func Fn1904(*base.Module, int32, int32, int32) int32
//go:linkname Fn1907 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn1907
func Fn1907(*base.Module, int32)
//go:linkname Fn2009 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn2009
func Fn2009(*base.Module, int32, int32, int32) int32
//go:linkname Fn2068 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2068
func Fn2068(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2106
func Fn2106(*base.Module, int32) int32
//go:linkname Fn2138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn2138
func Fn2138(*base.Module, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn2151
func Fn2151(*base.Module, int32, int32, int32) int32
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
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
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2264 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn2264
func Fn2264(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2274 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn2274
func Fn2274(*base.Module, int32, int32) int32
//go:linkname Fn2275 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn2275
func Fn2275(*base.Module, int32, int32)
//go:linkname Fn2276 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn2276
func Fn2276(*base.Module, int32, int32)
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn2277
func Fn2277(*base.Module, int32, int32)
//go:linkname Fn2297 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn2297
func Fn2297(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2339
func Fn2339(*base.Module, int32, int32) int32
//go:linkname Fn2359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2359
func Fn2359(*base.Module, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2366 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2366
func Fn2366(*base.Module, int32) int32
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2539 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2539
func Fn2539(*base.Module, int32) int32
//go:linkname Fn2540 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2540
func Fn2540(*base.Module, int32, int32, int32)
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2628 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2628
func Fn2628(*base.Module, int32, int32) int32
//go:linkname Fn2752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn2752
func Fn2752(*base.Module, int32, int32) int32
//go:linkname Fn2786 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn2786
func Fn2786(*base.Module, int32, int32) int32
//go:linkname Fn2885 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn2885
func Fn2885(*base.Module, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2995 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn2995
func Fn2995(*base.Module, int32) int32
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2997 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn2997
func Fn2997(*base.Module, int32)
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3006 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn3006
func Fn3006(*base.Module, int32, int32, int32) int32
//go:linkname Fn3009 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3009
func Fn3009(*base.Module, int32, int32, int32) int32
//go:linkname Fn3010 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3010
func Fn3010(*base.Module, int32, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3012 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3012
func Fn3012(*base.Module, int32) int32
//go:linkname Fn3014 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3014
func Fn3014(*base.Module, int32) int32
//go:linkname Fn3019 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3019
func Fn3019(*base.Module, int32) int32
//go:linkname Fn3029 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn3029
func Fn3029(*base.Module, int32, int32) int32
//go:linkname Fn3033 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3033
func Fn3033(*base.Module, int32) int32
//go:linkname Fn3034 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3034
func Fn3034(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3044 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3044
func Fn3044(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3072 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3072
func Fn3072(*base.Module, int32, int32, int32) int32
//go:linkname Fn3078 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn3078
func Fn3078(*base.Module, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn3161
func Fn3161(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn3163
func Fn3163(*base.Module, int32, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3169 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn3169
func Fn3169(*base.Module, int32, int32) int32
//go:linkname Fn3415 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3489 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3489
func Fn3489(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3769 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3769
func Fn3769(*base.Module, int32) int32
//go:linkname Fn3771 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3771
func Fn3771(*base.Module, int32) int32
//go:linkname Fn3792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn3792
func Fn3792(*base.Module, int32) int32
//go:linkname Fn3797 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn3797
func Fn3797(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn3799
func Fn3799(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3824 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn3824
func Fn3824(*base.Module, int32, int32) int32
//go:linkname Fn3825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn3825
func Fn3825(*base.Module, int32, int32) int32
//go:linkname Fn3828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn4059 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn4059
func Fn4059(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4074 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn4074
func Fn4074(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4149 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn4149
func Fn4149(*base.Module, int32, int32, int32) int32
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn4161
func Fn4161(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4215
func Fn4215(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4219
func Fn4219(*base.Module, int32)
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
//go:linkname Fn4463 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4463
func Fn4463(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4467 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn4467
func Fn4467(*base.Module, int32)
//go:linkname Fn4488 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn4488
func Fn4488(*base.Module, int32) int32
//go:linkname Fn4511 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn4511
func Fn4511(*base.Module, int32, int32) int32
//go:linkname Fn4512 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4512
func Fn4512(*base.Module, int32, int32, int32) int32
//go:linkname Fn4513 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn4513
func Fn4513(*base.Module, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4604 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4604
func Fn4604(*base.Module, int32, int32, int32) int32
//go:linkname Fn4611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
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
//go:linkname Fn4718 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4718
func Fn4718(*base.Module, int32, int32, int32)
//go:linkname Fn4719 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4719
func Fn4719(*base.Module, int32, int32)
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4733 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4733
func Fn4733(*base.Module, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4762 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn4762
func Fn4762(*base.Module, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4770 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4770
func Fn4770(*base.Module, int32) int32
//go:linkname Fn4771 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4771
func Fn4771(*base.Module, int32) int32
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4782 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4782
func Fn4782(*base.Module, int32, int32) int32
//go:linkname Fn4784 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4784
func Fn4784(*base.Module) int32
//go:linkname Fn4786 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4786
func Fn4786(*base.Module, int32) int32
//go:linkname Fn4797 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4797
func Fn4797(*base.Module, int32) int32
//go:linkname Fn4803 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4803
func Fn4803(*base.Module, int32)
//go:linkname Fn4804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4804
func Fn4804(*base.Module, int32)
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn4806
func Fn4806(*base.Module, int32) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4819 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn4819
func Fn4819(*base.Module) int32
//go:linkname Fn4821 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4821
func Fn4821(*base.Module, int32)
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn5017 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5174 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn5174
func Fn5174(*base.Module, int32, int32)
//go:linkname Fn5194 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn5194
func Fn5194(*base.Module, int32, int32) float64
//go:linkname Fn5196 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn5196
func Fn5196(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5202 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p31.Fn5202
func Fn5202(*base.Module, int32, int32) float64
//go:linkname Fn5359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5359
func Fn5359(*base.Module, int32, int32, int64) int32
//go:linkname Fn5492 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn5492
func Fn5492(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5495 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn5495
func Fn5495(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5540 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn5540
func Fn5540(*base.Module, int32, int32, int32) int32
//go:linkname Fn5549 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn5549
func Fn5549(*base.Module, int32, int32, int32) int32
//go:linkname Fn5785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5785
func Fn5785(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5912 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn5912
func Fn5912(*base.Module, int32, int32) int32
//go:linkname Fn5922 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn5922
func Fn5922(*base.Module, int32, int32) int32
//go:linkname Fn6399 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn6399
func Fn6399(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn6529 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn6529
func Fn6529(*base.Module, int32, int32, int32) int32
//go:linkname Fn6584 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p17.Fn6584
func Fn6584(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn6804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn6804
func Fn6804(*base.Module, int32) int32
//go:linkname Fn6805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn6805
func Fn6805(*base.Module, int32) int32
//go:linkname Fn6812 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn6812
func Fn6812(*base.Module, int32, int32) int32
//go:linkname Fn6888 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn6888
func Fn6888(*base.Module, int32, int32, int32, int32, int32, int64, int32) int32
//go:linkname Fn6924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn7260 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn7260
func Fn7260(*base.Module, int32, int32) int64
//go:linkname Fn7358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn7358
func Fn7358(*base.Module, int32, int32) int32
//go:linkname Fn7362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn7362
func Fn7362(*base.Module, int32, int32) int32
//go:linkname Fn7389 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn7389
func Fn7389(*base.Module, int32, int32, int32) int32
//go:linkname Fn7460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn7460
func Fn7460(*base.Module, int32, int32) int32
//go:linkname Fn7728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn7728
func Fn7728(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8243
func Fn8243(*base.Module, int32, int32, int32) int32
//go:linkname Fn8338 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8338
func Fn8338(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn8609 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn8609
func Fn8609(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8694 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn8694
func Fn8694(*base.Module, int32, int32, int32) int32
//go:linkname Fn8695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn8695
func Fn8695(*base.Module, int32, int32) int32
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8840 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn8840
func Fn8840(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8859
func Fn8859(*base.Module, int32)
//go:linkname Fn9011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9011
func Fn9011(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9023 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9023
func Fn9023(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9156 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9156
func Fn9156(*base.Module, int32, int32) int32
//go:linkname Fn9357 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn9357
func Fn9357(*base.Module, int32)
//go:linkname Fn9358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9358
func Fn9358(*base.Module, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9641
func Fn9641(*base.Module, int32, int32)
//go:linkname Fn9642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p58.Fn9642
func Fn9642(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9645
func Fn9645(*base.Module, int32)
//go:linkname Fn9706 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9706
func Fn9706(*base.Module, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10343 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn10343
func Fn10343(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn10396
func Fn10396(*base.Module, int32, int32)
//go:linkname Fn10417 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn10417
func Fn10417(*base.Module, int32, int32, int32)
//go:linkname Fn10425 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn10425
func Fn10425(*base.Module, int32, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn10570
func Fn10570(*base.Module, int32, int32, int32)
//go:linkname Fn10595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn10595
func Fn10595(*base.Module, int32, int32, int32)
//go:linkname Fn10597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10597
func Fn10597(*base.Module, int32, int32, int32) int32
//go:linkname Fn10909 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn10909
func Fn10909(*base.Module, int32, int32, int32)
//go:linkname Fn10973 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn10973
func Fn10973(*base.Module, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11299 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn11299
func Fn11299(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn11346
func Fn11346(*base.Module, int32)
//go:linkname Fn11347 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn11347
func Fn11347(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11412 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11451 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn11451
func Fn11451(*base.Module, int32, int32, int32)
//go:linkname Fn11721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23.Fn11721
func Fn11721(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12348 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12348
func Fn12348(*base.Module, int32, int32) int32
//go:linkname Fn12388 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12388
func Fn12388(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12399 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12399
func Fn12399(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12405 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12405
func Fn12405(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12435 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12435
func Fn12435(*base.Module, int32, int32, int32) int32
//go:linkname Fn12498 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p12.Fn12498
func Fn12498(*base.Module, int32, int32) int32
//go:linkname Fn12506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn12506
func Fn12506(*base.Module, int32) int32
//go:linkname Fn12579 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12579
func Fn12579(*base.Module, float64, float64, float64) float64
//go:linkname Fn12614 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12614
func Fn12614(*base.Module, int32) int32
//go:linkname Fn12615 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12615
func Fn12615(*base.Module, int32)
//go:linkname Fn12620 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12620
func Fn12620(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12636 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12636
func Fn12636(*base.Module, int32, int32) int32
//go:linkname Fn12637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12637
func Fn12637(*base.Module, int32, int32) int32
//go:linkname Fn12646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12681 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23.Fn12681
func Fn12681(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12711 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12711
func Fn12711(*base.Module, int32, int32, int32, int32, int32) int32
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
