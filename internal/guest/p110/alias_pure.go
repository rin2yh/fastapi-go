//go:build !arm64 && !amd64

package p110

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn63 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn63
func Fn63(*base.Module, int32) int32
//go:linkname Fn65 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn65
func Fn65(*base.Module, int32, int32, int32) int32
//go:linkname Fn68 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn69 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn69
func Fn69(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn74
func Fn74(*base.Module, int32, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn94 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn94
func Fn94(*base.Module, int32)
//go:linkname Fn109 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn109
func Fn109(*base.Module, int32, int32, int32) int32
//go:linkname Fn110 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn164 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn209 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn209
func Fn209(*base.Module, int32) int32
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn507
func Fn507(*base.Module, int32, int32, int32) int32
//go:linkname Fn513 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn513
func Fn513(*base.Module, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn523 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn523
func Fn523(*base.Module, int32, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn558 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn558
func Fn558(*base.Module, int32) int32
//go:linkname Fn563 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn563
func Fn563(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn582 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn582
func Fn582(*base.Module, int32, int32) int32
//go:linkname Fn622 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn622
func Fn622(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn623 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn623
func Fn623(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn630 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn630
func Fn630(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn661 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn661
func Fn661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn742 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn742
func Fn742(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn758 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn758
func Fn758(*base.Module, int32) int32
//go:linkname Fn759 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn759
func Fn759(*base.Module, int32, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn849
func Fn849(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn852 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn852
func Fn852(*base.Module, int32) int32
//go:linkname Fn858 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn858
func Fn858(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn874
func Fn874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn881 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn881
func Fn881(*base.Module, int32, int32) int32
//go:linkname Fn973 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn973
func Fn973(*base.Module, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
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
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1653
func Fn1653(*base.Module, int32) int32
//go:linkname Fn1654 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1663 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1669 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1669
func Fn1669(*base.Module, int32) int32
//go:linkname Fn1683 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1683
func Fn1683(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1685 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn1685
func Fn1685(*base.Module, int32, int32, int32) int32
//go:linkname Fn1694 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1694
func Fn1694(*base.Module, int32, int32) float64
//go:linkname Fn1757 github.com/rin2yh/fastapi-go/internal/guest/p40.Fn1757
func Fn1757(*base.Module, int32, int32) int32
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
//go:linkname Fn1836 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn1836
func Fn1836(*base.Module, int32) int32
//go:linkname Fn1837 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1837
func Fn1837(*base.Module, int32, int32, int32) int32
//go:linkname Fn1838 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1838
func Fn1838(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1843 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1843
func Fn1843(*base.Module, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn2067 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2067
func Fn2067(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2140 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2140
func Fn2140(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2146 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2146
func Fn2146(*base.Module, int32) int32
//go:linkname Fn2148 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2148
func Fn2148(*base.Module, int32)
//go:linkname Fn2149 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn2149
func Fn2149(*base.Module, int32) int32
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2160 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn2160
func Fn2160(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn2170 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2173 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2173
func Fn2173(*base.Module, int32, int32) int32
//go:linkname Fn2178 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2178
func Fn2178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2182 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2182
func Fn2182(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2214 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2214
func Fn2214(*base.Module, int32, int32, int32)
//go:linkname Fn2231 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn2231
func Fn2231(*base.Module, int32, int32, int32)
//go:linkname Fn2272 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2272
func Fn2272(*base.Module, int32, int32)
//go:linkname Fn2273 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2273
func Fn2273(*base.Module, int32, int32) int32
//go:linkname Fn2274 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn2274
func Fn2274(*base.Module, int32, int32)
//go:linkname Fn2275 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn2275
func Fn2275(*base.Module, int32, int32)
//go:linkname Fn2276 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn2276
func Fn2276(*base.Module, int32, int32)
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
//go:linkname Fn2441 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2441
func Fn2441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2467 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2467
func Fn2467(*base.Module, int32, int32) int32
//go:linkname Fn2475 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn2475
func Fn2475(*base.Module, int32, int32) int32
//go:linkname Fn2476 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn2476
func Fn2476(*base.Module, int32, int32) int32
//go:linkname Fn2477 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2477
func Fn2477(*base.Module, int32, int32) int32
//go:linkname Fn2483 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2483
func Fn2483(*base.Module, int32, int32) int32
//go:linkname Fn2491 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn2491
func Fn2491(*base.Module, int32, int32)
//go:linkname Fn2571 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2571
func Fn2571(*base.Module, int32, int32) int32
//go:linkname Fn2607 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2607
func Fn2607(*base.Module, int32) int32
//go:linkname Fn2616 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2616
func Fn2616(*base.Module, int32, int32) int32
//go:linkname Fn2618 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2618
func Fn2618(*base.Module, int32) int32
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2631 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn2631
func Fn2631(*base.Module, int32, int32, int32) int32
//go:linkname Fn2633 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn2633
func Fn2633(*base.Module, int32, int32, int32) int32
//go:linkname Fn2634 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2634
func Fn2634(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2641 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn2641
func Fn2641(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2651 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2651
func Fn2651(*base.Module, int32, int32, int32) int32
//go:linkname Fn2677 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2677
func Fn2677(*base.Module, int32) int32
//go:linkname Fn2993 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2993
func Fn2993(*base.Module, int32)
//go:linkname Fn2995 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn2997 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2997
func Fn2997(*base.Module, int32)
//go:linkname Fn3002 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3002
func Fn3002(*base.Module, int32, int32) int32
//go:linkname Fn3010 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3010
func Fn3010(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn3042
func Fn3042(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3043 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3043
func Fn3043(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3052
func Fn3052(*base.Module, int32, int32, int32) int32
//go:linkname Fn3053 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3053
func Fn3053(*base.Module, int32, int32)
//go:linkname Fn3058 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn3058
func Fn3058(*base.Module, int32, int32, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3064
func Fn3064(*base.Module, int32, int32, int32) int32
//go:linkname Fn3068 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn3068
func Fn3068(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3073 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn3073
func Fn3073(*base.Module, int32, int32) int32
//go:linkname Fn3078 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3078
func Fn3078(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3081 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3081
func Fn3081(*base.Module, int32, int32, int32) int32
//go:linkname Fn3085 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn3085
func Fn3085(*base.Module, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3093
func Fn3093(*base.Module, int32) int32
//go:linkname Fn3104 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn3104
func Fn3104(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3108 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn3108
func Fn3108(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3184 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn3184
func Fn3184(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3366 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn3366
func Fn3366(*base.Module, int32)
//go:linkname Fn3415 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3609 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3609
func Fn3609(*base.Module, int32) int32
//go:linkname Fn3610 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn3610
func Fn3610(*base.Module, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn4016 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn4016
func Fn4016(*base.Module, int32, int32, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4106 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4106
func Fn4106(*base.Module, int32, int32, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4107
func Fn4107(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn4142 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4142
func Fn4142(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4185 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4185
func Fn4185(*base.Module, int32, int32, int32) int32
//go:linkname Fn4193 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4193
func Fn4193(*base.Module, int32, int32, int32) int32
//go:linkname Fn4214 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4214
func Fn4214(*base.Module, int32)
//go:linkname Fn4217 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4217
func Fn4217(*base.Module, int32)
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
//go:linkname Fn4242 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4242
func Fn4242(*base.Module, int32) int32
//go:linkname Fn4243 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4243
func Fn4243(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4265 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn4265
func Fn4265(*base.Module, int32)
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4281 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4281
func Fn4281(*base.Module, int32) int32
//go:linkname Fn4286 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn4286
func Fn4286(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4291 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4291
func Fn4291(*base.Module) int32
//go:linkname Fn4341 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn4341
func Fn4341(*base.Module, int32)
//go:linkname Fn4385 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn4385
func Fn4385(*base.Module, int32, int32) int32
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4462 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4462
func Fn4462(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4510 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn4510
func Fn4510(*base.Module, int32, int32) int32
//go:linkname Fn4514 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn4514
func Fn4514(*base.Module, int32, int32, int32) int32
//go:linkname Fn4593 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4593
func Fn4593(*base.Module, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4610 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4653 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4653
func Fn4653(*base.Module, int32, int32, int32) int32
//go:linkname Fn4658 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4658
func Fn4658(*base.Module, int32, int32) int32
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
//go:linkname Fn4788 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4788
func Fn4788(*base.Module, int32) int32
//go:linkname Fn4795 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4795
func Fn4795(*base.Module) int32
//go:linkname Fn4802 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4802
func Fn4802(*base.Module, int32)
//go:linkname Fn4803 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4803
func Fn4803(*base.Module, int32)
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4828 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4828
func Fn4828(*base.Module) int32
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5018
func Fn5018(*base.Module, int32, int32, int32) int32
//go:linkname Fn5145 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn5145
func Fn5145(*base.Module, int32, int32, int32)
//go:linkname Fn5146 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn5146
func Fn5146(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5241 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5241
func Fn5241(*base.Module, int32, int32, int32) int32
//go:linkname Fn5590 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn5590
func Fn5590(*base.Module, int32, int32, int32) int32
//go:linkname Fn5613 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn5613
func Fn5613(*base.Module, int32) int64
//go:linkname Fn5616 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn5616
func Fn5616(*base.Module, int32, int32) int32
//go:linkname Fn5642 github.com/rin2yh/fastapi-go/internal/guest/p13.Fn5642
func Fn5642(*base.Module, int32, int32) int32
//go:linkname Fn5784 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5784
func Fn5784(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6002 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn6002
func Fn6002(*base.Module, int32, float64, float64)
//go:linkname Fn6022 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn6022
func Fn6022(*base.Module, int32, float64, float64)
//go:linkname Fn6026 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn6026
func Fn6026(*base.Module, int32, float64, float64)
//go:linkname Fn6783 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn6783
func Fn6783(*base.Module, int32) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6923
func Fn6923(*base.Module, int32) int32
//go:linkname Fn7357 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn7357
func Fn7357(*base.Module, int32, int32) int32
//go:linkname Fn7361 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn7361
func Fn7361(*base.Module, int32, int32) int32
//go:linkname Fn7455 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn7455
func Fn7455(*base.Module, int32) int32
//go:linkname Fn7459 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn7459
func Fn7459(*base.Module, int32, int32) int32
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
//go:linkname Fn8563 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8563
func Fn8563(*base.Module, int32, int32, int32)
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
//go:linkname Fn8591 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8613 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8613
func Fn8613(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8619 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8619
func Fn8619(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8674 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8674
func Fn8674(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8686 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn8686
func Fn8686(*base.Module, int32, int32, int32) int32
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn8687
func Fn8687(*base.Module, int32, int32) int32
//go:linkname Fn8717 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8717
func Fn8717(*base.Module, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8820 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn8820
func Fn8820(*base.Module, int32, int32)
//go:linkname Fn8821 github.com/rin2yh/fastapi-go/internal/guest/p2.Fn8821
func Fn8821(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8858 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8858
func Fn8858(*base.Module, int32)
//go:linkname Fn8859 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8859
func Fn8859(*base.Module, int32)
//go:linkname Fn8860 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8860
func Fn8860(*base.Module, int32, int32)
//go:linkname Fn8921 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8921
func Fn8921(*base.Module, int32)
//go:linkname Fn8975 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8975
func Fn8975(*base.Module, int32, int32, int32)
//go:linkname Fn9067 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9067
func Fn9067(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9138 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9138
func Fn9138(*base.Module, int32, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9316 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9316
func Fn9316(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9683 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn9683
func Fn9683(*base.Module, int32, int32)
//go:linkname Fn9747 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9747
func Fn9747(*base.Module, int32)
//go:linkname Fn10066 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn10066
func Fn10066(*base.Module, int32, int32, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10257 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn10257
func Fn10257(*base.Module, int32) int32
//go:linkname Fn10453 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10453
func Fn10453(*base.Module, int32, int32, int32)
//go:linkname Fn10484 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn10484
func Fn10484(*base.Module, int32, int32)
//go:linkname Fn10744 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10744
func Fn10744(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10757 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn10757
func Fn10757(*base.Module, int32, int32, int32)
//go:linkname Fn10951 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn10951
func Fn10951(*base.Module, int32, int32)
//go:linkname Fn11003 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn11003
func Fn11003(*base.Module, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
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
//go:linkname Fn11577 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn11577
func Fn11577(*base.Module, int32)
//go:linkname Fn11582 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn11582
func Fn11582(*base.Module, int32)
//go:linkname Fn11829 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn11829
func Fn11829(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11830 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn11830
func Fn11830(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11846 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11846
func Fn11846(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11866 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn11866
func Fn11866(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12223 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12223
func Fn12223(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12314 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12314
func Fn12314(*base.Module, int32)
//go:linkname Fn12324 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn12324
func Fn12324(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12335 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12335
func Fn12335(*base.Module, int32, int32, int32) int32
//go:linkname Fn12341 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12341
func Fn12341(*base.Module, int32, int64, int32) int32
//go:linkname Fn12343 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn12343
func Fn12343(*base.Module, int32) int32
//go:linkname Fn12354 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12354
func Fn12354(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12358 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12358
func Fn12358(*base.Module, int32, int32) int32
//go:linkname Fn12372 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn12372
func Fn12372(*base.Module) int32
//go:linkname Fn12439 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn12439
func Fn12439(*base.Module)
//go:linkname Fn12459 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12459
func Fn12459(*base.Module)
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
//go:linkname Fn12488 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12488
func Fn12488(*base.Module, int32, int32) int32
//go:linkname Fn12562 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn12562
func Fn12562(*base.Module, float64, int32) int32
//go:linkname Fn12578 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12578
func Fn12578(*base.Module, float64, float64, float64) float64
//go:linkname Fn12582 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12582
func Fn12582(*base.Module, float64, int32) float64
//go:linkname Fn12620 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12620
func Fn12620(*base.Module)
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12686 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12686
func Fn12686(*base.Module, int32, int32, int32) int32
//go:linkname Fn12691 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12691
func Fn12691(*base.Module, int32, int32) int32
//go:linkname Fn12697 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12697
func Fn12697(*base.Module, int32, int32) int32
//go:linkname Fn12710 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12710
func Fn12710(*base.Module, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn12727 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12730
func Fn12730(*base.Module, int32, int32) int32
