//go:build !arm64 && !amd64

package p83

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
//go:linkname Fn141 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn141
func Fn141(*base.Module, int32) int32
//go:linkname Fn164 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn170 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn170
func Fn170(*base.Module, int32) int32
//go:linkname Fn191 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn191
func Fn191(*base.Module, int32) int32
//go:linkname Fn256 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn256
func Fn256(*base.Module, int32)
//go:linkname Fn257 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn257
func Fn257(*base.Module, int32) int32
//go:linkname Fn344 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn344
func Fn344(*base.Module, int32) int32
//go:linkname Fn502 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn502
func Fn502(*base.Module, int32, int32) int32
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn505 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn509 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn509
func Fn509(*base.Module, int32, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn564 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn564
func Fn564(*base.Module, int32) int32
//go:linkname Fn565 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn565
func Fn565(*base.Module, int32, int32) int32
//go:linkname Fn569 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn569
func Fn569(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn758 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn758
func Fn758(*base.Module, int32) int32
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
//go:linkname Fn938 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn938
func Fn938(*base.Module, int32) int32
//go:linkname Fn939 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn939
func Fn939(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1653
func Fn1653(*base.Module, int32) int32
//go:linkname Fn1695 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1695
func Fn1695(*base.Module, int32) float64
//go:linkname Fn1775 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1775
func Fn1775(*base.Module) int32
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
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn1807
func Fn1807(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1813
func Fn1813(*base.Module, int32, int32, int32) int32
//go:linkname Fn1842 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1842
func Fn1842(*base.Module, int32) int32
//go:linkname Fn1843 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1843
func Fn1843(*base.Module, int32, int32) int32
//go:linkname Fn1868 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1868
func Fn1868(*base.Module, int32, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn1959 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1959
func Fn1959(*base.Module, int32, int32, int32) int32
//go:linkname Fn2095 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn2095
func Fn2095(*base.Module, int32, int32) int32
//go:linkname Fn2100 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn2100
func Fn2100(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2102 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2102
func Fn2102(*base.Module, int32) int32
//go:linkname Fn2140 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2140
func Fn2140(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2146 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2146
func Fn2146(*base.Module, int32) int32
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
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2214 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2214
func Fn2214(*base.Module, int32, int32, int32)
//go:linkname Fn2215 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn2215
func Fn2215(*base.Module, int32)
//go:linkname Fn2219 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2219
func Fn2219(*base.Module, int32)
//go:linkname Fn2220 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2220
func Fn2220(*base.Module, int32)
//go:linkname Fn2221 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn2221
func Fn2221(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2225 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn2225
func Fn2225(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2242 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2242
func Fn2242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2248 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn2248
func Fn2248(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2249 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn2249
func Fn2249(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2250 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn2250
func Fn2250(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2251 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn2251
func Fn2251(*base.Module, int32, int32)
//go:linkname Fn2261 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn2261
func Fn2261(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn2358 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2436 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn2436
func Fn2436(*base.Module, int32, int32) int32
//go:linkname Fn2459 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2459
func Fn2459(*base.Module, int32) int32
//go:linkname Fn2574 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2590 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn2590
func Fn2590(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2995 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3011
func Fn3011(*base.Module, int32) int32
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
//go:linkname Fn3060 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3060
func Fn3060(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3184 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn3184
func Fn3184(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3233 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn3233
func Fn3233(*base.Module, int32, int32, int32)
//go:linkname Fn3415 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3417 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3417
func Fn3417(*base.Module, int32, int32, int32) int32
//go:linkname Fn3497 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3497
func Fn3497(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3498 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3498
func Fn3498(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3508 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3508
func Fn3508(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3827 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3827
func Fn3827(*base.Module, int32, int32) int32
//go:linkname Fn3913 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3913
func Fn3913(*base.Module, int32, int32) int32
//go:linkname Fn3915 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3915
func Fn3915(*base.Module, int32, int32, int32) int32
//go:linkname Fn3927 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3927
func Fn3927(*base.Module, int32, int32) int32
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
//go:linkname Fn4109 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4109
func Fn4109(*base.Module, int32) int32
//go:linkname Fn4110 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4116
func Fn4116(*base.Module) int32
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
//go:linkname Fn4130 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4130
func Fn4130(*base.Module, int32)
//go:linkname Fn4132 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4132
func Fn4132(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4135 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4135
func Fn4135(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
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
//go:linkname Fn4243 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4243
func Fn4243(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4369 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn4369
func Fn4369(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4461 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn4461
func Fn4461(*base.Module, int32, int32, int32) int32
//go:linkname Fn4499 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn4499
func Fn4499(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4516 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn4516
func Fn4516(*base.Module) int32
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4603 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4603
func Fn4603(*base.Module, int32, int32, int32) int32
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5028 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn5028
func Fn5028(*base.Module, int32, int32, int32)
//go:linkname Fn6811 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn6811
func Fn6811(*base.Module, int32, int32) int32
//go:linkname Fn7207 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn7207
func Fn7207(*base.Module, int32, int32, int32) int32
//go:linkname Fn7434 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn7434
func Fn7434(*base.Module, int32, int32, int32) int32
//go:linkname Fn8113 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8113
func Fn8113(*base.Module, int32, int32, int32)
//go:linkname Fn8123 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn8123
func Fn8123(*base.Module, int32, int32, int32)
//go:linkname Fn8152 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8152
func Fn8152(*base.Module, int32, int32, int32) int32
//go:linkname Fn8169 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn8169
func Fn8169(*base.Module, int32, int32)
//go:linkname Fn8170 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8170
func Fn8170(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8186 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn8186
func Fn8186(*base.Module, int32, int32, int32)
//go:linkname Fn8242 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8242
func Fn8242(*base.Module, int32, int32, int32) int32
//go:linkname Fn8337 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8337
func Fn8337(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8351 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn8351
func Fn8351(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn8586 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8586
func Fn8586(*base.Module, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8627 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8627
func Fn8627(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn8712 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn8712
func Fn8712(*base.Module, int32, int32, int32) int32
//go:linkname Fn8785 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8785
func Fn8785(*base.Module, int32, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8807 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8807
func Fn8807(*base.Module, int32, int32) int32
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8828 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn8828
func Fn8828(*base.Module, int32, int32)
//go:linkname Fn8831 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn8831
func Fn8831(*base.Module, int32, int32, int32)
//go:linkname Fn8841 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn8841
func Fn8841(*base.Module, int32, int32)
//go:linkname Fn8843 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn8843
func Fn8843(*base.Module, int32, int32) int32
//go:linkname Fn8846 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8846
func Fn8846(*base.Module, int32, int32)
//go:linkname Fn8847 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn8847
func Fn8847(*base.Module, int32, int32)
//go:linkname Fn8848 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8848
func Fn8848(*base.Module, int32, int32) int32
//go:linkname Fn8850 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn8850
func Fn8850(*base.Module, int32, int32)
//go:linkname Fn8884 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn8884
func Fn8884(*base.Module, int32, int32) int32
//go:linkname Fn8914 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn8914
func Fn8914(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8987 github.com/rin2yh/fastapi-go/internal/guest/p7.Fn8987
func Fn8987(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8989 github.com/rin2yh/fastapi-go/internal/guest/p8.Fn8989
func Fn8989(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8992 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8992
func Fn8992(*base.Module, int32, int32)
//go:linkname Fn8995 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8995
func Fn8995(*base.Module, int32, int32)
//go:linkname Fn9016 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9016
func Fn9016(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9045 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9045
func Fn9045(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9087 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9087
func Fn9087(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9114 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9155 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn9155
func Fn9155(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9158 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9158
func Fn9158(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9178 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9178
func Fn9178(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9191 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn9191
func Fn9191(*base.Module, float64, int32) int32
//go:linkname Fn9209 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9209
func Fn9209(*base.Module, int32, int32, int32) int32
//go:linkname Fn9269 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9269
func Fn9269(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9743 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9743
func Fn9743(*base.Module, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10236 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn10236
func Fn10236(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10242 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10242
func Fn10242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10245 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10245
func Fn10245(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10409 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10409
func Fn10409(*base.Module, int32, int32, int32)
//go:linkname Fn10410 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10410
func Fn10410(*base.Module, int32, int32, int32)
//go:linkname Fn10563 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10563
func Fn10563(*base.Module, int32, int32, int32)
//go:linkname Fn10585 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10585
func Fn10585(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10587 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10587
func Fn10587(*base.Module, int32, int32, int32)
//go:linkname Fn10720 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn10720
func Fn10720(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10768 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn10768
func Fn10768(*base.Module, int32) int32
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11154 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11154
func Fn11154(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11261 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn11261
func Fn11261(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11532 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11532
func Fn11532(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11533 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn11533
func Fn11533(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11556 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn11556
func Fn11556(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11557 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn11557
func Fn11557(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11567 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11567
func Fn11567(*base.Module, int32) int32
//go:linkname Fn11582 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn11582
func Fn11582(*base.Module, int32)
//go:linkname Fn11587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn11587
func Fn11587(*base.Module, int32, int32)
//go:linkname Fn11590 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn11590
func Fn11590(*base.Module, int32, int32)
//go:linkname Fn11703 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn11703
func Fn11703(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11705 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn11705
func Fn11705(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11709 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn11709
func Fn11709(*base.Module, int32, int32, int32) int32
//go:linkname Fn12273 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12273
func Fn12273(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12283 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn12283
func Fn12283(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12323 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12323
func Fn12323(*base.Module, int32, int32) int32
//go:linkname Fn12341 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12341
func Fn12341(*base.Module, int32, int64, int32) int32
//go:linkname Fn12461 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12461
func Fn12461(*base.Module, int32)
//go:linkname Fn12591 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn12591
func Fn12591(*base.Module, float64, float64) float64
//go:linkname Fn12613 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn12613
func Fn12613(*base.Module, int32) int32
//go:linkname Fn12614 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12614
func Fn12614(*base.Module, int32)
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12633 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12633
func Fn12633(*base.Module, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12726
func Fn12726(*base.Module, int32, int32) int32
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
