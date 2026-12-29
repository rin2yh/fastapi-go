//go:build !arm64 && !amd64

package p62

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
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn138 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn138
func Fn138(*base.Module, int32, int32, int32) int32
//go:linkname Fn149 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn149
func Fn149(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn154 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn154
func Fn154(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn192 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn294 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn294
func Fn294(*base.Module, int32) int32
//go:linkname Fn295 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn295
func Fn295(*base.Module, int32) int32
//go:linkname Fn297 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn297
func Fn297(*base.Module, int32) int32
//go:linkname Fn485 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn485
func Fn485(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn524 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn532 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn532
func Fn532(*base.Module, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn740 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn746 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn746
func Fn746(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn780 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn780
func Fn780(*base.Module, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn861
func Fn861(*base.Module, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn869 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn869
func Fn869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn882 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn882
func Fn882(*base.Module, int32, int32) int32
//go:linkname Fn919 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn919
func Fn919(*base.Module, int32) int32
//go:linkname Fn921 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn921
func Fn921(*base.Module, int32) int32
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1320 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1320
func Fn1320(*base.Module, int32, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1540 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn1540
func Fn1540(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1558 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1646 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1650 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1650
func Fn1650(*base.Module, int64) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1656 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1661 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1661
func Fn1661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1662 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1662
func Fn1662(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1669 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1822 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1822
func Fn1822(*base.Module, int32, int32, int32) int32
//go:linkname Fn1831 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1831
func Fn1831(*base.Module, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn2141 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2153 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2180 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn2180
func Fn2180(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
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
//go:linkname Fn2567 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2591 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn2591
func Fn2591(*base.Module, int32, int32) int32
//go:linkname Fn2608 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3011 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3047 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn3047
func Fn3047(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3054 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3056 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn3093
func Fn3093(*base.Module, int32, int32, int32) int32
//go:linkname Fn3101 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3101
func Fn3101(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3102 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3102
func Fn3102(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn3113
func Fn3113(*base.Module, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3123 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3123
func Fn3123(*base.Module, int32, int32, int32) int32
//go:linkname Fn3138 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3138
func Fn3138(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3139 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn3139
func Fn3139(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3165 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn3165
func Fn3165(*base.Module, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3238 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn3238
func Fn3238(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3239 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn3239
func Fn3239(*base.Module, int32, int32, int32)
//go:linkname Fn3240 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn3240
func Fn3240(*base.Module, int32, int32, int32) int32
//go:linkname Fn3366 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3366
func Fn3366(*base.Module, int32, int32) int32
//go:linkname Fn3420 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn3420
func Fn3420(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3505 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3505
func Fn3505(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3506 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3506
func Fn3506(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3806 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3806
func Fn3806(*base.Module, int32) int32
//go:linkname Fn3828 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3853 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn3853
func Fn3853(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3892 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn3892
func Fn3892(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3914 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3914
func Fn3914(*base.Module, int32, int32) int32
//go:linkname Fn3916 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3916
func Fn3916(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4161 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn4161
func Fn4161(*base.Module, int32, int32, int32, int32, int32, int32)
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
//go:linkname Fn4396 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4397 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn4397
func Fn4397(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4398 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn4398
func Fn4398(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4404 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn4404
func Fn4404(*base.Module, int32, int32, int32) int32
//go:linkname Fn4405 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4405
func Fn4405(*base.Module, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4651 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4651
func Fn4651(*base.Module, int32, int32) int32
//go:linkname Fn4663 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4663
func Fn4663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4699 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4699
func Fn4699(*base.Module, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4775 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4775
func Fn4775(*base.Module, int32) int32
//go:linkname Fn4805 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn5027 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn5027
func Fn5027(*base.Module, int32, int32) int32
//go:linkname Fn5114 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5114
func Fn5114(*base.Module) int64
//go:linkname Fn5137 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn5137
func Fn5137(*base.Module, int32, int32, int32)
//go:linkname Fn5140 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn5140
func Fn5140(*base.Module, int32, int32, int32) int32
//go:linkname Fn5649 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn5649
func Fn5649(*base.Module, int32, int32, int32) int32
//go:linkname Fn5666 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn5666
func Fn5666(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5677 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn5677
func Fn5677(*base.Module, int32, int32, int32) int32
//go:linkname Fn6206 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn6206
func Fn6206(*base.Module, int32, int32, int32) int32
//go:linkname Fn6209 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn6209
func Fn6209(*base.Module, int32)
//go:linkname Fn6954 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6954
func Fn6954(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6979 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn6979
func Fn6979(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn6980 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn6980
func Fn6980(*base.Module, int32, int32) int32
//go:linkname Fn7010 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn7010
func Fn7010(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7045 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn7045
func Fn7045(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7046 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn7046
func Fn7046(*base.Module, int32, int32, int32) int32
//go:linkname Fn8305 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8305
func Fn8305(*base.Module, int32, int32) int32
//go:linkname Fn8340 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn8340
func Fn8340(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8341 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8341
func Fn8341(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8346 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn8346
func Fn8346(*base.Module, int32, int32, int32, int32, int32, int32, int32)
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
//go:linkname Fn8612 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8612
func Fn8612(*base.Module, int32)
//go:linkname Fn8614 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8614
func Fn8614(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8620 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8620
func Fn8620(*base.Module, int32)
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
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8687
func Fn8687(*base.Module, int32, int32)
//go:linkname Fn8711 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8711
func Fn8711(*base.Module, int32) int32
//go:linkname Fn8712 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8712
func Fn8712(*base.Module, int32) int32
//go:linkname Fn8813 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8813
func Fn8813(*base.Module, int32)
//go:linkname Fn8826 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8826
func Fn8826(*base.Module, int32, int32, int32)
//go:linkname Fn8832 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn8832
func Fn8832(*base.Module, int32, int32)
//go:linkname Fn8865 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8865
func Fn8865(*base.Module, int32)
//go:linkname Fn8925 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8925
func Fn8925(*base.Module, int32)
//go:linkname Fn8968 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8968
func Fn8968(*base.Module, int32)
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn8984
func Fn8984(*base.Module, int32, int32, int32)
//go:linkname Fn8985 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8985
func Fn8985(*base.Module, int32)
//go:linkname Fn8986 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8986
func Fn8986(*base.Module, int32, int32, int32)
//go:linkname Fn8990 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8990
func Fn8990(*base.Module, int32, int32) int32
//go:linkname Fn9152 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9152
func Fn9152(*base.Module, int32, int32) int32
//go:linkname Fn9157 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9157
func Fn9157(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9191 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9191
func Fn9191(*base.Module, int32, int32)
//go:linkname Fn9192 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn9192
func Fn9192(*base.Module, int32, int32, int32)
//go:linkname Fn9369 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9369
func Fn9369(*base.Module, int32, int32)
//go:linkname Fn9370 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9370
func Fn9370(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9399 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn9399
func Fn9399(*base.Module, int32, int32, int32)
//go:linkname Fn9428 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn9428
func Fn9428(*base.Module, int32, int32)
//go:linkname Fn9465 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9465
func Fn9465(*base.Module, int32, int32, int32)
//go:linkname Fn9486 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn9486
func Fn9486(*base.Module, int32, int32) int32
//go:linkname Fn9633 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn9633
func Fn9633(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9634
func Fn9634(*base.Module, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9638
func Fn9638(*base.Module, int32, int32)
//go:linkname Fn9715 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9715
func Fn9715(*base.Module, int32, int32, int32)
//go:linkname Fn9751 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9751
func Fn9751(*base.Module, int32)
//go:linkname Fn10070 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn10070
func Fn10070(*base.Module, int32, int32, int32)
//go:linkname Fn10114 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn10114
func Fn10114(*base.Module, int32, int32)
//go:linkname Fn10115 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10115
func Fn10115(*base.Module, int32, int32)
//go:linkname Fn10117 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn10117
func Fn10117(*base.Module, int32, int32)
//go:linkname Fn10118 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10118
func Fn10118(*base.Module, int32, int32, int32)
//go:linkname Fn10119 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn10119
func Fn10119(*base.Module, int32, int32, int32)
//go:linkname Fn10158 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn10158
func Fn10158(*base.Module, int32, int64)
//go:linkname Fn10187 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10187
func Fn10187(*base.Module, int32, int32, int32)
//go:linkname Fn10266 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10266
func Fn10266(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10269 github.com/rin2yh/fastapi-go/internal/guest/p37.Fn10269
func Fn10269(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10271 github.com/rin2yh/fastapi-go/internal/guest/p14.Fn10271
func Fn10271(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10272 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn10272
func Fn10272(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10273 github.com/rin2yh/fastapi-go/internal/guest/p20.Fn10273
func Fn10273(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10275 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10275
func Fn10275(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10277 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn10277
func Fn10277(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10279 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10279
func Fn10279(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10280 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn10280
func Fn10280(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10281 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn10281
func Fn10281(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10282 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn10282
func Fn10282(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10283 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn10283
func Fn10283(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10284 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn10284
func Fn10284(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10285 github.com/rin2yh/fastapi-go/internal/guest/p29.Fn10285
func Fn10285(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10286 github.com/rin2yh/fastapi-go/internal/guest/p14.Fn10286
func Fn10286(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10287 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn10287
func Fn10287(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10288 github.com/rin2yh/fastapi-go/internal/guest/p22.Fn10288
func Fn10288(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10289 github.com/rin2yh/fastapi-go/internal/guest/p17.Fn10289
func Fn10289(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10290 github.com/rin2yh/fastapi-go/internal/guest/p18.Fn10290
func Fn10290(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10292 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn10292
func Fn10292(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10293 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn10293
func Fn10293(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10294 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn10294
func Fn10294(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10295 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn10295
func Fn10295(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10296 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn10296
func Fn10296(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10298 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn10298
func Fn10298(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10300 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn10300
func Fn10300(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10301 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn10301
func Fn10301(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10302 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn10302
func Fn10302(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10303 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn10303
func Fn10303(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10305 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn10305
func Fn10305(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10306 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn10306
func Fn10306(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10307 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn10307
func Fn10307(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10308 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn10308
func Fn10308(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10309 github.com/rin2yh/fastapi-go/internal/guest/p29.Fn10309
func Fn10309(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10310 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn10310
func Fn10310(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10311 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn10311
func Fn10311(*base.Module, int32, int32, int32)
//go:linkname Fn10312 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn10312
func Fn10312(*base.Module, int32, int32, int32)
//go:linkname Fn10314 github.com/rin2yh/fastapi-go/internal/guest/p18.Fn10314
func Fn10314(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10315 github.com/rin2yh/fastapi-go/internal/guest/p6.Fn10315
func Fn10315(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10316 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn10316
func Fn10316(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10319 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn10319
func Fn10319(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10321 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn10321
func Fn10321(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10322 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn10322
func Fn10322(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10323 github.com/rin2yh/fastapi-go/internal/guest/p27.Fn10323
func Fn10323(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10324 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn10324
func Fn10324(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10325 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn10325
func Fn10325(*base.Module, int32, int32, int32)
//go:linkname Fn10326 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10326
func Fn10326(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10327 github.com/rin2yh/fastapi-go/internal/guest/p5.Fn10327
func Fn10327(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10331 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn10331
func Fn10331(*base.Module, int32, int32, int32)
//go:linkname Fn10340 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10340
func Fn10340(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10343 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn10343
func Fn10343(*base.Module, int32, int32) int32
//go:linkname Fn10351 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10351
func Fn10351(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10353 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn10353
func Fn10353(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10360 github.com/rin2yh/fastapi-go/internal/guest/p17.Fn10360
func Fn10360(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10367 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn10367
func Fn10367(*base.Module, int32, int32)
//go:linkname Fn10376 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10376
func Fn10376(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10377 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn10377
func Fn10377(*base.Module, int32, int32, int32)
//go:linkname Fn10397 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10397
func Fn10397(*base.Module, int32, int32)
//go:linkname Fn10422 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn10422
func Fn10422(*base.Module, int32, int32, int32)
//go:linkname Fn10453 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10453
func Fn10453(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10457 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10457
func Fn10457(*base.Module, int32, int32, int32)
//go:linkname Fn10479 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn10479
func Fn10479(*base.Module, int32, int32)
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn10576 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10576
func Fn10576(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10654 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10654
func Fn10654(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10655 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn10655
func Fn10655(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10656 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn10656
func Fn10656(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10659 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn10659
func Fn10659(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10660 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn10660
func Fn10660(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10662 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10662
func Fn10662(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10664 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn10664
func Fn10664(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10666 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10666
func Fn10666(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10667 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn10667
func Fn10667(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10668 github.com/rin2yh/fastapi-go/internal/guest/p29.Fn10668
func Fn10668(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10669 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn10669
func Fn10669(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10678 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn10678
func Fn10678(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10679 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn10679
func Fn10679(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10680 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn10680
func Fn10680(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10681 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn10681
func Fn10681(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10682 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn10682
func Fn10682(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10686 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn10686
func Fn10686(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10687 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10687
func Fn10687(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10688 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn10688
func Fn10688(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10689 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn10689
func Fn10689(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10691 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn10691
func Fn10691(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10692 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn10692
func Fn10692(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10693 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn10693
func Fn10693(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10694 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn10694
func Fn10694(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10695 github.com/rin2yh/fastapi-go/internal/guest/p46.Fn10695
func Fn10695(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10704 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn10704
func Fn10704(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10706 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn10706
func Fn10706(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10707 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn10707
func Fn10707(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10708 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn10708
func Fn10708(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10709 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn10709
func Fn10709(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10711 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn10711
func Fn10711(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10715 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn10715
func Fn10715(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10718 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10718
func Fn10718(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10721 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn10721
func Fn10721(*base.Module, int32, int32, int32)
//go:linkname Fn10722 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn10722
func Fn10722(*base.Module, int32, int32, int32)
//go:linkname Fn10725 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10725
func Fn10725(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10726 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn10726
func Fn10726(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10948 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn10948
func Fn10948(*base.Module, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11157 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11157
func Fn11157(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11297 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn11297
func Fn11297(*base.Module, int32)
//go:linkname Fn11346 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11346
func Fn11346(*base.Module, int32)
//go:linkname Fn11347 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn11347
func Fn11347(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11395 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11395
func Fn11395(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11485 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11485
func Fn11485(*base.Module, int32, int32)
//go:linkname Fn11567 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn11567
func Fn11567(*base.Module, int32)
//go:linkname Fn11568 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11568
func Fn11568(*base.Module, int32) int32
//go:linkname Fn12063 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12299 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn12299
func Fn12299(*base.Module, int32, int32, int32)
//go:linkname Fn12625 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12692 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12697 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12697
func Fn12697(*base.Module, int32, int32) int32
//go:linkname Fn12717 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12717
func Fn12717(*base.Module, int32, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
//go:linkname Fn12736 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12736
func Fn12736(*base.Module, int32, int64, int64, int64, int64)
