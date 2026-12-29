//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn70 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn236 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn236
func Fn236(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn532 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn532
func Fn532(*base.Module, int32, int32) int32
//go:linkname Fn565 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn565
func Fn565(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn740 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn850 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn867
func Fn867(*base.Module, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn874
func Fn874(*base.Module, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn925 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn925
func Fn925(*base.Module, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1146 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn1146
func Fn1146(*base.Module, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1402 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn1402
func Fn1402(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1669 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1778 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1778
func Fn1778(*base.Module, int32, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1789 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn1789
func Fn1789(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1792 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1805 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1810 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1810
func Fn1810(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn1813
func Fn1813(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn2068 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2068
func Fn2068(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2096 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn2096
func Fn2096(*base.Module, int32, int32) int32
//go:linkname Fn2105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2106 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2106
func Fn2106(*base.Module, int32) int32
//go:linkname Fn2141 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2154 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2154
func Fn2154(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2170 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2179 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2179
func Fn2179(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2208 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2208
func Fn2208(*base.Module, int32) int32
//go:linkname Fn2256 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn2256
func Fn2256(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2358 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32) int32
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2368 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2368
func Fn2368(*base.Module, int32) int32
//go:linkname Fn2372 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2416 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2416
func Fn2416(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2461 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2529 github.com/rin2yh/fastapi-go/internal/guest/p46.Fn2529
func Fn2529(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2575 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn2575
func Fn2575(*base.Module, int32, int32) int32
//go:linkname Fn2618 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2618
func Fn2618(*base.Module, int32)
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2642 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn2642
func Fn2642(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2985 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn2985
func Fn2985(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2986 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2986
func Fn2986(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3006 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3006
func Fn3006(*base.Module, int32, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3039 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3039
func Fn3039(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3054 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3075 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3075
func Fn3075(*base.Module, int32) int32
//go:linkname Fn3105 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn3105
func Fn3105(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn3113
func Fn3113(*base.Module, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3115 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3115
func Fn3115(*base.Module, int32) int32
//go:linkname Fn3123 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3123
func Fn3123(*base.Module, int32, int32, int32) int32
//go:linkname Fn3169 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3169
func Fn3169(*base.Module, int32, int32) int32
//go:linkname Fn3363 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3363
func Fn3363(*base.Module, int32, int32) int32
//go:linkname Fn3366 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3366
func Fn3366(*base.Module, int32, int32) int32
//go:linkname Fn3419 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn3419
func Fn3419(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3487 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn3487
func Fn3487(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3723 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3723
func Fn3723(*base.Module, int32, int32) int32
//go:linkname Fn3726 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn3726
func Fn3726(*base.Module, int32, int32, int32) int32
//go:linkname Fn3778 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn3778
func Fn3778(*base.Module) int32
//go:linkname Fn3780 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3780
func Fn3780(*base.Module, int32) int32
//go:linkname Fn3781 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn3781
func Fn3781(*base.Module, int32, int32, int32) int32
//go:linkname Fn4100 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4100
func Fn4100(*base.Module, int32, int32)
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4110 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32) int32
//go:linkname Fn4111 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4111
func Fn4111(*base.Module, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4131 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4131
func Fn4131(*base.Module, int32)
//go:linkname Fn4134 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn4134
func Fn4134(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4161 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn4161
func Fn4161(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4218 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4218
func Fn4218(*base.Module, int32)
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
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4336 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn4336
func Fn4336(*base.Module, int32, int32, int32) int32
//go:linkname Fn4339 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn4339
func Fn4339(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4367 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4367
func Fn4367(*base.Module, int32, int32, int32) int32
//go:linkname Fn4396 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4595 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4611 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4735 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn4735
func Fn4735(*base.Module, int32) int32
//go:linkname Fn4738 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4775 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4775
func Fn4775(*base.Module, int32) int32
//go:linkname Fn4781 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4805 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4843 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn4843
func Fn4843(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4870 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4870
func Fn4870(*base.Module, int64) int64
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5115 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5115
func Fn5115(*base.Module) int32
//go:linkname Fn5123 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5123
func Fn5123(*base.Module, int32, int64, int32) int32
//go:linkname Fn5125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5136 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn5136
func Fn5136(*base.Module, int32) int32
//go:linkname Fn5197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn5197
func Fn5197(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn5255 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn5255
func Fn5255(*base.Module, int32, int32, int32) int32
//go:linkname Fn5693 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn5693
func Fn5693(*base.Module, int32, int32, int32) int32
//go:linkname Fn5725 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn5725
func Fn5725(*base.Module, int32) int32
//go:linkname Fn6206 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn6206
func Fn6206(*base.Module, int32, int32, int32) int32
//go:linkname Fn6209 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn6209
func Fn6209(*base.Module, int32)
//go:linkname Fn6250 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn6250
func Fn6250(*base.Module, int32) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn6923
func Fn6923(*base.Module) int32
//go:linkname Fn6954 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6954
func Fn6954(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7123 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7123
func Fn7123(*base.Module, int32)
//go:linkname Fn7260 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn7260
func Fn7260(*base.Module, int32, int32) int64
//go:linkname Fn7386 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7386
func Fn7386(*base.Module, int32, int32, int32) int32
//go:linkname Fn7388 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn7388
func Fn7388(*base.Module, int32, int64, int32) int64
//go:linkname Fn7389 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7389
func Fn7389(*base.Module, int32, int32, int32) int32
//go:linkname Fn8203 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn8203
func Fn8203(*base.Module, int32, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8212 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8212
func Fn8212(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8214 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8214
func Fn8214(*base.Module, int32, int64)
//go:linkname Fn8313 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8313
func Fn8313(*base.Module, int32, int32)
//go:linkname Fn8435 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn8435
func Fn8435(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8539 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn8539
func Fn8539(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn8827 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8827
func Fn8827(*base.Module, int32, int32, int32)
//go:linkname Fn8829 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8829
func Fn8829(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8988 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8988
func Fn8988(*base.Module, int32) int32
//go:linkname Fn9032 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9032
func Fn9032(*base.Module, int32)
//go:linkname Fn9154 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9154
func Fn9154(*base.Module, int32, int32)
//go:linkname Fn9157 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9157
func Fn9157(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9335 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9335
func Fn9335(*base.Module, int32, int32, int32)
//go:linkname Fn9341 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9341
func Fn9341(*base.Module, int32, int32, int32)
//go:linkname Fn9496 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn9496
func Fn9496(*base.Module, int32, int32, int32)
//go:linkname Fn9513 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn9513
func Fn9513(*base.Module, int32, int32)
//go:linkname Fn9622 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9622
func Fn9622(*base.Module, int32, int32) int32
//go:linkname Fn9633 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn9633
func Fn9633(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9635 github.com/rin2yh/fastapi-go/internal/guest/p29.Fn9635
func Fn9635(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9639 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn9639
func Fn9639(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9643 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9643
func Fn9643(*base.Module, int32)
//go:linkname Fn9644 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9644
func Fn9644(*base.Module, int32)
//go:linkname Fn10198 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10198
func Fn10198(*base.Module, int32, int32, int32)
//go:linkname Fn10200 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10200
func Fn10200(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10243 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn10243
func Fn10243(*base.Module, int32, int32)
//go:linkname Fn10244 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn10244
func Fn10244(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10246 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10246
func Fn10246(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10367 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn10367
func Fn10367(*base.Module, int32, int32)
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10589 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10589
func Fn10589(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10592 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn10592
func Fn10592(*base.Module, int32, int32, int32)
//go:linkname Fn10630 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn10630
func Fn10630(*base.Module, int32, int32, int32)
//go:linkname Fn10719 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn10719
func Fn10719(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10907 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10907
func Fn10907(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11157 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11157
func Fn11157(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11378 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn11378
func Fn11378(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11379 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn11379
func Fn11379(*base.Module, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11419 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn11419
func Fn11419(*base.Module, int32, int32)
//go:linkname Fn11605 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn11605
func Fn11605(*base.Module, int32, int32, int32)
//go:linkname Fn11607 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn11607
func Fn11607(*base.Module, int32, int32)
//go:linkname Fn11610 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn11610
func Fn11610(*base.Module, int32, int32, int32)
//go:linkname Fn11624 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn11624
func Fn11624(*base.Module, int32, int32, int32)
//go:linkname Fn11657 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn11657
func Fn11657(*base.Module, int32)
//go:linkname Fn11895 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn11895
func Fn11895(*base.Module, int32, int32, int32)
//go:linkname Fn12274 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12274
func Fn12274(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12294 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn12294
func Fn12294(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12477 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12477
func Fn12477(*base.Module, int32) int32
//go:linkname Fn12478 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12478
func Fn12478(*base.Module, int32, int32) int32
//go:linkname Fn12488 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12488
func Fn12488(*base.Module) int32
//go:linkname Fn12544 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn12544
func Fn12544(*base.Module, int32, int32) int32
//go:linkname Fn12546 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12546
func Fn12546(*base.Module) int32
//go:linkname Fn12550 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn12550
func Fn12550(*base.Module, int32, int32) int32
//go:linkname Fn12581 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12581
func Fn12581(*base.Module, float64, int32) float64
//go:linkname Fn12583 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12583
func Fn12583(*base.Module, float64, int32) float64
//go:linkname Fn12657 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12692 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
