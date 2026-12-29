//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn142 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn145 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn145
func Fn145(*base.Module, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn171 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn237 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn237
func Fn237(*base.Module, int32) int32
//go:linkname Fn348 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn348
func Fn348(*base.Module, int32) int32
//go:linkname Fn501 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn513 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn513
func Fn513(*base.Module, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn532 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn532
func Fn532(*base.Module, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn586 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn880 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn880
func Fn880(*base.Module, int32, int32) int32
//go:linkname Fn882 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn882
func Fn882(*base.Module, int32, int32) int32
//go:linkname Fn1102 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1102
func Fn1102(*base.Module, int32, int32)
//go:linkname Fn1104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1104
func Fn1104(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1558 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1567 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1569 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1569
func Fn1569(*base.Module, int32, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1575 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1575
func Fn1575(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1656 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1662 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1662
func Fn1662(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1695 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1695
func Fn1695(*base.Module, int32, int32) float64
//go:linkname Fn1709 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn1709
func Fn1709(*base.Module, int32, int32) int32
//go:linkname Fn1789 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn1789
func Fn1789(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1804 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1804
func Fn1804(*base.Module, int32, int32, int32) int32
//go:linkname Fn1830 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn1830
func Fn1830(*base.Module, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn2105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2106 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2106
func Fn2106(*base.Module, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2155 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn2155
func Fn2155(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2171 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2216 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn2216
func Fn2216(*base.Module, int32)
//go:linkname Fn2220 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2220
func Fn2220(*base.Module, int32)
//go:linkname Fn2221 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2221
func Fn2221(*base.Module, int32)
//go:linkname Fn2223 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2223
func Fn2223(*base.Module, int32, int32, int32) int32
//go:linkname Fn2224 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2224
func Fn2224(*base.Module, int32, int32)
//go:linkname Fn2228 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2228
func Fn2228(*base.Module, int32, int32)
//go:linkname Fn2230 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn2230
func Fn2230(*base.Module, int32, int32)
//go:linkname Fn2231 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn2231
func Fn2231(*base.Module, int32, int32, int32) int32
//go:linkname Fn2238 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2238
func Fn2238(*base.Module, int32)
//go:linkname Fn2280 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2280
func Fn2280(*base.Module)
//go:linkname Fn2281 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn2281
func Fn2281(*base.Module)
//go:linkname Fn2282 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2282
func Fn2282(*base.Module) int32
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
//go:linkname Fn2547 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn2547
func Fn2547(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2608 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2619 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2619
func Fn2619(*base.Module, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2626
func Fn2626(*base.Module, int32, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2629 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2629
func Fn2629(*base.Module, int32, int32, int32) int32
//go:linkname Fn2642 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn2642
func Fn2642(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2678 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2678
func Fn2678(*base.Module, int32) int32
//go:linkname Fn2994 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3006 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3006
func Fn3006(*base.Module, int32, int32, int32) int32
//go:linkname Fn3007 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3007
func Fn3007(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3047 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn3047
func Fn3047(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3065 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3074 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn3074
func Fn3074(*base.Module, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3169 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3169
func Fn3169(*base.Module, int32, int32) int32
//go:linkname Fn3176 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn3176
func Fn3176(*base.Module, int32, int32)
//go:linkname Fn3416 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3418 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3418
func Fn3418(*base.Module, int32, int32, int32) int32
//go:linkname Fn3540 github.com/rin2yh/fastapi-go/internal/guest/p27.Fn3540
func Fn3540(*base.Module, int32, int32) int32
//go:linkname Fn3546 github.com/rin2yh/fastapi-go/internal/guest/p6.Fn3546
func Fn3546(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3723 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3723
func Fn3723(*base.Module, int32, int32) int32
//go:linkname Fn3784 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3784
func Fn3784(*base.Module, int32, int32) int32
//go:linkname Fn3828 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3870 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn3870
func Fn3870(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3919 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn3919
func Fn3919(*base.Module, int32)
//go:linkname Fn3954 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3954
func Fn3954(*base.Module, int32, int32) int32
//go:linkname Fn4048 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn4048
func Fn4048(*base.Module, int32) int32
//go:linkname Fn4054 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn4054
func Fn4054(*base.Module, int32) int32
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
//go:linkname Fn4109 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4109
func Fn4109(*base.Module, int32)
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
//go:linkname Fn4119 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4120 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4120
func Fn4120(*base.Module, int32, int32, int32)
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32, int32) int32
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4130 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4130
func Fn4130(*base.Module, int32, int32)
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4139 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4141 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4141
func Fn4141(*base.Module, int32) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4149 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4149
func Fn4149(*base.Module, int32, int32, int32) int32
//go:linkname Fn4155 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4219
func Fn4219(*base.Module, int32)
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
//go:linkname Fn4282 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4282
func Fn4282(*base.Module, int32) int32
//go:linkname Fn4467 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn4467
func Fn4467(*base.Module, int32)
//go:linkname Fn4546 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4546
func Fn4546(*base.Module, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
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
//go:linkname Fn4723 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4758 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn4758
func Fn4758(*base.Module, int32, int32, int64, int32)
//go:linkname Fn4763 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4763
func Fn4763(*base.Module, int32, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4796 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4796
func Fn4796(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn5016 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn5016
func Fn5016(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5146 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn5146
func Fn5146(*base.Module, int32, int32, int32)
//go:linkname Fn5147 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn5147
func Fn5147(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5242 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5242
func Fn5242(*base.Module, int32, int32, int32) int32
//go:linkname Fn5250 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn5250
func Fn5250(*base.Module, int32, int32, int32) int32
//go:linkname Fn6694 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn6694
func Fn6694(*base.Module, int32, int32, int32) int32
//go:linkname Fn6812 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn6812
func Fn6812(*base.Module, int32, int32) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn6923
func Fn6923(*base.Module) int32
//go:linkname Fn6924 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn6980 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn6980
func Fn6980(*base.Module, int32, int32) int32
//go:linkname Fn6983 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn6983
func Fn6983(*base.Module, int32) int32
//go:linkname Fn7466 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn7466
func Fn7466(*base.Module, int32) int32
//go:linkname Fn8230 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8230
func Fn8230(*base.Module, int32, int32, int32) int32
//go:linkname Fn8346 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn8346
func Fn8346(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8362 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8362
func Fn8362(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn8563 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8563
func Fn8563(*base.Module, int32, int32, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8567 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8567
func Fn8567(*base.Module, int32, int32)
//go:linkname Fn8569 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8569
func Fn8569(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8595
func Fn8595(*base.Module, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8605 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn8605
func Fn8605(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8612 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8612
func Fn8612(*base.Module, int32)
//go:linkname Fn8620 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8620
func Fn8620(*base.Module, int32)
//go:linkname Fn8622 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8622
func Fn8622(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8638 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8638
func Fn8638(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8639 github.com/rin2yh/fastapi-go/internal/guest/p14.Fn8639
func Fn8639(*base.Module, int32, int32, int32)
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8675 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8675
func Fn8675(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8714 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8714
func Fn8714(*base.Module, int32) int32
//go:linkname Fn8813 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8813
func Fn8813(*base.Module, int32)
//go:linkname Fn8821 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn8821
func Fn8821(*base.Module, int32) int32
//go:linkname Fn8865 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8865
func Fn8865(*base.Module, int32)
//go:linkname Fn8918 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn8918
func Fn8918(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8979 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8979
func Fn8979(*base.Module, int32, int32, int32)
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn8984
func Fn8984(*base.Module, int32, int32, int32)
//go:linkname Fn8985 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8985
func Fn8985(*base.Module, int32)
//go:linkname Fn8986 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8986
func Fn8986(*base.Module, int32, int32, int32)
//go:linkname Fn8990 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8990
func Fn8990(*base.Module, int32, int32) int32
//go:linkname Fn8994 github.com/rin2yh/fastapi-go/internal/guest/p10.Fn8994
func Fn8994(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8995 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn8995
func Fn8995(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8999 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8999
func Fn8999(*base.Module, int32, int32)
//go:linkname Fn9081 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9081
func Fn9081(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9109 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9109
func Fn9109(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9142
func Fn9142(*base.Module, int32, int32, int32)
//go:linkname Fn9182 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9182
func Fn9182(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9213 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9213
func Fn9213(*base.Module, int32, int32, int32) int32
//go:linkname Fn9223 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9223
func Fn9223(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9320 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9320
func Fn9320(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9335 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9335
func Fn9335(*base.Module, int32, int32, int32)
//go:linkname Fn9336 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9336
func Fn9336(*base.Module, int32, int32, int32)
//go:linkname Fn9387 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn9387
func Fn9387(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9477 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn9477
func Fn9477(*base.Module, int32, int32)
//go:linkname Fn9687 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn9687
func Fn9687(*base.Module, int32, int32)
//go:linkname Fn9747 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9747
func Fn9747(*base.Module, int32)
//go:linkname Fn9795 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9795
func Fn9795(*base.Module, int32)
//go:linkname Fn9796 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9796
func Fn9796(*base.Module, int32)
//go:linkname Fn9896 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9896
func Fn9896(*base.Module, int32, float64, int32) int32
//go:linkname Fn10200 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10200
func Fn10200(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10331 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn10331
func Fn10331(*base.Module, int32, int32, int32)
//go:linkname Fn10397 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10397
func Fn10397(*base.Module, int32, int32)
//go:linkname Fn10415 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10415
func Fn10415(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10418 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn10418
func Fn10418(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10614 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn10614
func Fn10614(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11157 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11157
func Fn11157(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11185 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn11185
func Fn11185(*base.Module, int32, int32, int32) int32
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11568 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11568
func Fn11568(*base.Module, int32) int32
//go:linkname Fn11601 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11601
func Fn11601(*base.Module, int32)
//go:linkname Fn11654 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn11654
func Fn11654(*base.Module, int32)
//go:linkname Fn11655 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn11655
func Fn11655(*base.Module, int32)
//go:linkname Fn11656 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn11656
func Fn11656(*base.Module, int32)
//go:linkname Fn11657 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn11657
func Fn11657(*base.Module, int32)
//go:linkname Fn11658 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn11658
func Fn11658(*base.Module, int32)
//go:linkname Fn12063 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12329 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12329
func Fn12329(*base.Module, int32, int64) int32
//go:linkname Fn12338 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn12338
func Fn12338(*base.Module, int32) int32
//go:linkname Fn12342 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12342
func Fn12342(*base.Module, int32, int64, int32) int32
//go:linkname Fn12349 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12349
func Fn12349(*base.Module, int32, int64) int32
//go:linkname Fn12356 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12356
func Fn12356(*base.Module, int32, int32, int32, int64, int32) int32
//go:linkname Fn12360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12360
func Fn12360(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12380 github.com/rin2yh/fastapi-go/internal/guest/p28.Fn12380
func Fn12380(*base.Module)
//go:linkname Fn12388 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12388
func Fn12388(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12392 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12392
func Fn12392(*base.Module, int32, int32) int32
//go:linkname Fn12393 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12393
func Fn12393(*base.Module, int32, int32) int32
//go:linkname Fn12402 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12402
func Fn12402(*base.Module, int32, int32) int32
//go:linkname Fn12403 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12403
func Fn12403(*base.Module, int32, int32) int32
//go:linkname Fn12405 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12405
func Fn12405(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12421 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12421
func Fn12421(*base.Module, int32, int32) int32
//go:linkname Fn12435 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12435
func Fn12435(*base.Module, int32, int32, int32) int32
//go:linkname Fn12523 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12523
func Fn12523(*base.Module, int32, int32) int32
//go:linkname Fn12581 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12581
func Fn12581(*base.Module, float64, int32) float64
//go:linkname Fn12583 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12583
func Fn12583(*base.Module, float64, int32) float64
//go:linkname Fn12616 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12616
func Fn12616(*base.Module, int32)
//go:linkname Fn12619 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12619
func Fn12619(*base.Module, int32) int32
//go:linkname Fn12620 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12620
func Fn12620(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12634 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12637 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12637
func Fn12637(*base.Module, int32, int32) int32
//go:linkname Fn12646 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12657 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12688 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12688
func Fn12688(*base.Module, int32, int32, int32) int32
//go:linkname Fn12692 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12699 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12699
func Fn12699(*base.Module, int32, int32) int32
//go:linkname Fn12700 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12700
func Fn12700(*base.Module, int32) int32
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
//go:linkname Fn12728 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
