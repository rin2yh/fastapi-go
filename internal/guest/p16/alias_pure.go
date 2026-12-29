//go:build !arm64 && !amd64

package p16

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn523 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn523
func Fn523(*base.Module, int32, int32, int32) int32
//go:linkname Fn530 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn530
func Fn530(*base.Module, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn537 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn537
func Fn537(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn554 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn554
func Fn554(*base.Module, int32) int32
//go:linkname Fn555 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn555
func Fn555(*base.Module, int32) int32
//go:linkname Fn556 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn556
func Fn556(*base.Module, int32) int32
//go:linkname Fn599 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn599
func Fn599(*base.Module, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1568 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1568
func Fn1568(*base.Module, int32, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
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
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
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
//go:linkname Fn2460 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2468 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2468
func Fn2468(*base.Module, int32, int32) int32
//go:linkname Fn2469 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2566 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2566
func Fn2566(*base.Module, int32) int32
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2656 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2656
func Fn2656(*base.Module, int32) int32
//go:linkname Fn3048 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3048
func Fn3048(*base.Module, int32, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4116
func Fn4116(*base.Module) int32
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4117
func Fn4117(*base.Module, int32, int32) int32
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4138 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn4138
func Fn4138(*base.Module, int32, int32, int32) int32
//go:linkname Fn4140 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4140
func Fn4140(*base.Module, int32) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4166 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4166
func Fn4166(*base.Module, int32) int32
//go:linkname Fn4167 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn4167
func Fn4167(*base.Module, int32) int32
//go:linkname Fn4168 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn4168
func Fn4168(*base.Module, int32) int32
//go:linkname Fn4169 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4169
func Fn4169(*base.Module, int32, int32, int32) int32
//go:linkname Fn4170 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4170
func Fn4170(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4171 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4171
func Fn4171(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4172 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn4172
func Fn4172(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4174 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4174
func Fn4174(*base.Module, int32, int32) int32
//go:linkname Fn4177 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn4177
func Fn4177(*base.Module, int32) int32
//go:linkname Fn4218 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4218
func Fn4218(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4224 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4224
func Fn4224(*base.Module, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4281 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4281
func Fn4281(*base.Module, int32) int32
//go:linkname Fn4335 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn4335
func Fn4335(*base.Module, int32, int32, int32) int32
//go:linkname Fn4342 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4342
func Fn4342(*base.Module, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4763 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4763
func Fn4763(*base.Module, int32)
//go:linkname Fn4780 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4780
func Fn4780(*base.Module, int32)
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4828 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4828
func Fn4828(*base.Module) int32
//go:linkname Fn5235 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn5235
func Fn5235(*base.Module, int32, int32, int32) int32
//go:linkname Fn6922 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn6922
func Fn6922(*base.Module) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6923
func Fn6923(*base.Module, int32) int32
//go:linkname Fn8242 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8242
func Fn8242(*base.Module, int32, int32, int32) int32
//go:linkname Fn8250 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn8250
func Fn8250(*base.Module, int32) int32
//go:linkname Fn8251 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn8251
func Fn8251(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8328 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn8328
func Fn8328(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8330 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8330
func Fn8330(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8331 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8331
func Fn8331(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8333 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn8333
func Fn8333(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8334 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8334
func Fn8334(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8335 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8335
func Fn8335(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8337 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8337
func Fn8337(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8339 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn8339
func Fn8339(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8340 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8340
func Fn8340(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8341 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn8341
func Fn8341(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8344 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8344
func Fn8344(*base.Module, int32, int32)
//go:linkname Fn8345 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn8345
func Fn8345(*base.Module, int32, int32, int32, int32, int32, int32, int32)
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
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8639 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8639
func Fn8639(*base.Module) int32
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8833 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn8833
func Fn8833(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8852 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8852
func Fn8852(*base.Module, int32)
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
//go:linkname Fn10244 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10244
func Fn10244(*base.Module, int32, int32)
//go:linkname Fn10245 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10245
func Fn10245(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10253 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10253
func Fn10253(*base.Module, int32)
//go:linkname Fn10329 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10329
func Fn10329(*base.Module, int32, int32, int32)
//go:linkname Fn10332 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn10332
func Fn10332(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10333 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn10333
func Fn10333(*base.Module, int32)
//go:linkname Fn10334 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10334
func Fn10334(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10335 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10335
func Fn10335(*base.Module, int32, int32)
//go:linkname Fn10337 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10337
func Fn10337(*base.Module, int32, int32, int32) int32
//go:linkname Fn10338 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn10338
func Fn10338(*base.Module, int32, int32, int32) int32
//go:linkname Fn10339 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn10339
func Fn10339(*base.Module, int32, int32) int32
//go:linkname Fn10889 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10889
func Fn10889(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10891 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10891
func Fn10891(*base.Module, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11411
func Fn11411(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12318 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12318
func Fn12318(*base.Module, int32, int32) int32
//go:linkname Fn12332 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12332
func Fn12332(*base.Module, int32, int32, int32) int32
//go:linkname Fn12343 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn12343
func Fn12343(*base.Module, int32) int32
//go:linkname Fn12354 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12354
func Fn12354(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12373 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12373
func Fn12373(*base.Module, int32, int32) int32
//go:linkname Fn12439 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn12439
func Fn12439(*base.Module)
//go:linkname Fn12633 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12633
func Fn12633(*base.Module, int32, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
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
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
