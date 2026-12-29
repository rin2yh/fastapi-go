//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn505 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn507
func Fn507(*base.Module, int32, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn509
func Fn509(*base.Module, int32, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn517 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn517
func Fn517(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn561 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn561
func Fn561(*base.Module, int32) int32
//go:linkname Fn564 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn564
func Fn564(*base.Module, int32) int32
//go:linkname Fn573 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn573
func Fn573(*base.Module, int32, int32) int32
//go:linkname Fn576 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn576
func Fn576(*base.Module, int32, int32) int32
//go:linkname Fn778 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn778
func Fn778(*base.Module, int32, int32) int32
//go:linkname Fn858 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn858
func Fn858(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn860
func Fn860(*base.Module, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn874
func Fn874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn926 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn926
func Fn926(*base.Module, int32, int32) int32
//go:linkname Fn1101 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1101
func Fn1101(*base.Module, int32, int32)
//go:linkname Fn1103 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1103
func Fn1103(*base.Module, int32, int32)
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1574
func Fn1574(*base.Module, int32, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1655
func Fn1655(*base.Module, int32) int32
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
//go:linkname Fn1786 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1786
func Fn1786(*base.Module, int32)
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1824 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1824
func Fn1824(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn1910 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn1910
func Fn1910(*base.Module, int32, int32) int32
//go:linkname Fn1995 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn1995
func Fn1995(*base.Module, int32, int32) int32
//go:linkname Fn2091 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn2091
func Fn2091(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2104
func Fn2104(*base.Module, int32) int32
//go:linkname Fn2105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2140 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2140
func Fn2140(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2170 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2178 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2178
func Fn2178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2200 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2200
func Fn2200(*base.Module, int32)
//go:linkname Fn2207 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2207
func Fn2207(*base.Module, int32) int32
//go:linkname Fn2214 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2214
func Fn2214(*base.Module, int32, int32, int32)
//go:linkname Fn2273 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2273
func Fn2273(*base.Module, int32, int32) int32
//go:linkname Fn2274 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn2274
func Fn2274(*base.Module, int32, int32)
//go:linkname Fn2305 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn2305
func Fn2305(*base.Module, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2441 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2441
func Fn2441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2451 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn2451
func Fn2451(*base.Module, int32, int32) int32
//go:linkname Fn2467 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2467
func Fn2467(*base.Module, int32, int32) int32
//go:linkname Fn2469 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2548 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn2548
func Fn2548(*base.Module, int32, int32) int32
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2641 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn2641
func Fn2641(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3052
func Fn3052(*base.Module, int32, int32, int32) int32
//go:linkname Fn3055 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3055
func Fn3055(*base.Module, int32, int32, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3081 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3081
func Fn3081(*base.Module, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3160 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn3160
func Fn3160(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3162 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3162
func Fn3162(*base.Module, int32, int32, int32) int32
//go:linkname Fn3173 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn3173
func Fn3173(*base.Module, int32, int32) int32
//go:linkname Fn3175 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn3175
func Fn3175(*base.Module, int32, int32)
//go:linkname Fn3180 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn3180
func Fn3180(*base.Module, int32, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3181
func Fn3181(*base.Module, int32) int32
//go:linkname Fn3419 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn3419
func Fn3419(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3558 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3558
func Fn3558(*base.Module, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3783 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3783
func Fn3783(*base.Module, int32, int32) int32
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
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4108
func Fn4108(*base.Module, int32)
//go:linkname Fn4109 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4109
func Fn4109(*base.Module, int32) int32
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
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
//go:linkname Fn4129 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4129
func Fn4129(*base.Module, int32, int32)
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4144 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4144
func Fn4144(*base.Module, int32, int32, int32) int32
//go:linkname Fn4145 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn4145
func Fn4145(*base.Module, int32) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4158 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn4158
func Fn4158(*base.Module, int32, int32, int32) int32
//go:linkname Fn4186 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4186
func Fn4186(*base.Module, int32) int32
//go:linkname Fn4189 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4189
func Fn4189(*base.Module, int32) int32
//go:linkname Fn4214 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4214
func Fn4214(*base.Module, int32)
//go:linkname Fn4216 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4216
func Fn4216(*base.Module, int32) int32
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4220
func Fn4220(*base.Module, int32, int32) int32
//go:linkname Fn4224 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4224
func Fn4224(*base.Module, int32) int32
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
//go:linkname Fn4345 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4345
func Fn4345(*base.Module, int32) int32
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4414 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4414
func Fn4414(*base.Module, int32, int32) int32
//go:linkname Fn4505 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4505
func Fn4505(*base.Module, int32, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4603 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4603
func Fn4603(*base.Module, int32, int32, int32) int32
//go:linkname Fn4646 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4646
func Fn4646(*base.Module, int32, int32) int32
//go:linkname Fn4653 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4653
func Fn4653(*base.Module, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4673 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4673
func Fn4673(*base.Module, int32, int32, int32)
//go:linkname Fn4674 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn4674
func Fn4674(*base.Module, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn5113 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5113
func Fn5113(*base.Module) int64
//go:linkname Fn5202 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn5202
func Fn5202(*base.Module, int32, int32, int32) int32
//go:linkname Fn5204 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn5204
func Fn5204(*base.Module, int32, int32) int32
//go:linkname Fn5205 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5205
func Fn5205(*base.Module, int32, int32) int32
//go:linkname Fn6886 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn6886
func Fn6886(*base.Module) int32
//go:linkname Fn7069 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn7069
func Fn7069(*base.Module, int32, int32) int32
//go:linkname Fn7075 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn7075
func Fn7075(*base.Module, int32) int32
//go:linkname Fn7434 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn7434
func Fn7434(*base.Module, int32, int32, int32) int32
//go:linkname Fn7465 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn7465
func Fn7465(*base.Module, int32) int32
//go:linkname Fn7466 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn7466
func Fn7466(*base.Module, int32, int32) int32
//go:linkname Fn8071 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn8071
func Fn8071(*base.Module, int32, int32, int32) int32
//go:linkname Fn8074 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn8074
func Fn8074(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn8568 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8568
func Fn8568(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8586 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8586
func Fn8586(*base.Module, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8590
func Fn8590(*base.Module, int32)
//go:linkname Fn8594 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8611 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8611
func Fn8611(*base.Module, int32)
//go:linkname Fn8613 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8613
func Fn8613(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8619 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8619
func Fn8619(*base.Module, int32)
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
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8794 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8794
func Fn8794(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8807 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8807
func Fn8807(*base.Module, int32, int32) int32
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8858 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8858
func Fn8858(*base.Module, int32)
//go:linkname Fn8861 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8861
func Fn8861(*base.Module, int32)
//go:linkname Fn8964 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8964
func Fn8964(*base.Module, int32)
//go:linkname Fn8975 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8975
func Fn8975(*base.Module, int32, int32, int32)
//go:linkname Fn8981 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8981
func Fn8981(*base.Module, int32)
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8984
func Fn8984(*base.Module, int32) int32
//go:linkname Fn9138 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9138
func Fn9138(*base.Module, int32, int32, int32)
//go:linkname Fn9146 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn9146
func Fn9146(*base.Module, int32, int32, int32)
//go:linkname Fn9219 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9219
func Fn9219(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9331 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9331
func Fn9331(*base.Module, int32, int32, int32)
//go:linkname Fn9343 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9343
func Fn9343(*base.Module, int32, int32, int32)
//go:linkname Fn9418 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9418
func Fn9418(*base.Module, int32, int32, int32)
//go:linkname Fn9479 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn9479
func Fn9479(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9506 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9506
func Fn9506(*base.Module, int32, int32, int32)
//go:linkname Fn9507 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn9507
func Fn9507(*base.Module, int32, int32, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9631 github.com/rin2yh/fastapi-go/internal/guest/p29.Fn9631
func Fn9631(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9635 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn9635
func Fn9635(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9639 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9639
func Fn9639(*base.Module, int32)
//go:linkname Fn9640 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9640
func Fn9640(*base.Module, int32)
//go:linkname Fn9659 github.com/rin2yh/fastapi-go/internal/guest/p22.Fn9659
func Fn9659(*base.Module, int32, int32)
//go:linkname Fn9699 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9699
func Fn9699(*base.Module, int32, int32)
//go:linkname Fn9743 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9743
func Fn9743(*base.Module, int32)
//go:linkname Fn10153 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn10153
func Fn10153(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10212 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn10212
func Fn10212(*base.Module, int32)
//go:linkname Fn10213 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn10213
func Fn10213(*base.Module, int32, int32, int32)
//go:linkname Fn10214 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10214
func Fn10214(*base.Module, int32)
//go:linkname Fn10215 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn10215
func Fn10215(*base.Module, int32, int32, int64)
//go:linkname Fn10239 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn10239
func Fn10239(*base.Module, int32, int32)
//go:linkname Fn10240 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn10240
func Fn10240(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10242 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10242
func Fn10242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10378 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10378
func Fn10378(*base.Module, int32, int32, int32)
//go:linkname Fn10411 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10411
func Fn10411(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10417 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn10417
func Fn10417(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10418 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn10418
func Fn10418(*base.Module, int32, int32, int32)
//go:linkname Fn10552 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10552
func Fn10552(*base.Module, int32, int32)
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10563 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10563
func Fn10563(*base.Module, int32, int32, int32)
//go:linkname Fn10585 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10585
func Fn10585(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10587 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10587
func Fn10587(*base.Module, int32, int32, int32)
//go:linkname Fn10710 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10710
func Fn10710(*base.Module, int32, int32, int32)
//go:linkname Fn10716 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn10716
func Fn10716(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11021 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11021
func Fn11021(*base.Module, int32)
//go:linkname Fn11022 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11022
func Fn11022(*base.Module, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11154 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11154
func Fn11154(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11167 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11167
func Fn11167(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11389 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn11389
func Fn11389(*base.Module, int32) int32
//go:linkname Fn11390 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11390
func Fn11390(*base.Module, int32)
//go:linkname Fn11403 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn11403
func Fn11403(*base.Module, int32, int32)
//go:linkname Fn11404 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn11404
func Fn11404(*base.Module, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11407 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11407
func Fn11407(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11411
func Fn11411(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11556 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn11556
func Fn11556(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11557 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn11557
func Fn11557(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11703 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn11703
func Fn11703(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11705 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn11705
func Fn11705(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11711 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn11711
func Fn11711(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12062 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12062
func Fn12062(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12273 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12273
func Fn12273(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12283 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn12283
func Fn12283(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12291 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn12291
func Fn12291(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12313 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12313
func Fn12313(*base.Module) int32
//go:linkname Fn12324 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn12324
func Fn12324(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12372 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn12372
func Fn12372(*base.Module) int32
//go:linkname Fn12537 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12537
func Fn12537(*base.Module, int32) int32
//go:linkname Fn12556 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12556
func Fn12556(*base.Module, float64) float64
//go:linkname Fn12560 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12560
func Fn12560(*base.Module, float64, float64) float64
//go:linkname Fn12562 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn12562
func Fn12562(*base.Module, float64, int32) int32
//go:linkname Fn12563 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12563
func Fn12563(*base.Module, float64, float64, int32) float64
//go:linkname Fn12571 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12571
func Fn12571(*base.Module, int32) float64
//go:linkname Fn12572 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12572
func Fn12572(*base.Module, int32) float64
//go:linkname Fn12574 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12574
func Fn12574(*base.Module, float64, int64, int64) float64
//go:linkname Fn12585 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn12585
func Fn12585(*base.Module, float64) float64
//go:linkname Fn12591 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn12591
func Fn12591(*base.Module, float64, float64) float64
//go:linkname Fn12595 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12595
func Fn12595(*base.Module, float64, int32) float64
//go:linkname Fn12664 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12664
func Fn12664(*base.Module, int32, int64)
//go:linkname Fn12666 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn12666
func Fn12666(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn12727 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
