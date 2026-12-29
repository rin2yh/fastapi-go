//go:build !arm64 && !amd64

package p58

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
//go:linkname Fn75 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn75
func Fn75(*base.Module, int32) int32
//go:linkname Fn94 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn94
func Fn94(*base.Module, int32)
//go:linkname Fn110 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn164 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn170 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn170
func Fn170(*base.Module, int32) int32
//go:linkname Fn197 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn197
func Fn197(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn209 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn209
func Fn209(*base.Module, int32) int32
//go:linkname Fn241 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn241
func Fn241(*base.Module, int32) int32
//go:linkname Fn242 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn242
func Fn242(*base.Module, int32)
//go:linkname Fn288 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn288
func Fn288(*base.Module, int32) int32
//go:linkname Fn306 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn306
func Fn306(*base.Module, int32) int32
//go:linkname Fn307 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn307
func Fn307(*base.Module, int32)
//go:linkname Fn308 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn308
func Fn308(*base.Module, int32)
//go:linkname Fn450 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn450
func Fn450(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn745 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn745
func Fn745(*base.Module, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1433 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn1433
func Fn1433(*base.Module, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1663 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1683 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1683
func Fn1683(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2161 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2161
func Fn2161(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2360
func Fn2360(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2365
func Fn2365(*base.Module, int32) int32
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2573 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2573
func Fn2573(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2995 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn3002 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3002
func Fn3002(*base.Module, int32, int32) int32
//go:linkname Fn3010 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3010
func Fn3010(*base.Module, int32) int32
//go:linkname Fn3046 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn3046
func Fn3046(*base.Module, int32, int32) int32
//go:linkname Fn3048 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3048
func Fn3048(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3114
func Fn3114(*base.Module, int32) int32
//go:linkname Fn3122 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3122
func Fn3122(*base.Module, int32, int32, int32) int32
//go:linkname Fn3415 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3441 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3441
func Fn3441(*base.Module, int32, int32) int32
//go:linkname Fn3491 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3491
func Fn3491(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3508 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3508
func Fn3508(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3791 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn3791
func Fn3791(*base.Module, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4106 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4106
func Fn4106(*base.Module, int32, int32, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4107
func Fn4107(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4116
func Fn4116(*base.Module) int32
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4117
func Fn4117(*base.Module, int32, int32) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4118
func Fn4118(*base.Module, int32, int32)
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4156 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn4156
func Fn4156(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4243 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4243
func Fn4243(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4820 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4820
func Fn4820(*base.Module, int32)
//go:linkname Fn5219 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5219
func Fn5219(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7462 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn7462
func Fn7462(*base.Module, int32, int32, int32) int32
//go:linkname Fn7463 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn7463
func Fn7463(*base.Module, int32, int32, int32) int32
//go:linkname Fn8344 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8344
func Fn8344(*base.Module, int32, int32)
//go:linkname Fn8345 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn8345
func Fn8345(*base.Module, int32, int32, int32, int32, int32, int32, int32)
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
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8604 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn8604
func Fn8604(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8606 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8606
func Fn8606(*base.Module, int32, int32, int32)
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
//go:linkname Fn8717 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8717
func Fn8717(*base.Module, int32, int32)
//go:linkname Fn8791 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8791
func Fn8791(*base.Module, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8794 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8794
func Fn8794(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8795 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8795
func Fn8795(*base.Module, int32, int32)
//go:linkname Fn8807 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8807
func Fn8807(*base.Module, int32, int32) int32
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn8811 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8811
func Fn8811(*base.Module) int32
//go:linkname Fn8828 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn8828
func Fn8828(*base.Module, int32, int32)
//go:linkname Fn8889 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn8889
func Fn8889(*base.Module, int32, int32, int32)
//go:linkname Fn8914 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn8914
func Fn8914(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8949 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn8949
func Fn8949(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8964 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8964
func Fn8964(*base.Module, int32)
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8984
func Fn8984(*base.Module, int32) int32
//go:linkname Fn8987 github.com/rin2yh/fastapi-go/internal/guest/p7.Fn8987
func Fn8987(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8989 github.com/rin2yh/fastapi-go/internal/guest/p8.Fn8989
func Fn8989(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8995 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8995
func Fn8995(*base.Module, int32, int32)
//go:linkname Fn9016 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9016
func Fn9016(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9045 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9045
func Fn9045(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9138 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9138
func Fn9138(*base.Module, int32, int32, int32)
//go:linkname Fn9145 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9145
func Fn9145(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9350 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9350
func Fn9350(*base.Module, int32)
//go:linkname Fn9351 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9351
func Fn9351(*base.Module, int32)
//go:linkname Fn9369 github.com/rin2yh/fastapi-go/internal/guest/p29.Fn9369
func Fn9369(*base.Module, int32, int32, int32)
//go:linkname Fn9370 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn9370
func Fn9370(*base.Module, int32, int32) int32
//go:linkname Fn9373 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9373
func Fn9373(*base.Module, int32, int32)
//go:linkname Fn9402 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn9402
func Fn9402(*base.Module, int32, int32)
//go:linkname Fn9420 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9420
func Fn9420(*base.Module, int32, int32)
//go:linkname Fn9426 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9426
func Fn9426(*base.Module, int32, int32, int32)
//go:linkname Fn9427 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9427
func Fn9427(*base.Module, int32, int32)
//go:linkname Fn9625 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn9625
func Fn9625(*base.Module, int32, int32, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9637 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9638
func Fn9638(*base.Module, int32)
//go:linkname Fn9639 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9639
func Fn9639(*base.Module, int32)
//go:linkname Fn9640 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9640
func Fn9640(*base.Module, int32)
//go:linkname Fn9641 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn9641
func Fn9641(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9659 github.com/rin2yh/fastapi-go/internal/guest/p22.Fn9659
func Fn9659(*base.Module, int32, int32)
//go:linkname Fn9745 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9745
func Fn9745(*base.Module, int32)
//go:linkname Fn9797 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9797
func Fn9797(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9798 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9798
func Fn9798(*base.Module, int32, int32)
//go:linkname Fn10099 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10099
func Fn10099(*base.Module, int32, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10236 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn10236
func Fn10236(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10352 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn10352
func Fn10352(*base.Module, int32, int32) int32
//go:linkname Fn10362 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn10362
func Fn10362(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10363 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn10363
func Fn10363(*base.Module, int32, int32)
//go:linkname Fn10392 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn10392
func Fn10392(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10393 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10393
func Fn10393(*base.Module, int32, int32)
//go:linkname Fn10434 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn10434
func Fn10434(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10453 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10453
func Fn10453(*base.Module, int32, int32, int32)
//go:linkname Fn10484 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn10484
func Fn10484(*base.Module, int32, int32)
//go:linkname Fn10600 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn10600
func Fn10600(*base.Module, int32, int32, int32)
//go:linkname Fn10716 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn10716
func Fn10716(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10717 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn10717
func Fn10717(*base.Module, int32, int32, int32)
//go:linkname Fn10739 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn10739
func Fn10739(*base.Module, int32, int32)
//go:linkname Fn11021 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11021
func Fn11021(*base.Module, int32)
//go:linkname Fn11037 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11037
func Fn11037(*base.Module, int32)
//go:linkname Fn11100 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn11100
func Fn11100(*base.Module, int32, int32)
//go:linkname Fn11102 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn11102
func Fn11102(*base.Module, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11261 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn11261
func Fn11261(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11269 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn11269
func Fn11269(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11272 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn11272
func Fn11272(*base.Module, int32, int32, int32)
//go:linkname Fn11348 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn11348
func Fn11348(*base.Module, int32)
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
//go:linkname Fn11701 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn11701
func Fn11701(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11702 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn11702
func Fn11702(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11705 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn11705
func Fn11705(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12544 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12544
func Fn12544(*base.Module, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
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
