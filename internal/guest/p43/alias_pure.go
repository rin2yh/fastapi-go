//go:build !arm64 && !amd64

package p43

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn584 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn584
func Fn584(*base.Module, int32, int32) int32
//go:linkname Fn585 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn585
func Fn585(*base.Module, int32, int32, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn742 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn742
func Fn742(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn745 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn745
func Fn745(*base.Module, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn866 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn866
func Fn866(*base.Module, int32, int32, int32) int32
//go:linkname Fn1119 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1119
func Fn1119(*base.Module, int32, int32) int32
//go:linkname Fn1123 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1123
func Fn1123(*base.Module, int32, int32) int32
//go:linkname Fn1126 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn1126
func Fn1126(*base.Module, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1912 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn1912
func Fn1912(*base.Module, int32) int32
//go:linkname Fn2104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2104
func Fn2104(*base.Module, int32) int32
//go:linkname Fn2105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2357 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2357
func Fn2357(*base.Module, int32) int32
//go:linkname Fn2360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2360
func Fn2360(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2566 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2566
func Fn2566(*base.Module, int32) int32
//go:linkname Fn2607 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2607
func Fn2607(*base.Module, int32) int32
//go:linkname Fn2618 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2618
func Fn2618(*base.Module, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2641 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn2641
func Fn2641(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2677 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2677
func Fn2677(*base.Module, int32) int32
//go:linkname Fn2995 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn3035 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3035
func Fn3035(*base.Module) int32
//go:linkname Fn3039 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn3039
func Fn3039(*base.Module, int32) int32
//go:linkname Fn3040 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3040
func Fn3040(*base.Module, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3086 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3086
func Fn3086(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3100 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3100
func Fn3100(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3108 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn3108
func Fn3108(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3542 github.com/rin2yh/fastapi-go/internal/guest/p13.Fn3542
func Fn3542(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3545 github.com/rin2yh/fastapi-go/internal/guest/p6.Fn3545
func Fn3545(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3722
func Fn3722(*base.Module, int32, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4148 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4148
func Fn4148(*base.Module, int32, int32, int32) int32
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4603 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4603
func Fn4603(*base.Module, int32, int32, int32) int32
//go:linkname Fn4653 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4653
func Fn4653(*base.Module, int32, int32, int32) int32
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4698
func Fn4698(*base.Module, int32, int32) int32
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
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8242 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8242
func Fn8242(*base.Module, int32, int32, int32) int32
//go:linkname Fn8246 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8246
func Fn8246(*base.Module, int32, int32, int32)
//go:linkname Fn8250 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn8250
func Fn8250(*base.Module, int32) int32
//go:linkname Fn8251 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn8251
func Fn8251(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8256 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8256
func Fn8256(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8331 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8331
func Fn8331(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8333 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn8333
func Fn8333(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8337 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8337
func Fn8337(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn8611 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8611
func Fn8611(*base.Module, int32)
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
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn8684 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn8684
func Fn8684(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8689 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn8689
func Fn8689(*base.Module, int32, int32)
//go:linkname Fn8696 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8696
func Fn8696(*base.Module, int32)
//go:linkname Fn8790 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8790
func Fn8790(*base.Module, int32)
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8819 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8819
func Fn8819(*base.Module, int32)
//go:linkname Fn8841 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn8841
func Fn8841(*base.Module, int32, int32)
//go:linkname Fn8842 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8842
func Fn8842(*base.Module, int32, int32) int32
//go:linkname Fn8843 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn8843
func Fn8843(*base.Module, int32, int32) int32
//go:linkname Fn8845 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8845
func Fn8845(*base.Module, int32, int32)
//go:linkname Fn8846 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8846
func Fn8846(*base.Module, int32, int32)
//go:linkname Fn8847 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn8847
func Fn8847(*base.Module, int32, int32)
//go:linkname Fn8935 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn8935
func Fn8935(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8984
func Fn8984(*base.Module, int32) int32
//go:linkname Fn9138 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9138
func Fn9138(*base.Module, int32, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9179 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9179
func Fn9179(*base.Module, int32, int32, int32)
//go:linkname Fn9344 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9344
func Fn9344(*base.Module, int32, int32, int32)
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
//go:linkname Fn9652 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9652
func Fn9652(*base.Module, int32, int32)
//go:linkname Fn9699 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9699
func Fn9699(*base.Module, int32, int32)
//go:linkname Fn9715 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9715
func Fn9715(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10142 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10142
func Fn10142(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10146 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn10146
func Fn10146(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10160 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn10160
func Fn10160(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10161 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10161
func Fn10161(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10176 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10176
func Fn10176(*base.Module, int32) int32
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10242 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10242
func Fn10242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10423 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn10423
func Fn10423(*base.Module, int32, int32, int32)
//go:linkname Fn10424 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn10424
func Fn10424(*base.Module, int32, int32)
//go:linkname Fn10426 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn10426
func Fn10426(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10429 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10429
func Fn10429(*base.Module, int32, int32, int32)
//go:linkname Fn10430 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn10430
func Fn10430(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10436 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn10436
func Fn10436(*base.Module, int32, int32)
//go:linkname Fn10552 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10552
func Fn10552(*base.Module, int32, int32)
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn10585 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10585
func Fn10585(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10592 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10592
func Fn10592(*base.Module, int32, int32, int32)
//go:linkname Fn10593 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn10593
func Fn10593(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10596 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn10596
func Fn10596(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10904 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn10904
func Fn10904(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10905 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn10905
func Fn10905(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11023 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn11023
func Fn11023(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11154 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11154
func Fn11154(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11167 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11167
func Fn11167(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn11407 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11407
func Fn11407(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn12273 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12273
func Fn12273(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12274 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn12274
func Fn12274(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12278 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12278
func Fn12278(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12281 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn12281
func Fn12281(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12290 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn12290
func Fn12290(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12293 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn12293
func Fn12293(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12476 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12476
func Fn12476(*base.Module, int32) int32
//go:linkname Fn12477 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12477
func Fn12477(*base.Module, int32, int32) int32
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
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
//go:linkname Fn12737 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn12737
func Fn12737(*base.Module, int32, int64, int64, int64, int64, int32)
