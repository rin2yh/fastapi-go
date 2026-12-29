//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn67 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn67
func Fn67(*base.Module, int32, int32, int32) int32
//go:linkname Fn68 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn96 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn96
func Fn96(*base.Module, int32, int32) int32
//go:linkname Fn192 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn297 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn297
func Fn297(*base.Module, int32) int32
//go:linkname Fn303 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn303
func Fn303(*base.Module, int32) int32
//go:linkname Fn345 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn345
func Fn345(*base.Module, int32) int32
//go:linkname Fn346 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn346
func Fn346(*base.Module, int32) int32
//go:linkname Fn347 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn347
func Fn347(*base.Module, int32) int32
//go:linkname Fn485 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn485
func Fn485(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn490 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn490
func Fn490(*base.Module, int32)
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn558 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn558
func Fn558(*base.Module, int32) int32
//go:linkname Fn574 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn574
func Fn574(*base.Module, int32, int32) int32
//go:linkname Fn586 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1569 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1569
func Fn1569(*base.Module, int32, int32, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1664 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1899 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn1899
func Fn1899(*base.Module, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2171 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2176 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2176
func Fn2176(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2442 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2470 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2574 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2717 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn2717
func Fn2717(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3043 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn3043
func Fn3043(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3054 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3056 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3076 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn3076
func Fn3076(*base.Module, int32) int32
//go:linkname Fn3082 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3082
func Fn3082(*base.Module, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3163 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3163
func Fn3163(*base.Module, int32, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3603 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3603
func Fn3603(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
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
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4141 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4141
func Fn4141(*base.Module, int32) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4222 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4225 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4225
func Fn4225(*base.Module, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4353 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn4353
func Fn4353(*base.Module, int32) int32
//go:linkname Fn4396 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4595 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4805 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4821 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4821
func Fn4821(*base.Module, int32)
//go:linkname Fn4901 github.com/rin2yh/fastapi-go/internal/guest/p16.Fn4901
func Fn4901(*base.Module, int32, int32, int32) int32
//go:linkname Fn5015 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5015
func Fn5015(*base.Module, int32, int32)
//go:linkname Fn5016 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn5016
func Fn5016(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5038 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn5038
func Fn5038(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6953 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6954 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6954
func Fn6954(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6955 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn6955
func Fn6955(*base.Module, int32, int32) int32
//go:linkname Fn7437 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn7437
func Fn7437(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7466 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn7466
func Fn7466(*base.Module, int32) int32
//go:linkname Fn7467 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn7467
func Fn7467(*base.Module, int32, int32) int32
//go:linkname Fn8095 github.com/rin2yh/fastapi-go/internal/guest/p26.Fn8095
func Fn8095(*base.Module, int32, int32) int32
//go:linkname Fn8097 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8097
func Fn8097(*base.Module, int32) int32
//go:linkname Fn8540 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8540
func Fn8540(*base.Module, int32)
//go:linkname Fn8543 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8543
func Fn8543(*base.Module, int32)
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
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8595
func Fn8595(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8596
func Fn8596(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8598 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8598
func Fn8598(*base.Module, int32, int32, int32)
//go:linkname Fn8608 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8608
func Fn8608(*base.Module, int32, int32, int32)
//go:linkname Fn8612 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8612
func Fn8612(*base.Module, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8687
func Fn8687(*base.Module, int32, int32)
//go:linkname Fn8741 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8741
func Fn8741(*base.Module, int32, int32, int32)
//go:linkname Fn8796 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8796
func Fn8796(*base.Module, int32, int32)
//go:linkname Fn8812 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8812
func Fn8812(*base.Module, int32, int32, int32) int32
//go:linkname Fn8815 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8815
func Fn8815(*base.Module) int32
//go:linkname Fn8825 github.com/rin2yh/fastapi-go/internal/guest/p2.Fn8825
func Fn8825(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8857 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8857
func Fn8857(*base.Module, int32, int32)
//go:linkname Fn8893 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn8893
func Fn8893(*base.Module, int32, int32, int32)
//go:linkname Fn8918 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn8918
func Fn8918(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8968 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8968
func Fn8968(*base.Module, int32)
//go:linkname Fn8982 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8982
func Fn8982(*base.Module, int32, int32, int32) int32
//go:linkname Fn8985 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8985
func Fn8985(*base.Module, int32)
//go:linkname Fn8988 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8988
func Fn8988(*base.Module, int32) int32
//go:linkname Fn8994 github.com/rin2yh/fastapi-go/internal/guest/p10.Fn8994
func Fn8994(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8995 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn8995
func Fn8995(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8999 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8999
func Fn8999(*base.Module, int32, int32)
//go:linkname Fn9075 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9075
func Fn9075(*base.Module, int32, int32, int32)
//go:linkname Fn9081 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9081
func Fn9081(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9103 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9103
func Fn9103(*base.Module, int32, int32, int32)
//go:linkname Fn9109 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9109
func Fn9109(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9142
func Fn9142(*base.Module, int32, int32, int32)
//go:linkname Fn9149 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9149
func Fn9149(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9431 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9431
func Fn9431(*base.Module, int32, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9634
func Fn9634(*base.Module, int32)
//go:linkname Fn9703 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9703
func Fn9703(*base.Module, int32, int32)
//go:linkname Fn9749 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9749
func Fn9749(*base.Module, int32)
//go:linkname Fn9801 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9801
func Fn9801(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9802 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9802
func Fn9802(*base.Module, int32, int32)
//go:linkname Fn10198 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10198
func Fn10198(*base.Module, int32, int32, int32)
//go:linkname Fn10200 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10200
func Fn10200(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10369 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn10369
func Fn10369(*base.Module, int32, int32, int32)
//go:linkname Fn10393 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn10393
func Fn10393(*base.Module, int32, int32)
//go:linkname Fn10394 github.com/rin2yh/fastapi-go/internal/guest/p25.Fn10394
func Fn10394(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10395 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn10395
func Fn10395(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10461 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn10461
func Fn10461(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10462 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10462
func Fn10462(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10471 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10471
func Fn10471(*base.Module, int32, int32, int32)
//go:linkname Fn10472 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn10472
func Fn10472(*base.Module, int32, int32) int32
//go:linkname Fn10473 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10473
func Fn10473(*base.Module, int32, int32, int32)
//go:linkname Fn10732 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn10732
func Fn10732(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10903 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10903
func Fn10903(*base.Module, int32, int32, int32)
//go:linkname Fn11107 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn11107
func Fn11107(*base.Module, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11157 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11157
func Fn11157(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11272 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn11272
func Fn11272(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11339 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11339
func Fn11339(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11390 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn11390
func Fn11390(*base.Module, int32) int32
//go:linkname Fn11391 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11391
func Fn11391(*base.Module, int32)
//go:linkname Fn11404 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn11404
func Fn11404(*base.Module, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn11405
func Fn11405(*base.Module, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11419 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn11419
func Fn11419(*base.Module, int32, int32)
//go:linkname Fn11437 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11437
func Fn11437(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11451 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn11451
func Fn11451(*base.Module, int32, int32, int32)
//go:linkname Fn11452 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn11452
func Fn11452(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12315 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12315
func Fn12315(*base.Module, int32)
//go:linkname Fn12324 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12460 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12460
func Fn12460(*base.Module)
//go:linkname Fn12621 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12621
func Fn12621(*base.Module)
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12692 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12717 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12717
func Fn12717(*base.Module, int32, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
