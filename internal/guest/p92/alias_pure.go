//go:build !arm64 && !amd64

package p92

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn68 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn165 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn239 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn239
func Fn239(*base.Module, int32) int32
//go:linkname Fn264 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn264
func Fn264(*base.Module, int32) int32
//go:linkname Fn366 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn366
func Fn366(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn590 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn590
func Fn590(*base.Module, int32, int32) int32
//go:linkname Fn591 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn591
func Fn591(*base.Module, int32, int32) int32
//go:linkname Fn640 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn640
func Fn640(*base.Module, int32, int32) int32
//go:linkname Fn643 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn643
func Fn643(*base.Module, int32, int32) int32
//go:linkname Fn644 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn644
func Fn644(*base.Module, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn780 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn780
func Fn780(*base.Module, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn875 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1100 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1100
func Fn1100(*base.Module, int32, int32) int32
//go:linkname Fn1101 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1101
func Fn1101(*base.Module, int32) int32
//go:linkname Fn1102 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1102
func Fn1102(*base.Module, int32, int32)
//go:linkname Fn1104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1104
func Fn1104(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1145 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1145
func Fn1145(*base.Module, int32, int32) int32
//go:linkname Fn1442 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn1442
func Fn1442(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1656 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1669 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1789 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn1789
func Fn1789(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1792 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1821 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1821
func Fn1821(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1831 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1831
func Fn1831(*base.Module, int32, int32) int32
//go:linkname Fn1844 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1844
func Fn1844(*base.Module, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn2138 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn2138
func Fn2138(*base.Module, int32) int32
//go:linkname Fn2141 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2147 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2147
func Fn2147(*base.Module, int32) int32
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
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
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
//go:linkname Fn2574 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2577 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn2577
func Fn2577(*base.Module, int32, int32) int32
//go:linkname Fn2618 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2618
func Fn2618(*base.Module, int32)
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2628 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn2628
func Fn2628(*base.Module, int32, int32) int32
//go:linkname Fn2680 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2680
func Fn2680(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2885 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn2885
func Fn2885(*base.Module, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn3006 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3006
func Fn3006(*base.Module, int32, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3019 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3019
func Fn3019(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3047 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn3047
func Fn3047(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3054 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3056 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3080 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3080
func Fn3080(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3081 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3081
func Fn3081(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3112 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3112
func Fn3112(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3115 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3115
func Fn3115(*base.Module, int32) int32
//go:linkname Fn3152 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn3152
func Fn3152(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3153 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3153
func Fn3153(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3154 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3154
func Fn3154(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3155 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn3155
func Fn3155(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3209 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3209
func Fn3209(*base.Module, int32, int32)
//go:linkname Fn3211 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3211
func Fn3211(*base.Module, int32) int32
//go:linkname Fn3325 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn3325
func Fn3325(*base.Module, int32, int32) int32
//go:linkname Fn3326 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn3326
func Fn3326(*base.Module, int32) int32
//go:linkname Fn3510 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3519 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3519
func Fn3519(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn3776 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3776
func Fn3776(*base.Module) int32
//go:linkname Fn3794 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3794
func Fn3794(*base.Module, int32, int32, int32) int32
//go:linkname Fn4035 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4035
func Fn4035(*base.Module, int32, int32) int32
//go:linkname Fn4043 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn4043
func Fn4043(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4100 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4100
func Fn4100(*base.Module, int32, int32)
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn4102
func Fn4102(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4109 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4109
func Fn4109(*base.Module, int32)
//go:linkname Fn4110 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32) int32
//go:linkname Fn4111 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4111
func Fn4111(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32, int32) int32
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
//go:linkname Fn4157 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn4157
func Fn4157(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4235 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn4235
func Fn4235(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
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
//go:linkname Fn4699 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4699
func Fn4699(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4735 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn4735
func Fn4735(*base.Module, int32) int32
//go:linkname Fn4738 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4770 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4770
func Fn4770(*base.Module, int32) int32
//go:linkname Fn4771 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4771
func Fn4771(*base.Module, int32) int32
//go:linkname Fn4781 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4784 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4784
func Fn4784(*base.Module) int32
//go:linkname Fn4786 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4786
func Fn4786(*base.Module, int32) int32
//go:linkname Fn4805 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4824 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4824
func Fn4824(*base.Module, int32, int32) int32
//go:linkname Fn4870 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4870
func Fn4870(*base.Module, int64) int64
//go:linkname Fn4969 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn4969
func Fn4969(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5115 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5115
func Fn5115(*base.Module) int32
//go:linkname Fn5121 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn5121
func Fn5121(*base.Module) int32
//go:linkname Fn5122 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5122
func Fn5122(*base.Module, int32)
//go:linkname Fn5123 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5123
func Fn5123(*base.Module, int32, int64, int32) int32
//go:linkname Fn5125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5336 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn5336
func Fn5336(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn6923
func Fn6923(*base.Module) int32
//go:linkname Fn7260 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn7260
func Fn7260(*base.Module, int32, int32) int64
//go:linkname Fn7388 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn7388
func Fn7388(*base.Module, int32, int64, int32) int64
//go:linkname Fn7389 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7389
func Fn7389(*base.Module, int32, int32, int32) int32
//go:linkname Fn7407 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn7407
func Fn7407(*base.Module, int32) int64
//go:linkname Fn7645 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn7645
func Fn7645(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7663 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn7663
func Fn7663(*base.Module, int32, int32, int32) int32
//go:linkname Fn7664 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn7664
func Fn7664(*base.Module, int32, int32, int32) int32
//go:linkname Fn7665 github.com/rin2yh/fastapi-go/internal/guest/p20.Fn7665
func Fn7665(*base.Module, int32, int32, int32) int32
//go:linkname Fn7666 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn7666
func Fn7666(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7728 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn7728
func Fn7728(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7731 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn7731
func Fn7731(*base.Module, int32) int32
//go:linkname Fn8134 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn8134
func Fn8134(*base.Module, int32, int32)
//go:linkname Fn8190 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8190
func Fn8190(*base.Module, int32, int32, int32, int32, int64, int32)
//go:linkname Fn8228 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn8228
func Fn8228(*base.Module, int32) int32
//go:linkname Fn8233 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn8233
func Fn8233(*base.Module, int32, int32, int32)
//go:linkname Fn8254 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn8254
func Fn8254(*base.Module, int32, int32) int32
//go:linkname Fn8304 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8304
func Fn8304(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn8563 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8563
func Fn8563(*base.Module, int32, int32, int32)
//go:linkname Fn8564 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8564
func Fn8564(*base.Module, int32, int32, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8567 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8567
func Fn8567(*base.Module, int32, int32)
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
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
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8687
func Fn8687(*base.Module, int32, int32)
//go:linkname Fn8812 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8812
func Fn8812(*base.Module, int32, int32, int32) int32
//go:linkname Fn8988 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8988
func Fn8988(*base.Module, int32) int32
//go:linkname Fn9159 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn9159
func Fn9159(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9162 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9162
func Fn9162(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9213 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9213
func Fn9213(*base.Module, int32, int32, int32) int32
//go:linkname Fn9223 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9223
func Fn9223(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9361 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn9361
func Fn9361(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9382 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn9382
func Fn9382(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9402 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn9402
func Fn9402(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9430 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9430
func Fn9430(*base.Module, int32, int32, int32)
//go:linkname Fn9431 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9431
func Fn9431(*base.Module, int32, int32)
//go:linkname Fn9524 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn9524
func Fn9524(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9548 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9548
func Fn9548(*base.Module, int32, int32)
//go:linkname Fn9549 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn9549
func Fn9549(*base.Module, int32)
//go:linkname Fn9559 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn9559
func Fn9559(*base.Module, int32, int32)
//go:linkname Fn9749 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9749
func Fn9749(*base.Module, int32)
//go:linkname Fn9801 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9801
func Fn9801(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9977 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9977
func Fn9977(*base.Module, int32, int32) int32
//go:linkname Fn10200 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10200
func Fn10200(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10261 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn10261
func Fn10261(*base.Module, int32) int32
//go:linkname Fn10483 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10483
func Fn10483(*base.Module, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn10580 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn10580
func Fn10580(*base.Module, int32, int32, int32)
//go:linkname Fn10608 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10608
func Fn10608(*base.Module, int32, int32)
//go:linkname Fn10914 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10914
func Fn10914(*base.Module, int32, int32)
//go:linkname Fn11027 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn11027
func Fn11027(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11123 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn11123
func Fn11123(*base.Module, int32, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11197 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn11197
func Fn11197(*base.Module, int32, int32, int32)
//go:linkname Fn11199 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn11199
func Fn11199(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11242 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn11242
func Fn11242(*base.Module, int32, int32, int32)
//go:linkname Fn11243 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn11243
func Fn11243(*base.Module, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11755 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11755
func Fn11755(*base.Module, int32, int32, int32) int32
//go:linkname Fn11917 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn11917
func Fn11917(*base.Module, int32, int32, int32)
//go:linkname Fn11919 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn11919
func Fn11919(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11983 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn11983
func Fn11983(*base.Module, int32, int32) int32
//go:linkname Fn12096 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn12096
func Fn12096(*base.Module, int32, int32) int32
//go:linkname Fn12315 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12315
func Fn12315(*base.Module, int32)
//go:linkname Fn12321 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12321
func Fn12321(*base.Module, int32, int32) int32
//go:linkname Fn12333 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12333
func Fn12333(*base.Module, int32, int32, int32) int32
//go:linkname Fn12359 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12359
func Fn12359(*base.Module, int32, int32) int32
//go:linkname Fn12408 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn12408
func Fn12408(*base.Module)
//go:linkname Fn12453 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12453
func Fn12453(*base.Module, int32) int32
//go:linkname Fn12460 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12460
func Fn12460(*base.Module)
//go:linkname Fn12477 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12477
func Fn12477(*base.Module, int32) int32
//go:linkname Fn12478 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12478
func Fn12478(*base.Module, int32, int32) int32
//go:linkname Fn12488 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12488
func Fn12488(*base.Module) int32
//go:linkname Fn12581 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12581
func Fn12581(*base.Module, float64, int32) float64
//go:linkname Fn12596 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12596
func Fn12596(*base.Module, float64, int32) float64
//go:linkname Fn12621 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12621
func Fn12621(*base.Module)
//go:linkname Fn12634 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12657 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12668 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12668
func Fn12668(*base.Module, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12676 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12676
func Fn12676(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12687 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12687
func Fn12687(*base.Module, int32, int32, int32) int32
//go:linkname Fn12692 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12697 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12697
func Fn12697(*base.Module, int32, int32) int32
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
//go:linkname Fn12728 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
//go:linkname Fn12731 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12731
func Fn12731(*base.Module, int32, int32) int32
