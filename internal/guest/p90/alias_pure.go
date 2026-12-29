//go:build !arm64 && !amd64

package p90

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn63 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn63
func Fn63(*base.Module, int32) int32
//go:linkname Fn67 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn67
func Fn67(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn69 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn69
func Fn69(*base.Module, int32, int32) int32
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
//go:linkname Fn197 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn197
func Fn197(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn208 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn208
func Fn208(*base.Module, int32) int32
//go:linkname Fn209 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn209
func Fn209(*base.Module, int32) int32
//go:linkname Fn228 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn228
func Fn228(*base.Module, int32) int32
//go:linkname Fn231 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn231
func Fn231(*base.Module, int32) int32
//go:linkname Fn241 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn241
func Fn241(*base.Module, int32) int32
//go:linkname Fn242 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn242
func Fn242(*base.Module, int32)
//go:linkname Fn254 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn254
func Fn254(*base.Module, int32) int32
//go:linkname Fn256 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn256
func Fn256(*base.Module, int32)
//go:linkname Fn257 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn257
func Fn257(*base.Module, int32) int32
//go:linkname Fn280 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn280
func Fn280(*base.Module, int32)
//go:linkname Fn306 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn306
func Fn306(*base.Module, int32) int32
//go:linkname Fn439 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn439
func Fn439(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn440 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn440
func Fn440(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn484 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn484
func Fn484(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn560 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn560
func Fn560(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn576 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn576
func Fn576(*base.Module, int32, int32) int32
//go:linkname Fn739 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn739
func Fn739(*base.Module, int32, int32) int32
//go:linkname Fn755 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn755
func Fn755(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn758 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn758
func Fn758(*base.Module, int32) int32
//go:linkname Fn848 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn848
func Fn848(*base.Module, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn849
func Fn849(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn850 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn858 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn858
func Fn858(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn866 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn866
func Fn866(*base.Module, int32, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn874
func Fn874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1098 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1098
func Fn1098(*base.Module, int32, int32) int32
//go:linkname Fn1103 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1103
func Fn1103(*base.Module, int32, int32)
//go:linkname Fn1119 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1119
func Fn1119(*base.Module, int32, int32) int32
//go:linkname Fn1123 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1123
func Fn1123(*base.Module, int32, int32) int32
//go:linkname Fn1126 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn1126
func Fn1126(*base.Module, int32, int32) int32
//go:linkname Fn1129 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1129
func Fn1129(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1568 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1568
func Fn1568(*base.Module, int32, int32, int32) int32
//go:linkname Fn1572 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1572
func Fn1572(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1574
func Fn1574(*base.Module, int32, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1685 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn1685
func Fn1685(*base.Module, int32, int32, int32) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1777
func Fn1777(*base.Module, int32, int32, int32) int32
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1788 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn1788
func Fn1788(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1809 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1809
func Fn1809(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1814 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn1814
func Fn1814(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1824 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1824
func Fn1824(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1867 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1867
func Fn1867(*base.Module, int32, int32) int32
//go:linkname Fn1868 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1868
func Fn1868(*base.Module, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn1903 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn1903
func Fn1903(*base.Module, int32, int32, int32) int32
//go:linkname Fn2008 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn2008
func Fn2008(*base.Module, int32, int32, int32) int32
//go:linkname Fn2104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2104
func Fn2104(*base.Module, int32) int32
//go:linkname Fn2105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2140 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2140
func Fn2140(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2146 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2146
func Fn2146(*base.Module, int32) int32
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2161 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2161
func Fn2161(*base.Module, int32, int32, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2165
func Fn2165(*base.Module, int32, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2178 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2178
func Fn2178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2183 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2183
func Fn2183(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn2215
func Fn2215(*base.Module, int32)
//go:linkname Fn2260 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn2260
func Fn2260(*base.Module, int32, int32, int32)
//go:linkname Fn2358 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32, int32) int32
//go:linkname Fn2360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2360
func Fn2360(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2373 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2373
func Fn2373(*base.Module, int32, int32) int32
//go:linkname Fn2467 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2467
func Fn2467(*base.Module, int32, int32) int32
//go:linkname Fn2475 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn2475
func Fn2475(*base.Module, int32, int32) int32
//go:linkname Fn2476 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn2476
func Fn2476(*base.Module, int32, int32) int32
//go:linkname Fn2477 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2477
func Fn2477(*base.Module, int32, int32) int32
//go:linkname Fn2573 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2573
func Fn2573(*base.Module, int32, int32) int32
//go:linkname Fn2607 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2607
func Fn2607(*base.Module, int32) int32
//go:linkname Fn2618 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2618
func Fn2618(*base.Module, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2641 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn2641
func Fn2641(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2677 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2677
func Fn2677(*base.Module, int32) int32
//go:linkname Fn2711 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2711
func Fn2711(*base.Module, int32, int32) int32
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
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3064
func Fn3064(*base.Module, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3149 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn3149
func Fn3149(*base.Module, int32) int32
//go:linkname Fn3165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn3165
func Fn3165(*base.Module, int32, int32) int32
//go:linkname Fn3415 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3508 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3508
func Fn3508(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3602 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3602
func Fn3602(*base.Module, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3810 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn3810
func Fn3810(*base.Module, int32) int32
//go:linkname Fn4008 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn4008
func Fn4008(*base.Module, int32)
//go:linkname Fn4035 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn4035
func Fn4035(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4049 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4049
func Fn4049(*base.Module, int32, int32) int32
//go:linkname Fn4059 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4059
func Fn4059(*base.Module, int32) int32
//go:linkname Fn4063 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4063
func Fn4063(*base.Module, int32, int32) int32
//go:linkname Fn4066 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn4066
func Fn4066(*base.Module, int32, int32) int32
//go:linkname Fn4069 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4069
func Fn4069(*base.Module, int32)
//go:linkname Fn4070 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4070
func Fn4070(*base.Module, int32)
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4106 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4106
func Fn4106(*base.Module, int32, int32, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4107
func Fn4107(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4108
func Fn4108(*base.Module, int32)
//go:linkname Fn4109 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4109
func Fn4109(*base.Module, int32) int32
//go:linkname Fn4110 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32, int32)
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
//go:linkname Fn4120 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn4120
func Fn4120(*base.Module, int32, int32) int32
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
//go:linkname Fn4138 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn4138
func Fn4138(*base.Module, int32, int32, int32) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4148 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4148
func Fn4148(*base.Module, int32, int32, int32) int32
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4156 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn4156
func Fn4156(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4214 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4214
func Fn4214(*base.Module, int32)
//go:linkname Fn4216 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4216
func Fn4216(*base.Module, int32) int32
//go:linkname Fn4218 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4218
func Fn4218(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4220
func Fn4220(*base.Module, int32, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4229 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn4229
func Fn4229(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4234 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn4234
func Fn4234(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4268 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4268
func Fn4268(*base.Module, int32, int32, int32)
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4274 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn4274
func Fn4274(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4281 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4281
func Fn4281(*base.Module, int32) int32
//go:linkname Fn4335 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn4335
func Fn4335(*base.Module, int32, int32, int32) int32
//go:linkname Fn4338 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn4338
func Fn4338(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4342 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4342
func Fn4342(*base.Module, int32)
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4653 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4653
func Fn4653(*base.Module, int32, int32, int32) int32
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4722 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4722
func Fn4722(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4759 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4759
func Fn4759(*base.Module, int32)
//go:linkname Fn4763 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4763
func Fn4763(*base.Module, int32)
//go:linkname Fn4766 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4766
func Fn4766(*base.Module, int32)
//go:linkname Fn4772 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4772
func Fn4772(*base.Module, int32) int32
//go:linkname Fn4773 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4773
func Fn4773(*base.Module, int32) int32
//go:linkname Fn4779 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn4779
func Fn4779(*base.Module, int32, int32) int32
//go:linkname Fn4780 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4780
func Fn4780(*base.Module, int32)
//go:linkname Fn4783 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4783
func Fn4783(*base.Module) int32
//go:linkname Fn4784 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4784
func Fn4784(*base.Module, int64) int32
//go:linkname Fn4790 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4790
func Fn4790(*base.Module, int32)
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4805 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn4805
func Fn4805(*base.Module, int32) int32
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4828 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4828
func Fn4828(*base.Module) int32
//go:linkname Fn4962 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn4962
func Fn4962(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4968 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn4968
func Fn4968(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5114 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5114
func Fn5114(*base.Module) int32
//go:linkname Fn5260 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn5260
func Fn5260(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6646 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn6646
func Fn6646(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn6689 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn6689
func Fn6689(*base.Module, int32, int32, int32) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6923
func Fn6923(*base.Module, int32) int32
//go:linkname Fn6987 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn6987
func Fn6987(*base.Module, int32) int32
//go:linkname Fn7357 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn7357
func Fn7357(*base.Module, int32, int32) int32
//go:linkname Fn7361 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn7361
func Fn7361(*base.Module, int32, int32) int32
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
//go:linkname Fn8594 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8606 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8606
func Fn8606(*base.Module, int32, int32, int32)
//go:linkname Fn8613 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8613
func Fn8613(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8628 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8628
func Fn8628(*base.Module)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8630
func Fn8630(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8674 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8674
func Fn8674(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn8831 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn8831
func Fn8831(*base.Module, int32, int32, int32)
//go:linkname Fn8980 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn8980
func Fn8980(*base.Module, int32, int32, int32)
//go:linkname Fn8981 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8981
func Fn8981(*base.Module, int32)
//go:linkname Fn8986 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8986
func Fn8986(*base.Module, int32, int32) int32
//go:linkname Fn9128 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn9128
func Fn9128(*base.Module, int32, int32) int32
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9155 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn9155
func Fn9155(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9158 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9158
func Fn9158(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9168 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9168
func Fn9168(*base.Module, int32, int64)
//go:linkname Fn9178 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9178
func Fn9178(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9192 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn9192
func Fn9192(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9293 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9293
func Fn9293(*base.Module, int32, int32) int32
//go:linkname Fn9295 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9295
func Fn9295(*base.Module, int32, int32) int32
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9659 github.com/rin2yh/fastapi-go/internal/guest/p22.Fn9659
func Fn9659(*base.Module, int32, int32)
//go:linkname Fn9745 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9745
func Fn9745(*base.Module, int32)
//go:linkname Fn9963 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn9963
func Fn9963(*base.Module, int32, int32) int32
//go:linkname Fn9973 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9973
func Fn9973(*base.Module, int32, int32) int32
//go:linkname Fn10193 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn10193
func Fn10193(*base.Module, int32, int32, int32)
//go:linkname Fn10194 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10194
func Fn10194(*base.Module, int32, int32, int32)
//go:linkname Fn10464 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn10464
func Fn10464(*base.Module, int32, int32) int32
//go:linkname Fn10481 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn10481
func Fn10481(*base.Module, int32, int32, int32) int32
//go:linkname Fn10482 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn10482
func Fn10482(*base.Module, int32, int32) int32
//go:linkname Fn10483 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn10483
func Fn10483(*base.Module, int32, int32, int32)
//go:linkname Fn10484 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn10484
func Fn10484(*base.Module, int32, int32)
//go:linkname Fn10488 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn10488
func Fn10488(*base.Module, int32) int32
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn10617 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10617
func Fn10617(*base.Module, int32)
//go:linkname Fn10626 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn10626
func Fn10626(*base.Module, int32, int32, int32)
//go:linkname Fn10728 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn10728
func Fn10728(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10899 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10899
func Fn10899(*base.Module, int32, int32, int32)
//go:linkname Fn11074 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn11074
func Fn11074(*base.Module, int32, int32) int32
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11363 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn11363
func Fn11363(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11386 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn11386
func Fn11386(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11407 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11407
func Fn11407(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11524 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11524
func Fn11524(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11528 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11528
func Fn11528(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11533 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn11533
func Fn11533(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11551 github.com/rin2yh/fastapi-go/internal/guest/p20.Fn11551
func Fn11551(*base.Module, int32)
//go:linkname Fn11652 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn11652
func Fn11652(*base.Module, int32)
//go:linkname Fn11653 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn11653
func Fn11653(*base.Module, int32)
//go:linkname Fn11654 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn11654
func Fn11654(*base.Module, int32)
//go:linkname Fn11656 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn11656
func Fn11656(*base.Module, int32)
//go:linkname Fn11657 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn11657
func Fn11657(*base.Module, int32)
//go:linkname Fn11797 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn11797
func Fn11797(*base.Module, int32, int32) int32
//go:linkname Fn11917 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn11917
func Fn11917(*base.Module, int32, int32, int32)
//go:linkname Fn12192 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12192
func Fn12192(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12193 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12193
func Fn12193(*base.Module, int32, int32, int32) int32
//go:linkname Fn12195 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn12195
func Fn12195(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12323 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12323
func Fn12323(*base.Module, int32, int32) int32
//go:linkname Fn12341 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12341
func Fn12341(*base.Module, int32, int64, int32) int32
//go:linkname Fn12343 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn12343
func Fn12343(*base.Module, int32) int32
//go:linkname Fn12356 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12356
func Fn12356(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn12439 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn12439
func Fn12439(*base.Module)
//go:linkname Fn12613 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn12613
func Fn12613(*base.Module, int32) int32
//go:linkname Fn12614 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12614
func Fn12614(*base.Module, int32)
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12639 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12639
func Fn12639(*base.Module, int32) int32
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12660 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12660
func Fn12660(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12677 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12677
func Fn12677(*base.Module, int32, int32) int32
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
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12726
func Fn12726(*base.Module, int32, int32) int32
//go:linkname Fn12727 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12730
func Fn12730(*base.Module, int32, int32) int32
