//go:build !arm64 && !amd64

package p95

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn63 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn63
func Fn63(*base.Module, int32) int32
//go:linkname Fn67 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn67
func Fn67(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn69 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn69
func Fn69(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn74
func Fn74(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn75
func Fn75(*base.Module, int32) int32
//go:linkname Fn78 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn78
func Fn78(*base.Module, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn94 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn94
func Fn94(*base.Module, int32)
//go:linkname Fn129 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn129
func Fn129(*base.Module, int32, int32) int32
//go:linkname Fn131 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn131
func Fn131(*base.Module, int32, int32) int32
//go:linkname Fn164 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn191 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn191
func Fn191(*base.Module, int32) int32
//go:linkname Fn243 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn243
func Fn243(*base.Module, int32) int32
//go:linkname Fn244 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn244
func Fn244(*base.Module, int32) int32
//go:linkname Fn268 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn268
func Fn268(*base.Module, int32) int32
//go:linkname Fn435 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn435
func Fn435(*base.Module, int32) int32
//go:linkname Fn450 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn450
func Fn450(*base.Module, int32, int32) int32
//go:linkname Fn459 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn459
func Fn459(*base.Module) int32
//go:linkname Fn460 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn460
func Fn460(*base.Module, int32)
//go:linkname Fn484 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn484
func Fn484(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn491 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn491
func Fn491(*base.Module, int32, int32, int32) int32
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn507
func Fn507(*base.Module, int32, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn517 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn517
func Fn517(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn523 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn523
func Fn523(*base.Module, int32, int32, int32) int32
//go:linkname Fn530 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn530
func Fn530(*base.Module, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn569 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn569
func Fn569(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn588 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn588
func Fn588(*base.Module, int32, int32, int32) int32
//go:linkname Fn742 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn742
func Fn742(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn745 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn745
func Fn745(*base.Module, int32, int32) int32
//go:linkname Fn758 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn758
func Fn758(*base.Module, int32) int32
//go:linkname Fn766 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn766
func Fn766(*base.Module, int32) int32
//go:linkname Fn778 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn778
func Fn778(*base.Module, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn849
func Fn849(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn858 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn858
func Fn858(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn874
func Fn874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn920
func Fn920(*base.Module, int32) int32
//go:linkname Fn925 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn925
func Fn925(*base.Module, int32, int32) int32
//go:linkname Fn1097 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1097
func Fn1097(*base.Module, int32) int32
//go:linkname Fn1099 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1099
func Fn1099(*base.Module, int32, int32) int32
//go:linkname Fn1103 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1103
func Fn1103(*base.Module, int32, int32)
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1335 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn1335
func Fn1335(*base.Module, float64) int32
//go:linkname Fn1400 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1400
func Fn1400(*base.Module, int32) int32
//go:linkname Fn1549 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1549
func Fn1549(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1668 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1668
func Fn1668(*base.Module, int64) int32
//go:linkname Fn1694 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1694
func Fn1694(*base.Module, int32, int32) float64
//go:linkname Fn1775 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1775
func Fn1775(*base.Module) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1800 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1800
func Fn1800(*base.Module, int32, int32) int32
//go:linkname Fn1838 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1838
func Fn1838(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn1995 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn1995
func Fn1995(*base.Module, int32, int32) int32
//go:linkname Fn2003 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn2003
func Fn2003(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2004 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn2004
func Fn2004(*base.Module, int32, int32, int32) int32
//go:linkname Fn2024 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn2024
func Fn2024(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2067 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2067
func Fn2067(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2145 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2145
func Fn2145(*base.Module, int32, int32) int32
//go:linkname Fn2150 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn2150
func Fn2150(*base.Module, int32, int32, int32) int32
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2161 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2161
func Fn2161(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2165
func Fn2165(*base.Module, int32, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2169 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn2169
func Fn2169(*base.Module, int32, int32, int32) int32
//go:linkname Fn2183 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2183
func Fn2183(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn2215
func Fn2215(*base.Module, int32)
//go:linkname Fn2216 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2216
func Fn2216(*base.Module, int32, int32, int32)
//go:linkname Fn2344 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn2344
func Fn2344(*base.Module, int32) int32
//go:linkname Fn2360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2360
func Fn2360(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2365
func Fn2365(*base.Module, int32) int32
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2435 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn2435
func Fn2435(*base.Module, int32, int32, int32) int32
//go:linkname Fn2441 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2441
func Fn2441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2459 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2459
func Fn2459(*base.Module, int32) int32
//go:linkname Fn2460 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2465 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn2465
func Fn2465(*base.Module, int32, int32) int32
//go:linkname Fn2468 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2468
func Fn2468(*base.Module, int32, int32) int32
//go:linkname Fn2475 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn2475
func Fn2475(*base.Module, int32, int32) int32
//go:linkname Fn2476 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn2476
func Fn2476(*base.Module, int32, int32) int32
//go:linkname Fn2477 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2477
func Fn2477(*base.Module, int32, int32) int32
//go:linkname Fn2539 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2539
func Fn2539(*base.Module, int32, int32, int32)
//go:linkname Fn2573 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2573
func Fn2573(*base.Module, int32, int32) int32
//go:linkname Fn2607 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2607
func Fn2607(*base.Module, int32) int32
//go:linkname Fn2616 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2616
func Fn2616(*base.Module, int32, int32) int32
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2631 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn2631
func Fn2631(*base.Module, int32, int32, int32) int32
//go:linkname Fn2719 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2719
func Fn2719(*base.Module, int32, int32, int32) int32
//go:linkname Fn2993 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2993
func Fn2993(*base.Module, int32)
//go:linkname Fn2997 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2997
func Fn2997(*base.Module, int32)
//go:linkname Fn3010 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3010
func Fn3010(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3064
func Fn3064(*base.Module, int32, int32, int32) int32
//go:linkname Fn3078 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3078
func Fn3078(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3080 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3080
func Fn3080(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3092 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn3092
func Fn3092(*base.Module, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3093
func Fn3093(*base.Module, int32) int32
//go:linkname Fn3104 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn3104
func Fn3104(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3352 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn3352
func Fn3352(*base.Module, int32, int32, int32) int32
//go:linkname Fn3362 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3362
func Fn3362(*base.Module, int32, int32) int32
//go:linkname Fn3415 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3487 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3487
func Fn3487(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn4047 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn4047
func Fn4047(*base.Module, int32) int32
//go:linkname Fn4048 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn4048
func Fn4048(*base.Module, int32) int32
//go:linkname Fn4053 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn4053
func Fn4053(*base.Module, int32) int32
//go:linkname Fn4100 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4100
func Fn4100(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4106 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4106
func Fn4106(*base.Module, int32, int32, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4107
func Fn4107(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4108
func Fn4108(*base.Module, int32)
//go:linkname Fn4110 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32, int32)
//go:linkname Fn4114 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4114
func Fn4114(*base.Module, int32, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4116
func Fn4116(*base.Module) int32
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4117
func Fn4117(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4119
func Fn4119(*base.Module, int32, int32, int32)
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
//go:linkname Fn4132 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4132
func Fn4132(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4148 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4148
func Fn4148(*base.Module, int32, int32, int32) int32
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4217 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4217
func Fn4217(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4220
func Fn4220(*base.Module, int32, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4229 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn4229
func Fn4229(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4234 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn4234
func Fn4234(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4243 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4243
func Fn4243(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4266 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn4266
func Fn4266(*base.Module, int32, int32, int32)
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4276 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4276
func Fn4276(*base.Module, int32) int32
//go:linkname Fn4352 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn4352
func Fn4352(*base.Module, int32) int32
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4509 github.com/rin2yh/fastapi-go/internal/guest/p26.Fn4509
func Fn4509(*base.Module, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4603 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4603
func Fn4603(*base.Module, int32, int32, int32) int32
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4672 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn4672
func Fn4672(*base.Module, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn4673 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4673
func Fn4673(*base.Module, int32, int32, int32)
//go:linkname Fn4674 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn4674
func Fn4674(*base.Module, int32)
//go:linkname Fn4687 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4687
func Fn4687(*base.Module, int32)
//go:linkname Fn4693 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4693
func Fn4693(*base.Module, int32, int32, int32)
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4702 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4702
func Fn4702(*base.Module, int32, int32) int32
//go:linkname Fn4710 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4710
func Fn4710(*base.Module) int32
//go:linkname Fn4714 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn4714
func Fn4714(*base.Module, int32) int32
//go:linkname Fn4715 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4715
func Fn4715(*base.Module, int32) int32
//go:linkname Fn4717 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4717
func Fn4717(*base.Module, int32, int32, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4763 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4763
func Fn4763(*base.Module, int32)
//go:linkname Fn4780 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4780
func Fn4780(*base.Module, int32)
//go:linkname Fn4788 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4788
func Fn4788(*base.Module, int32) int32
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4818 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn4818
func Fn4818(*base.Module) int32
//go:linkname Fn4820 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4820
func Fn4820(*base.Module, int32)
//go:linkname Fn4828 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4828
func Fn4828(*base.Module) int32
//go:linkname Fn4849 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4849
func Fn4849(*base.Module, int32, int32) int32
//go:linkname Fn4863 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4863
func Fn4863(*base.Module, int64) int32
//go:linkname Fn4886 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4886
func Fn4886(*base.Module, int32, int32)
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5114 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5114
func Fn5114(*base.Module) int32
//go:linkname Fn5198 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn5198
func Fn5198(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5617 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5617
func Fn5617(*base.Module, int32, int32, int32) int32
//go:linkname Fn5676 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn5676
func Fn5676(*base.Module, int32, int32, int32) int32
//go:linkname Fn5694 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5694
func Fn5694(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5792 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn5792
func Fn5792(*base.Module, int32, int32) int32
//go:linkname Fn6579 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn6579
func Fn6579(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6923
func Fn6923(*base.Module, int32) int32
//go:linkname Fn6952 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn6952
func Fn6952(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6953 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7644 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn7644
func Fn7644(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7665 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn7665
func Fn7665(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7669 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn7669
func Fn7669(*base.Module, int32, int32) int32
//go:linkname Fn8133 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn8133
func Fn8133(*base.Module, int32, int32)
//go:linkname Fn8142 github.com/rin2yh/fastapi-go/internal/guest/p25.Fn8142
func Fn8142(*base.Module, int32, int32)
//go:linkname Fn8169 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn8169
func Fn8169(*base.Module, int32, int32)
//go:linkname Fn8189 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8189
func Fn8189(*base.Module, int32, int32, int32, int32, int64, int32)
//go:linkname Fn8202 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn8202
func Fn8202(*base.Module, int32, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8242 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8242
func Fn8242(*base.Module, int32, int32, int32) int32
//go:linkname Fn8539 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8539
func Fn8539(*base.Module, int32)
//go:linkname Fn8558 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8558
func Fn8558(*base.Module)
//go:linkname Fn8559 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8559
func Fn8559(*base.Module, int32)
//go:linkname Fn8560 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8560
func Fn8560(*base.Module, int32, int32)
//go:linkname Fn8561 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8561
func Fn8561(*base.Module, int32)
//go:linkname Fn8562 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8562
func Fn8562(*base.Module, int32, int32, int32)
//go:linkname Fn8565 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8565
func Fn8565(*base.Module, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8566
func Fn8566(*base.Module, int32, int32)
//go:linkname Fn8568 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8568
func Fn8568(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8586 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8586
func Fn8586(*base.Module, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn8828 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn8828
func Fn8828(*base.Module, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9269 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9269
func Fn9269(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9745 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9745
func Fn9745(*base.Module, int32)
//go:linkname Fn9788 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn9788
func Fn9788(*base.Module, int32)
//go:linkname Fn9789 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn9789
func Fn9789(*base.Module, int32)
//go:linkname Fn10183 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10183
func Fn10183(*base.Module, int32, int32, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10574 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn10574
func Fn10574(*base.Module, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11363 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn11363
func Fn11363(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11367 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn11367
func Fn11367(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11389 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn11389
func Fn11389(*base.Module, int32) int32
//go:linkname Fn11403 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn11403
func Fn11403(*base.Module, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11407 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11407
func Fn11407(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11433 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11433
func Fn11433(*base.Module, int32)
//go:linkname Fn11504 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11504
func Fn11504(*base.Module, int32, int32)
//go:linkname Fn11532 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11532
func Fn11532(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11533 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn11533
func Fn11533(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11634 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn11634
func Fn11634(*base.Module, int32)
//go:linkname Fn11675 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11675
func Fn11675(*base.Module, int32)
//go:linkname Fn11705 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn11705
func Fn11705(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12314 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12314
func Fn12314(*base.Module, int32)
//go:linkname Fn12323 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12323
func Fn12323(*base.Module, int32, int32) int32
//go:linkname Fn12362 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12362
func Fn12362(*base.Module, int32, int32, int32, int64, int64, int32) int32
//go:linkname Fn12439 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn12439
func Fn12439(*base.Module)
//go:linkname Fn12459 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12459
func Fn12459(*base.Module)
//go:linkname Fn12461 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12461
func Fn12461(*base.Module, int32)
//go:linkname Fn12476 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12476
func Fn12476(*base.Module, int32) int32
//go:linkname Fn12477 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12477
func Fn12477(*base.Module, int32, int32) int32
//go:linkname Fn12479 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12479
func Fn12479(*base.Module, int32) int32
//go:linkname Fn12487 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12487
func Fn12487(*base.Module) int32
//go:linkname Fn12491 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12491
func Fn12491(*base.Module, int32, int32, int32)
//go:linkname Fn12582 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12582
func Fn12582(*base.Module, float64, int32) float64
//go:linkname Fn12619 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12619
func Fn12619(*base.Module, int32) int32
//go:linkname Fn12633 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12633
func Fn12633(*base.Module, int32, int32, int32) int32
//go:linkname Fn12636 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12636
func Fn12636(*base.Module, int32, int32) int32
//go:linkname Fn12645 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12645
func Fn12645(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12660 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12660
func Fn12660(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12677 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12677
func Fn12677(*base.Module, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12691 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12691
func Fn12691(*base.Module, int32, int32) int32
//go:linkname Fn12716 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12716
func Fn12716(*base.Module, int32, int32, int32) int32
//go:linkname Fn12721 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12721
func Fn12721(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12724 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12724
func Fn12724(*base.Module, int32)
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12727 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12735 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12735
func Fn12735(*base.Module, int32, int64, int64, int64, int64)
//go:linkname Fn12738 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12738
func Fn12738(*base.Module, int32, int64, int64, int64, int64)
