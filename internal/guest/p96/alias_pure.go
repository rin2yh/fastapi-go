//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn450 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn450
func Fn450(*base.Module, int32, int32) int32
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn533 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn533
func Fn533(*base.Module, int32, int32) int32
//go:linkname Fn557 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn557
func Fn557(*base.Module, int32) int32
//go:linkname Fn558 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn558
func Fn558(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn573 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn573
func Fn573(*base.Module, int32, int32) int32
//go:linkname Fn623 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn623
func Fn623(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn742 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn742
func Fn742(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn866 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn866
func Fn866(*base.Module, int32, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn973 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn973
func Fn973(*base.Module, int32) int32
//go:linkname Fn1097 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1097
func Fn1097(*base.Module, int32) int32
//go:linkname Fn1098 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1098
func Fn1098(*base.Module, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1319 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1319
func Fn1319(*base.Module, int32, int32, int32) int32
//go:linkname Fn1320 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn1320
func Fn1320(*base.Module, int32, int32) int32
//go:linkname Fn1321 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1321
func Fn1321(*base.Module, int32) int32
//go:linkname Fn1326 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn1326
func Fn1326(*base.Module, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1400 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1400
func Fn1400(*base.Module, int32) int32
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1564 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1564
func Fn1564(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn1649 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1649
func Fn1649(*base.Module, int64) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1653
func Fn1653(*base.Module, int32) int32
//go:linkname Fn1655 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1663 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1664 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1668 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1668
func Fn1668(*base.Module, int64) int32
//go:linkname Fn1670 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1670
func Fn1670(*base.Module, int32) int64
//go:linkname Fn1672 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1672
func Fn1672(*base.Module, int32, int32) int64
//go:linkname Fn1683 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1683
func Fn1683(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1703 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn1703
func Fn1703(*base.Module, int32, int32) int32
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
//go:linkname Fn1824 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1824
func Fn1824(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1830 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1830
func Fn1830(*base.Module, int32, int32) int32
//go:linkname Fn1837 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1837
func Fn1837(*base.Module, int32, int32, int32) int32
//go:linkname Fn1843 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1843
func Fn1843(*base.Module, int32, int32) int32
//go:linkname Fn1868 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1868
func Fn1868(*base.Module, int32, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn1903 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn1903
func Fn1903(*base.Module, int32, int32, int32) int32
//go:linkname Fn1906 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn1906
func Fn1906(*base.Module, int32)
//go:linkname Fn2140 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2140
func Fn2140(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2142 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn2142
func Fn2142(*base.Module, int32)
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn2183 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2183
func Fn2183(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2360
func Fn2360(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2366 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2366
func Fn2366(*base.Module, int32) int32
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2374 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2374
func Fn2374(*base.Module, int32)
//go:linkname Fn2441 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2441
func Fn2441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2459 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2459
func Fn2459(*base.Module, int32) int32
//go:linkname Fn2460 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2469 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2483 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2483
func Fn2483(*base.Module, int32, int32) int32
//go:linkname Fn2566 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2566
func Fn2566(*base.Module, int32) int32
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2993 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2993
func Fn2993(*base.Module, int32)
//go:linkname Fn2995 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn2997 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2997
func Fn2997(*base.Module, int32)
//go:linkname Fn3005 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3005
func Fn3005(*base.Module, int32, int32, int32) int32
//go:linkname Fn3010 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3010
func Fn3010(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn3042
func Fn3042(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3064
func Fn3064(*base.Module, int32, int32, int32) int32
//go:linkname Fn3069 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3069
func Fn3069(*base.Module, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3119 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn3119
func Fn3119(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3123 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3123
func Fn3123(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3161 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3161
func Fn3161(*base.Module, int32, int32) int32
//go:linkname Fn3162 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3162
func Fn3162(*base.Module, int32, int32, int32) int32
//go:linkname Fn3223 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn3223
func Fn3223(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3352 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn3352
func Fn3352(*base.Module, int32, int32, int32) int32
//go:linkname Fn3365 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3365
func Fn3365(*base.Module, int32, int32) int32
//go:linkname Fn3827 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3827
func Fn3827(*base.Module, int32, int32) int32
//go:linkname Fn3829 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn3829
func Fn3829(*base.Module, int32, int32) int32
//go:linkname Fn3856 github.com/rin2yh/fastapi-go/internal/guest/p5.Fn3856
func Fn3856(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3862 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3862
func Fn3862(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3913 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3913
func Fn3913(*base.Module, int32, int32) int32
//go:linkname Fn3915 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3915
func Fn3915(*base.Module, int32, int32, int32) int32
//go:linkname Fn3940 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3940
func Fn3940(*base.Module, int32) int32
//go:linkname Fn3945 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3945
func Fn3945(*base.Module, int32) int32
//go:linkname Fn3951 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3951
func Fn3951(*base.Module, int32) int32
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
//go:linkname Fn4119 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4119
func Fn4119(*base.Module, int32, int32, int32)
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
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
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4220
func Fn4220(*base.Module, int32, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4224 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4224
func Fn4224(*base.Module, int32) int32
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
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4414 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4414
func Fn4414(*base.Module, int32, int32) int32
//go:linkname Fn4510 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn4510
func Fn4510(*base.Module, int32, int32) int32
//go:linkname Fn4511 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4511
func Fn4511(*base.Module, int32, int32, int32) int32
//go:linkname Fn4541 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4541
func Fn4541(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4603 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4603
func Fn4603(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4709 github.com/rin2yh/fastapi-go/internal/guest/p2.Fn4709
func Fn4709(*base.Module) int32
//go:linkname Fn4711 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4711
func Fn4711(*base.Module) int32
//go:linkname Fn4722 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4722
func Fn4722(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4737 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4737
func Fn4737(*base.Module, int32, int32, int32)
//go:linkname Fn4759 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4759
func Fn4759(*base.Module, int32)
//go:linkname Fn4762 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4762
func Fn4762(*base.Module, int32, int32, int32)
//go:linkname Fn4774 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4774
func Fn4774(*base.Module, int32) int32
//go:linkname Fn4795 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4795
func Fn4795(*base.Module) int32
//go:linkname Fn4802 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4802
func Fn4802(*base.Module, int32)
//go:linkname Fn4803 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4803
func Fn4803(*base.Module, int32)
//go:linkname Fn4835 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn4835
func Fn4835(*base.Module, int32, int32)
//go:linkname Fn4848 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn4848
func Fn4848(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4849 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4849
func Fn4849(*base.Module, int32, int32) int32
//go:linkname Fn4878 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn4878
func Fn4878(*base.Module, int64, int32, int32, int32)
//go:linkname Fn5015 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn5015
func Fn5015(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5016 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5016
func Fn5016(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5018
func Fn5018(*base.Module, int32, int32, int32) int32
//go:linkname Fn5113 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5113
func Fn5113(*base.Module) int64
//go:linkname Fn5358 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5358
func Fn5358(*base.Module, int32, int32, int64) int32
//go:linkname Fn5613 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn5613
func Fn5613(*base.Module, int32) int64
//go:linkname Fn5616 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn5616
func Fn5616(*base.Module, int32, int32) int32
//go:linkname Fn5617 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5617
func Fn5617(*base.Module, int32, int32, int32) int32
//go:linkname Fn6016 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn6016
func Fn6016(*base.Module, int32, float64, float64)
//go:linkname Fn6205 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn6205
func Fn6205(*base.Module, int32, int32, int32) int32
//go:linkname Fn6952 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn6952
func Fn6952(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6953 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6982 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn6982
func Fn6982(*base.Module, int32) int32
//go:linkname Fn7069 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn7069
func Fn7069(*base.Module, int32, int32) int32
//go:linkname Fn7077 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn7077
func Fn7077(*base.Module, int32, int32, int64, int32, int32) int32
//go:linkname Fn7097 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn7097
func Fn7097(*base.Module, int64) int32
//go:linkname Fn8244 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn8244
func Fn8244(*base.Module, int32)
//go:linkname Fn8248 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn8248
func Fn8248(*base.Module, int32, int32) int32
//go:linkname Fn8298 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8298
func Fn8298(*base.Module, int32) int32
//go:linkname Fn8299 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8299
func Fn8299(*base.Module, int32, int32) int32
//go:linkname Fn8300 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn8300
func Fn8300(*base.Module, int32, int32, int32) int32
//go:linkname Fn8305 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8305
func Fn8305(*base.Module, int32) int32
//go:linkname Fn8308 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8308
func Fn8308(*base.Module, int32) int64
//go:linkname Fn8310 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8310
func Fn8310(*base.Module, int32) int64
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
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8604 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn8604
func Fn8604(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8606 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8606
func Fn8606(*base.Module, int32, int32, int32)
//go:linkname Fn8619 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8619
func Fn8619(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8717 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8717
func Fn8717(*base.Module, int32, int32)
//go:linkname Fn8791 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8791
func Fn8791(*base.Module, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn8828 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn8828
func Fn8828(*base.Module, int32, int32)
//go:linkname Fn8834 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn8834
func Fn8834(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8975 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8975
func Fn8975(*base.Module, int32, int32, int32)
//go:linkname Fn9155 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn9155
func Fn9155(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9209 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9209
func Fn9209(*base.Module, int32, int32, int32) int32
//go:linkname Fn9332 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9332
func Fn9332(*base.Module, int32, int32, int32)
//go:linkname Fn9344 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9344
func Fn9344(*base.Module, int32, int32, int32)
//go:linkname Fn9614 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn9614
func Fn9614(*base.Module, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9878 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9878
func Fn9878(*base.Module, int32, int32) int32
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10242 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10242
func Fn10242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10245 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10245
func Fn10245(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10449 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10449
func Fn10449(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10585 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10585
func Fn10585(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10717 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn10717
func Fn10717(*base.Module, int32, int32, int32)
//go:linkname Fn10721 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10721
func Fn10721(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10897 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn10897
func Fn10897(*base.Module, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11154 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11154
func Fn11154(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11400 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11400
func Fn11400(*base.Module, int32)
//go:linkname Fn11401 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn11401
func Fn11401(*base.Module, int32)
//go:linkname Fn11402 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn11402
func Fn11402(*base.Module) int32
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11407 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11407
func Fn11407(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11411
func Fn11411(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11450 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn11450
func Fn11450(*base.Module, int32, int32, int32)
//go:linkname Fn12115 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn12115
func Fn12115(*base.Module, int32, int32, int32)
//go:linkname Fn12116 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn12116
func Fn12116(*base.Module, int32, int32, int32)
//go:linkname Fn12118 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn12118
func Fn12118(*base.Module, int32, int32, int32)
//go:linkname Fn12119 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn12119
func Fn12119(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12191 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12191
func Fn12191(*base.Module, int32, int32, int32)
//go:linkname Fn12192 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12192
func Fn12192(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12193 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12193
func Fn12193(*base.Module, int32, int32, int32) int32
//go:linkname Fn12194 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12194
func Fn12194(*base.Module, int32, int32) int32
//go:linkname Fn12195 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn12195
func Fn12195(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12201 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn12201
func Fn12201(*base.Module, int32, int32) int32
//go:linkname Fn12314 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12314
func Fn12314(*base.Module, int32)
//go:linkname Fn12323 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12323
func Fn12323(*base.Module, int32, int32) int32
//go:linkname Fn12349 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12349
func Fn12349(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn12359 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12359
func Fn12359(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12407 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn12407
func Fn12407(*base.Module)
//go:linkname Fn12453 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12453
func Fn12453(*base.Module, int32, int32, int32) int32
//go:linkname Fn12459 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12459
func Fn12459(*base.Module)
//go:linkname Fn12476 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12476
func Fn12476(*base.Module, int32) int32
//go:linkname Fn12477 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12477
func Fn12477(*base.Module, int32, int32) int32
//go:linkname Fn12479 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12479
func Fn12479(*base.Module, int32) int32
//go:linkname Fn12487 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12487
func Fn12487(*base.Module) int32
//go:linkname Fn12490 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12490
func Fn12490(*base.Module, int32, int32, int32)
//go:linkname Fn12500 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn12500
func Fn12500(*base.Module, int32, int32, int32) int32
//go:linkname Fn12504 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn12504
func Fn12504(*base.Module, int32, int32) int32
//go:linkname Fn12543 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn12543
func Fn12543(*base.Module, int32, int32) int32
//go:linkname Fn12549 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn12549
func Fn12549(*base.Module, int32, int32) int32
//go:linkname Fn12616 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12616
func Fn12616(*base.Module, int32) int32
//go:linkname Fn12620 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12620
func Fn12620(*base.Module)
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12645 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12645
func Fn12645(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12650 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12650
func Fn12650(*base.Module, int32) int32
//go:linkname Fn12673 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12673
func Fn12673(*base.Module, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12676 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12676
func Fn12676(*base.Module, int32, int32) int32
//go:linkname Fn12677 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12677
func Fn12677(*base.Module, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12686 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12686
func Fn12686(*base.Module, int32, int32, int32) int32
//go:linkname Fn12710 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12710
func Fn12710(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12711 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn12711
func Fn12711(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn12735 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12735
func Fn12735(*base.Module, int32, int64, int64, int64, int64)
//go:linkname Fn12738 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12738
func Fn12738(*base.Module, int32, int64, int64, int64, int64)
