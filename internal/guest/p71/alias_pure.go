//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn91 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn91
func Fn91(*base.Module, int32, int32) int32
//go:linkname Fn141 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn141
func Fn141(*base.Module, int32, int32) int32
//go:linkname Fn440 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn440
func Fn440(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn559 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn559
func Fn559(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn640 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn640
func Fn640(*base.Module, int32, int32) int32
//go:linkname Fn643 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn643
func Fn643(*base.Module, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn867
func Fn867(*base.Module, int32, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn874
func Fn874(*base.Module, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1548 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn1548
func Fn1548(*base.Module, int32, int32, int32) int32
//go:linkname Fn1567 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1569 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1569
func Fn1569(*base.Module, int32, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn1574
func Fn1574(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1650 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1650
func Fn1650(*base.Module, int64) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1656 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1662 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1662
func Fn1662(*base.Module, int32) int32
//go:linkname Fn1669 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1671 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1671
func Fn1671(*base.Module, int32) int64
//go:linkname Fn1673 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1673
func Fn1673(*base.Module, int32, int32) int64
//go:linkname Fn1684 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1684
func Fn1684(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1696 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1696
func Fn1696(*base.Module, int32) float64
//go:linkname Fn1707 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1707
func Fn1707(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn1816 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn1816
func Fn1816(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1821 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1821
func Fn1821(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1831 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1831
func Fn1831(*base.Module, int32, int32) int32
//go:linkname Fn1839 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1839
func Fn1839(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1844 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1844
func Fn1844(*base.Module, int32, int32) int32
//go:linkname Fn1856 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn1856
func Fn1856(*base.Module, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2153 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2154 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2154
func Fn2154(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2159 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2216 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn2216
func Fn2216(*base.Module, int32)
//go:linkname Fn2247 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2247
func Fn2247(*base.Module) int32
//go:linkname Fn2358 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32) int32
//go:linkname Fn2359 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2359
func Fn2359(*base.Module, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2442 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2466 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn2466
func Fn2466(*base.Module, int32, int32) int32
//go:linkname Fn2608 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2619 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2619
func Fn2619(*base.Module, int32) int32
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2629 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2629
func Fn2629(*base.Module, int32, int32, int32) int32
//go:linkname Fn2642 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn2642
func Fn2642(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2678 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2678
func Fn2678(*base.Module, int32) int32
//go:linkname Fn2681 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn2681
func Fn2681(*base.Module, int32, int32)
//go:linkname Fn2994 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3003 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3003
func Fn3003(*base.Module, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3036 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3036
func Fn3036(*base.Module) int32
//go:linkname Fn3040 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn3040
func Fn3040(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3056 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3087 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3087
func Fn3087(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3099 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn3099
func Fn3099(*base.Module, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3115 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3115
func Fn3115(*base.Module, int32) int32
//go:linkname Fn3145 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn3145
func Fn3145(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3146 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn3146
func Fn3146(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3171 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn3171
func Fn3171(*base.Module, int32, int32, int32) int32
//go:linkname Fn3353 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn3353
func Fn3353(*base.Module, int32, int32, int32) int32
//go:linkname Fn3363 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3363
func Fn3363(*base.Module, int32, int32) int32
//go:linkname Fn3367 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn3367
func Fn3367(*base.Module, int32)
//go:linkname Fn3726 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn3726
func Fn3726(*base.Module, int32, int32, int32) int32
//go:linkname Fn3921 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3921
func Fn3921(*base.Module, int32)
//go:linkname Fn3954 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3954
func Fn3954(*base.Module, int32, int32) int32
//go:linkname Fn3957 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3957
func Fn3957(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3958 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3958
func Fn3958(*base.Module, int32, int32) int32
//go:linkname Fn3959 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn3959
func Fn3959(*base.Module, int32)
//go:linkname Fn4027 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4027
func Fn4027(*base.Module, int32, int32, int32) int32
//go:linkname Fn4034 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn4034
func Fn4034(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4035 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4035
func Fn4035(*base.Module, int32, int32) int32
//go:linkname Fn4037 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn4037
func Fn4037(*base.Module, int32, int32, int32) int32
//go:linkname Fn4100 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4100
func Fn4100(*base.Module, int32, int32)
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4109 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4109
func Fn4109(*base.Module, int32)
//go:linkname Fn4110 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32) int32
//go:linkname Fn4111 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4111
func Fn4111(*base.Module, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4120 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4120
func Fn4120(*base.Module, int32, int32, int32)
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
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4222 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4230 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn4230
func Fn4230(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4353 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn4353
func Fn4353(*base.Module, int32) int32
//go:linkname Fn4355 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4355
func Fn4355(*base.Module, int32)
//go:linkname Fn4396 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4399 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn4399
func Fn4399(*base.Module, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4611 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4735 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn4735
func Fn4735(*base.Module, int32) int32
//go:linkname Fn4738 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4870 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4870
func Fn4870(*base.Module, int64) int64
//go:linkname Fn4963 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn4963
func Fn4963(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4965 github.com/rin2yh/fastapi-go/internal/guest/p26.Fn4965
func Fn4965(*base.Module, int32, int32) int32
//go:linkname Fn4966 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn4966
func Fn4966(*base.Module, int32, int32) int32
//go:linkname Fn4967 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn4967
func Fn4967(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5115 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5115
func Fn5115(*base.Module) int32
//go:linkname Fn5123 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5123
func Fn5123(*base.Module, int32, int64, int32) int32
//go:linkname Fn5124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5124
func Fn5124(*base.Module, int32)
//go:linkname Fn5125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5202 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn5202
func Fn5202(*base.Module, int32, int32) float64
//go:linkname Fn5214 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn5214
func Fn5214(*base.Module, float64, int32, int32, int32, int32, int32) int32
//go:linkname Fn5359 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5359
func Fn5359(*base.Module, int32, int32, int64) int32
//go:linkname Fn5614 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn5614
func Fn5614(*base.Module, int32) int64
//go:linkname Fn5617 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn5617
func Fn5617(*base.Module, int32, int32) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn6923
func Fn6923(*base.Module) int32
//go:linkname Fn7260 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn7260
func Fn7260(*base.Module, int32, int32) int64
//go:linkname Fn7388 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn7388
func Fn7388(*base.Module, int32, int64, int32) int64
//go:linkname Fn7389 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7389
func Fn7389(*base.Module, int32, int32, int32) int32
//go:linkname Fn8073 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8073
func Fn8073(*base.Module, int32, int32, int32) int32
//go:linkname Fn8078 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn8078
func Fn8078(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8079 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8079
func Fn8079(*base.Module, int32) int32
//go:linkname Fn8084 github.com/rin2yh/fastapi-go/internal/guest/p40.Fn8084
func Fn8084(*base.Module, int32, int32) int32
//go:linkname Fn8094 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8094
func Fn8094(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8096 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8096
func Fn8096(*base.Module, int32, int32, int32) int32
//go:linkname Fn8143 github.com/rin2yh/fastapi-go/internal/guest/p25.Fn8143
func Fn8143(*base.Module, int32, int32)
//go:linkname Fn8540 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8540
func Fn8540(*base.Module, int32)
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
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8596
func Fn8596(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8612 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8612
func Fn8612(*base.Module, int32)
//go:linkname Fn8620 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8620
func Fn8620(*base.Module, int32)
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
//go:linkname Fn8697 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8697
func Fn8697(*base.Module, int32, int32, int32)
//go:linkname Fn8798 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8798
func Fn8798(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8799 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8799
func Fn8799(*base.Module, int32, int32)
//go:linkname Fn8807 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn8807
func Fn8807(*base.Module, int32, int32)
//go:linkname Fn8813 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8813
func Fn8813(*base.Module, int32)
//go:linkname Fn8827 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8827
func Fn8827(*base.Module, int32, int32, int32)
//go:linkname Fn8844 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn8844
func Fn8844(*base.Module, int32, int32)
//go:linkname Fn8925 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8925
func Fn8925(*base.Module, int32)
//go:linkname Fn8988 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8988
func Fn8988(*base.Module, int32) int32
//go:linkname Fn8991 github.com/rin2yh/fastapi-go/internal/guest/p7.Fn8991
func Fn8991(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8993 github.com/rin2yh/fastapi-go/internal/guest/p8.Fn8993
func Fn8993(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8999 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8999
func Fn8999(*base.Module, int32, int32)
//go:linkname Fn9020 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9020
func Fn9020(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9049 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9049
func Fn9049(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9145 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn9145
func Fn9145(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9153
func Fn9153(*base.Module, int32, int32) int32
//go:linkname Fn9159 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn9159
func Fn9159(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9213 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9213
func Fn9213(*base.Module, int32, int32, int32) int32
//go:linkname Fn9320 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9320
func Fn9320(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9324 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9324
func Fn9324(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9336 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9336
func Fn9336(*base.Module, int32, int32, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9638
func Fn9638(*base.Module, int32, int32)
//go:linkname Fn9639 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn9639
func Fn9639(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9751 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9751
func Fn9751(*base.Module, int32)
//go:linkname Fn9805 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn9805
func Fn9805(*base.Module, int32, int32) int32
//go:linkname Fn10264 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10264
func Fn10264(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10413 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10413
func Fn10413(*base.Module, int32, int32, int32)
//go:linkname Fn10453 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10453
func Fn10453(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10468 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn10468
func Fn10468(*base.Module, int32, int32) int32
//go:linkname Fn10482 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn10482
func Fn10482(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10567 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10567
func Fn10567(*base.Module, int32, int32, int32)
//go:linkname Fn10594 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10594
func Fn10594(*base.Module, int32, int32, int32) int32
//go:linkname Fn10625 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn10625
func Fn10625(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11364 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn11364
func Fn11364(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11368 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn11368
func Fn11368(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11376 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn11376
func Fn11376(*base.Module, int32, int32, int32)
//go:linkname Fn11387 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn11387
func Fn11387(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11388 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn11388
func Fn11388(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn12097 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn12097
func Fn12097(*base.Module, int32, int32) int32
//go:linkname Fn12112 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12112
func Fn12112(*base.Module, int32, int32, int32) int32
//go:linkname Fn12314 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12314
func Fn12314(*base.Module) int32
//go:linkname Fn12315 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12315
func Fn12315(*base.Module, int32)
//go:linkname Fn12324 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12325 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn12325
func Fn12325(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12334 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12334
func Fn12334(*base.Module, int32) int32
//go:linkname Fn12342 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12342
func Fn12342(*base.Module, int32, int64, int32) int32
//go:linkname Fn12373 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn12373
func Fn12373(*base.Module) int32
//go:linkname Fn12460 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12460
func Fn12460(*base.Module)
//go:linkname Fn12477 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12477
func Fn12477(*base.Module, int32) int32
//go:linkname Fn12478 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12478
func Fn12478(*base.Module, int32, int32) int32
//go:linkname Fn12488 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12488
func Fn12488(*base.Module) int32
//go:linkname Fn12562 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn12562
func Fn12562(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12581 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12581
func Fn12581(*base.Module, float64, int32) float64
//go:linkname Fn12583 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12583
func Fn12583(*base.Module, float64, int32) float64
//go:linkname Fn12621 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12621
func Fn12621(*base.Module)
//go:linkname Fn12646 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12661 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12661
func Fn12661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12682 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12682
func Fn12682(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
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
