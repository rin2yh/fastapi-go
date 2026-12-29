//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn67 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn67
func Fn67(*base.Module, int32, int32, int32) int32
//go:linkname Fn68 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn76 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn96 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn96
func Fn96(*base.Module, int32, int32) int32
//go:linkname Fn138 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn138
func Fn138(*base.Module, int32, int32, int32) int32
//go:linkname Fn139 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn139
func Fn139(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn192 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn297 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn297
func Fn297(*base.Module, int32) int32
//go:linkname Fn303 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn303
func Fn303(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn561 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn561
func Fn561(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn861
func Fn861(*base.Module, int32, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn869 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn869
func Fn869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn870 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn870
func Fn870(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1558 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1564 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1564
func Fn1564(*base.Module, int32, int32, int32) int32
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1565
func Fn1565(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1787 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1787
func Fn1787(*base.Module, int32)
//go:linkname Fn1792 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1911 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn1911
func Fn1911(*base.Module, int32, int32) int32
//go:linkname Fn2068 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2068
func Fn2068(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2092 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn2092
func Fn2092(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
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
//go:linkname Fn2171 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2179 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2179
func Fn2179(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2201 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2201
func Fn2201(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2372 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2567 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2996 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn3036 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3036
func Fn3036(*base.Module) int32
//go:linkname Fn3040 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn3040
func Fn3040(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3047 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn3047
func Fn3047(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3087 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3087
func Fn3087(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3217 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn3217
func Fn3217(*base.Module, int32, int32)
//go:linkname Fn3416 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3442 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3442
func Fn3442(*base.Module, int32, int32) int32
//go:linkname Fn3502 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3502
func Fn3502(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3504 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3504
func Fn3504(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3506 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3506
func Fn3506(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3784 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3784
func Fn3784(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4109 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4109
func Fn4109(*base.Module, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32, int32) int32
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4134 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn4134
func Fn4134(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4215 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4215
func Fn4215(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4222 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4242 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn4242
func Fn4242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4245 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4396 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4415 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4415
func Fn4415(*base.Module, int32, int32) int32
//go:linkname Fn4478 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4478
func Fn4478(*base.Module, int32, int32, int32)
//go:linkname Fn4604 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4604
func Fn4604(*base.Module, int32, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4661 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4661
func Fn4661(*base.Module, int32, int32, int32)
//go:linkname Fn4678 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn4678
func Fn4678(*base.Module, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4747 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn4747
func Fn4747(*base.Module, int32, int32)
//go:linkname Fn4749 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn4749
func Fn4749(*base.Module, int32, int32)
//go:linkname Fn4789 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4789
func Fn4789(*base.Module, int32) int32
//go:linkname Fn4805 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4824 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4824
func Fn4824(*base.Module, int32, int32) int32
//go:linkname Fn4836 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn4836
func Fn4836(*base.Module, int32, int32)
//go:linkname Fn4842 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4842
func Fn4842(*base.Module)
//go:linkname Fn4846 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4846
func Fn4846(*base.Module, int32)
//go:linkname Fn4953 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn4953
func Fn4953(*base.Module, int32) int32
//go:linkname Fn5008 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5008
func Fn5008(*base.Module, int32) int32
//go:linkname Fn5015 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5015
func Fn5015(*base.Module, int32, int32)
//go:linkname Fn5026 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn5026
func Fn5026(*base.Module, int32) int32
//go:linkname Fn5039 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5039
func Fn5039(*base.Module, int32, int32)
//go:linkname Fn5163 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5163
func Fn5163(*base.Module, int32) int32
//go:linkname Fn6344 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn6344
func Fn6344(*base.Module, int32, int32, int32) int32
//go:linkname Fn6927 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn6927
func Fn6927(*base.Module, int32) int32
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
//go:linkname Fn8581 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8581
func Fn8581(*base.Module, int32)
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8591
func Fn8591(*base.Module, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8595
func Fn8595(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8596
func Fn8596(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8598 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8598
func Fn8598(*base.Module, int32, int32, int32)
//go:linkname Fn8612 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8612
func Fn8612(*base.Module, int32)
//go:linkname Fn8614 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8614
func Fn8614(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8620 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8620
func Fn8620(*base.Module, int32)
//go:linkname Fn8628 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8628
func Fn8628(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8645 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8645
func Fn8645(*base.Module, int32, int32) int32
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8679 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8679
func Fn8679(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8687
func Fn8687(*base.Module, int32, int32)
//go:linkname Fn8722 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8722
func Fn8722(*base.Module, int32, int32)
//go:linkname Fn8798 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8798
func Fn8798(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8799 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8799
func Fn8799(*base.Module, int32, int32)
//go:linkname Fn8812 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8812
func Fn8812(*base.Module, int32, int32, int32) int32
//go:linkname Fn8813 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8813
func Fn8813(*base.Module, int32)
//go:linkname Fn8827 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8827
func Fn8827(*base.Module, int32, int32, int32)
//go:linkname Fn8828 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn8828
func Fn8828(*base.Module, int32)
//go:linkname Fn8835 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn8835
func Fn8835(*base.Module, int32, int32, int32)
//go:linkname Fn8865 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8865
func Fn8865(*base.Module, int32)
//go:linkname Fn8991 github.com/rin2yh/fastapi-go/internal/guest/p7.Fn8991
func Fn8991(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8993 github.com/rin2yh/fastapi-go/internal/guest/p8.Fn8993
func Fn8993(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8999 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8999
func Fn8999(*base.Module, int32, int32)
//go:linkname Fn9006 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9006
func Fn9006(*base.Module, int32)
//go:linkname Fn9020 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9020
func Fn9020(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9049 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9049
func Fn9049(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9145 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn9145
func Fn9145(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9157 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9157
func Fn9157(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9172 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9172
func Fn9172(*base.Module, int32, int64)
//go:linkname Fn9223 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9223
func Fn9223(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9335 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9335
func Fn9335(*base.Module, int32, int32, int32)
//go:linkname Fn9336 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9336
func Fn9336(*base.Module, int32, int32, int32)
//go:linkname Fn9342 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9342
func Fn9342(*base.Module, int32, int32, int32)
//go:linkname Fn9367 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9367
func Fn9367(*base.Module, int32)
//go:linkname Fn9373 github.com/rin2yh/fastapi-go/internal/guest/p29.Fn9373
func Fn9373(*base.Module, int32, int32, int32)
//go:linkname Fn9386 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn9386
func Fn9386(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9402 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn9402
func Fn9402(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9422 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9422
func Fn9422(*base.Module, int32, int32, int32)
//go:linkname Fn9430 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9430
func Fn9430(*base.Module, int32, int32, int32)
//go:linkname Fn9465 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9465
func Fn9465(*base.Module, int32, int32, int32)
//go:linkname Fn9484 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn9484
func Fn9484(*base.Module, int32) int32
//go:linkname Fn9485 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn9485
func Fn9485(*base.Module, int32, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9634
func Fn9634(*base.Module, int32)
//go:linkname Fn9749 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9749
func Fn9749(*base.Module, int32)
//go:linkname Fn9789 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn9789
func Fn9789(*base.Module, int32, int32)
//go:linkname Fn9801 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9801
func Fn9801(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9802 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9802
func Fn9802(*base.Module, int32, int32)
//go:linkname Fn10080 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn10080
func Fn10080(*base.Module, int32, int32, int32)
//go:linkname Fn10171 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10171
func Fn10171(*base.Module, int32, int32, int32)
//go:linkname Fn10172 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10172
func Fn10172(*base.Module, int32, int32, float64)
//go:linkname Fn10173 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10173
func Fn10173(*base.Module, int32) int32
//go:linkname Fn10200 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10200
func Fn10200(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11095 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn11095
func Fn11095(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11122 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11122
func Fn11122(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11265 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11265
func Fn11265(*base.Module, int32)
//go:linkname Fn11269 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn11269
func Fn11269(*base.Module, int32, int32, int64)
//go:linkname Fn11334 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn11334
func Fn11334(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11339 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11339
func Fn11339(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11364 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn11364
func Fn11364(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11367 github.com/rin2yh/fastapi-go/internal/guest/p25.Fn11367
func Fn11367(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11368 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn11368
func Fn11368(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11555 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11555
func Fn11555(*base.Module, int32)
//go:linkname Fn11567 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn11567
func Fn11567(*base.Module, int32)
//go:linkname Fn11568 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11568
func Fn11568(*base.Module, int32) int32
//go:linkname Fn11578 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn11578
func Fn11578(*base.Module, int32)
//go:linkname Fn11676 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11676
func Fn11676(*base.Module, int32)
//go:linkname Fn12063 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12139 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn12139
func Fn12139(*base.Module, int32)
//go:linkname Fn12140 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn12140
func Fn12140(*base.Module, int32)
//go:linkname Fn12550 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn12550
func Fn12550(*base.Module, int32, int32) int32
//go:linkname Fn12646 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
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
//go:linkname Fn12727 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12728 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
