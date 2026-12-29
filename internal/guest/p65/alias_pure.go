//go:build !arm64 && !amd64

package p65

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
//go:linkname Fn73 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn73
func Fn73(*base.Module, int32) int32
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn74
func Fn74(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn75
func Fn75(*base.Module, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn89
func Fn89(*base.Module, int32) int32
//go:linkname Fn94 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn94
func Fn94(*base.Module, int32)
//go:linkname Fn148 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn148
func Fn148(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn295 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn295
func Fn295(*base.Module, int32) int32
//go:linkname Fn331 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn331
func Fn331(*base.Module, int32) int32
//go:linkname Fn335 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn335
func Fn335(*base.Module, int32) int32
//go:linkname Fn338 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn338
func Fn338(*base.Module, int32) int32
//go:linkname Fn371 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn371
func Fn371(*base.Module, int32) int32
//go:linkname Fn376 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn376
func Fn376(*base.Module, int32) int32
//go:linkname Fn441 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn441
func Fn441(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn576 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn576
func Fn576(*base.Module, int32, int32) int32
//go:linkname Fn587 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn587
func Fn587(*base.Module, int32, int32) int32
//go:linkname Fn588 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn588
func Fn588(*base.Module, int32, int32, int32) int32
//go:linkname Fn636 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn636
func Fn636(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn637 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn637
func Fn637(*base.Module, int32, int32, int32)
//go:linkname Fn638 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn638
func Fn638(*base.Module, int32, int32, int32) int32
//go:linkname Fn733 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn733
func Fn733(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn734 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn734
func Fn734(*base.Module, int32, int32, int32)
//go:linkname Fn735 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn735
func Fn735(*base.Module, int32, int32, int32) int32
//go:linkname Fn742 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn742
func Fn742(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn758 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn758
func Fn758(*base.Module, int32) int32
//go:linkname Fn789 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn789
func Fn789(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn790 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn790
func Fn790(*base.Module, int32, int32, int32)
//go:linkname Fn791 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn791
func Fn791(*base.Module, int32, int32, int32) int32
//go:linkname Fn848 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn848
func Fn848(*base.Module, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn874
func Fn874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1319 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1319
func Fn1319(*base.Module, int32, int32, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1445 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1445
func Fn1445(*base.Module, int32) int32
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1562 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn1562
func Fn1562(*base.Module, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1574
func Fn1574(*base.Module, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1653
func Fn1653(*base.Module, int32) int32
//go:linkname Fn1663 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1664 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1775 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1775
func Fn1775(*base.Module) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn1906 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn1906
func Fn1906(*base.Module, int32)
//go:linkname Fn2067 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2067
func Fn2067(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2149 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn2149
func Fn2149(*base.Module, int32) int32
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn2441 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2441
func Fn2441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2459 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2459
func Fn2459(*base.Module, int32) int32
//go:linkname Fn2460 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2465 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn2465
func Fn2465(*base.Module, int32, int32) int32
//go:linkname Fn2468 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2468
func Fn2468(*base.Module, int32, int32) int32
//go:linkname Fn2470 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn2470
func Fn2470(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2606 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2606
func Fn2606(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2628 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2628
func Fn2628(*base.Module, int32, int32, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3046 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn3046
func Fn3046(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3053
func Fn3053(*base.Module, int32, int32)
//go:linkname Fn3055 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3055
func Fn3055(*base.Module, int32, int32, int32) int32
//go:linkname Fn3056 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3056
func Fn3056(*base.Module, int32, int32) int32
//go:linkname Fn3057 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3057
func Fn3057(*base.Module, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3181
func Fn3181(*base.Module, int32) int32
//go:linkname Fn3227 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn3227
func Fn3227(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3228 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn3228
func Fn3228(*base.Module, int32, int32, int32)
//go:linkname Fn3229 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn3229
func Fn3229(*base.Module, int32, int32, int32) int32
//go:linkname Fn3352 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn3352
func Fn3352(*base.Module, int32, int32, int32) int32
//go:linkname Fn3362 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3362
func Fn3362(*base.Module, int32, int32) int32
//go:linkname Fn3365 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3365
func Fn3365(*base.Module, int32, int32) int32
//go:linkname Fn3503 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3503
func Fn3503(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3505 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3505
func Fn3505(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3516 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3516
func Fn3516(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3725 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn3725
func Fn3725(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4120 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn4120
func Fn4120(*base.Module, int32, int32) int32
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
//go:linkname Fn4344 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4344
func Fn4344(*base.Module, int32) int32
//go:linkname Fn4352 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn4352
func Fn4352(*base.Module, int32) int32
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4472 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4472
func Fn4472(*base.Module, int32, int32, int32) int32
//go:linkname Fn4474 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn4474
func Fn4474(*base.Module, int32, int32) int32
//go:linkname Fn4620 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn4620
func Fn4620(*base.Module, int32) int32
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4653 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4653
func Fn4653(*base.Module, int32, int32, int32) int32
//go:linkname Fn4676 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn4676
func Fn4676(*base.Module, int32, int32)
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn4734
func Fn4734(*base.Module, int32) int32
//go:linkname Fn4763 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4763
func Fn4763(*base.Module, int32)
//go:linkname Fn4780 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4780
func Fn4780(*base.Module, int32)
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4821 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4821
func Fn4821(*base.Module, int32) int32
//go:linkname Fn4828 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4828
func Fn4828(*base.Module) int32
//go:linkname Fn4872 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn4872
func Fn4872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4878 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn4878
func Fn4878(*base.Module, int64, int32, int32, int32)
//go:linkname Fn5138 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn5138
func Fn5138(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5224 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn5224
func Fn5224(*base.Module, int32, int32) int32
//go:linkname Fn5258 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5258
func Fn5258(*base.Module, int32) int32
//go:linkname Fn6039 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn6039
func Fn6039(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6585 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn6585
func Fn6585(*base.Module, int32, int32, int32) int32
//go:linkname Fn6606 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn6606
func Fn6606(*base.Module, int32, int32, int32) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6923
func Fn6923(*base.Module, int32) int32
//go:linkname Fn6953 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6964 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6964
func Fn6964(*base.Module, int32, int32, int32) int32
//go:linkname Fn7097 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn7097
func Fn7097(*base.Module, int64) int32
//go:linkname Fn7098 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn7098
func Fn7098(*base.Module, int32) int32
//go:linkname Fn7102 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn7102
func Fn7102(*base.Module, int64) int64
//go:linkname Fn7844 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn7844
func Fn7844(*base.Module, int32, int32) int32
//go:linkname Fn8082 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn8082
func Fn8082(*base.Module, int32)
//go:linkname Fn8104 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn8104
func Fn8104(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8189 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8189
func Fn8189(*base.Module, int32, int32, int32, int32, int64, int32)
//go:linkname Fn8199 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn8199
func Fn8199(*base.Module, int32, int32, int32, int32, int32, int32)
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
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8619 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8619
func Fn8619(*base.Module, int32)
//go:linkname Fn8621 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8621
func Fn8621(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8630
func Fn8630(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8637 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8637
func Fn8637(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn8736 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8736
func Fn8736(*base.Module, int32, int32, int32)
//go:linkname Fn8781 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8781
func Fn8781(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8788 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8788
func Fn8788(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8807 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8807
func Fn8807(*base.Module, int32, int32) int32
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8828 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn8828
func Fn8828(*base.Module, int32, int32)
//go:linkname Fn8978 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8978
func Fn8978(*base.Module, int32, int32, int32) int32
//go:linkname Fn9128 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn9128
func Fn9128(*base.Module, int32, int32) int32
//go:linkname Fn9149 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9149
func Fn9149(*base.Module, int32, int32) int32
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9155 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn9155
func Fn9155(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9158 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9158
func Fn9158(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9178 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9178
func Fn9178(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9209 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9209
func Fn9209(*base.Module, int32, int32, int32) int32
//go:linkname Fn9282 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9282
func Fn9282(*base.Module, int64, int32) int32
//go:linkname Fn9383 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn9383
func Fn9383(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9627 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn9627
func Fn9627(*base.Module, int32, int32)
//go:linkname Fn9628 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9628
func Fn9628(*base.Module, int32, int32)
//go:linkname Fn9629 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn9629
func Fn9629(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9631 github.com/rin2yh/fastapi-go/internal/guest/p29.Fn9631
func Fn9631(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9713 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn9713
func Fn9713(*base.Module, int32) int32
//go:linkname Fn9892 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9892
func Fn9892(*base.Module, int32, float64, int32) int32
//go:linkname Fn10155 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn10155
func Fn10155(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10471 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn10471
func Fn10471(*base.Module, int32)
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn10579 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn10579
func Fn10579(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10580 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10580
func Fn10580(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11261 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn11261
func Fn11261(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11269 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn11269
func Fn11269(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11363 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn11363
func Fn11363(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn11532 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11532
func Fn11532(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11533 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn11533
func Fn11533(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11566 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn11566
func Fn11566(*base.Module, int32)
//go:linkname Fn11567 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11567
func Fn11567(*base.Module, int32) int32
//go:linkname Fn11701 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn11701
func Fn11701(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11703 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn11703
func Fn11703(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11705 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn11705
func Fn11705(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12062 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12062
func Fn12062(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12316 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn12316
func Fn12316(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn12323 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12323
func Fn12323(*base.Module, int32, int32) int32
//go:linkname Fn12452 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12452
func Fn12452(*base.Module, int32) int32
//go:linkname Fn12456 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12456
func Fn12456(*base.Module, int32) int32
//go:linkname Fn12479 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12479
func Fn12479(*base.Module, int32) int32
//go:linkname Fn12490 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12490
func Fn12490(*base.Module, int32, int32, int32)
//go:linkname Fn12496 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn12496
func Fn12496(*base.Module)
//go:linkname Fn12504 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn12504
func Fn12504(*base.Module, int32, int32) int32
//go:linkname Fn12645 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12645
func Fn12645(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12660 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12660
func Fn12660(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12710 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12710
func Fn12710(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12711 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn12711
func Fn12711(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
