//go:build !arm64 && !amd64

package p102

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
//go:linkname Fn73 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn73
func Fn73(*base.Module, int32) int32
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn74
func Fn74(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn75
func Fn75(*base.Module, int32) int32
//go:linkname Fn84 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn84
func Fn84(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn94 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn94
func Fn94(*base.Module, int32)
//go:linkname Fn117 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn117
func Fn117(*base.Module, int32, int32, int32) int32
//go:linkname Fn164 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn170 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn170
func Fn170(*base.Module, int32) int32
//go:linkname Fn197 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn197
func Fn197(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn209 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn209
func Fn209(*base.Module, int32) int32
//go:linkname Fn212 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn212
func Fn212(*base.Module, int32) int32
//go:linkname Fn268 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn268
func Fn268(*base.Module, int32) int32
//go:linkname Fn333 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn333
func Fn333(*base.Module, int32) int32
//go:linkname Fn343 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn343
func Fn343(*base.Module, int32) int32
//go:linkname Fn350 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn350
func Fn350(*base.Module, int32) int32
//go:linkname Fn381 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn381
func Fn381(*base.Module, int32) int32
//go:linkname Fn389 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn389
func Fn389(*base.Module, int32) int32
//go:linkname Fn394 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn394
func Fn394(*base.Module, int32) int32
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
//go:linkname Fn523 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn523
func Fn523(*base.Module, int32, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn643 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn643
func Fn643(*base.Module, int32, int32) int32
//go:linkname Fn758 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn758
func Fn758(*base.Module, int32) int32
//go:linkname Fn848 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn848
func Fn848(*base.Module, int32) int32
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
//go:linkname Fn881 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn881
func Fn881(*base.Module, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1549 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1549
func Fn1549(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1649 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1649
func Fn1649(*base.Module, int64) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1666 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1666
func Fn1666(*base.Module, int32) int32
//go:linkname Fn1668 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1668
func Fn1668(*base.Module, int64) int32
//go:linkname Fn1685 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn1685
func Fn1685(*base.Module, int32, int32, int32) int32
//go:linkname Fn1775 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1775
func Fn1775(*base.Module) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1777
func Fn1777(*base.Module, int32, int32, int32) int32
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn1824 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1824
func Fn1824(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn2008 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn2008
func Fn2008(*base.Module, int32, int32, int32) int32
//go:linkname Fn2044 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn2044
func Fn2044(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2137 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn2137
func Fn2137(*base.Module, int32) int32
//go:linkname Fn2140 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2140
func Fn2140(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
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
//go:linkname Fn2170 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2178 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2178
func Fn2178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2183 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2183
func Fn2183(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2214 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2214
func Fn2214(*base.Module, int32, int32, int32)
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
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2365
func Fn2365(*base.Module, int32) int32
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2467 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2467
func Fn2467(*base.Module, int32, int32) int32
//go:linkname Fn2538 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2538
func Fn2538(*base.Module, int32) int32
//go:linkname Fn2539 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2539
func Fn2539(*base.Module, int32, int32, int32)
//go:linkname Fn2573 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2573
func Fn2573(*base.Module, int32, int32) int32
//go:linkname Fn2607 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2607
func Fn2607(*base.Module, int32) int32
//go:linkname Fn2618 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2618
func Fn2618(*base.Module, int32) int32
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2641 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn2641
func Fn2641(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2666 github.com/rin2yh/fastapi-go/internal/guest/p25.Fn2666
func Fn2666(*base.Module, int32, int32, int32) int32
//go:linkname Fn2677 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2677
func Fn2677(*base.Module, int32) int32
//go:linkname Fn2695 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn2695
func Fn2695(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2702 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2702
func Fn2702(*base.Module, int32, int32) int32
//go:linkname Fn2993 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2993
func Fn2993(*base.Module, int32)
//go:linkname Fn2994 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn2994
func Fn2994(*base.Module, int32) int32
//go:linkname Fn2995 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn2997 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2997
func Fn2997(*base.Module, int32)
//go:linkname Fn3003 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3003
func Fn3003(*base.Module, int32, int32) int32
//go:linkname Fn3010 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3010
func Fn3010(*base.Module, int32) int32
//go:linkname Fn3011 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3038 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3038
func Fn3038(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3046 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn3046
func Fn3046(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3052
func Fn3052(*base.Module, int32, int32, int32) int32
//go:linkname Fn3056 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3056
func Fn3056(*base.Module, int32, int32) int32
//go:linkname Fn3057 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3057
func Fn3057(*base.Module, int32, int32) int32
//go:linkname Fn3060 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3060
func Fn3060(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3064
func Fn3064(*base.Module, int32, int32, int32) int32
//go:linkname Fn3073 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn3073
func Fn3073(*base.Module, int32, int32) int32
//go:linkname Fn3081 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3081
func Fn3081(*base.Module, int32, int32, int32) int32
//go:linkname Fn3091 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn3091
func Fn3091(*base.Module, int32, int32, int32) int32
//go:linkname Fn3092 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn3092
func Fn3092(*base.Module, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3093
func Fn3093(*base.Module, int32) int32
//go:linkname Fn3104 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn3104
func Fn3104(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3114
func Fn3114(*base.Module, int32) int32
//go:linkname Fn3122 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3122
func Fn3122(*base.Module, int32, int32, int32) int32
//go:linkname Fn3123 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3123
func Fn3123(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3362 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3362
func Fn3362(*base.Module, int32, int32) int32
//go:linkname Fn3366 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn3366
func Fn3366(*base.Module, int32)
//go:linkname Fn3489 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn3489
func Fn3489(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3516 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3516
func Fn3516(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3603 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3603
func Fn3603(*base.Module, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3791 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn3791
func Fn3791(*base.Module, int32) int32
//go:linkname Fn4026 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4026
func Fn4026(*base.Module, int32, int32, int32) int32
//go:linkname Fn4033 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn4033
func Fn4033(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4036 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn4036
func Fn4036(*base.Module, int32, int32, int32) int32
//go:linkname Fn4046 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4046
func Fn4046(*base.Module, int32) int32
//go:linkname Fn4049 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4049
func Fn4049(*base.Module, int32, int32) int32
//go:linkname Fn4070 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4070
func Fn4070(*base.Module, int32)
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
//go:linkname Fn4140 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4140
func Fn4140(*base.Module, int32) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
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
//go:linkname Fn4229 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn4229
func Fn4229(*base.Module, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn4293 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn4293
func Fn4293(*base.Module, int32, int32, int32) int32
//go:linkname Fn4397 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn4397
func Fn4397(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4610 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4622 github.com/rin2yh/fastapi-go/internal/guest/p37.Fn4622
func Fn4622(*base.Module, int32) int32
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4653 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4653
func Fn4653(*base.Module, int32, int32, int32) int32
//go:linkname Fn4664 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4664
func Fn4664(*base.Module, int32, int32, int32) int32
//go:linkname Fn4673 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4673
func Fn4673(*base.Module, int32, int32, int32)
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4698
func Fn4698(*base.Module, int32, int32) int32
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
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4820 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4820
func Fn4820(*base.Module, int32)
//go:linkname Fn4828 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4828
func Fn4828(*base.Module) int32
//go:linkname Fn4835 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn4835
func Fn4835(*base.Module, int32, int32)
//go:linkname Fn4838 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn4838
func Fn4838(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5018
func Fn5018(*base.Module, int32, int32, int32) int32
//go:linkname Fn5121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5121
func Fn5121(*base.Module, int32)
//go:linkname Fn5170 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn5170
func Fn5170(*base.Module, int32, int32, int32) int32
//go:linkname Fn5201 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn5201
func Fn5201(*base.Module, int32, int32) float64
//go:linkname Fn5204 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn5204
func Fn5204(*base.Module, int32, int32) int32
//go:linkname Fn5223 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn5223
func Fn5223(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5225 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn5225
func Fn5225(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5249 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn5249
func Fn5249(*base.Module, int32, int32, int32) int32
//go:linkname Fn6694 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6694
func Fn6694(*base.Module, int32, int32) int32
//go:linkname Fn6803 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn6803
func Fn6803(*base.Module, int32) int32
//go:linkname Fn6804 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn6804
func Fn6804(*base.Module, int32) int32
//go:linkname Fn6805 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn6805
func Fn6805(*base.Module, int32) int32
//go:linkname Fn6887 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn6887
func Fn6887(*base.Module, int32, int32, int32, int32, int32, int64, int32) int32
//go:linkname Fn6922 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn6922
func Fn6922(*base.Module) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6923
func Fn6923(*base.Module, int32) int32
//go:linkname Fn6952 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn6952
func Fn6952(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6953 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7009 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn7009
func Fn7009(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7122 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7122
func Fn7122(*base.Module, int32)
//go:linkname Fn7665 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn7665
func Fn7665(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7669 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn7669
func Fn7669(*base.Module, int32, int32) int32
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
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8613 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8613
func Fn8613(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8621 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8621
func Fn8621(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn8686 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn8686
func Fn8686(*base.Module, int32, int32, int32) int32
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn8687
func Fn8687(*base.Module, int32, int32) int32
//go:linkname Fn8736 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8736
func Fn8736(*base.Module, int32, int32, int32)
//go:linkname Fn8791 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8791
func Fn8791(*base.Module, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8807 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8807
func Fn8807(*base.Module, int32, int32) int32
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8811 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8811
func Fn8811(*base.Module) int32
//go:linkname Fn8893 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8893
func Fn8893(*base.Module, int32, int32) int32
//go:linkname Fn8964 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8964
func Fn8964(*base.Module, int32)
//go:linkname Fn8990 github.com/rin2yh/fastapi-go/internal/guest/p10.Fn8990
func Fn8990(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8991 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn8991
func Fn8991(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9004 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9004
func Fn9004(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9040 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9040
func Fn9040(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9141 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn9141
func Fn9141(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9143 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9143
func Fn9143(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9144 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9144
func Fn9144(*base.Module, int32, int32)
//go:linkname Fn9158 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9158
func Fn9158(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9209 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9209
func Fn9209(*base.Module, int32, int32, int32) int32
//go:linkname Fn9227 github.com/rin2yh/fastapi-go/internal/guest/p20.Fn9227
func Fn9227(*base.Module, int32, int32) int32
//go:linkname Fn9272 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9272
func Fn9272(*base.Module, int32, int32) int32
//go:linkname Fn9293 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9293
func Fn9293(*base.Module, int32, int32) int32
//go:linkname Fn9311 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9311
func Fn9311(*base.Module, int32, int32) int32
//go:linkname Fn9350 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9350
func Fn9350(*base.Module, int32)
//go:linkname Fn9351 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9351
func Fn9351(*base.Module, int32)
//go:linkname Fn9370 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn9370
func Fn9370(*base.Module, int32, int32) int32
//go:linkname Fn9484 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn9484
func Fn9484(*base.Module, int32, int32)
//go:linkname Fn9590 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9590
func Fn9590(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9638
func Fn9638(*base.Module, int32)
//go:linkname Fn9699 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9699
func Fn9699(*base.Module, int32, int32)
//go:linkname Fn9798 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9798
func Fn9798(*base.Module, int32, int32)
//go:linkname Fn9872 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn9872
func Fn9872(*base.Module, int32, int32) int32
//go:linkname Fn9885 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9885
func Fn9885(*base.Module, int32, int32) int32
//go:linkname Fn9905 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9905
func Fn9905(*base.Module, int32, int32) int32
//go:linkname Fn9913 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn9913
func Fn9913(*base.Module, int32, int32) int32
//go:linkname Fn9916 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9916
func Fn9916(*base.Module, int32, int32) int32
//go:linkname Fn9918 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9918
func Fn9918(*base.Module, int32, int32) int32
//go:linkname Fn9928 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9928
func Fn9928(*base.Module, int32, int32) int32
//go:linkname Fn9935 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9935
func Fn9935(*base.Module, int32, int32) int32
//go:linkname Fn9944 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9944
func Fn9944(*base.Module, int32, int32) int32
//go:linkname Fn9956 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn9956
func Fn9956(*base.Module, int32, int32) int32
//go:linkname Fn9961 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9961
func Fn9961(*base.Module, int32, int32) int32
//go:linkname Fn9982 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn9982
func Fn9982(*base.Module, int32, int32) int32
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11154 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11154
func Fn11154(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11528 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11528
func Fn11528(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11598 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn11598
func Fn11598(*base.Module, int32)
//go:linkname Fn11599 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11599
func Fn11599(*base.Module, int32)
//go:linkname Fn11735 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn11735
func Fn11735(*base.Module, int32, int32) int32
//go:linkname Fn11751 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn11751
func Fn11751(*base.Module, int32, int32) int32
//go:linkname Fn11766 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11766
func Fn11766(*base.Module, int32, int32) int32
//go:linkname Fn11780 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11780
func Fn11780(*base.Module, int32, int32) int32
//go:linkname Fn12335 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12335
func Fn12335(*base.Module, int32, int32, int32) int32
//go:linkname Fn12345 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12345
func Fn12345(*base.Module, int32, int32) int32
//go:linkname Fn12346 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12346
func Fn12346(*base.Module, int32, int32) int32
//go:linkname Fn12347 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12347
func Fn12347(*base.Module, int32, int32) int32
//go:linkname Fn12422 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12422
func Fn12422(*base.Module, int32, int32, int32) int32
//go:linkname Fn12453 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12453
func Fn12453(*base.Module, int32, int32, int32) int32
//go:linkname Fn12479 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12479
func Fn12479(*base.Module, int32) int32
//go:linkname Fn12480 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12480
func Fn12480(*base.Module, int32) int32
//go:linkname Fn12488 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12488
func Fn12488(*base.Module, int32, int32) int32
//go:linkname Fn12490 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12490
func Fn12490(*base.Module, int32, int32, int32)
//go:linkname Fn12491 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12491
func Fn12491(*base.Module, int32, int32, int32)
//go:linkname Fn12504 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn12504
func Fn12504(*base.Module, int32, int32) int32
//go:linkname Fn12549 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn12549
func Fn12549(*base.Module, int32, int32) int32
//go:linkname Fn12580 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12580
func Fn12580(*base.Module, float64, int32) float64
//go:linkname Fn12595 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12595
func Fn12595(*base.Module, float64, int32) float64
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12645 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12645
func Fn12645(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12648 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12648
func Fn12648(*base.Module) int32
//go:linkname Fn12649 github.com/rin2yh/fastapi-go/internal/guest/p17.Fn12649
func Fn12649(*base.Module)
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12677 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12677
func Fn12677(*base.Module, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12698 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12698
func Fn12698(*base.Module, int32, int32) int32
//go:linkname Fn12699 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12699
func Fn12699(*base.Module, int32) int32
//go:linkname Fn12701 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12701
func Fn12701(*base.Module, int32, int32, int32) int32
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
