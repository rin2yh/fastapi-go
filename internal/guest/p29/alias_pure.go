//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn523 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn523
func Fn523(*base.Module, int32, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1653
func Fn1653(*base.Module, int32) int32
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
//go:linkname Fn2286 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2286
func Fn2286(*base.Module)
//go:linkname Fn2360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2360
func Fn2360(*base.Module, int32)
//go:linkname Fn2460 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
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
//go:linkname Fn8562 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8562
func Fn8562(*base.Module, int32, int32, int32)
//go:linkname Fn8565 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8565
func Fn8565(*base.Module, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8566
func Fn8566(*base.Module, int32, int32)
//go:linkname Fn8586 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8586
func Fn8586(*base.Module, int32, int32, int32)
//go:linkname Fn8588 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8588
func Fn8588(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8611 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8611
func Fn8611(*base.Module, int32)
//go:linkname Fn8621 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8621
func Fn8621(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8637 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8637
func Fn8637(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8639 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8639
func Fn8639(*base.Module) int32
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8794 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8794
func Fn8794(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8803 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn8803
func Fn8803(*base.Module, int32, int32)
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn8811 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8811
func Fn8811(*base.Module) int32
//go:linkname Fn8974 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8974
func Fn8974(*base.Module, int32, int32)
//go:linkname Fn9138 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9138
func Fn9138(*base.Module, int32, int32, int32)
//go:linkname Fn9350 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9350
func Fn9350(*base.Module, int32)
//go:linkname Fn9351 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9351
func Fn9351(*base.Module, int32)
//go:linkname Fn9373 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9373
func Fn9373(*base.Module, int32, int32)
//go:linkname Fn9376 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9376
func Fn9376(*base.Module, int32, int32) int32
//go:linkname Fn9378 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn9378
func Fn9378(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9379 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9379
func Fn9379(*base.Module, int32, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9638
func Fn9638(*base.Module, int32)
//go:linkname Fn9791 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9791
func Fn9791(*base.Module, int32)
//go:linkname Fn9792 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9792
func Fn9792(*base.Module, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10204 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn10204
func Fn10204(*base.Module, int32, int32, int32) int32
//go:linkname Fn10206 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn10206
func Fn10206(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10216 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10216
func Fn10216(*base.Module, int32, int32, int32) int32
//go:linkname Fn10219 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10219
func Fn10219(*base.Module, int32)
//go:linkname Fn10220 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10220
func Fn10220(*base.Module, int32)
//go:linkname Fn10223 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10223
func Fn10223(*base.Module, int32)
//go:linkname Fn10227 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10227
func Fn10227(*base.Module, int32)
//go:linkname Fn10228 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10228
func Fn10228(*base.Module, int32)
//go:linkname Fn10229 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10229
func Fn10229(*base.Module, int32)
//go:linkname Fn10379 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn10379
func Fn10379(*base.Module, int32, int32)
//go:linkname Fn10382 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10382
func Fn10382(*base.Module, int32, int32, int32)
//go:linkname Fn10389 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn10389
func Fn10389(*base.Module, int32, int32)
//go:linkname Fn10392 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn10392
func Fn10392(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10393 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10393
func Fn10393(*base.Module, int32, int32)
//go:linkname Fn10395 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn10395
func Fn10395(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10434 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn10434
func Fn10434(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10435 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn10435
func Fn10435(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11278 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11278
func Fn11278(*base.Module, int32, int32, int32)
//go:linkname Fn11279 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11279
func Fn11279(*base.Module, int32, int32, int32)
//go:linkname Fn11280 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11280
func Fn11280(*base.Module, int32, int32, int32)
//go:linkname Fn11281 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11281
func Fn11281(*base.Module, int32, int32, int32)
//go:linkname Fn11282 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11282
func Fn11282(*base.Module, int32, int32, int32)
//go:linkname Fn11283 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11283
func Fn11283(*base.Module, int32, int32, int32)
//go:linkname Fn11284 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11284
func Fn11284(*base.Module, int32, int32, int32)
//go:linkname Fn11285 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11285
func Fn11285(*base.Module, int32, int32, int32)
//go:linkname Fn11286 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11286
func Fn11286(*base.Module, int32, int32, int32)
//go:linkname Fn11287 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn11287
func Fn11287(*base.Module, int32, int32, int32)
//go:linkname Fn11288 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn11288
func Fn11288(*base.Module, int32, int32, int32)
//go:linkname Fn11289 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11289
func Fn11289(*base.Module, int32, int32, int32)
//go:linkname Fn11290 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11290
func Fn11290(*base.Module, int32, int32, int32)
//go:linkname Fn11291 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11291
func Fn11291(*base.Module, int32, int32, int32)
//go:linkname Fn11292 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11292
func Fn11292(*base.Module, int32, int32, int32)
//go:linkname Fn11293 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11293
func Fn11293(*base.Module, int32, int32, int32)
//go:linkname Fn11294 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11294
func Fn11294(*base.Module, int32, int32, int32)
//go:linkname Fn11295 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11295
func Fn11295(*base.Module, int32, int32, int32)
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
//go:linkname Fn12323 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12323
func Fn12323(*base.Module, int32, int32) int32
//go:linkname Fn12408 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12408
func Fn12408(*base.Module)
//go:linkname Fn12460 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12460
func Fn12460(*base.Module, int32, int32, int32) int32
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
