//go:build !arm64 && !amd64

package p6

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn583 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn583
func Fn583(*base.Module, int32) int32
//go:linkname Fn584 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn584
func Fn584(*base.Module, int32, int32) int32
//go:linkname Fn585 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn585
func Fn585(*base.Module, int32, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1649 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1649
func Fn1649(*base.Module, int64) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1668 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1668
func Fn1668(*base.Module, int64) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn1824 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1824
func Fn1824(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1839 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1839
func Fn1839(*base.Module, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2184 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2566 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2566
func Fn2566(*base.Module, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn3048 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3048
func Fn3048(*base.Module, int32, int32) int32
//go:linkname Fn3582 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn3582
func Fn3582(*base.Module, int32, int32, int32) int32
//go:linkname Fn3590 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3590
func Fn3590(*base.Module, int32, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3722
func Fn3722(*base.Module, int32, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4107
func Fn4107(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4116
func Fn4116(*base.Module) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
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
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8639 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8639
func Fn8639(*base.Module) int32
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8669
func Fn8669(*base.Module, int32, int32)
//go:linkname Fn8823 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8823
func Fn8823(*base.Module, int32, int32, int32)
//go:linkname Fn8825 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8825
func Fn8825(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8833 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn8833
func Fn8833(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8852 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8852
func Fn8852(*base.Module, int32)
//go:linkname Fn8980 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn8980
func Fn8980(*base.Module, int32, int32, int32)
//go:linkname Fn8981 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8981
func Fn8981(*base.Module, int32)
//go:linkname Fn8982 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8982
func Fn8982(*base.Module, int32, int32, int32)
//go:linkname Fn8986 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8986
func Fn8986(*base.Module, int32, int32) int32
//go:linkname Fn9350 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9350
func Fn9350(*base.Module, int32)
//go:linkname Fn9351 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9351
func Fn9351(*base.Module, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9634
func Fn9634(*base.Module, int32, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9638
func Fn9638(*base.Module, int32)
//go:linkname Fn9683 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn9683
func Fn9683(*base.Module, int32, int32)
//go:linkname Fn10253 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10253
func Fn10253(*base.Module, int32)
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10324 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn10324
func Fn10324(*base.Module, int32, int32)
//go:linkname Fn10327 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn10327
func Fn10327(*base.Module, int32, int32, int32)
//go:linkname Fn10329 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10329
func Fn10329(*base.Module, int32, int32, int32)
//go:linkname Fn10332 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn10332
func Fn10332(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10334 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10334
func Fn10334(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10335 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10335
func Fn10335(*base.Module, int32, int32)
//go:linkname Fn10336 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10336
func Fn10336(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10337 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10337
func Fn10337(*base.Module, int32, int32, int32) int32
//go:linkname Fn10339 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn10339
func Fn10339(*base.Module, int32, int32) int32
//go:linkname Fn10344 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10344
func Fn10344(*base.Module, int32, int32)
//go:linkname Fn10357 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn10357
func Fn10357(*base.Module, int32, int32) int32
//go:linkname Fn10369 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn10369
func Fn10369(*base.Module, int32, int32)
//go:linkname Fn10389 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn10389
func Fn10389(*base.Module, int32, int32)
//go:linkname Fn10393 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10393
func Fn10393(*base.Module, int32, int32)
//go:linkname Fn10443 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn10443
func Fn10443(*base.Module, int32, int32, int32)
//go:linkname Fn10757 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn10757
func Fn10757(*base.Module, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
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
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11411
func Fn11411(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
