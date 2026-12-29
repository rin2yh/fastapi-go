//go:build !arm64 && !amd64

package p99

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn63 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn63
func Fn63(*base.Module, int32) int32
//go:linkname Fn65 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn65
func Fn65(*base.Module, int32, int32, int32) int32
//go:linkname Fn67 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn67
func Fn67(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn69 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn69
func Fn69(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn74
func Fn74(*base.Module, int32, int32) int32
//go:linkname Fn86 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn86
func Fn86(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn94 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn94
func Fn94(*base.Module, int32)
//go:linkname Fn117 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn117
func Fn117(*base.Module, int32, int32, int32) int32
//go:linkname Fn164 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn197 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn197
func Fn197(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn394 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn394
func Fn394(*base.Module, int32) int32
//go:linkname Fn450 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn450
func Fn450(*base.Module, int32, int32) int32
//go:linkname Fn461 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn461
func Fn461(*base.Module, int32)
//go:linkname Fn462 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn462
func Fn462(*base.Module, int32)
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn530 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn530
func Fn530(*base.Module, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn540 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn540
func Fn540(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn550 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn550
func Fn550(*base.Module, int32, int32) int32
//go:linkname Fn551 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn551
func Fn551(*base.Module, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn739 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn739
func Fn739(*base.Module, int32, int32) int32
//go:linkname Fn758 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn758
func Fn758(*base.Module, int32) int32
//go:linkname Fn778 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn778
func Fn778(*base.Module, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn848 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn848
func Fn848(*base.Module, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn849
func Fn849(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1103 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1103
func Fn1103(*base.Module, int32, int32)
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1442 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn1442
func Fn1442(*base.Module, int32, int32, int32) int32
//go:linkname Fn1549 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1549
func Fn1549(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1646 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1804 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn1804
func Fn1804(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1805 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn1898 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn1898
func Fn1898(*base.Module, int32, int32) int32
//go:linkname Fn1904 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn1904
func Fn1904(*base.Module, int32, int32) int32
//go:linkname Fn1906 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn1906
func Fn1906(*base.Module, int32)
//go:linkname Fn2000 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn2000
func Fn2000(*base.Module, int32, int32) int32
//go:linkname Fn2104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2104
func Fn2104(*base.Module, int32) int32
//go:linkname Fn2105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2140 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2140
func Fn2140(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2145 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2145
func Fn2145(*base.Module, int32, int32) int32
//go:linkname Fn2146 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2146
func Fn2146(*base.Module, int32) int32
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2156 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2156
func Fn2156(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2160 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn2160
func Fn2160(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2161 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2161
func Fn2161(*base.Module, int32, int32, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2170 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2175 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2175
func Fn2175(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2205 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2205
func Fn2205(*base.Module, int32, int32) int32
//go:linkname Fn2236 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn2236
func Fn2236(*base.Module, int32) int32
//go:linkname Fn2307 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn2307
func Fn2307(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2357 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2357
func Fn2357(*base.Module, int32) int32
//go:linkname Fn2358 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32, int32) int32
//go:linkname Fn2360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2360
func Fn2360(*base.Module, int32)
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
//go:linkname Fn2573 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2573
func Fn2573(*base.Module, int32, int32) int32
//go:linkname Fn2607 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2607
func Fn2607(*base.Module, int32) int32
//go:linkname Fn2616 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2616
func Fn2616(*base.Module, int32, int32) int32
//go:linkname Fn2618 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2618
func Fn2618(*base.Module, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2631 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn2631
func Fn2631(*base.Module, int32, int32, int32) int32
//go:linkname Fn2641 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn2641
func Fn2641(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2677 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2677
func Fn2677(*base.Module, int32) int32
//go:linkname Fn2993 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2993
func Fn2993(*base.Module, int32)
//go:linkname Fn2997 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2997
func Fn2997(*base.Module, int32)
//go:linkname Fn3010 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3010
func Fn3010(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3055 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3055
func Fn3055(*base.Module, int32, int32, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3064
func Fn3064(*base.Module, int32, int32, int32) int32
//go:linkname Fn3069 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3069
func Fn3069(*base.Module, int32, int32) int32
//go:linkname Fn3089 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn3089
func Fn3089(*base.Module, int32, int32, int32) int32
//go:linkname Fn3091 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn3091
func Fn3091(*base.Module, int32, int32, int32) int32
//go:linkname Fn3092 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn3092
func Fn3092(*base.Module, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3093
func Fn3093(*base.Module, int32) int32
//go:linkname Fn3111 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3111
func Fn3111(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3114
func Fn3114(*base.Module, int32) int32
//go:linkname Fn3141 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn3141
func Fn3141(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3158 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn3158
func Fn3158(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3180 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn3180
func Fn3180(*base.Module, int32, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3181
func Fn3181(*base.Module, int32) int32
//go:linkname Fn3366 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn3366
func Fn3366(*base.Module, int32)
//go:linkname Fn3415 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3722
func Fn3722(*base.Module, int32, int32) int32
//go:linkname Fn3779 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3779
func Fn3779(*base.Module, int32) int32
//go:linkname Fn3780 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn3780
func Fn3780(*base.Module, int32, int32, int32) int32
//go:linkname Fn4023 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4023
func Fn4023(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4103
func Fn4103(*base.Module, int32, int32, int32)
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4106 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4106
func Fn4106(*base.Module, int32, int32, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4107
func Fn4107(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn4119 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4119
func Fn4119(*base.Module, int32, int32, int32)
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn4125
func Fn4125(*base.Module, int32, int32, int32)
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
//go:linkname Fn4132 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4132
func Fn4132(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4133 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4135 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4135
func Fn4135(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4138 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn4138
func Fn4138(*base.Module, int32, int32, int32) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4148 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4148
func Fn4148(*base.Module, int32, int32, int32) int32
//go:linkname Fn4186 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4186
func Fn4186(*base.Module, int32) int32
//go:linkname Fn4218 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4218
func Fn4218(*base.Module, int32)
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
//go:linkname Fn4281 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4281
func Fn4281(*base.Module, int32) int32
//go:linkname Fn4335 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn4335
func Fn4335(*base.Module, int32, int32, int32) int32
//go:linkname Fn4336 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4336
func Fn4336(*base.Module, int32, int32) int32
//go:linkname Fn4338 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn4338
func Fn4338(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4341 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn4341
func Fn4341(*base.Module, int32)
//go:linkname Fn4342 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4342
func Fn4342(*base.Module, int32)
//go:linkname Fn4352 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn4352
func Fn4352(*base.Module, int32) int32
//go:linkname Fn4366 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4366
func Fn4366(*base.Module, int32, int32, int32) int32
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4422 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn4422
func Fn4422(*base.Module, int32, int32, int32) int32
//go:linkname Fn4478 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn4478
func Fn4478(*base.Module, int32, int32, int32)
//go:linkname Fn4511 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4511
func Fn4511(*base.Module, int32, int32, int32) int32
//go:linkname Fn4514 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn4514
func Fn4514(*base.Module, int32, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4609 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4609
func Fn4609(*base.Module, int32)
//go:linkname Fn4610 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4621 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4621
func Fn4621(*base.Module, int32, int32) int32
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4653 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4653
func Fn4653(*base.Module, int32, int32, int32) int32
//go:linkname Fn4668 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4668
func Fn4668(*base.Module, int32)
//go:linkname Fn4669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4669
func Fn4669(*base.Module, int32)
//go:linkname Fn4670 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn4670
func Fn4670(*base.Module, int32, int64) int32
//go:linkname Fn4671 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4671
func Fn4671(*base.Module, int32)
//go:linkname Fn4673 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4673
func Fn4673(*base.Module, int32, int32, int32)
//go:linkname Fn4677 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn4677
func Fn4677(*base.Module, int32, int32)
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4721 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4721
func Fn4721(*base.Module, int32, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4763 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4763
func Fn4763(*base.Module, int32)
//go:linkname Fn4780 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4780
func Fn4780(*base.Module, int32)
//go:linkname Fn4788 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4788
func Fn4788(*base.Module, int32) int32
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4828 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4828
func Fn4828(*base.Module) int32
//go:linkname Fn4872 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn4872
func Fn4872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4952 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn4952
func Fn4952(*base.Module, int32) int32
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5025 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn5025
func Fn5025(*base.Module, int32) int32
//go:linkname Fn5037 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn5037
func Fn5037(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5114 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5114
func Fn5114(*base.Module) int32
//go:linkname Fn5171 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn5171
func Fn5171(*base.Module) int32
//go:linkname Fn5176 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn5176
func Fn5176(*base.Module, int32, int32, int32) int32
//go:linkname Fn5636 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn5636
func Fn5636(*base.Module, int32, int32, int32) int32
//go:linkname Fn5697 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn5697
func Fn5697(*base.Module, int32) int32
//go:linkname Fn5773 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn5773
func Fn5773(*base.Module, int32, int32, int32) int32
//go:linkname Fn5781 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn5781
func Fn5781(*base.Module, int32, int32, int32) int32
//go:linkname Fn6805 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn6805
func Fn6805(*base.Module, int32) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6923
func Fn6923(*base.Module, int32) int32
//go:linkname Fn7787 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn7787
func Fn7787(*base.Module, int32, int32) int32
//go:linkname Fn8061 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8061
func Fn8061(*base.Module, int32, int32) int32
//go:linkname Fn8074 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn8074
func Fn8074(*base.Module, int32, int32, int32) int32
//go:linkname Fn8189 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8189
func Fn8189(*base.Module, int32, int32, int32, int32, int64, int32)
//go:linkname Fn8236 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn8236
func Fn8236(*base.Module, int32) int32
//go:linkname Fn8250 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn8250
func Fn8250(*base.Module, int32) int32
//go:linkname Fn8251 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn8251
func Fn8251(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8611 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8611
func Fn8611(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8644 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8644
func Fn8644(*base.Module, int32, int32) int32
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8693 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8693
func Fn8693(*base.Module, int32, int32, int32)
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8975 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8975
func Fn8975(*base.Module, int32, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9209 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9209
func Fn9209(*base.Module, int32, int32, int32) int32
//go:linkname Fn9320 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9320
func Fn9320(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9327 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9327
func Fn9327(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9332 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9332
func Fn9332(*base.Module, int32, int32, int32)
//go:linkname Fn9344 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9344
func Fn9344(*base.Module, int32, int32, int32)
//go:linkname Fn9350 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9350
func Fn9350(*base.Module, int32)
//go:linkname Fn9427 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9427
func Fn9427(*base.Module, int32, int32)
//go:linkname Fn9745 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9745
func Fn9745(*base.Module, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10242 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10242
func Fn10242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn11023 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn11023
func Fn11023(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11156 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn11156
func Fn11156(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11515 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn11515
func Fn11515(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11516 github.com/rin2yh/fastapi-go/internal/guest/p14.Fn11516
func Fn11516(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11917 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn11917
func Fn11917(*base.Module, int32, int32, int32)
//go:linkname Fn11918 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn11918
func Fn11918(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12223 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12223
func Fn12223(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12308 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12308
func Fn12308(*base.Module, int32) int32
//go:linkname Fn12323 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12323
func Fn12323(*base.Module, int32, int32) int32
//go:linkname Fn12337 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn12337
func Fn12337(*base.Module, int32) int32
//go:linkname Fn12345 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12345
func Fn12345(*base.Module, int32, int32) int32
//go:linkname Fn12346 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12346
func Fn12346(*base.Module, int32, int32) int32
//go:linkname Fn12370 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12370
func Fn12370(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12420 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12420
func Fn12420(*base.Module, int32, int32) int32
//go:linkname Fn12479 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12479
func Fn12479(*base.Module, int32) int32
//go:linkname Fn12488 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12488
func Fn12488(*base.Module, int32, int32) int32
//go:linkname Fn12490 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12490
func Fn12490(*base.Module, int32, int32, int32)
//go:linkname Fn12491 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12491
func Fn12491(*base.Module, int32, int32, int32)
//go:linkname Fn12501 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn12501
func Fn12501(*base.Module, int32, int32) int32
//go:linkname Fn12504 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn12504
func Fn12504(*base.Module, int32, int32) int32
//go:linkname Fn12607 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12607
func Fn12607(*base.Module, int32, int32) int32
//go:linkname Fn12613 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn12613
func Fn12613(*base.Module, int32) int32
//go:linkname Fn12614 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12614
func Fn12614(*base.Module, int32)
//go:linkname Fn12616 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12616
func Fn12616(*base.Module, int32) int32
//go:linkname Fn12626 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12626
func Fn12626(*base.Module, int32) int32
//go:linkname Fn12645 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12645
func Fn12645(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12673 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12673
func Fn12673(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/fastapi-go/internal/guest/p23.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12682 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12682
func Fn12682(*base.Module, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12717 github.com/rin2yh/fastapi-go/internal/guest/p28.Fn12717
func Fn12717(*base.Module, int32, int32, int32, int32, int32) int32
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
