//go:build !arm64 && !amd64

package p8

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn516 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn516
func Fn516(*base.Module, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn573 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn573
func Fn573(*base.Module, int32, int32) int32
//go:linkname Fn583 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn583
func Fn583(*base.Module, int32) int32
//go:linkname Fn584 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn584
func Fn584(*base.Module, int32, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn766 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn766
func Fn766(*base.Module, int32) int32
//go:linkname Fn778 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn778
func Fn778(*base.Module, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn848 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn848
func Fn848(*base.Module, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn972 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn972
func Fn972(*base.Module, int32) float64
//go:linkname Fn974 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn974
func Fn974(*base.Module, int32) float64
//go:linkname Fn1103 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1103
func Fn1103(*base.Module, int32, int32)
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1144 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn1144
func Fn1144(*base.Module, int32, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1574 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1574
func Fn1574(*base.Module, int32, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1663 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1666 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1666
func Fn1666(*base.Module, int32) int32
//go:linkname Fn1775 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1775
func Fn1775(*base.Module) int32
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn1812 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn1812
func Fn1812(*base.Module, int32, int32, int32) int32
//go:linkname Fn1854 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1854
func Fn1854(*base.Module, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2573 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2573
func Fn2573(*base.Module, int32, int32) int32
//go:linkname Fn2574 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3087 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn3087
func Fn3087(*base.Module, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3162 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3162
func Fn3162(*base.Module, int32, int32, int32) int32
//go:linkname Fn3171 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3171
func Fn3171(*base.Module, int32, int32) int32
//go:linkname Fn3189 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn3189
func Fn3189(*base.Module, int32, int32, int32) int32
//go:linkname Fn3415 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3722
func Fn3722(*base.Module, int32, int32) int32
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
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4646 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4646
func Fn4646(*base.Module, int32, int32) int32
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4662 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4662
func Fn4662(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4997 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn4997
func Fn4997(*base.Module, int32, int32) int32
//go:linkname Fn5196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn5196
func Fn5196(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn5648 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn5648
func Fn5648(*base.Module, int32, int32, int32) int32
//go:linkname Fn5651 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn5651
func Fn5651(*base.Module, int32, int32) int32
//go:linkname Fn5665 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn5665
func Fn5665(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5666 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn5666
func Fn5666(*base.Module, int32, int32) int32
//go:linkname Fn5671 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5671
func Fn5671(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5672 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn5672
func Fn5672(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5674 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn5674
func Fn5674(*base.Module, int32, int32, int32) int32
//go:linkname Fn5676 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn5676
func Fn5676(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn8611 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8611
func Fn8611(*base.Module, int32)
//go:linkname Fn8627 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8627
func Fn8627(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn8686 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn8686
func Fn8686(*base.Module, int32, int32, int32) int32
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn8687
func Fn8687(*base.Module, int32, int32) int32
//go:linkname Fn8688 github.com/rin2yh/fastapi-go/internal/guest/p15.Fn8688
func Fn8688(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8703 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8703
func Fn8703(*base.Module, int32)
//go:linkname Fn8706 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8706
func Fn8706(*base.Module, int32) int32
//go:linkname Fn8707 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8707
func Fn8707(*base.Module, int32) int32
//go:linkname Fn8708 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8708
func Fn8708(*base.Module, int32) int32
//go:linkname Fn8712 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn8712
func Fn8712(*base.Module, int32, int32, int32) int32
//go:linkname Fn8714 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8714
func Fn8714(*base.Module, int32, int32)
//go:linkname Fn8716 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8716
func Fn8716(*base.Module, int32)
//go:linkname Fn8735 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8735
func Fn8735(*base.Module, int32)
//go:linkname Fn8753 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8753
func Fn8753(*base.Module, int32, int32)
//go:linkname Fn8760 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8760
func Fn8760(*base.Module, int32, int32)
//go:linkname Fn8785 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8785
func Fn8785(*base.Module, int32, int32, int32)
//go:linkname Fn8790 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8790
func Fn8790(*base.Module, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8795 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8795
func Fn8795(*base.Module, int32, int32)
//go:linkname Fn8807 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8807
func Fn8807(*base.Module, int32, int32) int32
//go:linkname Fn8819 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8819
func Fn8819(*base.Module, int32)
//go:linkname Fn8820 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn8820
func Fn8820(*base.Module, int32, int32)
//go:linkname Fn8821 github.com/rin2yh/fastapi-go/internal/guest/p2.Fn8821
func Fn8821(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8858 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8858
func Fn8858(*base.Module, int32)
//go:linkname Fn8889 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn8889
func Fn8889(*base.Module, int32, int32, int32)
//go:linkname Fn8895 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8895
func Fn8895(*base.Module, int32, int32)
//go:linkname Fn8898 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8898
func Fn8898(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8899 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8899
func Fn8899(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8900 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn8900
func Fn8900(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8904 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn8904
func Fn8904(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8907 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8907
func Fn8907(*base.Module, int32)
//go:linkname Fn8909 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8909
func Fn8909(*base.Module, int32, int32)
//go:linkname Fn8914 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn8914
func Fn8914(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8917 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8917
func Fn8917(*base.Module, int32, int32)
//go:linkname Fn8919 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8919
func Fn8919(*base.Module, int32)
//go:linkname Fn8922 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn8922
func Fn8922(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8923 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8923
func Fn8923(*base.Module, int32, int32) int32
//go:linkname Fn8924 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8924
func Fn8924(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8925 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8925
func Fn8925(*base.Module, int32) int32
//go:linkname Fn8927 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8927
func Fn8927(*base.Module, int32)
//go:linkname Fn8928 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8928
func Fn8928(*base.Module, int32, int32, int32)
//go:linkname Fn8929 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn8929
func Fn8929(*base.Module, int32)
//go:linkname Fn8930 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8930
func Fn8930(*base.Module, int32)
//go:linkname Fn8931 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8931
func Fn8931(*base.Module, int32, int32, int32)
//go:linkname Fn8935 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn8935
func Fn8935(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8936 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8936
func Fn8936(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8937 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn8937
func Fn8937(*base.Module, int32, int32)
//go:linkname Fn8938 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8938
func Fn8938(*base.Module, int32, int32)
//go:linkname Fn8939 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8939
func Fn8939(*base.Module, int32, int32) int32
//go:linkname Fn8940 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8940
func Fn8940(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8942 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8942
func Fn8942(*base.Module, int32, int32, int32) int32
//go:linkname Fn8943 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn8943
func Fn8943(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8947 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8947
func Fn8947(*base.Module, int32)
//go:linkname Fn8949 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn8949
func Fn8949(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8952 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8952
func Fn8952(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8955 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn8955
func Fn8955(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8956 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8956
func Fn8956(*base.Module, int32, int32)
//go:linkname Fn8957 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn8957
func Fn8957(*base.Module, int32, int32)
//go:linkname Fn8958 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8958
func Fn8958(*base.Module, int32, int32, int32)
//go:linkname Fn8963 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8963
func Fn8963(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8975 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8975
func Fn8975(*base.Module, int32, int32, int32)
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8984
func Fn8984(*base.Module, int32) int32
//go:linkname Fn8992 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8992
func Fn8992(*base.Module, int32, int32)
//go:linkname Fn8995 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8995
func Fn8995(*base.Module, int32, int32)
//go:linkname Fn9002 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9002
func Fn9002(*base.Module, int32)
//go:linkname Fn9006 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9006
func Fn9006(*base.Module, int32)
//go:linkname Fn9026 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn9026
func Fn9026(*base.Module, int32, int32, int64)
//go:linkname Fn9028 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9028
func Fn9028(*base.Module, int32)
//go:linkname Fn9036 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn9036
func Fn9036(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9040 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9040
func Fn9040(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9042 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9042
func Fn9042(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9044 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9044
func Fn9044(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9045 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9045
func Fn9045(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9047 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9047
func Fn9047(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9048 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9048
func Fn9048(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9049 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9049
func Fn9049(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9050 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9050
func Fn9050(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9051 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9051
func Fn9051(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9053 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn9053
func Fn9053(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9056 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn9056
func Fn9056(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9128 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn9128
func Fn9128(*base.Module, int32, int32) int32
//go:linkname Fn9129 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn9129
func Fn9129(*base.Module, int32, int32, int32)
//go:linkname Fn9130 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9130
func Fn9130(*base.Module, int32, int32)
//go:linkname Fn9137 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn9137
func Fn9137(*base.Module, int32)
//go:linkname Fn9138 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9138
func Fn9138(*base.Module, int32, int32, int32)
//go:linkname Fn9141 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn9141
func Fn9141(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9142
func Fn9142(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9144 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9144
func Fn9144(*base.Module, int32, int32)
//go:linkname Fn9149 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9149
func Fn9149(*base.Module, int32, int32) int32
//go:linkname Fn9598 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn9598
func Fn9598(*base.Module, int32, int32, float64)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11407 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11407
func Fn11407(*base.Module, int32)
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12662 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12662
func Fn12662(*base.Module, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12721 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12721
func Fn12721(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12724 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12724
func Fn12724(*base.Module, int32)
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12725
func Fn12725(*base.Module, int32)
