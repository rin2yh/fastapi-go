//go:build !arm64 && !amd64

package p118

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn80 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn80
func Fn80(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn81 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn81
func Fn81(*base.Module, int32)
//go:linkname Fn82 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn82
func Fn82(*base.Module, int32) int32
//go:linkname Fn460 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn460
func Fn460(*base.Module, int32)
//go:linkname Fn465 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn465
func Fn465(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn476 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn476
func Fn476(*base.Module, int32, int32, int32) int32
//go:linkname Fn481 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn481
func Fn481(*base.Module, int32, int32, int32) int32
//go:linkname Fn489 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn489
func Fn489(*base.Module, int32)
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn509 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn509
func Fn509(*base.Module, int32, int32, int32) int32
//go:linkname Fn511 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn511
func Fn511(*base.Module, int32, int32) int32
//go:linkname Fn512 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn512
func Fn512(*base.Module, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn528 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn528
func Fn528(*base.Module, int32, int32) int32
//go:linkname Fn535 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn535
func Fn535(*base.Module, int32, int32) int32
//go:linkname Fn564 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn564
func Fn564(*base.Module, int32) int32
//go:linkname Fn574 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn574
func Fn574(*base.Module, int32, int32, int32) int32
//go:linkname Fn587 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn587
func Fn587(*base.Module, int32, int32) int32
//go:linkname Fn703 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn703
func Fn703(*base.Module, int32, int32, int32) int32
//go:linkname Fn765 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn765
func Fn765(*base.Module, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn823 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn823
func Fn823(*base.Module, int32, int32, int32) int32
//go:linkname Fn848 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn848
func Fn848(*base.Module, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn849
func Fn849(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn850 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn854 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn854
func Fn854(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn858 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn858
func Fn858(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn860
func Fn860(*base.Module, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn864 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn864
func Fn864(*base.Module, int32, int32) int32
//go:linkname Fn866 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn866
func Fn866(*base.Module, int32, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn874
func Fn874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn879 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn879
func Fn879(*base.Module, int32, int32) int32
//go:linkname Fn925 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn925
func Fn925(*base.Module, int32, int32) int32
//go:linkname Fn973 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn973
func Fn973(*base.Module, int32) int32
//go:linkname Fn1101 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1101
func Fn1101(*base.Module, int32, int32)
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1253 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn1253
func Fn1253(*base.Module, int32, int32, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1347 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1347
func Fn1347(*base.Module, int32, int32) int32
//go:linkname Fn1411 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn1411
func Fn1411(*base.Module, int32, int32) int32
//go:linkname Fn1413 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn1413
func Fn1413(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1448 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn1448
func Fn1448(*base.Module, int32) int32
//go:linkname Fn1539 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn1539
func Fn1539(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1541 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn1541
func Fn1541(*base.Module, int32, int32, int32) int32
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1568 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1568
func Fn1568(*base.Module, int32, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1574
func Fn1574(*base.Module, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1653
func Fn1653(*base.Module, int32) int32
//go:linkname Fn1660 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1660
func Fn1660(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1664 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1668 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1668
func Fn1668(*base.Module, int64) int32
//go:linkname Fn1669 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1669
func Fn1669(*base.Module, int32) int32
//go:linkname Fn1681 github.com/rin2yh/fastapi-go/internal/guest/p40.Fn1681
func Fn1681(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1682 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn1682
func Fn1682(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1695 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1695
func Fn1695(*base.Module, int32) float64
//go:linkname Fn1775 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1775
func Fn1775(*base.Module) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1788 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn1788
func Fn1788(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn1807
func Fn1807(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1813
func Fn1813(*base.Module, int32, int32, int32) int32
//go:linkname Fn1814 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn1814
func Fn1814(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1820 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1820
func Fn1820(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1830 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1830
func Fn1830(*base.Module, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn1959 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1959
func Fn1959(*base.Module, int32, int32, int32) int32
//go:linkname Fn2102 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2102
func Fn2102(*base.Module, int32) int32
//go:linkname Fn2104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2104
func Fn2104(*base.Module, int32) int32
//go:linkname Fn2105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2140 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2140
func Fn2140(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2149 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn2149
func Fn2149(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2160 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn2160
func Fn2160(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2161 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2161
func Fn2161(*base.Module, int32, int32, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2165
func Fn2165(*base.Module, int32, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2171 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2171
func Fn2171(*base.Module, int32) int32
//go:linkname Fn2172 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2172
func Fn2172(*base.Module, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2357 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2357
func Fn2357(*base.Module, int32) int32
//go:linkname Fn2359 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2359
func Fn2359(*base.Module, int32, int32) int32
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
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2374 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2374
func Fn2374(*base.Module, int32)
//go:linkname Fn2441 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2441
func Fn2441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2457 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn2457
func Fn2457(*base.Module, int32, int32) int32
//go:linkname Fn2527 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn2527
func Fn2527(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2566 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2566
func Fn2566(*base.Module, int32) int32
//go:linkname Fn2573 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2573
func Fn2573(*base.Module, int32, int32) int32
//go:linkname Fn2587 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2587
func Fn2587(*base.Module, int32, int32) int32
//go:linkname Fn2616 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2616
func Fn2616(*base.Module, int32, int32) int32
//go:linkname Fn2625 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2625
func Fn2625(*base.Module, int32, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2631 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn2631
func Fn2631(*base.Module, int32, int32, int32) int32
//go:linkname Fn2658 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn2658
func Fn2658(*base.Module, int32, int32) int32
//go:linkname Fn2666 github.com/rin2yh/fastapi-go/internal/guest/p25.Fn2666
func Fn2666(*base.Module, int32, int32, int32) int32
//go:linkname Fn2701 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2701
func Fn2701(*base.Module, int32) int32
//go:linkname Fn2716 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn2716
func Fn2716(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2729 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2729
func Fn2729(*base.Module, int32, int32) int32
//go:linkname Fn2730 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn2730
func Fn2730(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2745 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn2745
func Fn2745(*base.Module, int32) int32
//go:linkname Fn2751 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn2751
func Fn2751(*base.Module, int32, int32) int32
//go:linkname Fn2993 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2993
func Fn2993(*base.Module, int32)
//go:linkname Fn2997 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2997
func Fn2997(*base.Module, int32)
//go:linkname Fn3010 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3010
func Fn3010(*base.Module, int32) int32
//go:linkname Fn3035 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3035
func Fn3035(*base.Module) int32
//go:linkname Fn3039 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn3039
func Fn3039(*base.Module, int32) int32
//go:linkname Fn3040 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3040
func Fn3040(*base.Module, int32, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3045 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn3045
func Fn3045(*base.Module, int32, int32) int32
//go:linkname Fn3046 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn3046
func Fn3046(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3052
func Fn3052(*base.Module, int32, int32, int32) int32
//go:linkname Fn3053 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3053
func Fn3053(*base.Module, int32, int32)
//go:linkname Fn3055 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3055
func Fn3055(*base.Module, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3064
func Fn3064(*base.Module, int32, int32, int32) int32
//go:linkname Fn3078 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3078
func Fn3078(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3087 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn3087
func Fn3087(*base.Module, int32, int32, int32) int32
//go:linkname Fn3091 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn3091
func Fn3091(*base.Module, int32, int32, int32) int32
//go:linkname Fn3092 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn3092
func Fn3092(*base.Module, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3125 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn3125
func Fn3125(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3127 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn3127
func Fn3127(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3160 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn3160
func Fn3160(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3161 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3161
func Fn3161(*base.Module, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3170 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn3170
func Fn3170(*base.Module, int32, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3181
func Fn3181(*base.Module, int32) int32
//go:linkname Fn3269 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn3269
func Fn3269(*base.Module, int32, int32, int32) int32
//go:linkname Fn3300 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn3300
func Fn3300(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3352 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn3352
func Fn3352(*base.Module, int32, int32, int32) int32
//go:linkname Fn3366 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn3366
func Fn3366(*base.Module, int32)
//go:linkname Fn3428 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3428
func Fn3428(*base.Module, int32)
//go:linkname Fn3626 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn3626
func Fn3626(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3827 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3827
func Fn3827(*base.Module, int32, int32) int32
//go:linkname Fn3828 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3855 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn3855
func Fn3855(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3861 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3861
func Fn3861(*base.Module, int32, int32) int32
//go:linkname Fn3915 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3915
func Fn3915(*base.Module, int32, int32, int32) int32
//go:linkname Fn3918 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn3918
func Fn3918(*base.Module, int32)
//go:linkname Fn3953 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3953
func Fn3953(*base.Module, int32, int32) int32
//go:linkname Fn3958 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn3958
func Fn3958(*base.Module, int32)
//go:linkname Fn3961 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn3961
func Fn3961(*base.Module) int32
//go:linkname Fn3969 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn3969
func Fn3969(*base.Module, int32, int32) int32
//go:linkname Fn3971 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3971
func Fn3971(*base.Module, int32) int32
//go:linkname Fn4099 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4099
func Fn4099(*base.Module, int32, int32)
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4106 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4106
func Fn4106(*base.Module, int32, int32, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4107
func Fn4107(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4109 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4109
func Fn4109(*base.Module, int32) int32
//go:linkname Fn4110 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32, int32)
//go:linkname Fn4111 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4111
func Fn4111(*base.Module, int32)
//go:linkname Fn4113 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4113
func Fn4113(*base.Module, int32)
//go:linkname Fn4114 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4114
func Fn4114(*base.Module, int32, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4116
func Fn4116(*base.Module) int32
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4117
func Fn4117(*base.Module, int32, int32) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4118
func Fn4118(*base.Module, int32, int32)
//go:linkname Fn4119 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4119
func Fn4119(*base.Module, int32, int32, int32)
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
//go:linkname Fn4129 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4129
func Fn4129(*base.Module, int32, int32)
//go:linkname Fn4130 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4130
func Fn4130(*base.Module, int32)
//go:linkname Fn4132 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4132
func Fn4132(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4138 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn4138
func Fn4138(*base.Module, int32, int32, int32) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32, int32, int32)
//go:linkname Fn4156 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn4156
func Fn4156(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4187 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn4187
func Fn4187(*base.Module, int32)
//go:linkname Fn4190 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn4190
func Fn4190(*base.Module, int32, int32, int32) int32
//go:linkname Fn4214 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4214
func Fn4214(*base.Module, int32)
//go:linkname Fn4216 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4216
func Fn4216(*base.Module, int32) int32
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4220
func Fn4220(*base.Module, int32, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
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
//go:linkname Fn4283 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn4283
func Fn4283(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4294 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn4294
func Fn4294(*base.Module, int32, int32) int32
//go:linkname Fn4335 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn4335
func Fn4335(*base.Module, int32, int32, int32) int32
//go:linkname Fn4394 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4394
func Fn4394(*base.Module, int32) int32
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4411 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4411
func Fn4411(*base.Module, int32)
//go:linkname Fn4510 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn4510
func Fn4510(*base.Module, int32, int32) int32
//go:linkname Fn4511 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4511
func Fn4511(*base.Module, int32, int32, int32) int32
//go:linkname Fn4512 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn4512
func Fn4512(*base.Module, int32, int32, int32) int32
//go:linkname Fn4545 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4545
func Fn4545(*base.Module, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4603 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4603
func Fn4603(*base.Module, int32, int32, int32) int32
//go:linkname Fn4617 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn4617
func Fn4617(*base.Module, int32, int32) int32
//go:linkname Fn4646 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4646
func Fn4646(*base.Module, int32, int32) int32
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
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4701 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4701
func Fn4701(*base.Module, int32) int32
//go:linkname Fn4702 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4702
func Fn4702(*base.Module, int32, int32) int32
//go:linkname Fn4722 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4722
func Fn4722(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4775 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4775
func Fn4775(*base.Module, int32) int64
//go:linkname Fn4779 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn4779
func Fn4779(*base.Module, int32, int32) int32
//go:linkname Fn4780 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4780
func Fn4780(*base.Module, int32)
//go:linkname Fn4802 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4802
func Fn4802(*base.Module, int32)
//go:linkname Fn4803 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4803
func Fn4803(*base.Module, int32)
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4822 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4822
func Fn4822(*base.Module) int32
//go:linkname Fn4864 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn4864
func Fn4864(*base.Module, int32, int32, int32) int32
//go:linkname Fn4893 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn4893
func Fn4893(*base.Module, int64, int32) int32
//go:linkname Fn4960 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn4960
func Fn4960(*base.Module, int32, int32, int32) int32
//go:linkname Fn4961 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4961
func Fn4961(*base.Module, int32)
//go:linkname Fn4997 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn4997
func Fn4997(*base.Module, int32, int32) int32
//go:linkname Fn5014 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5014
func Fn5014(*base.Module, int32, int32)
//go:linkname Fn5015 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn5015
func Fn5015(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5016 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5016
func Fn5016(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5112 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5112
func Fn5112(*base.Module, int32) int32
//go:linkname Fn5113 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5113
func Fn5113(*base.Module) int64
//go:linkname Fn5114 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5114
func Fn5114(*base.Module) int32
//go:linkname Fn5162 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5162
func Fn5162(*base.Module, int32) int32
//go:linkname Fn5219 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5219
func Fn5219(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5221 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5221
func Fn5221(*base.Module) int32
//go:linkname Fn5227 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn5227
func Fn5227(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5648 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn5648
func Fn5648(*base.Module, int32, int32, int32) int32
//go:linkname Fn5665 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn5665
func Fn5665(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5676 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn5676
func Fn5676(*base.Module, int32, int32, int32) int32
//go:linkname Fn5714 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn5714
func Fn5714(*base.Module, int32) int32
//go:linkname Fn5724 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn5724
func Fn5724(*base.Module, int32) int32
//go:linkname Fn5760 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn5760
func Fn5760(*base.Module, int32, int32) int32
//go:linkname Fn6317 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn6317
func Fn6317(*base.Module, int32) int32
//go:linkname Fn6324 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn6324
func Fn6324(*base.Module, int32, int32, int32) int32
//go:linkname Fn6381 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6381
func Fn6381(*base.Module, int32) int32
//go:linkname Fn6581 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn6581
func Fn6581(*base.Module, int32, int32, int32) int32
//go:linkname Fn6711 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn6711
func Fn6711(*base.Module, int32) int32
//go:linkname Fn6805 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn6805
func Fn6805(*base.Module, int32) int32
//go:linkname Fn6952 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn6952
func Fn6952(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6953 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7192 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn7192
func Fn7192(*base.Module, int32, int32) int32
//go:linkname Fn8202 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn8202
func Fn8202(*base.Module, int32, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8250 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn8250
func Fn8250(*base.Module, int32) int32
//go:linkname Fn8539 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8539
func Fn8539(*base.Module, int32)
//go:linkname Fn8558 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8558
func Fn8558(*base.Module)
//go:linkname Fn8559 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8559
func Fn8559(*base.Module, int32)
//go:linkname Fn8560 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8560
func Fn8560(*base.Module, int32, int32)
//go:linkname Fn8562 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8562
func Fn8562(*base.Module, int32, int32, int32)
//go:linkname Fn8563 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8563
func Fn8563(*base.Module, int32, int32, int32)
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
//go:linkname Fn8591 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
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
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8861 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8861
func Fn8861(*base.Module, int32)
//go:linkname Fn9016 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9016
func Fn9016(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9045 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9045
func Fn9045(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9087 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9087
func Fn9087(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9114 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10242 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10242
func Fn10242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11034 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11034
func Fn11034(*base.Module, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11118 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11118
func Fn11118(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11296 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn11296
func Fn11296(*base.Module, int32)
//go:linkname Fn11338 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11338
func Fn11338(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11345 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11345
func Fn11345(*base.Module, int32)
//go:linkname Fn11346 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn11346
func Fn11346(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11411
func Fn11411(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11491 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn11491
func Fn11491(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11504 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11504
func Fn11504(*base.Module, int32, int32)
//go:linkname Fn11675 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11675
func Fn11675(*base.Module, int32)
//go:linkname Fn12062 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12062
func Fn12062(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12195 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn12195
func Fn12195(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12213 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn12213
func Fn12213(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12221 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12221
func Fn12221(*base.Module)
//go:linkname Fn12223 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12223
func Fn12223(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12273 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12273
func Fn12273(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12310 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn12310
func Fn12310(*base.Module, int32, int32, int32) int32
//go:linkname Fn12323 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12323
func Fn12323(*base.Module, int32, int32) int32
//go:linkname Fn12341 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12341
func Fn12341(*base.Module, int32, int64, int32) int32
//go:linkname Fn12343 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn12343
func Fn12343(*base.Module, int32) int32
//go:linkname Fn12345 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12345
func Fn12345(*base.Module, int32, int32) int32
//go:linkname Fn12346 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12346
func Fn12346(*base.Module, int32, int32) int32
//go:linkname Fn12348 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12348
func Fn12348(*base.Module, int32, int64) int32
//go:linkname Fn12354 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12354
func Fn12354(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12356 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12356
func Fn12356(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn12358 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12358
func Fn12358(*base.Module, int32, int32) int32
//go:linkname Fn12359 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12359
func Fn12359(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12365 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12365
func Fn12365(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12370 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12370
func Fn12370(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12377 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12377
func Fn12377(*base.Module, int32, int32) int32
//go:linkname Fn12380 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn12380
func Fn12380(*base.Module, int32, int32, int32) int32
//go:linkname Fn12387 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12387
func Fn12387(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12404 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12404
func Fn12404(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12407 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn12407
func Fn12407(*base.Module)
//go:linkname Fn12408 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12408
func Fn12408(*base.Module)
//go:linkname Fn12437 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn12437
func Fn12437(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12439 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn12439
func Fn12439(*base.Module)
//go:linkname Fn12442 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12442
func Fn12442(*base.Module, int32, int32, int32) int32
//go:linkname Fn12452 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12452
func Fn12452(*base.Module, int32) int32
//go:linkname Fn12471 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn12471
func Fn12471(*base.Module, int32) int32
//go:linkname Fn12472 github.com/rin2yh/fastapi-go/internal/guest/p37.Fn12472
func Fn12472(*base.Module, int32, int32) int32
//go:linkname Fn12473 github.com/rin2yh/fastapi-go/internal/guest/p15.Fn12473
func Fn12473(*base.Module, int32, int32, int32) int32
//go:linkname Fn12474 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12474
func Fn12474(*base.Module, int32) int32
//go:linkname Fn12475 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12475
func Fn12475(*base.Module, int32, int32) int32
//go:linkname Fn12476 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12476
func Fn12476(*base.Module, int32) int32
//go:linkname Fn12477 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12477
func Fn12477(*base.Module, int32, int32) int32
//go:linkname Fn12478 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12478
func Fn12478(*base.Module, int32, int32) int32
//go:linkname Fn12479 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12479
func Fn12479(*base.Module, int32) int32
//go:linkname Fn12487 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12487
func Fn12487(*base.Module) int32
//go:linkname Fn12489 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn12489
func Fn12489(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12490 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12490
func Fn12490(*base.Module, int32, int32, int32)
//go:linkname Fn12491 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12491
func Fn12491(*base.Module, int32, int32, int32)
//go:linkname Fn12518 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn12518
func Fn12518(*base.Module, int64, int32) int32
//go:linkname Fn12541 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12541
func Fn12541(*base.Module, int32, int32) int32
//go:linkname Fn12543 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn12543
func Fn12543(*base.Module, int32, int32) int32
//go:linkname Fn12549 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn12549
func Fn12549(*base.Module, int32, int32) int32
//go:linkname Fn12556 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12556
func Fn12556(*base.Module, float64) float64
//go:linkname Fn12613 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn12613
func Fn12613(*base.Module, int32) int32
//go:linkname Fn12614 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12614
func Fn12614(*base.Module, int32)
//go:linkname Fn12621 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12621
func Fn12621(*base.Module, int32) int32
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12633 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12633
func Fn12633(*base.Module, int32, int32, int32) int32
//go:linkname Fn12635 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12635
func Fn12635(*base.Module, int32, int32) int32
//go:linkname Fn12636 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12636
func Fn12636(*base.Module, int32, int32) int32
//go:linkname Fn12637 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12637
func Fn12637(*base.Module, int32, int32) int32
//go:linkname Fn12645 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12645
func Fn12645(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12650 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12650
func Fn12650(*base.Module, int32) int32
//go:linkname Fn12653 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12653
func Fn12653(*base.Module, int32, int64, int32) int32
//go:linkname Fn12660 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12660
func Fn12660(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12664 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12664
func Fn12664(*base.Module, int32, int64)
//go:linkname Fn12666 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn12666
func Fn12666(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn12673 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12673
func Fn12673(*base.Module, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12676 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12676
func Fn12676(*base.Module, int32, int32) int32
//go:linkname Fn12677 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12677
func Fn12677(*base.Module, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/fastapi-go/internal/guest/p23.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12686 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12686
func Fn12686(*base.Module, int32, int32, int32) int32
//go:linkname Fn12691 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12691
func Fn12691(*base.Module, int32, int32) int32
//go:linkname Fn12696 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12696
func Fn12696(*base.Module, int32, int32) int32
//go:linkname Fn12699 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12699
func Fn12699(*base.Module, int32) int32
//go:linkname Fn12711 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn12711
func Fn12711(*base.Module, int32, int32, int32) int32
//go:linkname Fn12712 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12712
func Fn12712(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12730
func Fn12730(*base.Module, int32, int32) int32
