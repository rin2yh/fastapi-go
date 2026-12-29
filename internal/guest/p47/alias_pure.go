//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn742 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn742
func Fn742(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn764 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn764
func Fn764(*base.Module, int32, int32) int32
//go:linkname Fn777 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn777
func Fn777(*base.Module, int32, int32)
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn849
func Fn849(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn860
func Fn860(*base.Module, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn866 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn866
func Fn866(*base.Module, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn873
func Fn873(*base.Module, int32, int32, int32) int32
//go:linkname Fn1101 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1101
func Fn1101(*base.Module, int32, int32)
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1653
func Fn1653(*base.Module, int32) int32
//go:linkname Fn1668 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1668
func Fn1668(*base.Module, int64) int32
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2153 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2179 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn2179
func Fn2179(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2180 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2180
func Fn2180(*base.Module, int32, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2460 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2469 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2566 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2566
func Fn2566(*base.Module, int32) int32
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
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3114
func Fn3114(*base.Module, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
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
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
//go:linkname Fn4132 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4132
func Fn4132(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4224 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4224
func Fn4224(*base.Module, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4610 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn4734
func Fn4734(*base.Module, int32) int32
//go:linkname Fn4737 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4737
func Fn4737(*base.Module, int32, int32, int32)
//go:linkname Fn4869 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4869
func Fn4869(*base.Module, int64) int64
//go:linkname Fn5114 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5114
func Fn5114(*base.Module) int32
//go:linkname Fn5122 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5122
func Fn5122(*base.Module, int32, int64, int32) int32
//go:linkname Fn5124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5124
func Fn5124(*base.Module, int32, int32) int32
//go:linkname Fn5921 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn5921
func Fn5921(*base.Module, int32, int32) int32
//go:linkname Fn5922 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn5922
func Fn5922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6922 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn6922
func Fn6922(*base.Module) int32
//go:linkname Fn7259 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn7259
func Fn7259(*base.Module, int32, int32) int64
//go:linkname Fn7385 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7385
func Fn7385(*base.Module, int32, int32, int32) int32
//go:linkname Fn7387 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn7387
func Fn7387(*base.Module, int32, int64, int32) int64
//go:linkname Fn7388 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7388
func Fn7388(*base.Module, int32, int32, int32) int32
//go:linkname Fn8539 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8539
func Fn8539(*base.Module, int32)
//go:linkname Fn8540 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8540
func Fn8540(*base.Module, int32)
//go:linkname Fn8542 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8542
func Fn8542(*base.Module, int32)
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
//go:linkname Fn8568 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8568
func Fn8568(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8574 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8574
func Fn8574(*base.Module, int32)
//go:linkname Fn8578 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8578
func Fn8578(*base.Module, int32)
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
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8597
func Fn8597(*base.Module, int32, int32, int32)
//go:linkname Fn8607 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8607
func Fn8607(*base.Module, int32, int32, int32)
//go:linkname Fn8611 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8611
func Fn8611(*base.Module, int32)
//go:linkname Fn8621 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8621
func Fn8621(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8628 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8628
func Fn8628(*base.Module)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8630
func Fn8630(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8637 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8637
func Fn8637(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8644 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8644
func Fn8644(*base.Module, int32, int32) int32
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn8686 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn8686
func Fn8686(*base.Module, int32, int32, int32) int32
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn8687
func Fn8687(*base.Module, int32, int32) int32
//go:linkname Fn8688 github.com/rin2yh/fastapi-go/internal/guest/p15.Fn8688
func Fn8688(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8689 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn8689
func Fn8689(*base.Module, int32, int32)
//go:linkname Fn8696 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8696
func Fn8696(*base.Module, int32)
//go:linkname Fn8790 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8790
func Fn8790(*base.Module, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8803 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn8803
func Fn8803(*base.Module, int32, int32)
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn8821 github.com/rin2yh/fastapi-go/internal/guest/p2.Fn8821
func Fn8821(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8831 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn8831
func Fn8831(*base.Module, int32, int32, int32)
//go:linkname Fn8847 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn8847
func Fn8847(*base.Module, int32, int32)
//go:linkname Fn8853 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8853
func Fn8853(*base.Module, int32, int32)
//go:linkname Fn8937 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn8937
func Fn8937(*base.Module, int32, int32)
//go:linkname Fn8978 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8978
func Fn8978(*base.Module, int32, int32, int32) int32
//go:linkname Fn8981 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8981
func Fn8981(*base.Module, int32)
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8984
func Fn8984(*base.Module, int32) int32
//go:linkname Fn9138 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9138
func Fn9138(*base.Module, int32, int32, int32)
//go:linkname Fn9150 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9150
func Fn9150(*base.Module, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9184 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn9184
func Fn9184(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9185 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn9185
func Fn9185(*base.Module, int32, int32)
//go:linkname Fn9342 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn9342
func Fn9342(*base.Module, int32, int32, int32)
//go:linkname Fn9350 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9350
func Fn9350(*base.Module, int32)
//go:linkname Fn9351 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9351
func Fn9351(*base.Module, int32)
//go:linkname Fn9366 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9366
func Fn9366(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9427 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9427
func Fn9427(*base.Module, int32, int32)
//go:linkname Fn9461 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9461
func Fn9461(*base.Module, int32, int32, int32)
//go:linkname Fn9517 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn9517
func Fn9517(*base.Module, int32, int32)
//go:linkname Fn9518 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9518
func Fn9518(*base.Module, int32, int32, int32)
//go:linkname Fn9520 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn9520
func Fn9520(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9521 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn9521
func Fn9521(*base.Module, int32)
//go:linkname Fn9541 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9541
func Fn9541(*base.Module, int32, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9634
func Fn9634(*base.Module, int32, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9638
func Fn9638(*base.Module, int32)
//go:linkname Fn9652 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9652
func Fn9652(*base.Module, int32, int32)
//go:linkname Fn9659 github.com/rin2yh/fastapi-go/internal/guest/p22.Fn9659
func Fn9659(*base.Module, int32, int32)
//go:linkname Fn9699 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9699
func Fn9699(*base.Module, int32, int32)
//go:linkname Fn9715 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9715
func Fn9715(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9743 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9743
func Fn9743(*base.Module, int32)
//go:linkname Fn9745 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9745
func Fn9745(*base.Module, int32)
//go:linkname Fn9797 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9797
func Fn9797(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9798 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9798
func Fn9798(*base.Module, int32, int32)
//go:linkname Fn10121 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10121
func Fn10121(*base.Module, int32, int32)
//go:linkname Fn10123 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn10123
func Fn10123(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10141 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn10141
func Fn10141(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10193 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn10193
func Fn10193(*base.Module, int32, int32, int32)
//go:linkname Fn10194 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10194
func Fn10194(*base.Module, int32, int32, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10242 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10242
func Fn10242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10253 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10253
func Fn10253(*base.Module, int32)
//go:linkname Fn10257 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn10257
func Fn10257(*base.Module, int32) int32
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10333 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn10333
func Fn10333(*base.Module, int32)
//go:linkname Fn10336 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10336
func Fn10336(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10350 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn10350
func Fn10350(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10351 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn10351
func Fn10351(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10363 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn10363
func Fn10363(*base.Module, int32, int32)
//go:linkname Fn10393 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10393
func Fn10393(*base.Module, int32, int32)
//go:linkname Fn10410 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10410
func Fn10410(*base.Module, int32, int32, int32)
//go:linkname Fn10436 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn10436
func Fn10436(*base.Module, int32, int32)
//go:linkname Fn10456 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10456
func Fn10456(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10457 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn10457
func Fn10457(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10458 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10458
func Fn10458(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10552 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10552
func Fn10552(*base.Module, int32, int32)
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn10626 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn10626
func Fn10626(*base.Module, int32, int32, int32)
//go:linkname Fn10743 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10743
func Fn10743(*base.Module, int32, int32)
//go:linkname Fn10744 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10744
func Fn10744(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10745 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn10745
func Fn10745(*base.Module, int32, int32, int32)
//go:linkname Fn10746 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10746
func Fn10746(*base.Module, int32, int32)
//go:linkname Fn11091 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn11091
func Fn11091(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11118 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11118
func Fn11118(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11154 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11154
func Fn11154(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11245 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn11245
func Fn11245(*base.Module, int32, int32, int32)
//go:linkname Fn11272 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn11272
func Fn11272(*base.Module, int32, int32, int32)
//go:linkname Fn11296 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn11296
func Fn11296(*base.Module, int32)
//go:linkname Fn11338 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11338
func Fn11338(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11345 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11345
func Fn11345(*base.Module, int32)
//go:linkname Fn11346 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn11346
func Fn11346(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11411
func Fn11411(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11436 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11436
func Fn11436(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11451 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn11451
func Fn11451(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11534 github.com/rin2yh/fastapi-go/internal/guest/p46.Fn11534
func Fn11534(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11537 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn11537
func Fn11537(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11598 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn11598
func Fn11598(*base.Module, int32)
//go:linkname Fn12062 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12062
func Fn12062(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12084 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn12084
func Fn12084(*base.Module, int32)
//go:linkname Fn12476 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12476
func Fn12476(*base.Module, int32) int32
//go:linkname Fn12477 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12477
func Fn12477(*base.Module, int32, int32) int32
//go:linkname Fn12487 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12487
func Fn12487(*base.Module) int32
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
//go:linkname Fn12727 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
//go:linkname Fn12737 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn12737
func Fn12737(*base.Module, int32, int64, int64, int64, int64, int32)
