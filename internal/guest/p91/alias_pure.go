//go:build !arm64 && !amd64

package p91

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn63 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn63
func Fn63(*base.Module, int32) int32
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn74
func Fn74(*base.Module, int32, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn450 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn450
func Fn450(*base.Module, int32, int32) int32
//go:linkname Fn459 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn459
func Fn459(*base.Module) int32
//go:linkname Fn460 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn460
func Fn460(*base.Module, int32)
//go:linkname Fn461 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn461
func Fn461(*base.Module, int32)
//go:linkname Fn462 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn462
func Fn462(*base.Module, int32)
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn507
func Fn507(*base.Module, int32, int32, int32) int32
//go:linkname Fn512 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn512
func Fn512(*base.Module, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn558 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn558
func Fn558(*base.Module, int32) int32
//go:linkname Fn559 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn559
func Fn559(*base.Module, int32) int32
//go:linkname Fn585 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn585
func Fn585(*base.Module, int32, int32, int32) int32
//go:linkname Fn589 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn589
func Fn589(*base.Module, int32, int32) int32
//go:linkname Fn739 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn739
func Fn739(*base.Module, int32, int32) int32
//go:linkname Fn758 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn758
func Fn758(*base.Module, int32) int32
//go:linkname Fn778 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn778
func Fn778(*base.Module, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn849
func Fn849(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn858 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn858
func Fn858(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn874
func Fn874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn879 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn879
func Fn879(*base.Module, int32, int32) int32
//go:linkname Fn1101 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1101
func Fn1101(*base.Module, int32, int32)
//go:linkname Fn1103 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1103
func Fn1103(*base.Module, int32, int32)
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1144 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn1144
func Fn1144(*base.Module, int32, int32) int32
//go:linkname Fn1564 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1564
func Fn1564(*base.Module, int32, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1663 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1668 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1668
func Fn1668(*base.Module, int64) int32
//go:linkname Fn1694 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1694
func Fn1694(*base.Module, int32, int32) float64
//go:linkname Fn1775 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1775
func Fn1775(*base.Module) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1800 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1800
func Fn1800(*base.Module, int32, int32) int32
//go:linkname Fn1804 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn1804
func Fn1804(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1805 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1822 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1822
func Fn1822(*base.Module, int32, int32, int32) int32
//go:linkname Fn1824 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1824
func Fn1824(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1839 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1839
func Fn1839(*base.Module, int32, int32) int32
//go:linkname Fn1843 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1843
func Fn1843(*base.Module, int32, int32) int32
//go:linkname Fn1846 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1846
func Fn1846(*base.Module, int32) int32
//go:linkname Fn1906 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn1906
func Fn1906(*base.Module, int32)
//go:linkname Fn1995 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn1995
func Fn1995(*base.Module, int32, int32) int32
//go:linkname Fn2018 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn2018
func Fn2018(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2093 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2093
func Fn2093(*base.Module, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2146 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2146
func Fn2146(*base.Module, int32) int32
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2165
func Fn2165(*base.Module, int32, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2170 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2183 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2183
func Fn2183(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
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
//go:linkname Fn2574 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2625 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2625
func Fn2625(*base.Module, int32, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2666 github.com/rin2yh/fastapi-go/internal/guest/p25.Fn2666
func Fn2666(*base.Module, int32, int32, int32) int32
//go:linkname Fn3012 github.com/rin2yh/fastapi-go/internal/guest/p12.Fn3012
func Fn3012(*base.Module, int32) float64
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3053
func Fn3053(*base.Module, int32, int32)
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3069 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3069
func Fn3069(*base.Module, int32, int32) int32
//go:linkname Fn3078 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3078
func Fn3078(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3109 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3109
func Fn3109(*base.Module, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3180 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn3180
func Fn3180(*base.Module, int32, int32, int32) int32
//go:linkname Fn3365 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3365
func Fn3365(*base.Module, int32, int32) int32
//go:linkname Fn3366 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn3366
func Fn3366(*base.Module, int32)
//go:linkname Fn3415 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3417 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3417
func Fn3417(*base.Module, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3536 github.com/rin2yh/fastapi-go/internal/guest/p28.Fn3536
func Fn3536(*base.Module, int32, int32) int32
//go:linkname Fn3539 github.com/rin2yh/fastapi-go/internal/guest/p27.Fn3539
func Fn3539(*base.Module, int32, int32) int32
//go:linkname Fn3576 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn3576
func Fn3576(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3827 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3827
func Fn3827(*base.Module, int32, int32) int32
//go:linkname Fn3912 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn3912
func Fn3912(*base.Module, int32) int32
//go:linkname Fn3913 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3913
func Fn3913(*base.Module, int32, int32) int32
//go:linkname Fn3915 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3915
func Fn3915(*base.Module, int32, int32, int32) int32
//go:linkname Fn3916 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn3916
func Fn3916(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3918 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn3918
func Fn3918(*base.Module, int32)
//go:linkname Fn3920 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3920
func Fn3920(*base.Module, int32)
//go:linkname Fn3940 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3940
func Fn3940(*base.Module, int32) int32
//go:linkname Fn3945 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3945
func Fn3945(*base.Module, int32) int32
//go:linkname Fn4020 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn4020
func Fn4020(*base.Module, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
//go:linkname Fn4129 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4129
func Fn4129(*base.Module, int32, int32)
//go:linkname Fn4132 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4132
func Fn4132(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4133 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4135 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4135
func Fn4135(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module, int32, int32) int32
//go:linkname Fn4140 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4140
func Fn4140(*base.Module, int32) int32
//go:linkname Fn4144 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4144
func Fn4144(*base.Module, int32, int32, int32) int32
//go:linkname Fn4145 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn4145
func Fn4145(*base.Module, int32) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32, int32, int32)
//go:linkname Fn4186 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4186
func Fn4186(*base.Module, int32) int32
//go:linkname Fn4214 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4214
func Fn4214(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4229 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn4229
func Fn4229(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4234 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn4234
func Fn4234(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4243 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4243
func Fn4243(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4345 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4345
func Fn4345(*base.Module, int32) int32
//go:linkname Fn4347 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4347
func Fn4347(*base.Module, int32, int32) int32
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4509 github.com/rin2yh/fastapi-go/internal/guest/p26.Fn4509
func Fn4509(*base.Module, int32, int32) int32
//go:linkname Fn4510 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn4510
func Fn4510(*base.Module, int32, int32) int32
//go:linkname Fn4541 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4541
func Fn4541(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4545 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4545
func Fn4545(*base.Module, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4653 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4653
func Fn4653(*base.Module, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4673 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4673
func Fn4673(*base.Module, int32, int32, int32)
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4774 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4774
func Fn4774(*base.Module, int32) int32
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5018
func Fn5018(*base.Module, int32, int32, int32) int32
//go:linkname Fn5439 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn5439
func Fn5439(*base.Module, int32, int32) int32
//go:linkname Fn5692 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn5692
func Fn5692(*base.Module, int32, int32, int32) int32
//go:linkname Fn6330 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6330
func Fn6330(*base.Module, int32, int32, int32) int32
//go:linkname Fn6403 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn6403
func Fn6403(*base.Module, int32, int32) int32
//go:linkname Fn6811 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn6811
func Fn6811(*base.Module, int32, int32) int32
//go:linkname Fn6855 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn6855
func Fn6855(*base.Module, int32, int32) int32
//go:linkname Fn6922 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn6922
func Fn6922(*base.Module) int32
//go:linkname Fn7021 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn7021
func Fn7021(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7644 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn7644
func Fn7644(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7662 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn7662
func Fn7662(*base.Module, int32, int32, int32) int32
//go:linkname Fn7663 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn7663
func Fn7663(*base.Module, int32, int32, int32) int32
//go:linkname Fn7664 github.com/rin2yh/fastapi-go/internal/guest/p20.Fn7664
func Fn7664(*base.Module, int32, int32, int32) int32
//go:linkname Fn7665 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn7665
func Fn7665(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8113 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8113
func Fn8113(*base.Module, int32, int32, int32)
//go:linkname Fn8123 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn8123
func Fn8123(*base.Module, int32, int32, int32)
//go:linkname Fn8133 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn8133
func Fn8133(*base.Module, int32, int32)
//go:linkname Fn8142 github.com/rin2yh/fastapi-go/internal/guest/p25.Fn8142
func Fn8142(*base.Module, int32, int32)
//go:linkname Fn8170 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8170
func Fn8170(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8189 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8189
func Fn8189(*base.Module, int32, int32, int32, int32, int64, int32)
//go:linkname Fn8202 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn8202
func Fn8202(*base.Module, int32, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8213 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8213
func Fn8213(*base.Module, int32, int64)
//go:linkname Fn8242 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8242
func Fn8242(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn8562 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8562
func Fn8562(*base.Module, int32, int32, int32)
//go:linkname Fn8565 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8565
func Fn8565(*base.Module, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8566
func Fn8566(*base.Module, int32, int32)
//go:linkname Fn8586 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8586
func Fn8586(*base.Module, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8604 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn8604
func Fn8604(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8611 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8611
func Fn8611(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8637 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8637
func Fn8637(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8674 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8674
func Fn8674(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8795 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8795
func Fn8795(*base.Module, int32, int32)
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn8828 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn8828
func Fn8828(*base.Module, int32, int32)
//go:linkname Fn8893 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8893
func Fn8893(*base.Module, int32, int32) int32
//go:linkname Fn9138 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9138
func Fn9138(*base.Module, int32, int32, int32)
//go:linkname Fn9155 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn9155
func Fn9155(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9158 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9158
func Fn9158(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9209 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9209
func Fn9209(*base.Module, int32, int32, int32) int32
//go:linkname Fn9227 github.com/rin2yh/fastapi-go/internal/guest/p20.Fn9227
func Fn9227(*base.Module, int32, int32) int32
//go:linkname Fn9282 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9282
func Fn9282(*base.Module, int64, int32) int32
//go:linkname Fn9289 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9289
func Fn9289(*base.Module, int32, int32) int32
//go:linkname Fn9298 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn9298
func Fn9298(*base.Module, int32, int32) int32
//go:linkname Fn9306 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9306
func Fn9306(*base.Module, int32, int32) int32
//go:linkname Fn9307 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn9307
func Fn9307(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9313 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9313
func Fn9313(*base.Module, int32, int32) int32
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9659 github.com/rin2yh/fastapi-go/internal/guest/p22.Fn9659
func Fn9659(*base.Module, int32, int32)
//go:linkname Fn9711 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9711
func Fn9711(*base.Module, int32, int32, int32)
//go:linkname Fn9801 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn9801
func Fn9801(*base.Module, int32, int32) int32
//go:linkname Fn9936 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9936
func Fn9936(*base.Module, int32, int32) int32
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10456 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10456
func Fn10456(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10602 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10602
func Fn10602(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10730 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10730
func Fn10730(*base.Module, int32, int32)
//go:linkname Fn10908 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10908
func Fn10908(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11064 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn11064
func Fn11064(*base.Module, int32, int32) int32
//go:linkname Fn11065 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn11065
func Fn11065(*base.Module, int32, int32) int32
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11508 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn11508
func Fn11508(*base.Module, int32, int32) int32
//go:linkname Fn11516 github.com/rin2yh/fastapi-go/internal/guest/p14.Fn11516
func Fn11516(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11852 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn11852
func Fn11852(*base.Module, int32, int32) int32
//go:linkname Fn11853 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn11853
func Fn11853(*base.Module, int32, int32) int32
//go:linkname Fn11855 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11855
func Fn11855(*base.Module, int32, int32) int32
//go:linkname Fn11984 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn11984
func Fn11984(*base.Module, int32, int32) int32
//go:linkname Fn12310 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn12310
func Fn12310(*base.Module, int32, int32, int32) int32
//go:linkname Fn12314 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12314
func Fn12314(*base.Module, int32)
//go:linkname Fn12318 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12318
func Fn12318(*base.Module, int32, int32) int32
//go:linkname Fn12356 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12356
func Fn12356(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn12398 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12398
func Fn12398(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12423 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12423
func Fn12423(*base.Module, int32, int32) int32
//go:linkname Fn12424 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12424
func Fn12424(*base.Module, int32, int32) int32
//go:linkname Fn12459 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12459
func Fn12459(*base.Module)
//go:linkname Fn12582 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12582
func Fn12582(*base.Module, float64, int32) float64
//go:linkname Fn12613 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn12613
func Fn12613(*base.Module, int32) int32
//go:linkname Fn12614 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12614
func Fn12614(*base.Module, int32)
//go:linkname Fn12616 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12616
func Fn12616(*base.Module, int32) int32
//go:linkname Fn12620 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12620
func Fn12620(*base.Module)
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32)
//go:linkname Fn12627 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12627
func Fn12627(*base.Module, int32, int32) int32
//go:linkname Fn12628 github.com/rin2yh/fastapi-go/internal/guest/p22.Fn12628
func Fn12628(*base.Module, int32, int32, int32) int32
//go:linkname Fn12643 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12643
func Fn12643(*base.Module, int32)
//go:linkname Fn12645 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12645
func Fn12645(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12647 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12647
func Fn12647(*base.Module, int32) int32
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12659 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12659
func Fn12659(*base.Module, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/fastapi-go/internal/guest/p23.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12691 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12691
func Fn12691(*base.Module, int32, int32) int32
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
