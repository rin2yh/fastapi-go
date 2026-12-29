//go:build !arm64 && !amd64

package p1

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn507
func Fn507(*base.Module, int32, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn509
func Fn509(*base.Module, int32, int32, int32) int32
//go:linkname Fn511 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn511
func Fn511(*base.Module, int32, int32) int32
//go:linkname Fn520 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn520
func Fn520(*base.Module, int32, int32) int32
//go:linkname Fn554 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn554
func Fn554(*base.Module, int32) int32
//go:linkname Fn556 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn556
func Fn556(*base.Module, int32) int32
//go:linkname Fn569 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn569
func Fn569(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn576 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn576
func Fn576(*base.Module, int32, int32) int32
//go:linkname Fn585 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn585
func Fn585(*base.Module, int32, int32, int32) int32
//go:linkname Fn587 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn587
func Fn587(*base.Module, int32, int32) int32
//go:linkname Fn598 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn598
func Fn598(*base.Module, int32, int32, int32)
//go:linkname Fn858 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn858
func Fn858(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn925 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn925
func Fn925(*base.Module, int32, int32) int32
//go:linkname Fn1097 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1097
func Fn1097(*base.Module, int32) int32
//go:linkname Fn1098 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1098
func Fn1098(*base.Module, int32, int32) int32
//go:linkname Fn1103 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1103
func Fn1103(*base.Module, int32, int32)
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1256 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn1256
func Fn1256(*base.Module, int32) int32
//go:linkname Fn1266 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1266
func Fn1266(*base.Module, int32, int32) int32
//go:linkname Fn1400 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1400
func Fn1400(*base.Module, int32) int32
//go:linkname Fn1442 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn1442
func Fn1442(*base.Module, int32, int32, int32) int32
//go:linkname Fn1445 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1445
func Fn1445(*base.Module, int32) int32
//go:linkname Fn1539 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn1539
func Fn1539(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1541 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn1541
func Fn1541(*base.Module, int32, int32, int32) int32
//go:linkname Fn1549 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1549
func Fn1549(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1568 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1568
func Fn1568(*base.Module, int32, int32, int32) int32
//go:linkname Fn1575 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn1575
func Fn1575(*base.Module, int32, int32) int32
//go:linkname Fn1598 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1598
func Fn1598(*base.Module, int32, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1788 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn1788
func Fn1788(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1790 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1790
func Fn1790(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1793 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1793
func Fn1793(*base.Module, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1801
func Fn1801(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1820 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1820
func Fn1820(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1824 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1824
func Fn1824(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1830 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1830
func Fn1830(*base.Module, int32, int32) int32
//go:linkname Fn1831 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1831
func Fn1831(*base.Module, int32, int32, int32) int32
//go:linkname Fn1909 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1909
func Fn1909(*base.Module, int32, int32) int32
//go:linkname Fn1910 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn1910
func Fn1910(*base.Module, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2170 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2172 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2172
func Fn2172(*base.Module, int32, int32) int32
//go:linkname Fn2178 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2178
func Fn2178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2199 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn2199
func Fn2199(*base.Module, int32)
//go:linkname Fn2356 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2356
func Fn2356(*base.Module, int32, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2374 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2374
func Fn2374(*base.Module, int32)
//go:linkname Fn2435 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn2435
func Fn2435(*base.Module, int32, int32, int32) int32
//go:linkname Fn2441 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2441
func Fn2441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2452 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn2452
func Fn2452(*base.Module, int32, int32) int32
//go:linkname Fn2523 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn2523
func Fn2523(*base.Module, int32, int32, int32) int32
//go:linkname Fn2527 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn2527
func Fn2527(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2574 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2630 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2630
func Fn2630(*base.Module, int32, int32) int32
//go:linkname Fn2667 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn2667
func Fn2667(*base.Module, int32, int32) int32
//go:linkname Fn2671 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2671
func Fn2671(*base.Module, int32, int32, int32) int32
//go:linkname Fn2729 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2729
func Fn2729(*base.Module, int32, int32) int32
//go:linkname Fn2730 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn2730
func Fn2730(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn3042
func Fn3042(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3075 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn3075
func Fn3075(*base.Module, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3114
func Fn3114(*base.Module, int32) int32
//go:linkname Fn3162 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3162
func Fn3162(*base.Module, int32, int32, int32) int32
//go:linkname Fn3175 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn3175
func Fn3175(*base.Module, int32, int32)
//go:linkname Fn3180 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn3180
func Fn3180(*base.Module, int32, int32, int32) int32
//go:linkname Fn3194 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3194
func Fn3194(*base.Module, int32)
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3723 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn3723
func Fn3723(*base.Module, int32, int32, int32) int32
//go:linkname Fn3724 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn3724
func Fn3724(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3726 github.com/rin2yh/fastapi-go/internal/guest/p37.Fn3726
func Fn3726(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3729 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn3729
func Fn3729(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3730 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn3730
func Fn3730(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3740 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn3740
func Fn3740(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3743 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn3743
func Fn3743(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3744 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3744
func Fn3744(*base.Module, int32, int32, int32, int32)
//go:linkname Fn3745 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn3745
func Fn3745(*base.Module, int32, int32, int32, int32)
//go:linkname Fn3746 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3746
func Fn3746(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3747 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn3747
func Fn3747(*base.Module, int32) int32
//go:linkname Fn3748 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn3748
func Fn3748(*base.Module, int32, int32) int32
//go:linkname Fn3749 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn3749
func Fn3749(*base.Module, int32, int32, int32) int32
//go:linkname Fn3750 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3750
func Fn3750(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3751 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn3751
func Fn3751(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3752 github.com/rin2yh/fastapi-go/internal/guest/p4.Fn3752
func Fn3752(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3755 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn3755
func Fn3755(*base.Module, int32, int32, int32) int32
//go:linkname Fn3757 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn3757
func Fn3757(*base.Module, int32, int32, int32) int32
//go:linkname Fn3758 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3758
func Fn3758(*base.Module, int32, int32, int32)
//go:linkname Fn3759 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn3759
func Fn3759(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3783 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3783
func Fn3783(*base.Module, int32, int32) int32
//go:linkname Fn3785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn3785
func Fn3785(*base.Module, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn4112 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4112
func Fn4112(*base.Module, int32, int32)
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
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
//go:linkname Fn4130 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4130
func Fn4130(*base.Module, int32)
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4187 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn4187
func Fn4187(*base.Module, int32)
//go:linkname Fn4214 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4214
func Fn4214(*base.Module, int32)
//go:linkname Fn4218 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4218
func Fn4218(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4276 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4276
func Fn4276(*base.Module, int32) int32
//go:linkname Fn4499 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn4499
func Fn4499(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4506 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn4506
func Fn4506(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4507 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn4507
func Fn4507(*base.Module, int32, int32, int32) int32
//go:linkname Fn4509 github.com/rin2yh/fastapi-go/internal/guest/p26.Fn4509
func Fn4509(*base.Module, int32, int32) int32
//go:linkname Fn4722 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4722
func Fn4722(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4763 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4763
func Fn4763(*base.Module, int32)
//go:linkname Fn4780 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4780
func Fn4780(*base.Module, int32)
//go:linkname Fn4798 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn4798
func Fn4798(*base.Module, int32)
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4821 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4821
func Fn4821(*base.Module, int32) int32
//go:linkname Fn4825 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn4825
func Fn4825(*base.Module, int32, int32)
//go:linkname Fn4828 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4828
func Fn4828(*base.Module) int32
//go:linkname Fn4906 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4906
func Fn4906(*base.Module, int32, int32, int32)
//go:linkname Fn4909 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn4909
func Fn4909(*base.Module, int32, int32, int32)
//go:linkname Fn4912 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn4912
func Fn4912(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4915 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn4915
func Fn4915(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6923
func Fn6923(*base.Module, int32) int32
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12660 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12660
func Fn12660(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
