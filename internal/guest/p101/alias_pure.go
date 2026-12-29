//go:build !arm64 && !amd64

package p101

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
//go:linkname Fn75 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn75
func Fn75(*base.Module, int32) int32
//go:linkname Fn94 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn94
func Fn94(*base.Module, int32)
//go:linkname Fn164 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn208 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn208
func Fn208(*base.Module, int32) int32
//go:linkname Fn232 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn232
func Fn232(*base.Module, int32) int32
//go:linkname Fn235 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn235
func Fn235(*base.Module, int32) int32
//go:linkname Fn256 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn256
func Fn256(*base.Module, int32)
//go:linkname Fn257 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn257
func Fn257(*base.Module, int32) int32
//go:linkname Fn497 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn497
func Fn497(*base.Module, int32, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn507
func Fn507(*base.Module, int32, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn509
func Fn509(*base.Module, int32, int32, int32) int32
//go:linkname Fn512 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn512
func Fn512(*base.Module, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn523 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn523
func Fn523(*base.Module, int32, int32, int32) int32
//go:linkname Fn530 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn530
func Fn530(*base.Module, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn585 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn585
func Fn585(*base.Module, int32, int32, int32) int32
//go:linkname Fn742 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn742
func Fn742(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn744
func Fn744(*base.Module, int32) int32
//go:linkname Fn746 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn746
func Fn746(*base.Module, int32)
//go:linkname Fn747 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn747
func Fn747(*base.Module, int32, int32) int32
//go:linkname Fn753 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn753
func Fn753(*base.Module, int32) int32
//go:linkname Fn778 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn778
func Fn778(*base.Module, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn849
func Fn849(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn851 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn851
func Fn851(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn866 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn866
func Fn866(*base.Module, int32, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn874
func Fn874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn940 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn940
func Fn940(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1108 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn1108
func Fn1108(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1564 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1564
func Fn1564(*base.Module, int32, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1572 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1572
func Fn1572(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1574
func Fn1574(*base.Module, int32, int32) int32
//go:linkname Fn1575 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn1575
func Fn1575(*base.Module, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1653
func Fn1653(*base.Module, int32) int32
//go:linkname Fn1655 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1663 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1670 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1670
func Fn1670(*base.Module, int32) int64
//go:linkname Fn1694 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1694
func Fn1694(*base.Module, int32, int32) float64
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
//go:linkname Fn1803 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1803
func Fn1803(*base.Module, int32, int32, int32) int32
//go:linkname Fn1821 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1821
func Fn1821(*base.Module, int32, int32, int32) int32
//go:linkname Fn1824 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1824
func Fn1824(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1843 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1843
func Fn1843(*base.Module, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn2090 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2090
func Fn2090(*base.Module, int32) int32
//go:linkname Fn2103 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn2103
func Fn2103(*base.Module, int32, int32) int32
//go:linkname Fn2109 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2109
func Fn2109(*base.Module, int32) int32
//go:linkname Fn2140 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2140
func Fn2140(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2161 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2161
func Fn2161(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2178 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2178
func Fn2178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2214 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2214
func Fn2214(*base.Module, int32, int32, int32)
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
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2365
func Fn2365(*base.Module, int32) int32
//go:linkname Fn2367 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2367
func Fn2367(*base.Module, int32) int32
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2374 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2374
func Fn2374(*base.Module, int32)
//go:linkname Fn2541 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2541
func Fn2541(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2574 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2607 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2607
func Fn2607(*base.Module, int32) int32
//go:linkname Fn2617 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2617
func Fn2617(*base.Module, int32)
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2663 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2663
func Fn2663(*base.Module, int32, int32) int32
//go:linkname Fn2704 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn2704
func Fn2704(*base.Module, int32, int32) int32
//go:linkname Fn2993 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2993
func Fn2993(*base.Module, int32)
//go:linkname Fn2997 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2997
func Fn2997(*base.Module, int32)
//go:linkname Fn3010 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3010
func Fn3010(*base.Module, int32) int32
//go:linkname Fn3038 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3038
func Fn3038(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3048 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3048
func Fn3048(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3056 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3056
func Fn3056(*base.Module, int32, int32) int32
//go:linkname Fn3057 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3057
func Fn3057(*base.Module, int32, int32) int32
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
//go:linkname Fn3096 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3096
func Fn3096(*base.Module, int32, int32, int32) int32
//go:linkname Fn3097 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn3097
func Fn3097(*base.Module, int32, int32, int32) int32
//go:linkname Fn3104 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn3104
func Fn3104(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3105 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3105
func Fn3105(*base.Module, int32, int32) int32
//go:linkname Fn3106 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3106
func Fn3106(*base.Module, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3114
func Fn3114(*base.Module, int32) int32
//go:linkname Fn3143 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3143
func Fn3143(*base.Module, int32, int32, int32) int32
//go:linkname Fn3184 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn3184
func Fn3184(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3189 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn3189
func Fn3189(*base.Module, int32, int32, int32) int32
//go:linkname Fn3192 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn3192
func Fn3192(*base.Module, int32, int32, int32) int32
//go:linkname Fn3208 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3208
func Fn3208(*base.Module, int32, int32)
//go:linkname Fn3259 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3259
func Fn3259(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3366 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn3366
func Fn3366(*base.Module, int32)
//go:linkname Fn3419 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn3419
func Fn3419(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3508 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3508
func Fn3508(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3827 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3827
func Fn3827(*base.Module, int32, int32) int32
//go:linkname Fn3961 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn3961
func Fn3961(*base.Module) int32
//go:linkname Fn4009 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4009
func Fn4009(*base.Module, int32)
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
//go:linkname Fn4119 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4119
func Fn4119(*base.Module, int32, int32, int32)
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
//go:linkname Fn4138 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn4138
func Fn4138(*base.Module, int32, int32, int32) int32
//go:linkname Fn4140 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4140
func Fn4140(*base.Module, int32) int32
//go:linkname Fn4142 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4142
func Fn4142(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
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
//go:linkname Fn4243 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4243
func Fn4243(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4266 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn4266
func Fn4266(*base.Module, int32, int32, int32)
//go:linkname Fn4267 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4267
func Fn4267(*base.Module, int32)
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4281 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4281
func Fn4281(*base.Module, int32) int32
//go:linkname Fn4282 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn4282
func Fn4282(*base.Module, int32, int32, int32) int32
//go:linkname Fn4285 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn4285
func Fn4285(*base.Module, int32, int32) int32
//go:linkname Fn4291 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4291
func Fn4291(*base.Module) int32
//go:linkname Fn4366 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4366
func Fn4366(*base.Module, int32, int32, int32) int32
//go:linkname Fn4377 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn4377
func Fn4377(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4412 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4412
func Fn4412(*base.Module, int32)
//go:linkname Fn4415 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4415
func Fn4415(*base.Module, int32)
//go:linkname Fn4422 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn4422
func Fn4422(*base.Module, int32, int32, int32) int32
//go:linkname Fn4461 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn4461
func Fn4461(*base.Module, int32, int32, int32) int32
//go:linkname Fn4466 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn4466
func Fn4466(*base.Module, int32)
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4605 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4605
func Fn4605(*base.Module, int32)
//go:linkname Fn4608 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn4608
func Fn4608(*base.Module, int32) int32
//go:linkname Fn4609 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4609
func Fn4609(*base.Module, int32)
//go:linkname Fn4610 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4624 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn4624
func Fn4624(*base.Module, int32, int32, int32) int32
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4673 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4673
func Fn4673(*base.Module, int32, int32, int32)
//go:linkname Fn4689 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4689
func Fn4689(*base.Module, int32, int32)
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4716 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn4716
func Fn4716(*base.Module, int32, int32, int32)
//go:linkname Fn4722 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4722
func Fn4722(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4724 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn4724
func Fn4724(*base.Module, int32, int32)
//go:linkname Fn4726 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn4726
func Fn4726(*base.Module, int32)
//go:linkname Fn4727 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4727
func Fn4727(*base.Module, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4753 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4753
func Fn4753(*base.Module, int32, int32)
//go:linkname Fn4761 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn4761
func Fn4761(*base.Module, int32)
//go:linkname Fn4763 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4763
func Fn4763(*base.Module, int32)
//go:linkname Fn4779 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn4779
func Fn4779(*base.Module, int32, int32) int32
//go:linkname Fn4780 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4780
func Fn4780(*base.Module, int32)
//go:linkname Fn4788 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4788
func Fn4788(*base.Module, int32) int32
//go:linkname Fn4792 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4792
func Fn4792(*base.Module, int32) int32
//go:linkname Fn4793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn4793
func Fn4793(*base.Module, int32, int32)
//go:linkname Fn4795 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4795
func Fn4795(*base.Module) int32
//go:linkname Fn4799 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4799
func Fn4799(*base.Module, int32)
//go:linkname Fn4801 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4801
func Fn4801(*base.Module, int32)
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4814 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4814
func Fn4814(*base.Module, int32)
//go:linkname Fn4823 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4823
func Fn4823(*base.Module, int32, int32) int32
//go:linkname Fn4828 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4828
func Fn4828(*base.Module) int32
//go:linkname Fn5015 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn5015
func Fn5015(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5038 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5038
func Fn5038(*base.Module, int32, int32)
//go:linkname Fn5198 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn5198
func Fn5198(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5563 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn5563
func Fn5563(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5781 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn5781
func Fn5781(*base.Module, int32, int32, int32) int32
//go:linkname Fn5905 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn5905
func Fn5905(*base.Module, int32, int32, int32) int32
//go:linkname Fn5941 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn5941
func Fn5941(*base.Module, int32, int32, float64, int32) float64
//go:linkname Fn6646 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn6646
func Fn6646(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6923
func Fn6923(*base.Module, int32) int32
//go:linkname Fn6953 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6971 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn6971
func Fn6971(*base.Module, int32, int32, int32, int32)
//go:linkname Fn7057 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn7057
func Fn7057(*base.Module, int32, int32) int32
//go:linkname Fn7206 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn7206
func Fn7206(*base.Module, int32) int32
//go:linkname Fn7207 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn7207
func Fn7207(*base.Module, int32, int32, int32) int32
//go:linkname Fn8061 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8061
func Fn8061(*base.Module, int32, int32) int32
//go:linkname Fn8538 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn8538
func Fn8538(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8539 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8539
func Fn8539(*base.Module, int32)
//go:linkname Fn8555 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn8555
func Fn8555(*base.Module, int32, int32, int32)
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
//go:linkname Fn8644 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8644
func Fn8644(*base.Module, int32, int32) int32
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8674 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8674
func Fn8674(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8686 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn8686
func Fn8686(*base.Module, int32, int32, int32) int32
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn8687
func Fn8687(*base.Module, int32, int32) int32
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8893 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8893
func Fn8893(*base.Module, int32, int32) int32
//go:linkname Fn9141 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn9141
func Fn9141(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9142
func Fn9142(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9155 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn9155
func Fn9155(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9158 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9158
func Fn9158(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9192 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn9192
func Fn9192(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9209 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9209
func Fn9209(*base.Module, int32, int32, int32) int32
//go:linkname Fn9291 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9291
func Fn9291(*base.Module, int32, int32) int32
//go:linkname Fn9293 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9293
func Fn9293(*base.Module, int32, int32) int32
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9699 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9699
func Fn9699(*base.Module, int32, int32)
//go:linkname Fn9706 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9706
func Fn9706(*base.Module, int32, int32) int32
//go:linkname Fn9789 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn9789
func Fn9789(*base.Module, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10336 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10336
func Fn10336(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10572 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10572
func Fn10572(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11023 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn11023
func Fn11023(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11167 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11167
func Fn11167(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11296 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn11296
func Fn11296(*base.Module, int32)
//go:linkname Fn11345 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11345
func Fn11345(*base.Module, int32)
//go:linkname Fn11346 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn11346
func Fn11346(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11407 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11407
func Fn11407(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11433 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11433
func Fn11433(*base.Module, int32)
//go:linkname Fn11567 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11567
func Fn11567(*base.Module, int32) int32
//go:linkname Fn11667 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn11667
func Fn11667(*base.Module, int32)
//go:linkname Fn12213 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn12213
func Fn12213(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12221 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12221
func Fn12221(*base.Module)
//go:linkname Fn12324 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn12324
func Fn12324(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12340 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12340
func Fn12340(*base.Module, int32, int32) int32
//go:linkname Fn12341 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12341
func Fn12341(*base.Module, int32, int64, int32) int32
//go:linkname Fn12342 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12342
func Fn12342(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn12345 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12345
func Fn12345(*base.Module, int32, int32) int32
//go:linkname Fn12350 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12350
func Fn12350(*base.Module, int32, int32, int32, int64, int32) int32
//go:linkname Fn12359 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12359
func Fn12359(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12372 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn12372
func Fn12372(*base.Module) int32
//go:linkname Fn12476 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12476
func Fn12476(*base.Module, int32) int32
//go:linkname Fn12477 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12477
func Fn12477(*base.Module, int32, int32) int32
//go:linkname Fn12479 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12479
func Fn12479(*base.Module, int32) int32
//go:linkname Fn12481 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12481
func Fn12481(*base.Module)
//go:linkname Fn12487 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12487
func Fn12487(*base.Module) int32
//go:linkname Fn12511 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12511
func Fn12511(*base.Module, int32) int32
//go:linkname Fn12514 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12514
func Fn12514(*base.Module, int32) int32
//go:linkname Fn12522 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12522
func Fn12522(*base.Module, int32, int32) int32
//go:linkname Fn12549 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn12549
func Fn12549(*base.Module, int32, int32) int32
//go:linkname Fn12568 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn12568
func Fn12568(*base.Module, int32, float64) float64
//go:linkname Fn12582 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12582
func Fn12582(*base.Module, float64, int32) float64
//go:linkname Fn12613 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn12613
func Fn12613(*base.Module, int32) int32
//go:linkname Fn12614 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12614
func Fn12614(*base.Module, int32)
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12645 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12645
func Fn12645(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12660 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12660
func Fn12660(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12673 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12673
func Fn12673(*base.Module, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12678
func Fn12678(*base.Module, int32, int32) int32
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
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12730
func Fn12730(*base.Module, int32, int32) int32
