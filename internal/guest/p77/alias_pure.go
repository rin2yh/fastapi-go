//go:build !arm64 && !amd64

package p77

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
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn121
func Fn121(*base.Module, int32, int32, int32) int32
//go:linkname Fn144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn144
func Fn144(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn239 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn239
func Fn239(*base.Module, int32) int32
//go:linkname Fn264 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn264
func Fn264(*base.Module, int32) int32
//go:linkname Fn266 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn266
func Fn266(*base.Module, int32) int32
//go:linkname Fn271 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn271
func Fn271(*base.Module, int32) int32
//go:linkname Fn277 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn277
func Fn277(*base.Module, int32) int32
//go:linkname Fn278 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn278
func Fn278(*base.Module, int32) int32
//go:linkname Fn370 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn370
func Fn370(*base.Module, int32) int32
//go:linkname Fn441 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn441
func Fn441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn566
func Fn566(*base.Module, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn574
func Fn574(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn867
func Fn867(*base.Module, int32, int32, int32) int32
//go:linkname Fn869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn869
func Fn869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn874
func Fn874(*base.Module, int32, int32, int32) int32
//go:linkname Fn925 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn925
func Fn925(*base.Module, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1133 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1133
func Fn1133(*base.Module, int32, int32) int32
//go:linkname Fn1146 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn1146
func Fn1146(*base.Module, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1402 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1402
func Fn1402(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1540 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn1540
func Fn1540(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1544 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn1544
func Fn1544(*base.Module, int32, int32, int32) int32
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1690
func Fn1690(*base.Module, int64) int32
//go:linkname Fn1695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1695
func Fn1695(*base.Module, int32, int32) float64
//go:linkname Fn1709 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn1709
func Fn1709(*base.Module, int32, int32) int32
//go:linkname Fn1712 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1712
func Fn1712(*base.Module, int32, int32) int32
//go:linkname Fn1713 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn1713
func Fn1713(*base.Module, int32, int32) int32
//go:linkname Fn1743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn1743
func Fn1743(*base.Module, int32, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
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
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1831 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1831
func Fn1831(*base.Module, int32, int32) int32
//go:linkname Fn1844 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1844
func Fn1844(*base.Module, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1894 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1894
func Fn1894(*base.Module, int32) int32
//go:linkname Fn1902 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn1902
func Fn1902(*base.Module, int32, int32, int32) int32
//go:linkname Fn2101 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn2101
func Fn2101(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2106
func Fn2106(*base.Module, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2147
func Fn2147(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2153 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2154 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2154
func Fn2154(*base.Module, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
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
//go:linkname Fn2216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn2216
func Fn2216(*base.Module, int32)
//go:linkname Fn2217 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn2217
func Fn2217(*base.Module, int32, int32, int32)
//go:linkname Fn2252 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn2252
func Fn2252(*base.Module, int32, int32)
//go:linkname Fn2253 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2253
func Fn2253(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2254 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn2254
func Fn2254(*base.Module, int32, int32)
//go:linkname Fn2259 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2259
func Fn2259(*base.Module, int32, int32, int32)
//go:linkname Fn2260 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn2260
func Fn2260(*base.Module, int32, int32)
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn2277
func Fn2277(*base.Module, int32, int32)
//go:linkname Fn2305 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn2305
func Fn2305(*base.Module, int32, int32, int32)
//go:linkname Fn2361 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2368 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2368
func Fn2368(*base.Module, int32) int32
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2470 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2617
func Fn2617(*base.Module, int32, int32) int32
//go:linkname Fn2621 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn2621
func Fn2621(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn2632
func Fn2632(*base.Module, int32, int32, int32) int32
//go:linkname Fn2667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25.Fn2667
func Fn2667(*base.Module, int32, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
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
//go:linkname Fn3056 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3112 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3112
func Fn3112(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3115
func Fn3115(*base.Module, int32) int32
//go:linkname Fn3123 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3123
func Fn3123(*base.Module, int32, int32, int32) int32
//go:linkname Fn3132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn3132
func Fn3132(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn3163
func Fn3163(*base.Module, int32, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3442
func Fn3442(*base.Module, int32, int32) int32
//go:linkname Fn3446 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3446
func Fn3446(*base.Module, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3784 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3784
func Fn3784(*base.Module, int32, int32) int32
//go:linkname Fn4009 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn4009
func Fn4009(*base.Module, int32)
//go:linkname Fn4100 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4100
func Fn4100(*base.Module, int32, int32)
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4108 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4109 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4109
func Fn4109(*base.Module, int32)
//go:linkname Fn4110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32) int32
//go:linkname Fn4111 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4111
func Fn4111(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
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
//go:linkname Fn4135 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4135
func Fn4135(*base.Module, int32, int32, int32) int32
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn4157
func Fn4157(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4215
func Fn4215(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4225 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4225
func Fn4225(*base.Module, int32) int32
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
//go:linkname Fn4361 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4361
func Fn4361(*base.Module) int32
//go:linkname Fn4371 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn4371
func Fn4371(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4423 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn4423
func Fn4423(*base.Module, int32, int32, int32) int32
//go:linkname Fn4453 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn4453
func Fn4453(*base.Module, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4710 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p2.Fn4710
func Fn4710(*base.Module) int32
//go:linkname Fn4712 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4712
func Fn4712(*base.Module) int32
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4735 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn4735
func Fn4735(*base.Module, int32) int32
//go:linkname Fn4738 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4760 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4760
func Fn4760(*base.Module, int32)
//go:linkname Fn4763 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4763
func Fn4763(*base.Module, int32, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4780 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn4780
func Fn4780(*base.Module, int32, int32) int32
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4791 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4791
func Fn4791(*base.Module, int32)
//go:linkname Fn4796 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4796
func Fn4796(*base.Module) int32
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn4806
func Fn4806(*base.Module, int32) int32
//go:linkname Fn4848 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4848
func Fn4848(*base.Module, int32)
//go:linkname Fn4870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4870
func Fn4870(*base.Module, int64) int64
//go:linkname Fn4998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn4998
func Fn4998(*base.Module, int32, int32) int32
//go:linkname Fn5004 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn5004
func Fn5004(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn5115
func Fn5115(*base.Module) int32
//go:linkname Fn5123 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5123
func Fn5123(*base.Module, int32, int64, int32) int32
//go:linkname Fn5125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn5136
func Fn5136(*base.Module, int32) int32
//go:linkname Fn5298 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn5298
func Fn5298(*base.Module, int32) int32
//go:linkname Fn5643 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p13.Fn5643
func Fn5643(*base.Module, int32, int32) int32
//go:linkname Fn5942 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn5942
func Fn5942(*base.Module, int32, int32, float64, int32) float64
//go:linkname Fn6206 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn6206
func Fn6206(*base.Module, int32, int32, int32) int32
//go:linkname Fn6519 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn6519
func Fn6519(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6812 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn6812
func Fn6812(*base.Module, int32, int32) int32
//go:linkname Fn6923 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn6923
func Fn6923(*base.Module) int32
//go:linkname Fn6964 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn6964
func Fn6964(*base.Module, int32, int32) int32
//go:linkname Fn6965 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6965
func Fn6965(*base.Module, int32, int32, int32) int32
//go:linkname Fn7260 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn7260
func Fn7260(*base.Module, int32, int32) int64
//go:linkname Fn7386 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn7386
func Fn7386(*base.Module, int32, int32, int32) int32
//go:linkname Fn7388 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn7388
func Fn7388(*base.Module, int32, int64, int32) int64
//go:linkname Fn7389 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn7389
func Fn7389(*base.Module, int32, int32, int32) int32
//go:linkname Fn8094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn8094
func Fn8094(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8098 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8098
func Fn8098(*base.Module, int32, int32, int32) int32
//go:linkname Fn8243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8243
func Fn8243(*base.Module, int32, int32, int32) int32
//go:linkname Fn8251 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn8251
func Fn8251(*base.Module, int32) int32
//go:linkname Fn8252 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn8252
func Fn8252(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8427 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn8427
func Fn8427(*base.Module, int32) int32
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
//go:linkname Fn8599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8599
func Fn8599(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8609 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn8609
func Fn8609(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8611
func Fn8611(*base.Module, int32, int32, int32)
//go:linkname Fn8616 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8616
func Fn8616(*base.Module, int32)
//go:linkname Fn8624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8624
func Fn8624(*base.Module, int32)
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
//go:linkname Fn8678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8678
func Fn8678(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8802 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8802
func Fn8802(*base.Module, int32, int32)
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8816 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8816
func Fn8816(*base.Module, int32)
//go:linkname Fn8848 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn8848
func Fn8848(*base.Module, int32, int32)
//go:linkname Fn9132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn9132
func Fn9132(*base.Module, int32, int32) int32
//go:linkname Fn9154 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn9154
func Fn9154(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9185
func Fn9185(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9216
func Fn9216(*base.Module, int32, int32, int32) int32
//go:linkname Fn9433 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn9433
func Fn9433(*base.Module, int32, int32, int32)
//go:linkname Fn9706 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9706
func Fn9706(*base.Module, int32, int32)
//go:linkname Fn9752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9752
func Fn9752(*base.Module, int32)
//go:linkname Fn9804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9804
func Fn9804(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn9805
func Fn9805(*base.Module, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10211 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn10211
func Fn10211(*base.Module, int32, int32, int32) int32
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn11158
func Fn11158(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11177 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn11177
func Fn11177(*base.Module, int32, int32, int32)
//go:linkname Fn11178 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn11178
func Fn11178(*base.Module, int32, int32, int32)
//go:linkname Fn11185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn11185
func Fn11185(*base.Module, int32, int32) int32
//go:linkname Fn11390 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn11390
func Fn11390(*base.Module, int32) int32
//go:linkname Fn11391 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11391
func Fn11391(*base.Module, int32)
//go:linkname Fn11401 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn11401
func Fn11401(*base.Module, int32)
//go:linkname Fn11402 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn11402
func Fn11402(*base.Module, int32)
//go:linkname Fn11403 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn11403
func Fn11403(*base.Module) int32
//go:linkname Fn11404 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn11404
func Fn11404(*base.Module, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn11405
func Fn11405(*base.Module, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11525 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11525
func Fn11525(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11551 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11551
func Fn11551(*base.Module, int32)
//go:linkname Fn11568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn11568
func Fn11568(*base.Module, int32) int32
//go:linkname Fn11569 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn11569
func Fn11569(*base.Module, int32) int32
//go:linkname Fn11583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn11583
func Fn11583(*base.Module, int32)
//go:linkname Fn11628 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn11628
func Fn11628(*base.Module, int32, int32)
//go:linkname Fn11719 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn11719
func Fn11719(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23.Fn11721
func Fn11721(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn11723
func Fn11723(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11903 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p10.Fn11903
func Fn11903(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12286 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn12286
func Fn12286(*base.Module, int32, int32)
//go:linkname Fn12287 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p34.Fn12287
func Fn12287(*base.Module, int32, int32)
//go:linkname Fn12305 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn12305
func Fn12305(*base.Module, int32, int32)
//go:linkname Fn12324 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12342
func Fn12342(*base.Module, int32, int64, int32) int32
//go:linkname Fn12386 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12386
func Fn12386(*base.Module, int32, int32) int32
//go:linkname Fn12405 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12405
func Fn12405(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p11.Fn12408
func Fn12408(*base.Module)
//go:linkname Fn12444 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12444
func Fn12444(*base.Module, int32) int32
//go:linkname Fn12477 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12477
func Fn12477(*base.Module, int32) int32
//go:linkname Fn12478 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12478
func Fn12478(*base.Module, int32, int32) int32
//go:linkname Fn12488 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12488
func Fn12488(*base.Module) int32
//go:linkname Fn12583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12583
func Fn12583(*base.Module, float64, int32) float64
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12661
func Fn12661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12663 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12663
func Fn12663(*base.Module, int32, int32, int32) int32
//go:linkname Fn12665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12665
func Fn12665(*base.Module, int32, int64)
//go:linkname Fn12667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn12667
func Fn12667(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12687 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12687
func Fn12687(*base.Module, int32, int32, int32) int32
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
