//go:build !arm64 && !amd64

package p95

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
//go:linkname Fn79 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn79
func Fn79(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn130 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn130
func Fn130(*base.Module, int32, int32) int32
//go:linkname Fn132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn132
func Fn132(*base.Module, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn244
func Fn244(*base.Module, int32) int32
//go:linkname Fn245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn245
func Fn245(*base.Module, int32) int32
//go:linkname Fn269 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn269
func Fn269(*base.Module, int32) int32
//go:linkname Fn436 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn436
func Fn436(*base.Module, int32) int32
//go:linkname Fn451 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn451
func Fn451(*base.Module, int32, int32) int32
//go:linkname Fn460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn460
func Fn460(*base.Module) int32
//go:linkname Fn461 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn461
func Fn461(*base.Module, int32)
//go:linkname Fn485 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn485
func Fn485(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn492 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn492
func Fn492(*base.Module, int32, int32, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn508 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn508
func Fn508(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn518 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn518
func Fn518(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn532 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn532
func Fn532(*base.Module, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn589 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn589
func Fn589(*base.Module, int32, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn746 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn746
func Fn746(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn767 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn767
func Fn767(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn780 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn780
func Fn780(*base.Module, int32, int32) int32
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
//go:linkname Fn875 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn921 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn921
func Fn921(*base.Module, int32) int32
//go:linkname Fn926 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn926
func Fn926(*base.Module, int32, int32) int32
//go:linkname Fn1098 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1098
func Fn1098(*base.Module, int32) int32
//go:linkname Fn1100 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1100
func Fn1100(*base.Module, int32, int32) int32
//go:linkname Fn1104 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1104
func Fn1104(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn1336
func Fn1336(*base.Module, float64) int32
//go:linkname Fn1401 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn1401
func Fn1401(*base.Module, int32) int32
//go:linkname Fn1550 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1550
func Fn1550(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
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
//go:linkname Fn1669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1695
func Fn1695(*base.Module, int32, int32) float64
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1839 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1839
func Fn1839(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1996
func Fn1996(*base.Module, int32, int32) int32
//go:linkname Fn2004 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn2004
func Fn2004(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2005 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn2005
func Fn2005(*base.Module, int32, int32, int32) int32
//go:linkname Fn2025 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn2025
func Fn2025(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2068 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2068
func Fn2068(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2146 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2146
func Fn2146(*base.Module, int32, int32) int32
//go:linkname Fn2151 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn2151
func Fn2151(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn2184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn2216
func Fn2216(*base.Module, int32)
//go:linkname Fn2217 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn2217
func Fn2217(*base.Module, int32, int32, int32)
//go:linkname Fn2345 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn2345
func Fn2345(*base.Module, int32) int32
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
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2436 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn2436
func Fn2436(*base.Module, int32, int32, int32) int32
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2461 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2466 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn2466
func Fn2466(*base.Module, int32, int32) int32
//go:linkname Fn2469 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2476 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn2476
func Fn2476(*base.Module, int32, int32) int32
//go:linkname Fn2477 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn2477
func Fn2477(*base.Module, int32, int32) int32
//go:linkname Fn2478 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2478
func Fn2478(*base.Module, int32, int32) int32
//go:linkname Fn2540 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2540
func Fn2540(*base.Module, int32, int32, int32)
//go:linkname Fn2574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2617
func Fn2617(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2628 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2628
func Fn2628(*base.Module, int32, int32) int32
//go:linkname Fn2632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn2632
func Fn2632(*base.Module, int32, int32, int32) int32
//go:linkname Fn2720 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2720
func Fn2720(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3080 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3080
func Fn3080(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3081 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn3081
func Fn3081(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn3093
func Fn3093(*base.Module, int32, int32, int32) int32
//go:linkname Fn3094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3094
func Fn3094(*base.Module, int32) int32
//go:linkname Fn3105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn3105
func Fn3105(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3353 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn3353
func Fn3353(*base.Module, int32, int32, int32) int32
//go:linkname Fn3363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3363
func Fn3363(*base.Module, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3488 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3488
func Fn3488(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn4048 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4048
func Fn4048(*base.Module, int32) int32
//go:linkname Fn4049 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn4049
func Fn4049(*base.Module, int32) int32
//go:linkname Fn4054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn4054
func Fn4054(*base.Module, int32) int32
//go:linkname Fn4101 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn4101
func Fn4101(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn4120 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn4120
func Fn4120(*base.Module, int32, int32, int32)
//go:linkname Fn4122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4133 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4149 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn4149
func Fn4149(*base.Module, int32, int32, int32) int32
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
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
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn4267
func Fn4267(*base.Module, int32, int32, int32)
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4277 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4277
func Fn4277(*base.Module, int32) int32
//go:linkname Fn4353 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn4353
func Fn4353(*base.Module, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p26.Fn4510
func Fn4510(*base.Module, int32, int32) int32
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
//go:linkname Fn4673 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn4673
func Fn4673(*base.Module, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn4675
func Fn4675(*base.Module, int32)
//go:linkname Fn4688 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4688
func Fn4688(*base.Module, int32)
//go:linkname Fn4694 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn4694
func Fn4694(*base.Module, int32, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4703 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4703
func Fn4703(*base.Module, int32, int32) int32
//go:linkname Fn4711 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4711
func Fn4711(*base.Module) int32
//go:linkname Fn4715 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn4715
func Fn4715(*base.Module, int32) int32
//go:linkname Fn4716 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4716
func Fn4716(*base.Module, int32) int32
//go:linkname Fn4718 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4718
func Fn4718(*base.Module, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4789
func Fn4789(*base.Module, int32) int32
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4819 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn4819
func Fn4819(*base.Module) int32
//go:linkname Fn4821 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4821
func Fn4821(*base.Module, int32)
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn4850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn4850
func Fn4850(*base.Module, int32, int32) int32
//go:linkname Fn4864 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4864
func Fn4864(*base.Module, int64) int32
//go:linkname Fn4887 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4887
func Fn4887(*base.Module, int32, int32)
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn5115
func Fn5115(*base.Module) int32
//go:linkname Fn5199 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn5199
func Fn5199(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5618
func Fn5618(*base.Module, int32, int32, int32) int32
//go:linkname Fn5677 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn5677
func Fn5677(*base.Module, int32, int32, int32) int32
//go:linkname Fn5695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5695
func Fn5695(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5793 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn5793
func Fn5793(*base.Module, int32, int32) int32
//go:linkname Fn6580 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn6580
func Fn6580(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn6924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn6953 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6954 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn6954
func Fn6954(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn7645
func Fn7645(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7666 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn7666
func Fn7666(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn7670
func Fn7670(*base.Module, int32, int32) int32
//go:linkname Fn8134 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn8134
func Fn8134(*base.Module, int32, int32)
//go:linkname Fn8143 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25.Fn8143
func Fn8143(*base.Module, int32, int32)
//go:linkname Fn8170 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn8170
func Fn8170(*base.Module, int32, int32)
//go:linkname Fn8190 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8190
func Fn8190(*base.Module, int32, int32, int32, int32, int64, int32)
//go:linkname Fn8203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p32.Fn8203
func Fn8203(*base.Module, int32, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8243
func Fn8243(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8816 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8816
func Fn8816(*base.Module, int32)
//go:linkname Fn8835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn8835
func Fn8835(*base.Module, int32, int32)
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9276 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn9276
func Fn9276(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9752
func Fn9752(*base.Module, int32)
//go:linkname Fn9795 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn9795
func Fn9795(*base.Module, int32)
//go:linkname Fn9796 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn9796
func Fn9796(*base.Module, int32)
//go:linkname Fn10190 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn10190
func Fn10190(*base.Module, int32, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10581 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn10581
func Fn10581(*base.Module, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn11364
func Fn11364(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11368 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn11368
func Fn11368(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11390 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn11390
func Fn11390(*base.Module, int32) int32
//go:linkname Fn11404 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn11404
func Fn11404(*base.Module, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11434 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11434
func Fn11434(*base.Module, int32)
//go:linkname Fn11505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11505
func Fn11505(*base.Module, int32, int32)
//go:linkname Fn11533 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn11533
func Fn11533(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11534 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p24.Fn11534
func Fn11534(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn11635
func Fn11635(*base.Module, int32)
//go:linkname Fn11676 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn11676
func Fn11676(*base.Module, int32)
//go:linkname Fn11706 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn11706
func Fn11706(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12315 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12315
func Fn12315(*base.Module, int32)
//go:linkname Fn12324 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12363
func Fn12363(*base.Module, int32, int32, int32, int64, int64, int32) int32
//go:linkname Fn12440 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn12440
func Fn12440(*base.Module)
//go:linkname Fn12460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn12460
func Fn12460(*base.Module)
//go:linkname Fn12462 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12462
func Fn12462(*base.Module, int32)
//go:linkname Fn12477 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12477
func Fn12477(*base.Module, int32) int32
//go:linkname Fn12478 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12478
func Fn12478(*base.Module, int32, int32) int32
//go:linkname Fn12480 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12480
func Fn12480(*base.Module, int32) int32
//go:linkname Fn12488 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12488
func Fn12488(*base.Module) int32
//go:linkname Fn12492 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12492
func Fn12492(*base.Module, int32, int32, int32)
//go:linkname Fn12583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12583
func Fn12583(*base.Module, float64, int32) float64
//go:linkname Fn12620 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12620
func Fn12620(*base.Module, int32) int32
//go:linkname Fn12634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12637
func Fn12637(*base.Module, int32, int32) int32
//go:linkname Fn12646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12661
func Fn12661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12680
func Fn12680(*base.Module, int32, int32) int32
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
//go:linkname Fn12728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
//go:linkname Fn12736 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12736
func Fn12736(*base.Module, int32, int64, int64, int64, int64)
//go:linkname Fn12739 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12739
func Fn12739(*base.Module, int32, int64, int64, int64, int64)
