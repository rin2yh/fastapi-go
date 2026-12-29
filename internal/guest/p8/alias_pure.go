//go:build !arm64 && !amd64

package p8

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn501 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn517 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn517
func Fn517(*base.Module, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn574 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn574
func Fn574(*base.Module, int32, int32) int32
//go:linkname Fn584 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn584
func Fn584(*base.Module, int32) int32
//go:linkname Fn585 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn585
func Fn585(*base.Module, int32, int32) int32
//go:linkname Fn597 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn767 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn767
func Fn767(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn780 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn780
func Fn780(*base.Module, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn860 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn973 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn973
func Fn973(*base.Module, int32) float64
//go:linkname Fn975 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn975
func Fn975(*base.Module, int32) float64
//go:linkname Fn1104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1104
func Fn1104(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1145 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1145
func Fn1145(*base.Module, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1558 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1575 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1575
func Fn1575(*base.Module, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1649 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1649
func Fn1649(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1664 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1667 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1667
func Fn1667(*base.Module, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn1813
func Fn1813(*base.Module, int32, int32, int32) int32
//go:linkname Fn1855 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1855
func Fn1855(*base.Module, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2153 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2574 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2575 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn2575
func Fn2575(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3088 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3088
func Fn3088(*base.Module, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3163 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3163
func Fn3163(*base.Module, int32, int32, int32) int32
//go:linkname Fn3172 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3172
func Fn3172(*base.Module, int32, int32) int32
//go:linkname Fn3190 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn3190
func Fn3190(*base.Module, int32, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3723 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3723
func Fn3723(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4111 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4111
func Fn4111(*base.Module, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4122 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4222 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4396 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4663 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4663
func Fn4663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4998 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn4998
func Fn4998(*base.Module, int32, int32) int32
//go:linkname Fn5197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn5197
func Fn5197(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn5649 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn5649
func Fn5649(*base.Module, int32, int32, int32) int32
//go:linkname Fn5652 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn5652
func Fn5652(*base.Module, int32, int32) int32
//go:linkname Fn5666 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn5666
func Fn5666(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5667 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn5667
func Fn5667(*base.Module, int32, int32) int32
//go:linkname Fn5672 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5672
func Fn5672(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5673 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn5673
func Fn5673(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5675 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn5675
func Fn5675(*base.Module, int32, int32, int32) int32
//go:linkname Fn5677 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn5677
func Fn5677(*base.Module, int32, int32, int32) int32
//go:linkname Fn8559 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8559
func Fn8559(*base.Module)
//go:linkname Fn8560 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8560
func Fn8560(*base.Module, int32)
//go:linkname Fn8561 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8561
func Fn8561(*base.Module, int32, int32)
//go:linkname Fn8562 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8562
func Fn8562(*base.Module, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8567 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8567
func Fn8567(*base.Module, int32, int32)
//go:linkname Fn8569 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8569
func Fn8569(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8596
func Fn8596(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8612 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8612
func Fn8612(*base.Module, int32)
//go:linkname Fn8628 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8628
func Fn8628(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8645 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8645
func Fn8645(*base.Module, int32, int32) int32
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8679 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8679
func Fn8679(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8687
func Fn8687(*base.Module, int32, int32)
//go:linkname Fn8691 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn8691
func Fn8691(*base.Module, int32, int32, int32) int32
//go:linkname Fn8692 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn8692
func Fn8692(*base.Module, int32, int32) int32
//go:linkname Fn8693 github.com/rin2yh/fastapi-go/internal/guest/p15.Fn8693
func Fn8693(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8708 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8708
func Fn8708(*base.Module, int32)
//go:linkname Fn8711 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8711
func Fn8711(*base.Module, int32) int32
//go:linkname Fn8712 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8712
func Fn8712(*base.Module, int32) int32
//go:linkname Fn8713 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8713
func Fn8713(*base.Module, int32) int32
//go:linkname Fn8717 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn8717
func Fn8717(*base.Module, int32, int32, int32) int32
//go:linkname Fn8719 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8719
func Fn8719(*base.Module, int32, int32)
//go:linkname Fn8721 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8721
func Fn8721(*base.Module, int32)
//go:linkname Fn8740 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8740
func Fn8740(*base.Module, int32)
//go:linkname Fn8758 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8758
func Fn8758(*base.Module, int32, int32)
//go:linkname Fn8765 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8765
func Fn8765(*base.Module, int32, int32)
//go:linkname Fn8790 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8790
func Fn8790(*base.Module, int32, int32, int32)
//go:linkname Fn8795 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8795
func Fn8795(*base.Module, int32)
//go:linkname Fn8799 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8799
func Fn8799(*base.Module, int32, int32)
//go:linkname Fn8811 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8811
func Fn8811(*base.Module, int32, int32) int32
//go:linkname Fn8823 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8823
func Fn8823(*base.Module, int32)
//go:linkname Fn8824 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn8824
func Fn8824(*base.Module, int32, int32)
//go:linkname Fn8825 github.com/rin2yh/fastapi-go/internal/guest/p2.Fn8825
func Fn8825(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8862 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8862
func Fn8862(*base.Module, int32)
//go:linkname Fn8893 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn8893
func Fn8893(*base.Module, int32, int32, int32)
//go:linkname Fn8899 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8899
func Fn8899(*base.Module, int32, int32)
//go:linkname Fn8902 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8902
func Fn8902(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8903 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8903
func Fn8903(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8904 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn8904
func Fn8904(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8908 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn8908
func Fn8908(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8911 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8911
func Fn8911(*base.Module, int32)
//go:linkname Fn8913 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8913
func Fn8913(*base.Module, int32, int32)
//go:linkname Fn8918 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn8918
func Fn8918(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8921 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8921
func Fn8921(*base.Module, int32, int32)
//go:linkname Fn8923 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8923
func Fn8923(*base.Module, int32)
//go:linkname Fn8926 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn8926
func Fn8926(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8927 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8927
func Fn8927(*base.Module, int32, int32) int32
//go:linkname Fn8928 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8928
func Fn8928(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8929 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8929
func Fn8929(*base.Module, int32) int32
//go:linkname Fn8931 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8931
func Fn8931(*base.Module, int32)
//go:linkname Fn8932 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8932
func Fn8932(*base.Module, int32, int32, int32)
//go:linkname Fn8933 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn8933
func Fn8933(*base.Module, int32)
//go:linkname Fn8934 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8934
func Fn8934(*base.Module, int32)
//go:linkname Fn8935 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8935
func Fn8935(*base.Module, int32, int32, int32)
//go:linkname Fn8939 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn8939
func Fn8939(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8940 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8940
func Fn8940(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8941 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn8941
func Fn8941(*base.Module, int32, int32)
//go:linkname Fn8942 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8942
func Fn8942(*base.Module, int32, int32)
//go:linkname Fn8943 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8943
func Fn8943(*base.Module, int32, int32) int32
//go:linkname Fn8944 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8944
func Fn8944(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8946 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8946
func Fn8946(*base.Module, int32, int32, int32) int32
//go:linkname Fn8947 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn8947
func Fn8947(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8951 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8951
func Fn8951(*base.Module, int32)
//go:linkname Fn8953 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn8953
func Fn8953(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8956 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8956
func Fn8956(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8959 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn8959
func Fn8959(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8960 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8960
func Fn8960(*base.Module, int32, int32)
//go:linkname Fn8961 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn8961
func Fn8961(*base.Module, int32, int32)
//go:linkname Fn8962 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8962
func Fn8962(*base.Module, int32, int32, int32)
//go:linkname Fn8967 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8967
func Fn8967(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8979 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8979
func Fn8979(*base.Module, int32, int32, int32)
//go:linkname Fn8988 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8988
func Fn8988(*base.Module, int32) int32
//go:linkname Fn8996 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8996
func Fn8996(*base.Module, int32, int32)
//go:linkname Fn8999 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8999
func Fn8999(*base.Module, int32, int32)
//go:linkname Fn9006 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9006
func Fn9006(*base.Module, int32)
//go:linkname Fn9010 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9010
func Fn9010(*base.Module, int32)
//go:linkname Fn9030 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn9030
func Fn9030(*base.Module, int32, int32, int64)
//go:linkname Fn9032 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9032
func Fn9032(*base.Module, int32)
//go:linkname Fn9040 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn9040
func Fn9040(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9044 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9044
func Fn9044(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9046 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9046
func Fn9046(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9048 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9048
func Fn9048(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9049 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9049
func Fn9049(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9051 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9051
func Fn9051(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9052 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9052
func Fn9052(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9053 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9053
func Fn9053(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9054 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9054
func Fn9054(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9055 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9055
func Fn9055(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9057 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn9057
func Fn9057(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9060 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn9060
func Fn9060(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9132 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn9132
func Fn9132(*base.Module, int32, int32) int32
//go:linkname Fn9133 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn9133
func Fn9133(*base.Module, int32, int32, int32)
//go:linkname Fn9134 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9134
func Fn9134(*base.Module, int32, int32)
//go:linkname Fn9141 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn9141
func Fn9141(*base.Module, int32)
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9142
func Fn9142(*base.Module, int32, int32, int32)
//go:linkname Fn9145 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn9145
func Fn9145(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9146 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9146
func Fn9146(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9148 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9148
func Fn9148(*base.Module, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9153
func Fn9153(*base.Module, int32, int32) int32
//go:linkname Fn9602 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn9602
func Fn9602(*base.Module, int32, int32, float64)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn12657 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12663 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12663
func Fn12663(*base.Module, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
