//go:build !arm64 && !amd64

package p12

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn523 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn523
func Fn523(*base.Module, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1775 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1775
func Fn1775(*base.Module) int32
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2360
func Fn2360(*base.Module, int32)
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn3048 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3048
func Fn3048(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4106 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4106
func Fn4106(*base.Module, int32, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4117
func Fn4117(*base.Module, int32, int32) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4118
func Fn4118(*base.Module, int32, int32)
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4709 github.com/rin2yh/fastapi-go/internal/guest/p2.Fn4709
func Fn4709(*base.Module) int32
//go:linkname Fn4711 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4711
func Fn4711(*base.Module) int32
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4737 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4737
func Fn4737(*base.Module, int32, int32, int32)
//go:linkname Fn4759 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4759
func Fn4759(*base.Module, int32)
//go:linkname Fn4762 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4762
func Fn4762(*base.Module, int32, int32, int32)
//go:linkname Fn4820 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4820
func Fn4820(*base.Module, int32)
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
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8611 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8611
func Fn8611(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8644 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8644
func Fn8644(*base.Module, int32, int32) int32
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn8774 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8774
func Fn8774(*base.Module)
//go:linkname Fn8794 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8794
func Fn8794(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8803 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn8803
func Fn8803(*base.Module, int32, int32)
//go:linkname Fn8811 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8811
func Fn8811(*base.Module) int32
//go:linkname Fn8858 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8858
func Fn8858(*base.Module, int32)
//go:linkname Fn8861 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8861
func Fn8861(*base.Module, int32)
//go:linkname Fn8974 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8974
func Fn8974(*base.Module, int32, int32)
//go:linkname Fn9028 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9028
func Fn9028(*base.Module, int32)
//go:linkname Fn9138 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9138
func Fn9138(*base.Module, int32, int32, int32)
//go:linkname Fn9178 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9178
func Fn9178(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9219 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9219
func Fn9219(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9221 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9221
func Fn9221(*base.Module, int32, int32)
//go:linkname Fn9222 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn9222
func Fn9222(*base.Module, int32, int32)
//go:linkname Fn9223 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9223
func Fn9223(*base.Module, int32, int32)
//go:linkname Fn9331 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9331
func Fn9331(*base.Module, int32, int32, int32)
//go:linkname Fn9337 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9337
func Fn9337(*base.Module, int32, int32, int32)
//go:linkname Fn9338 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9338
func Fn9338(*base.Module, int32, int32, int32)
//go:linkname Fn9418 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9418
func Fn9418(*base.Module, int32, int32, int32)
//go:linkname Fn9421 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn9421
func Fn9421(*base.Module, int32, int32, int32)
//go:linkname Fn9424 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn9424
func Fn9424(*base.Module, int32, int32)
//go:linkname Fn9426 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9426
func Fn9426(*base.Module, int32, int32, int32)
//go:linkname Fn9427 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9427
func Fn9427(*base.Module, int32, int32)
//go:linkname Fn9429 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn9429
func Fn9429(*base.Module, int32, int32)
//go:linkname Fn9436 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn9436
func Fn9436(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9437 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn9437
func Fn9437(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9438 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9438
func Fn9438(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9439 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9439
func Fn9439(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9440 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn9440
func Fn9440(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9441 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9441
func Fn9441(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9442 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9442
func Fn9442(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9443 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn9443
func Fn9443(*base.Module, int32, int32, int32)
//go:linkname Fn9444 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn9444
func Fn9444(*base.Module, int32, int32, int32)
//go:linkname Fn9448 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9448
func Fn9448(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9449 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9449
func Fn9449(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9450 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn9450
func Fn9450(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9451 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn9451
func Fn9451(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9452 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn9452
func Fn9452(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9453 github.com/rin2yh/fastapi-go/internal/guest/p27.Fn9453
func Fn9453(*base.Module, int32, int32)
//go:linkname Fn9455 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn9455
func Fn9455(*base.Module, int32, int32, int32)
//go:linkname Fn9456 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn9456
func Fn9456(*base.Module, int32, int32, int32)
//go:linkname Fn9457 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn9457
func Fn9457(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9459 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn9459
func Fn9459(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9461 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9461
func Fn9461(*base.Module, int32, int32, int32)
//go:linkname Fn9463 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9463
func Fn9463(*base.Module, int32, int32, int32)
//go:linkname Fn9464 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn9464
func Fn9464(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9468 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn9468
func Fn9468(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9469 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn9469
func Fn9469(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9472 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn9472
func Fn9472(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9473 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn9473
func Fn9473(*base.Module, int32, int32)
//go:linkname Fn9528 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn9528
func Fn9528(*base.Module, int32, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10379 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn10379
func Fn10379(*base.Module, int32, int32)
//go:linkname Fn10382 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10382
func Fn10382(*base.Module, int32, int32, int32)
//go:linkname Fn10552 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10552
func Fn10552(*base.Module, int32, int32)
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10577 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn10577
func Fn10577(*base.Module, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11389 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn11389
func Fn11389(*base.Module, int32) int32
//go:linkname Fn11390 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11390
func Fn11390(*base.Module, int32)
//go:linkname Fn11400 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11400
func Fn11400(*base.Module, int32)
//go:linkname Fn11401 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn11401
func Fn11401(*base.Module, int32)
//go:linkname Fn11402 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn11402
func Fn11402(*base.Module) int32
//go:linkname Fn11403 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn11403
func Fn11403(*base.Module, int32, int32)
//go:linkname Fn11404 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn11404
func Fn11404(*base.Module, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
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
