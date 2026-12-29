//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn63 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn63
func Fn63(*base.Module, int32) int32
//go:linkname Fn65 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn65
func Fn65(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn109 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn109
func Fn109(*base.Module, int32, int32, int32) int32
//go:linkname Fn141 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn141
func Fn141(*base.Module, int32) int32
//go:linkname Fn144 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn144
func Fn144(*base.Module, int32, int32) int32
//go:linkname Fn164 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn170 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn170
func Fn170(*base.Module, int32) int32
//go:linkname Fn209 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn209
func Fn209(*base.Module, int32) int32
//go:linkname Fn241 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn241
func Fn241(*base.Module, int32) int32
//go:linkname Fn255 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn255
func Fn255(*base.Module, int32) int32
//go:linkname Fn260 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn260
func Fn260(*base.Module, int32) int32
//go:linkname Fn262 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn262
func Fn262(*base.Module, int32) int32
//go:linkname Fn266 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn266
func Fn266(*base.Module, int32) int32
//go:linkname Fn267 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn267
func Fn267(*base.Module, int32) int32
//go:linkname Fn347 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn347
func Fn347(*base.Module, int32) int32
//go:linkname Fn368 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn368
func Fn368(*base.Module, int32) int32
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn517 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn517
func Fn517(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn585 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn585
func Fn585(*base.Module, int32, int32, int32) int32
//go:linkname Fn589 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn589
func Fn589(*base.Module, int32, int32) int32
//go:linkname Fn590 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn590
func Fn590(*base.Module, int32, int32) int32
//go:linkname Fn637 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn637
func Fn637(*base.Module, int32, int32, int32)
//go:linkname Fn639 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn639
func Fn639(*base.Module, int32, int32) int32
//go:linkname Fn642 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn642
func Fn642(*base.Module, int32, int32) int32
//go:linkname Fn734 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn734
func Fn734(*base.Module, int32, int32, int32)
//go:linkname Fn739 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn739
func Fn739(*base.Module, int32, int32) int32
//go:linkname Fn742 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn742
func Fn742(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn758 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn758
func Fn758(*base.Module, int32) int32
//go:linkname Fn778 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn778
func Fn778(*base.Module, int32, int32) int32
//go:linkname Fn790 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn790
func Fn790(*base.Module, int32, int32, int32)
//go:linkname Fn848 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn848
func Fn848(*base.Module, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn849
func Fn849(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn864 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn864
func Fn864(*base.Module, int32, int32) int32
//go:linkname Fn866 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn866
func Fn866(*base.Module, int32, int32, int32) int32
//go:linkname Fn947 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn947
func Fn947(*base.Module, int32) int32
//go:linkname Fn973 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn973
func Fn973(*base.Module, int32) int32
//go:linkname Fn1103 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1103
func Fn1103(*base.Module, int32, int32)
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1655 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1663 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1695 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1695
func Fn1695(*base.Module, int32) float64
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
//go:linkname Fn1812 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn1812
func Fn1812(*base.Module, int32, int32, int32) int32
//go:linkname Fn1824 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1824
func Fn1824(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1837 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1837
func Fn1837(*base.Module, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn1901 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn1901
func Fn1901(*base.Module, int32, int32, int32) int32
//go:linkname Fn1906 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn1906
func Fn1906(*base.Module, int32)
//go:linkname Fn1995 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn1995
func Fn1995(*base.Module, int32, int32) int32
//go:linkname Fn2100 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn2100
func Fn2100(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2104
func Fn2104(*base.Module, int32) int32
//go:linkname Fn2105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2152
func Fn2152(*base.Module, int32) int32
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
//go:linkname Fn2183 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2183
func Fn2183(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2357 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2357
func Fn2357(*base.Module, int32) int32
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
//go:linkname Fn2374 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2374
func Fn2374(*base.Module, int32)
//go:linkname Fn2469 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2573 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2573
func Fn2573(*base.Module, int32, int32) int32
//go:linkname Fn2574 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2607 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2607
func Fn2607(*base.Module, int32) int32
//go:linkname Fn2618 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2618
func Fn2618(*base.Module, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2641 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn2641
func Fn2641(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2666 github.com/rin2yh/fastapi-go/internal/guest/p25.Fn2666
func Fn2666(*base.Module, int32, int32, int32) int32
//go:linkname Fn2677 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2677
func Fn2677(*base.Module, int32) int32
//go:linkname Fn2739 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2739
func Fn2739(*base.Module, int32) int32
//go:linkname Fn2993 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2993
func Fn2993(*base.Module, int32)
//go:linkname Fn2997 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2997
func Fn2997(*base.Module, int32)
//go:linkname Fn3010 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3010
func Fn3010(*base.Module, int32) int32
//go:linkname Fn3040 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3040
func Fn3040(*base.Module, int32, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn3042
func Fn3042(*base.Module, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3064
func Fn3064(*base.Module, int32, int32, int32) int32
//go:linkname Fn3069 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3069
func Fn3069(*base.Module, int32, int32) int32
//go:linkname Fn3081 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3081
func Fn3081(*base.Module, int32, int32, int32) int32
//go:linkname Fn3109 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3109
func Fn3109(*base.Module, int32, int32) int32
//go:linkname Fn3111 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3111
func Fn3111(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3114
func Fn3114(*base.Module, int32) int32
//go:linkname Fn3181 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3181
func Fn3181(*base.Module, int32) int32
//go:linkname Fn3228 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn3228
func Fn3228(*base.Module, int32, int32, int32)
//go:linkname Fn3308 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3352 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn3352
func Fn3352(*base.Module, int32, int32, int32) int32
//go:linkname Fn3508 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3508
func Fn3508(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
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
//go:linkname Fn4142 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4142
func Fn4142(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4144 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4144
func Fn4144(*base.Module, int32, int32, int32) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4155 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32, int32, int32)
//go:linkname Fn4217 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4217
func Fn4217(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4220
func Fn4220(*base.Module, int32, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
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
//go:linkname Fn4366 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4366
func Fn4366(*base.Module, int32, int32, int32) int32
//go:linkname Fn4377 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn4377
func Fn4377(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4385 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn4385
func Fn4385(*base.Module, int32, int32) int32
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4422 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn4422
func Fn4422(*base.Module, int32, int32, int32) int32
//go:linkname Fn4446 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn4446
func Fn4446(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4609 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4609
func Fn4609(*base.Module, int32)
//go:linkname Fn4610 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4611 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn4611
func Fn4611(*base.Module, int32, int32)
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4652 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn4652
func Fn4652(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4653 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4653
func Fn4653(*base.Module, int32, int32, int32) int32
//go:linkname Fn4673 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4673
func Fn4673(*base.Module, int32, int32, int32)
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4722 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4722
func Fn4722(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn4823 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4823
func Fn4823(*base.Module, int32, int32) int32
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5018
func Fn5018(*base.Module, int32, int32, int32) int32
//go:linkname Fn5038 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5038
func Fn5038(*base.Module, int32, int32)
//go:linkname Fn5193 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn5193
func Fn5193(*base.Module, int32, int32) float64
//go:linkname Fn5201 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn5201
func Fn5201(*base.Module, int32, int32) float64
//go:linkname Fn5264 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn5264
func Fn5264(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5999 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5999
func Fn5999(*base.Module, int32, float64, float64)
//go:linkname Fn6694 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6694
func Fn6694(*base.Module, int32, int32) int32
//go:linkname Fn6922 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn6922
func Fn6922(*base.Module) int32
//go:linkname Fn6952 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn6952
func Fn6952(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6953 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6968 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn6968
func Fn6968(*base.Module, int32, int32, int32) int32
//go:linkname Fn8083 github.com/rin2yh/fastapi-go/internal/guest/p40.Fn8083
func Fn8083(*base.Module, int32, int32) int32
//go:linkname Fn8169 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn8169
func Fn8169(*base.Module, int32, int32)
//go:linkname Fn8170 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8170
func Fn8170(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8185 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8185
func Fn8185(*base.Module, int32, int32, int32)
//go:linkname Fn8202 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn8202
func Fn8202(*base.Module, int32, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8213 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8213
func Fn8213(*base.Module, int32, int64)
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
//go:linkname Fn8586 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8586
func Fn8586(*base.Module, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8621 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8621
func Fn8621(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8627 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8627
func Fn8627(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8628 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8628
func Fn8628(*base.Module)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8637 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8637
func Fn8637(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8644 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8644
func Fn8644(*base.Module, int32, int32) int32
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8712 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn8712
func Fn8712(*base.Module, int32, int32, int32) int32
//go:linkname Fn8785 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8785
func Fn8785(*base.Module, int32, int32, int32)
//go:linkname Fn8788 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8788
func Fn8788(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8795 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8795
func Fn8795(*base.Module, int32, int32)
//go:linkname Fn8807 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8807
func Fn8807(*base.Module, int32, int32) int32
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn8816 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn8816
func Fn8816(*base.Module, int32, int32)
//go:linkname Fn8853 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8853
func Fn8853(*base.Module, int32, int32)
//go:linkname Fn9138 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9138
func Fn9138(*base.Module, int32, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9219 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9219
func Fn9219(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9344 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9344
func Fn9344(*base.Module, int32, int32, int32)
//go:linkname Fn9365 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9365
func Fn9365(*base.Module, int32, int32)
//go:linkname Fn9366 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9366
func Fn9366(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9384 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9384
func Fn9384(*base.Module, int32)
//go:linkname Fn9385 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9385
func Fn9385(*base.Module, int32)
//go:linkname Fn9461 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9461
func Fn9461(*base.Module, int32, int32, int32)
//go:linkname Fn9504 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9504
func Fn9504(*base.Module, int32, int32, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9640 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9640
func Fn9640(*base.Module, int32)
//go:linkname Fn9743 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9743
func Fn9743(*base.Module, int32)
//go:linkname Fn9745 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9745
func Fn9745(*base.Module, int32)
//go:linkname Fn10131 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn10131
func Fn10131(*base.Module, int32, int32) int32
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10242 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10242
func Fn10242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10409 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10409
func Fn10409(*base.Module, int32, int32, int32)
//go:linkname Fn10410 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10410
func Fn10410(*base.Module, int32, int32, int32)
//go:linkname Fn10411 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10411
func Fn10411(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10413 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn10413
func Fn10413(*base.Module, int32)
//go:linkname Fn10418 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn10418
func Fn10418(*base.Module, int32, int32, int32)
//go:linkname Fn10484 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn10484
func Fn10484(*base.Module, int32, int32)
//go:linkname Fn10552 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10552
func Fn10552(*base.Module, int32, int32)
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn10600 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn10600
func Fn10600(*base.Module, int32, int32, int32)
//go:linkname Fn10615 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn10615
func Fn10615(*base.Module, int32, int32)
//go:linkname Fn10710 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10710
func Fn10710(*base.Module, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11245 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn11245
func Fn11245(*base.Module, int32, int32, int32)
//go:linkname Fn11389 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn11389
func Fn11389(*base.Module, int32) int32
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11407 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11407
func Fn11407(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11528 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11528
func Fn11528(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11583 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn11583
func Fn11583(*base.Module, int32)
//go:linkname Fn11666 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11666
func Fn11666(*base.Module, int32, int32)
//go:linkname Fn11667 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn11667
func Fn11667(*base.Module, int32)
//go:linkname Fn11693 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11693
func Fn11693(*base.Module, int32, int32)
//go:linkname Fn12080 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn12080
func Fn12080(*base.Module, int32)
//go:linkname Fn12310 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn12310
func Fn12310(*base.Module, int32, int32, int32) int32
//go:linkname Fn12461 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12461
func Fn12461(*base.Module, int32)
//go:linkname Fn12527 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn12527
func Fn12527(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn12556 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12556
func Fn12556(*base.Module, float64) float64
//go:linkname Fn12585 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn12585
func Fn12585(*base.Module, float64) float64
//go:linkname Fn12587 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12587
func Fn12587(*base.Module, float64) float64
//go:linkname Fn12602 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn12602
func Fn12602(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12616 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12616
func Fn12616(*base.Module, int32) int32
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12627 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12627
func Fn12627(*base.Module, int32, int32) int32
//go:linkname Fn12633 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12633
func Fn12633(*base.Module, int32, int32, int32) int32
//go:linkname Fn12645 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12645
func Fn12645(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12664 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12664
func Fn12664(*base.Module, int32, int64)
//go:linkname Fn12666 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn12666
func Fn12666(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn12669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12669
func Fn12669(*base.Module, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12679
func Fn12679(*base.Module, int32, int32) int32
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
