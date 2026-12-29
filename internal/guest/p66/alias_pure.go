//go:build !arm64 && !amd64

package p66

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn70 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn75 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn142 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn165 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn232 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn232
func Fn232(*base.Module, int32) int32
//go:linkname Fn269 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn269
func Fn269(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn597 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn708 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn708
func Fn708(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn765 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn765
func Fn765(*base.Module, int32, int32) int32
//go:linkname Fn850 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn852 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn852
func Fn852(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn882 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn882
func Fn882(*base.Module, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1558 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1575 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1575
func Fn1575(*base.Module, int32, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1665 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1665
func Fn1665(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1681 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1681
func Fn1681(*base.Module, int32, int32) int32
//go:linkname Fn1684 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1684
func Fn1684(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1778 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1778
func Fn1778(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn2004 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn2004
func Fn2004(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2147 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2147
func Fn2147(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2154 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2154
func Fn2154(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn2184 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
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
//go:linkname Fn2436 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn2436
func Fn2436(*base.Module, int32, int32, int32) int32
//go:linkname Fn2442 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2476 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn2476
func Fn2476(*base.Module, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2575 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn2575
func Fn2575(*base.Module, int32, int32) int32
//go:linkname Fn2577 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn2577
func Fn2577(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2992 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn2992
func Fn2992(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2996 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn3003 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3003
func Fn3003(*base.Module, int32, int32) int32
//go:linkname Fn3007 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3007
func Fn3007(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3043 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn3043
func Fn3043(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3046 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn3046
func Fn3046(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3056 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3112 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3112
func Fn3112(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3115 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3115
func Fn3115(*base.Module, int32) int32
//go:linkname Fn3182 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3416 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3603 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3603
func Fn3603(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3727 github.com/rin2yh/fastapi-go/internal/guest/p37.Fn3727
func Fn3727(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3728 github.com/rin2yh/fastapi-go/internal/guest/p1.Fn3728
func Fn3728(*base.Module, int32, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4133 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4188 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn4188
func Fn4188(*base.Module, int32)
//go:linkname Fn4218 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4218
func Fn4218(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4222 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4396 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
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
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4735 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn4735
func Fn4735(*base.Module, int32) int32
//go:linkname Fn4738 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4781 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4805 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4870 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4870
func Fn4870(*base.Module, int64) int64
//go:linkname Fn5115 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5115
func Fn5115(*base.Module) int32
//go:linkname Fn5123 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5123
func Fn5123(*base.Module, int32, int64, int32) int32
//go:linkname Fn5125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5214 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn5214
func Fn5214(*base.Module, float64, int32, int32, int32, int32, int32) int32
//go:linkname Fn5904 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn5904
func Fn5904(*base.Module, int32, int32, int32) int32
//go:linkname Fn6142 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn6142
func Fn6142(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int64, int32, int32, int32) int32
//go:linkname Fn7386 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7386
func Fn7386(*base.Module, int32, int32, int32) int32
//go:linkname Fn7387 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn7387
func Fn7387(*base.Module, int32) int32
//go:linkname Fn7388 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn7388
func Fn7388(*base.Module, int32, int64, int32) int64
//go:linkname Fn7515 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn7515
func Fn7515(*base.Module, int32, int32) int32
//go:linkname Fn7645 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn7645
func Fn7645(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7670 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn7670
func Fn7670(*base.Module, int32, int32) int32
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
//go:linkname Fn8569 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8569
func Fn8569(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8595
func Fn8595(*base.Module, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8607 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8607
func Fn8607(*base.Module, int32, int32, int32)
//go:linkname Fn8628 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8628
func Fn8628(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8675 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8675
func Fn8675(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8679 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8679
func Fn8679(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8687
func Fn8687(*base.Module, int32, int32)
//go:linkname Fn8788 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8788
func Fn8788(*base.Module, int32)
//go:linkname Fn8792 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn8792
func Fn8792(*base.Module, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8798 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8798
func Fn8798(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8799 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8799
func Fn8799(*base.Module, int32, int32)
//go:linkname Fn8812 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8812
func Fn8812(*base.Module, int32, int32, int32) int32
//go:linkname Fn8813 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8813
func Fn8813(*base.Module, int32)
//go:linkname Fn8988 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8988
func Fn8988(*base.Module, int32) int32
//go:linkname Fn9032 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9032
func Fn9032(*base.Module, int32)
//go:linkname Fn9213 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9213
func Fn9213(*base.Module, int32, int32, int32) int32
//go:linkname Fn9219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn9219
func Fn9219(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9320 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9320
func Fn9320(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9634
func Fn9634(*base.Module, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9638
func Fn9638(*base.Module, int32, int32)
//go:linkname Fn9644 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9644
func Fn9644(*base.Module, int32)
//go:linkname Fn9715 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9715
func Fn9715(*base.Module, int32, int32, int32)
//go:linkname Fn9747 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9747
func Fn9747(*base.Module, int32)
//go:linkname Fn9805 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn9805
func Fn9805(*base.Module, int32, int32) int32
//go:linkname Fn9991 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn9991
func Fn9991(*base.Module, int32, int32) int32
//go:linkname Fn10116 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10116
func Fn10116(*base.Module, int32, int32, int32)
//go:linkname Fn10117 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn10117
func Fn10117(*base.Module, int32, int32)
//go:linkname Fn10118 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10118
func Fn10118(*base.Module, int32, int32, int32)
//go:linkname Fn10192 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10192
func Fn10192(*base.Module, int32, int32, int32)
//go:linkname Fn10193 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn10193
func Fn10193(*base.Module, int32, int32, int32)
//go:linkname Fn10200 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10200
func Fn10200(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10264 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10264
func Fn10264(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10340 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10340
func Fn10340(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10414 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10414
func Fn10414(*base.Module, int32, int32, int32)
//go:linkname Fn10415 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10415
func Fn10415(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10417 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn10417
func Fn10417(*base.Module, int32)
//go:linkname Fn10422 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn10422
func Fn10422(*base.Module, int32, int32, int32)
//go:linkname Fn10423 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn10423
func Fn10423(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn10579 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn10579
func Fn10579(*base.Module, int32, int32, float64)
//go:linkname Fn10588 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10588
func Fn10588(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10591 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10591
func Fn10591(*base.Module, int32, int32, int32)
//go:linkname Fn10594 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10594
func Fn10594(*base.Module, int32, int32, int32) int32
//go:linkname Fn10619 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn10619
func Fn10619(*base.Module, int32, int32)
//go:linkname Fn10724 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn10724
func Fn10724(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11122 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11122
func Fn11122(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11412 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11533 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11533
func Fn11533(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11534 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn11534
func Fn11534(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11599 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn11599
func Fn11599(*base.Module, int32)
//go:linkname Fn11600 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11600
func Fn11600(*base.Module, int32)
//go:linkname Fn11642 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn11642
func Fn11642(*base.Module, int32, int32)
//go:linkname Fn11671 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn11671
func Fn11671(*base.Module, int32, int32)
//go:linkname Fn11681 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn11681
func Fn11681(*base.Module, int32, int32)
//go:linkname Fn11702 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn11702
func Fn11702(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11703 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn11703
func Fn11703(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11710 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn11710
func Fn11710(*base.Module, int32, int32, int32) int32
//go:linkname Fn11880 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn11880
func Fn11880(*base.Module, int32) int32
//go:linkname Fn12477 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12477
func Fn12477(*base.Module, int32) int32
//go:linkname Fn12478 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12478
func Fn12478(*base.Module, int32, int32) int32
//go:linkname Fn12488 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12488
func Fn12488(*base.Module) int32
//go:linkname Fn12663 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12663
func Fn12663(*base.Module, int32, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12688 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12688
func Fn12688(*base.Module, int32, int32, int32) int32
//go:linkname Fn12692 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12728 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
