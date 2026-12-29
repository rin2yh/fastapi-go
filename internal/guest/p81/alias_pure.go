//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn70 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn75 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn165 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn210 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn213 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn213
func Fn213(*base.Module, int32) int32
//go:linkname Fn231 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn231
func Fn231(*base.Module, int32) int32
//go:linkname Fn402 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn402
func Fn402(*base.Module, int32) int32
//go:linkname Fn450 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn450
func Fn450(*base.Module, int32, int32) int32
//go:linkname Fn486 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn486
func Fn486(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn499 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn499
func Fn499(*base.Module, int32, int32, int32) int32
//go:linkname Fn501 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn508 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn508
func Fn508(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn574 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn574
func Fn574(*base.Module, int32, int32) int32
//go:linkname Fn577 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn577
func Fn577(*base.Module, int32, int32) int32
//go:linkname Fn589 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn589
func Fn589(*base.Module, int32, int32, int32) int32
//go:linkname Fn595 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn595
func Fn595(*base.Module, int32) int32
//go:linkname Fn640 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn640
func Fn640(*base.Module, int32, int32) int32
//go:linkname Fn643 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn643
func Fn643(*base.Module, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn850 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn974 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn974
func Fn974(*base.Module, int32) int32
//go:linkname Fn1086 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1086
func Fn1086(*base.Module, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1442 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn1442
func Fn1442(*base.Module, int32) int32
//go:linkname Fn1558 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1567 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1649 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1649
func Fn1649(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1662 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1662
func Fn1662(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1695 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1695
func Fn1695(*base.Module, int32, int32) float64
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1804 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1804
func Fn1804(*base.Module, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn1813
func Fn1813(*base.Module, int32, int32, int32) int32
//go:linkname Fn1839 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1839
func Fn1839(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1897 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn1897
func Fn1897(*base.Module, int32, int32, int32) int32
//go:linkname Fn2141 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2153 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2159 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2198 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2198
func Fn2198(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2216 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn2216
func Fn2216(*base.Module, int32)
//go:linkname Fn2217 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2217
func Fn2217(*base.Module, int32, int32, int32)
//go:linkname Fn2240 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2240
func Fn2240(*base.Module, int32, int32) int32
//go:linkname Fn2284 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn2284
func Fn2284(*base.Module, int32)
//go:linkname Fn2357 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2357
func Fn2357(*base.Module, int32, int32)
//go:linkname Fn2359 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2359
func Fn2359(*base.Module, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2374 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2374
func Fn2374(*base.Module, int32, int32) int32
//go:linkname Fn2375 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2375
func Fn2375(*base.Module, int32)
//go:linkname Fn2567 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2574 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2998 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3011 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3056 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3112 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3112
func Fn3112(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn3113
func Fn3113(*base.Module, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3129 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3129
func Fn3129(*base.Module, int32) int32
//go:linkname Fn3152 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn3152
func Fn3152(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3153 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3153
func Fn3153(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3154 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3154
func Fn3154(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3155 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn3155
func Fn3155(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3163 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3163
func Fn3163(*base.Module, int32, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3204 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn3204
func Fn3204(*base.Module, int32, int32)
//go:linkname Fn3414 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn3414
func Fn3414(*base.Module, int32) int32
//go:linkname Fn3416 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3490 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn3490
func Fn3490(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3603 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3603
func Fn3603(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3776 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3776
func Fn3776(*base.Module) int32
//go:linkname Fn3782 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn3782
func Fn3782(*base.Module, int32, int32, int32) int32
//go:linkname Fn3794 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3794
func Fn3794(*base.Module, int32, int32, int32) int32
//go:linkname Fn4079 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4079
func Fn4079(*base.Module, int32)
//go:linkname Fn4100 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4100
func Fn4100(*base.Module, int32, int32)
//go:linkname Fn4101 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4101
func Fn4101(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn4102
func Fn4102(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4133 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4149 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4149
func Fn4149(*base.Module, int32, int32, int32) int32
//go:linkname Fn4215 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4215
func Fn4215(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4267 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn4267
func Fn4267(*base.Module, int32, int32, int32)
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4277 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4277
func Fn4277(*base.Module, int32) int32
//go:linkname Fn4410 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn4410
func Fn4410(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4455 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4455
func Fn4455(*base.Module, int32)
//go:linkname Fn4457 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4457
func Fn4457(*base.Module, int32)
//go:linkname Fn4463 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4463
func Fn4463(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4595 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4611 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4654 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4673 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn4673
func Fn4673(*base.Module, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4675 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn4675
func Fn4675(*base.Module, int32)
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4744 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn4744
func Fn4744(*base.Module, int32, int32)
//go:linkname Fn4745 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn4745
func Fn4745(*base.Module, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4796 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4796
func Fn4796(*base.Module) int32
//go:linkname Fn4805 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn4848 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4848
func Fn4848(*base.Module, int32)
//go:linkname Fn4873 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn4873
func Fn4873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4901 github.com/rin2yh/fastapi-go/internal/guest/p16.Fn4901
func Fn4901(*base.Module, int32, int32, int32) int32
//go:linkname Fn5016 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn5016
func Fn5016(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5028 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn5028
func Fn5028(*base.Module, int32, int32, int32)
//go:linkname Fn5113 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5113
func Fn5113(*base.Module, int32) int32
//go:linkname Fn5192 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn5192
func Fn5192(*base.Module, int32, int32, int32) int32
//go:linkname Fn5205 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn5205
func Fn5205(*base.Module, int32, int32) int32
//go:linkname Fn5242 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5242
func Fn5242(*base.Module, int32, int32, int32) int32
//go:linkname Fn5621 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn5621
func Fn5621(*base.Module, int64, int64, int32) int32
//go:linkname Fn5622 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn5622
func Fn5622(*base.Module, int32, int64, int32) int32
//go:linkname Fn5637 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn5637
func Fn5637(*base.Module, int32, int32, int32) int32
//go:linkname Fn6924 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn7728 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn7728
func Fn7728(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8072 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn8072
func Fn8072(*base.Module, int32, int32, int32) int32
//go:linkname Fn8083 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn8083
func Fn8083(*base.Module, int32)
//go:linkname Fn8162 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8162
func Fn8162(*base.Module, int32, int32, int32) int32
//go:linkname Fn8326 github.com/rin2yh/fastapi-go/internal/guest/p16.Fn8326
func Fn8326(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8349 github.com/rin2yh/fastapi-go/internal/guest/p28.Fn8349
func Fn8349(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8567 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8567
func Fn8567(*base.Module, int32, int32)
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8596
func Fn8596(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8675 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8675
func Fn8675(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8702 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn8702
func Fn8702(*base.Module, int32) int32
//go:linkname Fn8703 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn8703
func Fn8703(*base.Module, int32) int32
//go:linkname Fn8812 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8812
func Fn8812(*base.Module, int32, int32, int32) int32
//go:linkname Fn8822 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8822
func Fn8822(*base.Module, int32, int32, int32)
//go:linkname Fn8845 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn8845
func Fn8845(*base.Module, int32, int32)
//go:linkname Fn8865 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8865
func Fn8865(*base.Module, int32)
//go:linkname Fn9157 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9157
func Fn9157(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9159 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn9159
func Fn9159(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9213 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9213
func Fn9213(*base.Module, int32, int32, int32) int32
//go:linkname Fn9223 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9223
func Fn9223(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9335 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9335
func Fn9335(*base.Module, int32, int32, int32)
//go:linkname Fn9354 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9354
func Fn9354(*base.Module, int32)
//go:linkname Fn9428 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn9428
func Fn9428(*base.Module, int32, int32)
//go:linkname Fn9430 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9430
func Fn9430(*base.Module, int32, int32, int32)
//go:linkname Fn9477 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn9477
func Fn9477(*base.Module, int32, int32)
//go:linkname Fn9519 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn9519
func Fn9519(*base.Module, int32, int32) int32
//go:linkname Fn9633 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn9633
func Fn9633(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9634
func Fn9634(*base.Module, int32)
//go:linkname Fn9749 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9749
func Fn9749(*base.Module, int32)
//go:linkname Fn9801 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9801
func Fn9801(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9802 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9802
func Fn9802(*base.Module, int32, int32)
//go:linkname Fn10066 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10066
func Fn10066(*base.Module, int32, int32)
//go:linkname Fn10150 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn10150
func Fn10150(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10264 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10264
func Fn10264(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10336 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn10336
func Fn10336(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10737 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn10737
func Fn10737(*base.Module, int32, int32, int32)
//go:linkname Fn10738 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10738
func Fn10738(*base.Module, int32, int32, int32)
//go:linkname Fn10907 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10907
func Fn10907(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11378 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn11378
func Fn11378(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11379 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn11379
func Fn11379(*base.Module, int32, int32, int32)
//go:linkname Fn11380 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn11380
func Fn11380(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11412 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11694 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11694
func Fn11694(*base.Module, int32, int32)
//go:linkname Fn12063 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12139 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn12139
func Fn12139(*base.Module, int32)
//go:linkname Fn12140 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn12140
func Fn12140(*base.Module, int32)
//go:linkname Fn12173 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn12173
func Fn12173(*base.Module, int32, int32)
//go:linkname Fn12324 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12380 github.com/rin2yh/fastapi-go/internal/guest/p28.Fn12380
func Fn12380(*base.Module)
//go:linkname Fn12408 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn12408
func Fn12408(*base.Module)
//go:linkname Fn12472 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn12472
func Fn12472(*base.Module, int32) int32
//go:linkname Fn12473 github.com/rin2yh/fastapi-go/internal/guest/p29.Fn12473
func Fn12473(*base.Module, int32, int32) int32
//go:linkname Fn12474 github.com/rin2yh/fastapi-go/internal/guest/p15.Fn12474
func Fn12474(*base.Module, int32, int32, int32) int32
//go:linkname Fn12479 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12479
func Fn12479(*base.Module, int32, int32) int32
//go:linkname Fn12488 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12488
func Fn12488(*base.Module) int32
//go:linkname Fn12557 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12557
func Fn12557(*base.Module, float64) float64
//go:linkname Fn12561 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12561
func Fn12561(*base.Module, float64, float64) float64
//go:linkname Fn12563 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn12563
func Fn12563(*base.Module, float64, int32) int32
//go:linkname Fn12564 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12564
func Fn12564(*base.Module, float64, float64, int32) float64
//go:linkname Fn12566 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12566
func Fn12566(*base.Module, float64) float64
//go:linkname Fn12572 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12572
func Fn12572(*base.Module, int32) float64
//go:linkname Fn12573 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12573
func Fn12573(*base.Module, int32) float64
//go:linkname Fn12574 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12574
func Fn12574(*base.Module, float64) float64
//go:linkname Fn12575 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12575
func Fn12575(*base.Module, float64, int64, int64) float64
//go:linkname Fn12578 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn12578
func Fn12578(*base.Module, float64) float64
//go:linkname Fn12581 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12581
func Fn12581(*base.Module, float64, int32) float64
//go:linkname Fn12582 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12582
func Fn12582(*base.Module, float64, float64) float64
//go:linkname Fn12583 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12583
func Fn12583(*base.Module, float64, int32) float64
//go:linkname Fn12586 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn12586
func Fn12586(*base.Module, float64) float64
//go:linkname Fn12596 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12596
func Fn12596(*base.Module, float64, int32) float64
//go:linkname Fn12599 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12599
func Fn12599(*base.Module, float64, float64, int32) float64
//go:linkname Fn12620 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12620
func Fn12620(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12637 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12637
func Fn12637(*base.Module, int32, int32) int32
//go:linkname Fn12646 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12661 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12661
func Fn12661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12681 github.com/rin2yh/fastapi-go/internal/guest/p23.Fn12681
func Fn12681(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12687 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12687
func Fn12687(*base.Module, int32, int32, int32) int32
//go:linkname Fn12717 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12717
func Fn12717(*base.Module, int32, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12727 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12727
func Fn12727(*base.Module, int32, int32) int32
