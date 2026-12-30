//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn88 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn138
func Fn138(*base.Module, int32, int32, int32) int32
//go:linkname Fn149 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn149
func Fn149(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn154 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn154
func Fn154(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn294 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn294
func Fn294(*base.Module, int32) int32
//go:linkname Fn295 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn295
func Fn295(*base.Module, int32) int32
//go:linkname Fn297 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn297
func Fn297(*base.Module, int32) int32
//go:linkname Fn485 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn485
func Fn485(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn532 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn532
func Fn532(*base.Module, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn746 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn746
func Fn746(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn780 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn780
func Fn780(*base.Module, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn861
func Fn861(*base.Module, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn869
func Fn869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn882 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn882
func Fn882(*base.Module, int32, int32) int32
//go:linkname Fn919 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn919
func Fn919(*base.Module, int32) int32
//go:linkname Fn921 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn921
func Fn921(*base.Module, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1320 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1320
func Fn1320(*base.Module, int32, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1540 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn1540
func Fn1540(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1650
func Fn1650(*base.Module, int64) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn1661
func Fn1661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1662 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1662
func Fn1662(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1822 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1822
func Fn1822(*base.Module, int32, int32, int32) int32
//go:linkname Fn1831 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1831
func Fn1831(*base.Module, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2153 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2180 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn2180
func Fn2180(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn2591
func Fn2591(*base.Module, int32, int32) int32
//go:linkname Fn2608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3047 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn3047
func Fn3047(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3056 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn3093
func Fn3093(*base.Module, int32, int32, int32) int32
//go:linkname Fn3101 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn3101
func Fn3101(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3102 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3102
func Fn3102(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn3113 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn3113
func Fn3113(*base.Module, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3123 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3123
func Fn3123(*base.Module, int32, int32, int32) int32
//go:linkname Fn3138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3138
func Fn3138(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn3139
func Fn3139(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn3165
func Fn3165(*base.Module, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3238 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn3238
func Fn3238(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3239 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn3239
func Fn3239(*base.Module, int32, int32, int32)
//go:linkname Fn3240 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn3240
func Fn3240(*base.Module, int32, int32, int32) int32
//go:linkname Fn3366 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3366
func Fn3366(*base.Module, int32, int32) int32
//go:linkname Fn3420 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn3420
func Fn3420(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3505
func Fn3505(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3506
func Fn3506(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3806
func Fn3806(*base.Module, int32) int32
//go:linkname Fn3828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3853 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn3853
func Fn3853(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3892 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn3892
func Fn3892(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3914 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn3914
func Fn3914(*base.Module, int32, int32) int32
//go:linkname Fn3916 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn3916
func Fn3916(*base.Module, int32, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn4161
func Fn4161(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4397 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn4397
func Fn4397(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4398 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn4398
func Fn4398(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4404 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn4404
func Fn4404(*base.Module, int32, int32, int32) int32
//go:linkname Fn4405 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4405
func Fn4405(*base.Module, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4651 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4651
func Fn4651(*base.Module, int32, int32) int32
//go:linkname Fn4663 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4663
func Fn4663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4699 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4699
func Fn4699(*base.Module, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4775 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4775
func Fn4775(*base.Module, int32) int32
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn5027 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn5027
func Fn5027(*base.Module, int32, int32) int32
//go:linkname Fn5114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn5114
func Fn5114(*base.Module) int64
//go:linkname Fn5137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn5137
func Fn5137(*base.Module, int32, int32, int32)
//go:linkname Fn5140 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn5140
func Fn5140(*base.Module, int32, int32, int32) int32
//go:linkname Fn5649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn5649
func Fn5649(*base.Module, int32, int32, int32) int32
//go:linkname Fn5666 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn5666
func Fn5666(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5677 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn5677
func Fn5677(*base.Module, int32, int32, int32) int32
//go:linkname Fn6206 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn6206
func Fn6206(*base.Module, int32, int32, int32) int32
//go:linkname Fn6209 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn6209
func Fn6209(*base.Module, int32)
//go:linkname Fn6954 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn6954
func Fn6954(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6979 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn6979
func Fn6979(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn6980 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn6980
func Fn6980(*base.Module, int32, int32) int32
//go:linkname Fn7010 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn7010
func Fn7010(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7045 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn7045
func Fn7045(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7046 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn7046
func Fn7046(*base.Module, int32, int32, int32) int32
//go:linkname Fn8305 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8305
func Fn8305(*base.Module, int32, int32) int32
//go:linkname Fn8340 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn8340
func Fn8340(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8341
func Fn8341(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn8346
func Fn8346(*base.Module, int32, int32, int32, int32, int32, int32, int32)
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
//go:linkname Fn8570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8570
func Fn8570(*base.Module, int32)
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8571
func Fn8571(*base.Module, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8616 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8616
func Fn8616(*base.Module, int32)
//go:linkname Fn8618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8618
func Fn8618(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8624
func Fn8624(*base.Module, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8634
func Fn8634(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn8714 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8714
func Fn8714(*base.Module, int32) int32
//go:linkname Fn8715 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8715
func Fn8715(*base.Module, int32) int32
//go:linkname Fn8816 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8816
func Fn8816(*base.Module, int32)
//go:linkname Fn8829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8829
func Fn8829(*base.Module, int32, int32, int32)
//go:linkname Fn8835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn8835
func Fn8835(*base.Module, int32, int32)
//go:linkname Fn8868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8868
func Fn8868(*base.Module, int32)
//go:linkname Fn8928 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8928
func Fn8928(*base.Module, int32)
//go:linkname Fn8971 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8971
func Fn8971(*base.Module, int32)
//go:linkname Fn8987 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn8987
func Fn8987(*base.Module, int32, int32, int32)
//go:linkname Fn8988 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn8988
func Fn8988(*base.Module, int32)
//go:linkname Fn8989 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn8989
func Fn8989(*base.Module, int32, int32, int32)
//go:linkname Fn8993 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8993
func Fn8993(*base.Module, int32, int32) int32
//go:linkname Fn9155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9155
func Fn9155(*base.Module, int32, int32) int32
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9194 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn9194
func Fn9194(*base.Module, int32, int32)
//go:linkname Fn9195 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p44.Fn9195
func Fn9195(*base.Module, int32, int32, int32)
//go:linkname Fn9372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9372
func Fn9372(*base.Module, int32, int32)
//go:linkname Fn9373 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn9373
func Fn9373(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9402 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn9402
func Fn9402(*base.Module, int32, int32, int32)
//go:linkname Fn9431 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn9431
func Fn9431(*base.Module, int32, int32)
//go:linkname Fn9468 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9468
func Fn9468(*base.Module, int32, int32, int32)
//go:linkname Fn9489 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn9489
func Fn9489(*base.Module, int32, int32) int32
//go:linkname Fn9636 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn9636
func Fn9636(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9641
func Fn9641(*base.Module, int32, int32)
//go:linkname Fn9718 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9718
func Fn9718(*base.Module, int32, int32, int32)
//go:linkname Fn9754 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9754
func Fn9754(*base.Module, int32)
//go:linkname Fn10073 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn10073
func Fn10073(*base.Module, int32, int32, int32)
//go:linkname Fn10117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn10117
func Fn10117(*base.Module, int32, int32)
//go:linkname Fn10118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn10118
func Fn10118(*base.Module, int32, int32)
//go:linkname Fn10120 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn10120
func Fn10120(*base.Module, int32, int32)
//go:linkname Fn10121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10121
func Fn10121(*base.Module, int32, int32, int32)
//go:linkname Fn10122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn10122
func Fn10122(*base.Module, int32, int32, int32)
//go:linkname Fn10161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn10161
func Fn10161(*base.Module, int32, int64)
//go:linkname Fn10190 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn10190
func Fn10190(*base.Module, int32, int32, int32)
//go:linkname Fn10269 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn10269
func Fn10269(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn10272
func Fn10272(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10274 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p14.Fn10274
func Fn10274(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10275 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p58.Fn10275
func Fn10275(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10276 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p20.Fn10276
func Fn10276(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10278 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10278
func Fn10278(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10280 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn10280
func Fn10280(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10282 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn10282
func Fn10282(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10283 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn10283
func Fn10283(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10284 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p32.Fn10284
func Fn10284(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10285 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn10285
func Fn10285(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10286 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn10286
func Fn10286(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10287 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn10287
func Fn10287(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10288 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p29.Fn10288
func Fn10288(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10289 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p14.Fn10289
func Fn10289(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10290 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p24.Fn10290
func Fn10290(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10291 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p22.Fn10291
func Fn10291(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10292 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p17.Fn10292
func Fn10292(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10293 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p18.Fn10293
func Fn10293(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10295 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn10295
func Fn10295(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10296 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn10296
func Fn10296(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10297 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn10297
func Fn10297(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10298 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn10298
func Fn10298(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10299 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn10299
func Fn10299(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10301 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn10301
func Fn10301(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10303 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn10303
func Fn10303(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10304 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn10304
func Fn10304(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10305 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn10305
func Fn10305(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10306 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn10306
func Fn10306(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10308 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn10308
func Fn10308(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10309 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn10309
func Fn10309(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10310 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn10310
func Fn10310(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10311 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn10311
func Fn10311(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10312 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p29.Fn10312
func Fn10312(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10313 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn10313
func Fn10313(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10314 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn10314
func Fn10314(*base.Module, int32, int32, int32)
//go:linkname Fn10315 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn10315
func Fn10315(*base.Module, int32, int32, int32)
//go:linkname Fn10317 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p18.Fn10317
func Fn10317(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10318 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p6.Fn10318
func Fn10318(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10319 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn10319
func Fn10319(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10322 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn10322
func Fn10322(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10324 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn10324
func Fn10324(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10325 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn10325
func Fn10325(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10326 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p27.Fn10326
func Fn10326(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10327 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn10327
func Fn10327(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10328 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn10328
func Fn10328(*base.Module, int32, int32, int32)
//go:linkname Fn10329 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn10329
func Fn10329(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10330 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p5.Fn10330
func Fn10330(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10334 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn10334
func Fn10334(*base.Module, int32, int32, int32)
//go:linkname Fn10343 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn10343
func Fn10343(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn10346
func Fn10346(*base.Module, int32, int32) int32
//go:linkname Fn10354 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10354
func Fn10354(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10356 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn10356
func Fn10356(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p17.Fn10363
func Fn10363(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10370 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn10370
func Fn10370(*base.Module, int32, int32)
//go:linkname Fn10379 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10379
func Fn10379(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10380 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn10380
func Fn10380(*base.Module, int32, int32, int32)
//go:linkname Fn10400 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10400
func Fn10400(*base.Module, int32, int32)
//go:linkname Fn10425 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn10425
func Fn10425(*base.Module, int32, int32, int32)
//go:linkname Fn10456 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10456
func Fn10456(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10460
func Fn10460(*base.Module, int32, int32, int32)
//go:linkname Fn10482 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn10482
func Fn10482(*base.Module, int32, int32)
//go:linkname Fn10559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn10559
func Fn10559(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10579 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10579
func Fn10579(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn10657
func Fn10657(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10658 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn10658
func Fn10658(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10659 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn10659
func Fn10659(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10662 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn10662
func Fn10662(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10663 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn10663
func Fn10663(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10665
func Fn10665(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn10667
func Fn10667(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10669
func Fn10669(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn10670
func Fn10670(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10671 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p29.Fn10671
func Fn10671(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p34.Fn10672
func Fn10672(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10681 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn10681
func Fn10681(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn10682
func Fn10682(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10683 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn10683
func Fn10683(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10684 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn10684
func Fn10684(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn10685
func Fn10685(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10689 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p58.Fn10689
func Fn10689(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn10690
func Fn10690(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10691 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn10691
func Fn10691(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn10692
func Fn10692(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10694 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn10694
func Fn10694(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn10695
func Fn10695(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10696 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn10696
func Fn10696(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10697 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn10697
func Fn10697(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p46.Fn10698
func Fn10698(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10707 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn10707
func Fn10707(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10709 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn10709
func Fn10709(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10710 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn10710
func Fn10710(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10711 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn10711
func Fn10711(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10712 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn10712
func Fn10712(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10714 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn10714
func Fn10714(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10718 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn10718
func Fn10718(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10721
func Fn10721(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10724 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn10724
func Fn10724(*base.Module, int32, int32, int32)
//go:linkname Fn10725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn10725
func Fn10725(*base.Module, int32, int32, int32)
//go:linkname Fn10728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn10728
func Fn10728(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10729 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn10729
func Fn10729(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10951 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn10951
func Fn10951(*base.Module, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn11158
func Fn11158(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11297 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn11297
func Fn11297(*base.Module, int32)
//go:linkname Fn11346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn11346
func Fn11346(*base.Module, int32)
//go:linkname Fn11347 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn11347
func Fn11347(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11395 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11395
func Fn11395(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11485 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11485
func Fn11485(*base.Module, int32, int32)
//go:linkname Fn11567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn11567
func Fn11567(*base.Module, int32)
//go:linkname Fn11568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn11568
func Fn11568(*base.Module, int32) int32
//go:linkname Fn12063 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12299 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn12299
func Fn12299(*base.Module, int32, int32, int32)
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12697 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12697
func Fn12697(*base.Module, int32, int32) int32
//go:linkname Fn12717 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn12717
func Fn12717(*base.Module, int32, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12730 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
//go:linkname Fn12736 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12736
func Fn12736(*base.Module, int32, int64, int64, int64, int64)
