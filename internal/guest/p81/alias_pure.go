//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn63 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn63
func Fn63(*base.Module, int32) int32
//go:linkname Fn69 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn69
func Fn69(*base.Module, int32, int32) int32
//go:linkname Fn73 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn73
func Fn73(*base.Module, int32) int32
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn74
func Fn74(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn75
func Fn75(*base.Module, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn94 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn94
func Fn94(*base.Module, int32)
//go:linkname Fn164 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn209 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn209
func Fn209(*base.Module, int32) int32
//go:linkname Fn212 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn212
func Fn212(*base.Module, int32) int32
//go:linkname Fn230 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn230
func Fn230(*base.Module, int32) int32
//go:linkname Fn401 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn401
func Fn401(*base.Module, int32) int32
//go:linkname Fn449 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn449
func Fn449(*base.Module, int32, int32) int32
//go:linkname Fn485 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn485
func Fn485(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn498 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn498
func Fn498(*base.Module, int32, int32, int32) int32
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn507
func Fn507(*base.Module, int32, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn523 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn523
func Fn523(*base.Module, int32, int32, int32) int32
//go:linkname Fn530 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn530
func Fn530(*base.Module, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn573 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn573
func Fn573(*base.Module, int32, int32) int32
//go:linkname Fn576 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn576
func Fn576(*base.Module, int32, int32) int32
//go:linkname Fn588 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn588
func Fn588(*base.Module, int32, int32, int32) int32
//go:linkname Fn594 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn594
func Fn594(*base.Module, int32) int32
//go:linkname Fn639 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn639
func Fn639(*base.Module, int32, int32) int32
//go:linkname Fn642 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn642
func Fn642(*base.Module, int32, int32) int32
//go:linkname Fn739 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn739
func Fn739(*base.Module, int32, int32) int32
//go:linkname Fn758 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn758
func Fn758(*base.Module, int32) int32
//go:linkname Fn778 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn778
func Fn778(*base.Module, int32, int32) int32
//go:linkname Fn848 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn848
func Fn848(*base.Module, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn849
func Fn849(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn858 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn858
func Fn858(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn973 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn973
func Fn973(*base.Module, int32) int32
//go:linkname Fn1085 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1085
func Fn1085(*base.Module, int32, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1441 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn1441
func Fn1441(*base.Module, int32) int32
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1572 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1572
func Fn1572(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1646 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1653
func Fn1653(*base.Module, int32) int32
//go:linkname Fn1661 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1661
func Fn1661(*base.Module, int32) int32
//go:linkname Fn1663 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1694 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1694
func Fn1694(*base.Module, int32, int32) float64
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1800 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1800
func Fn1800(*base.Module, int32, int32) int32
//go:linkname Fn1803 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1803
func Fn1803(*base.Module, int32, int32, int32) int32
//go:linkname Fn1812 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn1812
func Fn1812(*base.Module, int32, int32, int32) int32
//go:linkname Fn1838 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1838
func Fn1838(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn1896 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn1896
func Fn1896(*base.Module, int32, int32, int32) int32
//go:linkname Fn2140 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2140
func Fn2140(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2161 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2161
func Fn2161(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2214 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2214
func Fn2214(*base.Module, int32, int32, int32)
//go:linkname Fn2215 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn2215
func Fn2215(*base.Module, int32)
//go:linkname Fn2216 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2216
func Fn2216(*base.Module, int32, int32, int32)
//go:linkname Fn2239 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2239
func Fn2239(*base.Module, int32, int32) int32
//go:linkname Fn2283 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn2283
func Fn2283(*base.Module, int32)
//go:linkname Fn2356 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2356
func Fn2356(*base.Module, int32, int32)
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
//go:linkname Fn2373 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2373
func Fn2373(*base.Module, int32, int32) int32
//go:linkname Fn2374 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2374
func Fn2374(*base.Module, int32)
//go:linkname Fn2566 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2566
func Fn2566(*base.Module, int32) int32
//go:linkname Fn2573 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2573
func Fn2573(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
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
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3064
func Fn3064(*base.Module, int32, int32, int32) int32
//go:linkname Fn3078 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3078
func Fn3078(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3111 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3111
func Fn3111(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3112 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn3112
func Fn3112(*base.Module, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3128 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3128
func Fn3128(*base.Module, int32) int32
//go:linkname Fn3151 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn3151
func Fn3151(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3152 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3152
func Fn3152(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3153 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3153
func Fn3153(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3154 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn3154
func Fn3154(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3162 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3162
func Fn3162(*base.Module, int32, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3181
func Fn3181(*base.Module, int32) int32
//go:linkname Fn3203 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn3203
func Fn3203(*base.Module, int32, int32)
//go:linkname Fn3413 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn3413
func Fn3413(*base.Module, int32) int32
//go:linkname Fn3415 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3489 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn3489
func Fn3489(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3602 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3602
func Fn3602(*base.Module, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3775 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn3775
func Fn3775(*base.Module) int32
//go:linkname Fn3781 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn3781
func Fn3781(*base.Module, int32, int32, int32) int32
//go:linkname Fn3793 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3793
func Fn3793(*base.Module, int32, int32, int32) int32
//go:linkname Fn4078 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4078
func Fn4078(*base.Module, int32)
//go:linkname Fn4099 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4099
func Fn4099(*base.Module, int32, int32)
//go:linkname Fn4100 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4100
func Fn4100(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4101 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn4101
func Fn4101(*base.Module, int32, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4106 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4106
func Fn4106(*base.Module, int32, int32, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4107
func Fn4107(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn4132 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4132
func Fn4132(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4135 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4135
func Fn4135(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4148 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4148
func Fn4148(*base.Module, int32, int32, int32) int32
//go:linkname Fn4214 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4214
func Fn4214(*base.Module, int32)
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
//go:linkname Fn4266 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn4266
func Fn4266(*base.Module, int32, int32, int32)
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4276 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4276
func Fn4276(*base.Module, int32) int32
//go:linkname Fn4409 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn4409
func Fn4409(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4454 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4454
func Fn4454(*base.Module, int32)
//go:linkname Fn4456 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4456
func Fn4456(*base.Module, int32)
//go:linkname Fn4462 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4462
func Fn4462(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4610 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4653 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4653
func Fn4653(*base.Module, int32, int32, int32) int32
//go:linkname Fn4672 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn4672
func Fn4672(*base.Module, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn4673 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4673
func Fn4673(*base.Module, int32, int32, int32)
//go:linkname Fn4674 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn4674
func Fn4674(*base.Module, int32)
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4722 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4722
func Fn4722(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4743 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn4743
func Fn4743(*base.Module, int32, int32)
//go:linkname Fn4744 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn4744
func Fn4744(*base.Module, int32, int32)
//go:linkname Fn4763 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4763
func Fn4763(*base.Module, int32)
//go:linkname Fn4780 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4780
func Fn4780(*base.Module, int32)
//go:linkname Fn4795 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4795
func Fn4795(*base.Module) int32
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4828 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4828
func Fn4828(*base.Module) int32
//go:linkname Fn4847 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4847
func Fn4847(*base.Module, int32)
//go:linkname Fn4872 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn4872
func Fn4872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4900 github.com/rin2yh/fastapi-go/internal/guest/p16.Fn4900
func Fn4900(*base.Module, int32, int32, int32) int32
//go:linkname Fn5015 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn5015
func Fn5015(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5027 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn5027
func Fn5027(*base.Module, int32, int32, int32)
//go:linkname Fn5112 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5112
func Fn5112(*base.Module, int32) int32
//go:linkname Fn5191 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn5191
func Fn5191(*base.Module, int32, int32, int32) int32
//go:linkname Fn5204 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn5204
func Fn5204(*base.Module, int32, int32) int32
//go:linkname Fn5241 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5241
func Fn5241(*base.Module, int32, int32, int32) int32
//go:linkname Fn5620 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn5620
func Fn5620(*base.Module, int64, int64, int32) int32
//go:linkname Fn5621 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn5621
func Fn5621(*base.Module, int32, int64, int32) int32
//go:linkname Fn5636 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn5636
func Fn5636(*base.Module, int32, int32, int32) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6923
func Fn6923(*base.Module, int32) int32
//go:linkname Fn7727 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn7727
func Fn7727(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8071 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn8071
func Fn8071(*base.Module, int32, int32, int32) int32
//go:linkname Fn8082 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn8082
func Fn8082(*base.Module, int32)
//go:linkname Fn8161 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8161
func Fn8161(*base.Module, int32, int32, int32) int32
//go:linkname Fn8325 github.com/rin2yh/fastapi-go/internal/guest/p16.Fn8325
func Fn8325(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8348 github.com/rin2yh/fastapi-go/internal/guest/p28.Fn8348
func Fn8348(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn8674 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8674
func Fn8674(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8697 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn8697
func Fn8697(*base.Module, int32) int32
//go:linkname Fn8698 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn8698
func Fn8698(*base.Module, int32) int32
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8818 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8818
func Fn8818(*base.Module, int32, int32, int32)
//go:linkname Fn8841 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn8841
func Fn8841(*base.Module, int32, int32)
//go:linkname Fn8861 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8861
func Fn8861(*base.Module, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9155 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn9155
func Fn9155(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9209 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9209
func Fn9209(*base.Module, int32, int32, int32) int32
//go:linkname Fn9219 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9219
func Fn9219(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9331 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9331
func Fn9331(*base.Module, int32, int32, int32)
//go:linkname Fn9350 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9350
func Fn9350(*base.Module, int32)
//go:linkname Fn9424 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn9424
func Fn9424(*base.Module, int32, int32)
//go:linkname Fn9426 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9426
func Fn9426(*base.Module, int32, int32, int32)
//go:linkname Fn9473 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn9473
func Fn9473(*base.Module, int32, int32)
//go:linkname Fn9515 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn9515
func Fn9515(*base.Module, int32, int32) int32
//go:linkname Fn9629 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn9629
func Fn9629(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9745 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9745
func Fn9745(*base.Module, int32)
//go:linkname Fn9797 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9797
func Fn9797(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9798 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9798
func Fn9798(*base.Module, int32, int32)
//go:linkname Fn10062 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10062
func Fn10062(*base.Module, int32, int32)
//go:linkname Fn10146 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn10146
func Fn10146(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10332 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn10332
func Fn10332(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10733 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn10733
func Fn10733(*base.Module, int32, int32, int32)
//go:linkname Fn10734 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10734
func Fn10734(*base.Module, int32, int32, int32)
//go:linkname Fn10903 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10903
func Fn10903(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11377 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn11377
func Fn11377(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11378 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn11378
func Fn11378(*base.Module, int32, int32, int32)
//go:linkname Fn11379 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn11379
func Fn11379(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11411
func Fn11411(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11528 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11528
func Fn11528(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11693 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11693
func Fn11693(*base.Module, int32, int32)
//go:linkname Fn12062 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12062
func Fn12062(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12138 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn12138
func Fn12138(*base.Module, int32)
//go:linkname Fn12139 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn12139
func Fn12139(*base.Module, int32)
//go:linkname Fn12172 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn12172
func Fn12172(*base.Module, int32, int32)
//go:linkname Fn12323 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12323
func Fn12323(*base.Module, int32, int32) int32
//go:linkname Fn12379 github.com/rin2yh/fastapi-go/internal/guest/p28.Fn12379
func Fn12379(*base.Module)
//go:linkname Fn12407 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn12407
func Fn12407(*base.Module)
//go:linkname Fn12471 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn12471
func Fn12471(*base.Module, int32) int32
//go:linkname Fn12472 github.com/rin2yh/fastapi-go/internal/guest/p37.Fn12472
func Fn12472(*base.Module, int32, int32) int32
//go:linkname Fn12473 github.com/rin2yh/fastapi-go/internal/guest/p15.Fn12473
func Fn12473(*base.Module, int32, int32, int32) int32
//go:linkname Fn12478 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12478
func Fn12478(*base.Module, int32, int32) int32
//go:linkname Fn12487 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12487
func Fn12487(*base.Module) int32
//go:linkname Fn12556 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12556
func Fn12556(*base.Module, float64) float64
//go:linkname Fn12560 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12560
func Fn12560(*base.Module, float64, float64) float64
//go:linkname Fn12562 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn12562
func Fn12562(*base.Module, float64, int32) int32
//go:linkname Fn12563 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12563
func Fn12563(*base.Module, float64, float64, int32) float64
//go:linkname Fn12565 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12565
func Fn12565(*base.Module, float64) float64
//go:linkname Fn12571 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12571
func Fn12571(*base.Module, int32) float64
//go:linkname Fn12572 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12572
func Fn12572(*base.Module, int32) float64
//go:linkname Fn12573 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12573
func Fn12573(*base.Module, float64) float64
//go:linkname Fn12574 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12574
func Fn12574(*base.Module, float64, int64, int64) float64
//go:linkname Fn12577 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn12577
func Fn12577(*base.Module, float64) float64
//go:linkname Fn12580 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12580
func Fn12580(*base.Module, float64, int32) float64
//go:linkname Fn12581 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12581
func Fn12581(*base.Module, float64, float64) float64
//go:linkname Fn12582 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12582
func Fn12582(*base.Module, float64, int32) float64
//go:linkname Fn12585 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn12585
func Fn12585(*base.Module, float64) float64
//go:linkname Fn12595 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12595
func Fn12595(*base.Module, float64, int32) float64
//go:linkname Fn12598 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12598
func Fn12598(*base.Module, float64, float64, int32) float64
//go:linkname Fn12619 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12619
func Fn12619(*base.Module, int32) int32
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12636 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12636
func Fn12636(*base.Module, int32, int32) int32
//go:linkname Fn12645 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12645
func Fn12645(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12660 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12660
func Fn12660(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12677 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12677
func Fn12677(*base.Module, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/fastapi-go/internal/guest/p23.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12686 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12686
func Fn12686(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12726
func Fn12726(*base.Module, int32, int32) int32
