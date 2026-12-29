//go:build !arm64 && !amd64

package p89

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
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn117
func Fn117(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn191 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn191
func Fn191(*base.Module, int32) int32
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn242 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn242
func Fn242(*base.Module, int32) int32
//go:linkname Fn243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn243
func Fn243(*base.Module, int32)
//go:linkname Fn307 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn307
func Fn307(*base.Module, int32) int32
//go:linkname Fn372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn372
func Fn372(*base.Module, int32) int32
//go:linkname Fn374 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn374
func Fn374(*base.Module, int32) int32
//go:linkname Fn395 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn395
func Fn395(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn518 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn518
func Fn518(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn565 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn565
func Fn565(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn861
func Fn861(*base.Module, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1098 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1098
func Fn1098(*base.Module, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1285 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn1285
func Fn1285(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1401 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn1401
func Fn1401(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1695
func Fn1695(*base.Module, int32, int32) float64
//go:linkname Fn1709 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn1709
func Fn1709(*base.Module, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn1789
func Fn1789(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1996
func Fn1996(*base.Module, int32, int32) int32
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2206 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2206
func Fn2206(*base.Module, int32, int32) int32
//go:linkname Fn2216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn2216
func Fn2216(*base.Module, int32)
//go:linkname Fn2247 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2247
func Fn2247(*base.Module) int32
//go:linkname Fn2254 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn2254
func Fn2254(*base.Module, int32, int32)
//go:linkname Fn2358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32) int32
//go:linkname Fn2359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2359
func Fn2359(*base.Module, int32, int32) int32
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
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2374 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2374
func Fn2374(*base.Module, int32, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn2386
func Fn2386(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn2416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn2416
func Fn2416(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2461 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2828
func Fn2828(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2993 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2993
func Fn2993(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3172 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3172
func Fn3172(*base.Module, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3511 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3511
func Fn3511(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p1.Fn3728
func Fn3728(*base.Module, int32, int32, int32) int32
//go:linkname Fn4027 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4027
func Fn4027(*base.Module, int32, int32, int32) int32
//go:linkname Fn4034 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn4034
func Fn4034(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4035 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4035
func Fn4035(*base.Module, int32, int32) int32
//go:linkname Fn4037 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn4037
func Fn4037(*base.Module, int32, int32, int32) int32
//go:linkname Fn4100 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4100
func Fn4100(*base.Module, int32, int32)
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
//go:linkname Fn4110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32) int32
//go:linkname Fn4114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4114
func Fn4114(*base.Module, int32)
//go:linkname Fn4115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4120 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn4120
func Fn4120(*base.Module, int32, int32, int32)
//go:linkname Fn4122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn4157
func Fn4157(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4160
func Fn4160(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4215
func Fn4215(*base.Module, int32)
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
//go:linkname Fn4339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4339
func Fn4339(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4354 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn4354
func Fn4354(*base.Module, int32, int32, int32) int32
//go:linkname Fn4355 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn4355
func Fn4355(*base.Module, int32)
//go:linkname Fn4367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4367
func Fn4367(*base.Module, int32, int32, int32) int32
//go:linkname Fn4371 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn4371
func Fn4371(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4398 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn4398
func Fn4398(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4604 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4604
func Fn4604(*base.Module, int32, int32, int32) int32
//go:linkname Fn4610 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4651 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4651
func Fn4651(*base.Module, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4760 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4760
func Fn4760(*base.Module, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4894 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn4894
func Fn4894(*base.Module, int64, int32) int32
//go:linkname Fn4969 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn4969
func Fn4969(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn5121
func Fn5121(*base.Module) int32
//go:linkname Fn5122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5122
func Fn5122(*base.Module, int32)
//go:linkname Fn5621 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn5621
func Fn5621(*base.Module, int64, int64, int32) int32
//go:linkname Fn5622 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn5622
func Fn5622(*base.Module, int32, int64, int32) int32
//go:linkname Fn5623 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn5623
func Fn5623(*base.Module, int32, int32) int32
//go:linkname Fn6308 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn6308
func Fn6308(*base.Module, int32, int32) int32
//go:linkname Fn6333 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn6333
func Fn6333(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn6954 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn6954
func Fn6954(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6972 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn6972
func Fn6972(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6980 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn6980
func Fn6980(*base.Module, int32, int32) int32
//go:linkname Fn6983 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn6983
func Fn6983(*base.Module, int32) int32
//go:linkname Fn6984 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn6984
func Fn6984(*base.Module, int32, int32, int32) int32
//go:linkname Fn7407 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn7407
func Fn7407(*base.Module, int32) int64
//go:linkname Fn8302 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8302
func Fn8302(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn8573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn8573
func Fn8573(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8599
func Fn8599(*base.Module, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8618
func Fn8618(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8624
func Fn8624(*base.Module, int32)
//go:linkname Fn8632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8632
func Fn8632(*base.Module)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8634
func Fn8634(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8725
func Fn8725(*base.Module, int32, int32)
//go:linkname Fn8802 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8802
func Fn8802(*base.Module, int32, int32)
//go:linkname Fn8828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p2.Fn8828
func Fn8828(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn8850
func Fn8850(*base.Module, int32, int32) int32
//go:linkname Fn8853 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn8853
func Fn8853(*base.Module, int32, int32)
//go:linkname Fn8921 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn8921
func Fn8921(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9135 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn9135
func Fn9135(*base.Module, int32, int32) int32
//go:linkname Fn9145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn9145
func Fn9145(*base.Module, int32, int32, int32)
//go:linkname Fn9155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9155
func Fn9155(*base.Module, int32, int32) int32
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn9165
func Fn9165(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9289 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn9289
func Fn9289(*base.Module, int64, int32) int32
//go:linkname Fn9300 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn9300
func Fn9300(*base.Module, int32, int32) int32
//go:linkname Fn9357 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn9357
func Fn9357(*base.Module, int32)
//go:linkname Fn9372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9372
func Fn9372(*base.Module, int32, int32)
//go:linkname Fn9641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9641
func Fn9641(*base.Module, int32, int32)
//go:linkname Fn9642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p58.Fn9642
func Fn9642(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10385 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10385
func Fn10385(*base.Module, int32, int32, int32)
//go:linkname Fn10418 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10418
func Fn10418(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10420 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn10420
func Fn10420(*base.Module, int32)
//go:linkname Fn10421 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn10421
func Fn10421(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10951 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn10951
func Fn10951(*base.Module, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11123 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11123
func Fn11123(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn11158
func Fn11158(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11392 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn11392
func Fn11392(*base.Module)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11531 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn11531
func Fn11531(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn11568
func Fn11568(*base.Module, int32) int32
//go:linkname Fn12054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn12054
func Fn12054(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12059 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn12059
func Fn12059(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12063 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn12185
func Fn12185(*base.Module, int32, int32, int32) int32
//go:linkname Fn12222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12222
func Fn12222(*base.Module)
//go:linkname Fn12349 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12349
func Fn12349(*base.Module, int32, int64) int32
//go:linkname Fn12359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12359
func Fn12359(*base.Module, int32, int32) int32
//go:linkname Fn12360 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12360
func Fn12360(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12483 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12483
func Fn12483(*base.Module, int32, int32) int32
//go:linkname Fn12544 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn12544
func Fn12544(*base.Module, int32, int32) int32
//go:linkname Fn12550 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn12550
func Fn12550(*base.Module, int32, int32) int32
//go:linkname Fn12583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12583
func Fn12583(*base.Module, float64, int32) float64
//go:linkname Fn12596 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12596
func Fn12596(*base.Module, float64, int32) float64
//go:linkname Fn12603 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn12603
func Fn12603(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
