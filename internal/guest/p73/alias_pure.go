//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn63 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn63
func Fn63(*base.Module, int32) int32
//go:linkname Fn69 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn69
func Fn69(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn75
func Fn75(*base.Module, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn94 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn94
func Fn94(*base.Module, int32)
//go:linkname Fn235 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn235
func Fn235(*base.Module, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn523 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn523
func Fn523(*base.Module, int32, int32, int32) int32
//go:linkname Fn530 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn530
func Fn530(*base.Module, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn564 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn564
func Fn564(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn739 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn739
func Fn739(*base.Module, int32, int32) int32
//go:linkname Fn742 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn742
func Fn742(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn849
func Fn849(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn866 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn866
func Fn866(*base.Module, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn873
func Fn873(*base.Module, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn874
func Fn874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn924 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn924
func Fn924(*base.Module, int32, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1145 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn1145
func Fn1145(*base.Module, int32, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1401 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn1401
func Fn1401(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1646 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1668 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1668
func Fn1668(*base.Module, int64) int32
//go:linkname Fn1775 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1775
func Fn1775(*base.Module) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1777
func Fn1777(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn1804 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn1804
func Fn1804(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn1809 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1809
func Fn1809(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1812 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn1812
func Fn1812(*base.Module, int32, int32, int32) int32
//go:linkname Fn1824 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1824
func Fn1824(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn2067 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2067
func Fn2067(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2095 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn2095
func Fn2095(*base.Module, int32, int32) int32
//go:linkname Fn2104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2104
func Fn2104(*base.Module, int32) int32
//go:linkname Fn2105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2140 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2140
func Fn2140(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2153 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2153
func Fn2153(*base.Module, int32) int32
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
//go:linkname Fn2178 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2178
func Fn2178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2207 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2207
func Fn2207(*base.Module, int32) int32
//go:linkname Fn2255 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn2255
func Fn2255(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2357 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2357
func Fn2357(*base.Module, int32) int32
//go:linkname Fn2360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2360
func Fn2360(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2367 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2367
func Fn2367(*base.Module, int32) int32
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2415 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2415
func Fn2415(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2460 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2528 github.com/rin2yh/fastapi-go/internal/guest/p46.Fn2528
func Fn2528(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2566 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2566
func Fn2566(*base.Module, int32) int32
//go:linkname Fn2574 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2617 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2617
func Fn2617(*base.Module, int32)
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2641 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn2641
func Fn2641(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2984 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn2984
func Fn2984(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2985 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2985
func Fn2985(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2993 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2993
func Fn2993(*base.Module, int32)
//go:linkname Fn2995 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn2997 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2997
func Fn2997(*base.Module, int32)
//go:linkname Fn3005 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3005
func Fn3005(*base.Module, int32, int32, int32) int32
//go:linkname Fn3010 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3010
func Fn3010(*base.Module, int32) int32
//go:linkname Fn3038 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3038
func Fn3038(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3052
func Fn3052(*base.Module, int32, int32, int32) int32
//go:linkname Fn3053 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3053
func Fn3053(*base.Module, int32, int32)
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3064
func Fn3064(*base.Module, int32, int32, int32) int32
//go:linkname Fn3074 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3074
func Fn3074(*base.Module, int32) int32
//go:linkname Fn3104 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn3104
func Fn3104(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3112 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn3112
func Fn3112(*base.Module, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3114
func Fn3114(*base.Module, int32) int32
//go:linkname Fn3122 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3122
func Fn3122(*base.Module, int32, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3362 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3362
func Fn3362(*base.Module, int32, int32) int32
//go:linkname Fn3365 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3365
func Fn3365(*base.Module, int32, int32) int32
//go:linkname Fn3418 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn3418
func Fn3418(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3486 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn3486
func Fn3486(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3722
func Fn3722(*base.Module, int32, int32) int32
//go:linkname Fn3725 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn3725
func Fn3725(*base.Module, int32, int32, int32) int32
//go:linkname Fn3777 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn3777
func Fn3777(*base.Module) int32
//go:linkname Fn3779 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3779
func Fn3779(*base.Module, int32) int32
//go:linkname Fn3780 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn3780
func Fn3780(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4114 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4114
func Fn4114(*base.Module, int32, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4116
func Fn4116(*base.Module) int32
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4117
func Fn4117(*base.Module, int32, int32) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
//go:linkname Fn4130 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4130
func Fn4130(*base.Module, int32)
//go:linkname Fn4133 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4135 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4135
func Fn4135(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4160 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn4160
func Fn4160(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4217 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4217
func Fn4217(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4220
func Fn4220(*base.Module, int32, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4243 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4243
func Fn4243(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4335 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn4335
func Fn4335(*base.Module, int32, int32, int32) int32
//go:linkname Fn4338 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn4338
func Fn4338(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4366 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4366
func Fn4366(*base.Module, int32, int32, int32) int32
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4610 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4646 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4646
func Fn4646(*base.Module, int32, int32) int32
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4653 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4653
func Fn4653(*base.Module, int32, int32, int32) int32
//go:linkname Fn4673 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4673
func Fn4673(*base.Module, int32, int32, int32)
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn4734
func Fn4734(*base.Module, int32) int32
//go:linkname Fn4737 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4737
func Fn4737(*base.Module, int32, int32, int32)
//go:linkname Fn4774 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4774
func Fn4774(*base.Module, int32) int32
//go:linkname Fn4780 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4780
func Fn4780(*base.Module, int32)
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4842 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn4842
func Fn4842(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4869 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4869
func Fn4869(*base.Module, int64) int64
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5114 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5114
func Fn5114(*base.Module) int32
//go:linkname Fn5122 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5122
func Fn5122(*base.Module, int32, int64, int32) int32
//go:linkname Fn5124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5124
func Fn5124(*base.Module, int32, int32) int32
//go:linkname Fn5135 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn5135
func Fn5135(*base.Module, int32) int32
//go:linkname Fn5196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn5196
func Fn5196(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn5254 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn5254
func Fn5254(*base.Module, int32, int32, int32) int32
//go:linkname Fn5692 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn5692
func Fn5692(*base.Module, int32, int32, int32) int32
//go:linkname Fn5724 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn5724
func Fn5724(*base.Module, int32) int32
//go:linkname Fn6205 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn6205
func Fn6205(*base.Module, int32, int32, int32) int32
//go:linkname Fn6208 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn6208
func Fn6208(*base.Module, int32)
//go:linkname Fn6249 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn6249
func Fn6249(*base.Module, int32) int32
//go:linkname Fn6922 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn6922
func Fn6922(*base.Module) int32
//go:linkname Fn6953 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7122 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7122
func Fn7122(*base.Module, int32)
//go:linkname Fn7259 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn7259
func Fn7259(*base.Module, int32, int32) int64
//go:linkname Fn7385 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7385
func Fn7385(*base.Module, int32, int32, int32) int32
//go:linkname Fn7387 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn7387
func Fn7387(*base.Module, int32, int64, int32) int64
//go:linkname Fn7388 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7388
func Fn7388(*base.Module, int32, int32, int32) int32
//go:linkname Fn8202 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn8202
func Fn8202(*base.Module, int32, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8211 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8211
func Fn8211(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8213 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8213
func Fn8213(*base.Module, int32, int64)
//go:linkname Fn8312 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8312
func Fn8312(*base.Module, int32, int32)
//go:linkname Fn8434 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn8434
func Fn8434(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8538 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn8538
func Fn8538(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn8565 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8565
func Fn8565(*base.Module, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8566
func Fn8566(*base.Module, int32, int32)
//go:linkname Fn8586 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8586
func Fn8586(*base.Module, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8630
func Fn8630(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8823 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8823
func Fn8823(*base.Module, int32, int32, int32)
//go:linkname Fn8825 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8825
func Fn8825(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8984
func Fn8984(*base.Module, int32) int32
//go:linkname Fn9028 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9028
func Fn9028(*base.Module, int32)
//go:linkname Fn9150 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9150
func Fn9150(*base.Module, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9331 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9331
func Fn9331(*base.Module, int32, int32, int32)
//go:linkname Fn9337 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9337
func Fn9337(*base.Module, int32, int32, int32)
//go:linkname Fn9492 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn9492
func Fn9492(*base.Module, int32, int32, int32)
//go:linkname Fn9509 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn9509
func Fn9509(*base.Module, int32, int32)
//go:linkname Fn9618 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9618
func Fn9618(*base.Module, int32, int32) int32
//go:linkname Fn9629 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn9629
func Fn9629(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9631 github.com/rin2yh/fastapi-go/internal/guest/p29.Fn9631
func Fn9631(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9635 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn9635
func Fn9635(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9639 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9639
func Fn9639(*base.Module, int32)
//go:linkname Fn9640 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9640
func Fn9640(*base.Module, int32)
//go:linkname Fn10194 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10194
func Fn10194(*base.Module, int32, int32, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10239 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn10239
func Fn10239(*base.Module, int32, int32)
//go:linkname Fn10240 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn10240
func Fn10240(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10242 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10242
func Fn10242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10363 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn10363
func Fn10363(*base.Module, int32, int32)
//go:linkname Fn10552 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10552
func Fn10552(*base.Module, int32, int32)
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10585 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10585
func Fn10585(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10588 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn10588
func Fn10588(*base.Module, int32, int32, int32)
//go:linkname Fn10626 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn10626
func Fn10626(*base.Module, int32, int32, int32)
//go:linkname Fn10715 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn10715
func Fn10715(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10903 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10903
func Fn10903(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11154 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11154
func Fn11154(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11377 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn11377
func Fn11377(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11378 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn11378
func Fn11378(*base.Module, int32, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11418 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn11418
func Fn11418(*base.Module, int32, int32)
//go:linkname Fn11604 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn11604
func Fn11604(*base.Module, int32, int32, int32)
//go:linkname Fn11606 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn11606
func Fn11606(*base.Module, int32, int32)
//go:linkname Fn11609 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn11609
func Fn11609(*base.Module, int32, int32, int32)
//go:linkname Fn11623 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn11623
func Fn11623(*base.Module, int32, int32, int32)
//go:linkname Fn11656 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn11656
func Fn11656(*base.Module, int32)
//go:linkname Fn11894 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn11894
func Fn11894(*base.Module, int32, int32, int32)
//go:linkname Fn12273 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12273
func Fn12273(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12293 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn12293
func Fn12293(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12476 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12476
func Fn12476(*base.Module, int32) int32
//go:linkname Fn12477 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12477
func Fn12477(*base.Module, int32, int32) int32
//go:linkname Fn12487 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12487
func Fn12487(*base.Module) int32
//go:linkname Fn12543 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn12543
func Fn12543(*base.Module, int32, int32) int32
//go:linkname Fn12545 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12545
func Fn12545(*base.Module) int32
//go:linkname Fn12549 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn12549
func Fn12549(*base.Module, int32, int32) int32
//go:linkname Fn12580 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12580
func Fn12580(*base.Module, float64, int32) float64
//go:linkname Fn12582 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12582
func Fn12582(*base.Module, float64, int32) float64
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12691 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12691
func Fn12691(*base.Module, int32, int32) int32
//go:linkname Fn12721 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12721
func Fn12721(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12724 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12724
func Fn12724(*base.Module, int32)
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
