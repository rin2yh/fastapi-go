//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn63 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn63
func Fn63(*base.Module, int32) int32
//go:linkname Fn65 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn65
func Fn65(*base.Module, int32, int32, int32) int32
//go:linkname Fn66 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn67 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn67
func Fn67(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn69 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn69
func Fn69(*base.Module, int32, int32) int32
//go:linkname Fn73 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn73
func Fn73(*base.Module, int32) int32
//go:linkname Fn75 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn75
func Fn75(*base.Module, int32) int32
//go:linkname Fn87 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn87
func Fn87(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn94 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn94
func Fn94(*base.Module, int32)
//go:linkname Fn95 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32, int32) int32
//go:linkname Fn137 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn137
func Fn137(*base.Module, int32, int32, int32) int32
//go:linkname Fn138 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn138
func Fn138(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn191 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn191
func Fn191(*base.Module, int32) int32
//go:linkname Fn296 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn296
func Fn296(*base.Module, int32) int32
//go:linkname Fn302 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn302
func Fn302(*base.Module, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn560 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn560
func Fn560(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn848 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn848
func Fn848(*base.Module, int32) int32
//go:linkname Fn860 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn860
func Fn860(*base.Module, int32, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn869 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn869
func Fn869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn874
func Fn874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1563 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1563
func Fn1563(*base.Module, int32, int32, int32) int32
//go:linkname Fn1564 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1564
func Fn1564(*base.Module, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1574
func Fn1574(*base.Module, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1661 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1661
func Fn1661(*base.Module, int32) int32
//go:linkname Fn1663 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn1868 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1868
func Fn1868(*base.Module, int32, int32, int32) int32
//go:linkname Fn1910 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn1910
func Fn1910(*base.Module, int32, int32) int32
//go:linkname Fn2067 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2067
func Fn2067(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2091 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn2091
func Fn2091(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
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
//go:linkname Fn2170 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2178 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2178
func Fn2178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2183 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2183
func Fn2183(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2200 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2200
func Fn2200(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2566 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2566
func Fn2566(*base.Module, int32) int32
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2995 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn3035 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3035
func Fn3035(*base.Module) int32
//go:linkname Fn3039 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn3039
func Fn3039(*base.Module, int32) int32
//go:linkname Fn3040 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3040
func Fn3040(*base.Module, int32, int32) int32
//go:linkname Fn3046 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn3046
func Fn3046(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3086 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3086
func Fn3086(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3216 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn3216
func Fn3216(*base.Module, int32, int32)
//go:linkname Fn3415 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3441 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3441
func Fn3441(*base.Module, int32, int32) int32
//go:linkname Fn3501 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3501
func Fn3501(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3503 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3503
func Fn3503(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3505 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3505
func Fn3505(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3783 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3783
func Fn3783(*base.Module, int32, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4107
func Fn4107(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4108
func Fn4108(*base.Module, int32)
//go:linkname Fn4114 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4114
func Fn4114(*base.Module, int32, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4116
func Fn4116(*base.Module) int32
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4117
func Fn4117(*base.Module, int32, int32) int32
//go:linkname Fn4120 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn4120
func Fn4120(*base.Module, int32, int32) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4133 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4135 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4135
func Fn4135(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4214 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4214
func Fn4214(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4241 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn4241
func Fn4241(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4394 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4394
func Fn4394(*base.Module, int32) int32
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4414 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4414
func Fn4414(*base.Module, int32, int32) int32
//go:linkname Fn4477 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4477
func Fn4477(*base.Module, int32, int32, int32)
//go:linkname Fn4603 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4603
func Fn4603(*base.Module, int32, int32, int32) int32
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4660 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4660
func Fn4660(*base.Module, int32, int32, int32)
//go:linkname Fn4677 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn4677
func Fn4677(*base.Module, int32, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4746 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn4746
func Fn4746(*base.Module, int32, int32)
//go:linkname Fn4748 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn4748
func Fn4748(*base.Module, int32, int32)
//go:linkname Fn4788 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4788
func Fn4788(*base.Module, int32) int32
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4823 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4823
func Fn4823(*base.Module, int32, int32) int32
//go:linkname Fn4835 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn4835
func Fn4835(*base.Module, int32, int32)
//go:linkname Fn4841 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4841
func Fn4841(*base.Module)
//go:linkname Fn4845 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4845
func Fn4845(*base.Module, int32)
//go:linkname Fn4952 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn4952
func Fn4952(*base.Module, int32) int32
//go:linkname Fn5007 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5007
func Fn5007(*base.Module, int32) int32
//go:linkname Fn5014 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5014
func Fn5014(*base.Module, int32, int32)
//go:linkname Fn5025 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn5025
func Fn5025(*base.Module, int32) int32
//go:linkname Fn5038 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5038
func Fn5038(*base.Module, int32, int32)
//go:linkname Fn5162 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5162
func Fn5162(*base.Module, int32) int32
//go:linkname Fn6343 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn6343
func Fn6343(*base.Module, int32, int32, int32) int32
//go:linkname Fn6926 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn6926
func Fn6926(*base.Module, int32) int32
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
//go:linkname Fn8568 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8568
func Fn8568(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8580 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8580
func Fn8580(*base.Module, int32)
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
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8597
func Fn8597(*base.Module, int32, int32, int32)
//go:linkname Fn8611 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8611
func Fn8611(*base.Module, int32)
//go:linkname Fn8613 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8613
func Fn8613(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8619 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8619
func Fn8619(*base.Module, int32)
//go:linkname Fn8627 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8627
func Fn8627(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8628 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8628
func Fn8628(*base.Module)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8630
func Fn8630(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8644 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8644
func Fn8644(*base.Module, int32, int32) int32
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn8717 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8717
func Fn8717(*base.Module, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8794 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8794
func Fn8794(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8795 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8795
func Fn8795(*base.Module, int32, int32)
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn8823 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8823
func Fn8823(*base.Module, int32, int32, int32)
//go:linkname Fn8824 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn8824
func Fn8824(*base.Module, int32)
//go:linkname Fn8831 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn8831
func Fn8831(*base.Module, int32, int32, int32)
//go:linkname Fn8861 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8861
func Fn8861(*base.Module, int32)
//go:linkname Fn8987 github.com/rin2yh/fastapi-go/internal/guest/p7.Fn8987
func Fn8987(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8989 github.com/rin2yh/fastapi-go/internal/guest/p8.Fn8989
func Fn8989(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8995 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8995
func Fn8995(*base.Module, int32, int32)
//go:linkname Fn9002 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9002
func Fn9002(*base.Module, int32)
//go:linkname Fn9016 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9016
func Fn9016(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9045 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9045
func Fn9045(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9141 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn9141
func Fn9141(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9168 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9168
func Fn9168(*base.Module, int32, int64)
//go:linkname Fn9219 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9219
func Fn9219(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9331 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9331
func Fn9331(*base.Module, int32, int32, int32)
//go:linkname Fn9332 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9332
func Fn9332(*base.Module, int32, int32, int32)
//go:linkname Fn9338 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9338
func Fn9338(*base.Module, int32, int32, int32)
//go:linkname Fn9363 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9363
func Fn9363(*base.Module, int32)
//go:linkname Fn9369 github.com/rin2yh/fastapi-go/internal/guest/p29.Fn9369
func Fn9369(*base.Module, int32, int32, int32)
//go:linkname Fn9382 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn9382
func Fn9382(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9398 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn9398
func Fn9398(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9418 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9418
func Fn9418(*base.Module, int32, int32, int32)
//go:linkname Fn9426 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9426
func Fn9426(*base.Module, int32, int32, int32)
//go:linkname Fn9461 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9461
func Fn9461(*base.Module, int32, int32, int32)
//go:linkname Fn9480 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9481 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn9481
func Fn9481(*base.Module, int32, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9745 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9745
func Fn9745(*base.Module, int32)
//go:linkname Fn9785 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn9785
func Fn9785(*base.Module, int32, int32)
//go:linkname Fn9797 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9797
func Fn9797(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9798 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9798
func Fn9798(*base.Module, int32, int32)
//go:linkname Fn10076 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn10076
func Fn10076(*base.Module, int32, int32, int32)
//go:linkname Fn10167 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10167
func Fn10167(*base.Module, int32, int32, int32)
//go:linkname Fn10168 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10168
func Fn10168(*base.Module, int32, int32, float64)
//go:linkname Fn10169 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10169
func Fn10169(*base.Module, int32) int32
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11091 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn11091
func Fn11091(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11118 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11118
func Fn11118(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11264 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11264
func Fn11264(*base.Module, int32)
//go:linkname Fn11268 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn11268
func Fn11268(*base.Module, int32, int32, int64)
//go:linkname Fn11333 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn11333
func Fn11333(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11338 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11338
func Fn11338(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11363 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn11363
func Fn11363(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11366 github.com/rin2yh/fastapi-go/internal/guest/p25.Fn11366
func Fn11366(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11367 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn11367
func Fn11367(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11407 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11407
func Fn11407(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11554 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11554
func Fn11554(*base.Module, int32)
//go:linkname Fn11566 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn11566
func Fn11566(*base.Module, int32)
//go:linkname Fn11567 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11567
func Fn11567(*base.Module, int32) int32
//go:linkname Fn11577 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn11577
func Fn11577(*base.Module, int32)
//go:linkname Fn11675 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11675
func Fn11675(*base.Module, int32)
//go:linkname Fn12062 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12062
func Fn12062(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12138 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn12138
func Fn12138(*base.Module, int32)
//go:linkname Fn12139 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn12139
func Fn12139(*base.Module, int32)
//go:linkname Fn12549 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn12549
func Fn12549(*base.Module, int32, int32) int32
//go:linkname Fn12645 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12645
func Fn12645(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12678
func Fn12678(*base.Module, int32, int32) int32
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
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12726
func Fn12726(*base.Module, int32, int32) int32
//go:linkname Fn12727 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
