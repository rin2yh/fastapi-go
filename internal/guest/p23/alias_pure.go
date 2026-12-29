//go:build !arm64 && !amd64

package p23

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn881 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn881
func Fn881(*base.Module, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn3048 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3048
func Fn3048(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4780 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4780
func Fn4780(*base.Module, int32)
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
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8606 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8606
func Fn8606(*base.Module, int32, int32, int32)
//go:linkname Fn8613 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8613
func Fn8613(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8639 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8639
func Fn8639(*base.Module) int32
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn9137 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn9137
func Fn9137(*base.Module, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9350 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9350
func Fn9350(*base.Module, int32)
//go:linkname Fn9351 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9351
func Fn9351(*base.Module, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9638
func Fn9638(*base.Module, int32)
//go:linkname Fn9659 github.com/rin2yh/fastapi-go/internal/guest/p22.Fn9659
func Fn9659(*base.Module, int32, int32)
//go:linkname Fn9686 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9686
func Fn9686(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9688 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn9688
func Fn9688(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9690 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9690
func Fn9690(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9691 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn9691
func Fn9691(*base.Module, int32, int32)
//go:linkname Fn9693 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9693
func Fn9693(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9695 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn9695
func Fn9695(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9697 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9697
func Fn9697(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9698 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9698
func Fn9698(*base.Module, int32, int32)
//go:linkname Fn9711 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9711
func Fn9711(*base.Module, int32, int32, int32)
//go:linkname Fn9788 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn9788
func Fn9788(*base.Module, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10242 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10242
func Fn10242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10253 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10253
func Fn10253(*base.Module, int32)
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn10552 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10552
func Fn10552(*base.Module, int32, int32)
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10743 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10743
func Fn10743(*base.Module, int32, int32)
//go:linkname Fn10744 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10744
func Fn10744(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10745 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn10745
func Fn10745(*base.Module, int32, int32, int32)
//go:linkname Fn10746 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10746
func Fn10746(*base.Module, int32, int32)
//go:linkname Fn10769 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn10769
func Fn10769(*base.Module, int32, int32, int32)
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
//go:linkname Fn11506 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn11506
func Fn11506(*base.Module, int32, int32) int32
//go:linkname Fn11518 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn11518
func Fn11518(*base.Module, int32, int32, int32) int32
//go:linkname Fn11519 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn11519
func Fn11519(*base.Module, int32, int32, int32) int32
//go:linkname Fn11524 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11524
func Fn11524(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11528 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11528
func Fn11528(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11550 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11550
func Fn11550(*base.Module, int32)
//go:linkname Fn11598 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn11598
func Fn11598(*base.Module, int32)
//go:linkname Fn11599 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11599
func Fn11599(*base.Module, int32)
//go:linkname Fn11666 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11666
func Fn11666(*base.Module, int32, int32)
//go:linkname Fn11667 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn11667
func Fn11667(*base.Module, int32)
//go:linkname Fn11669 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn11669
func Fn11669(*base.Module, int32)
//go:linkname Fn11670 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn11670
func Fn11670(*base.Module, int32, int32)
//go:linkname Fn11671 github.com/rin2yh/fastapi-go/internal/guest/p10.Fn11671
func Fn11671(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11672 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn11672
func Fn11672(*base.Module, int32, int32)
//go:linkname Fn11674 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn11674
func Fn11674(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11676 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn11676
func Fn11676(*base.Module, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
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
