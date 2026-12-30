//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn68 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn84 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn84
func Fn84(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn184
func Fn184(*base.Module, int32) int32
//go:linkname Fn459 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn459
func Fn459(*base.Module, int32, int32) int32
//go:linkname Fn484 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn484
func Fn484(*base.Module, int32, int32, int32) int32
//go:linkname Fn485 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn485
func Fn485(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn555 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn555
func Fn555(*base.Module, int32) int32
//go:linkname Fn562 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn562
func Fn562(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn640 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn640
func Fn640(*base.Module, int32, int32) int32
//go:linkname Fn643 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn643
func Fn643(*base.Module, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn867
func Fn867(*base.Module, int32, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn974 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn974
func Fn974(*base.Module, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1327 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn1327
func Fn1327(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn1442
func Fn1442(*base.Module, int32) int32
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1569 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1569
func Fn1569(*base.Module, int32, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn1574
func Fn1574(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1690
func Fn1690(*base.Module, int64) int32
//go:linkname Fn1712 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1712
func Fn1712(*base.Module, int32, int32) int32
//go:linkname Fn1713 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn1713
func Fn1713(*base.Module, int32, int32) int32
//go:linkname Fn1742 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn1742
func Fn1742(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1758 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p40.Fn1758
func Fn1758(*base.Module, int32, int32) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1822 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1822
func Fn1822(*base.Module, int32, int32, int32) int32
//go:linkname Fn1831 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1831
func Fn1831(*base.Module, int32, int32) int32
//go:linkname Fn1856 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn1856
func Fn1856(*base.Module, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2147
func Fn2147(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2170 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn2216
func Fn2216(*base.Module, int32)
//go:linkname Fn2264 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn2264
func Fn2264(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2306 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn2306
func Fn2306(*base.Module, int32, int32) int32
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2618
func Fn2618(*base.Module, int32)
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2629 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn2629
func Fn2629(*base.Module, int32, int32, int32) int32
//go:linkname Fn2635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2635
func Fn2635(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2740
func Fn2740(*base.Module, int32) int32
//go:linkname Fn2746 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn2746
func Fn2746(*base.Module, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3036 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3036
func Fn3036(*base.Module) int32
//go:linkname Fn3040 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn3040
func Fn3040(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3056 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3057 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn3057
func Fn3057(*base.Module, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3099 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn3099
func Fn3099(*base.Module, int32, int32, int32) int32
//go:linkname Fn3110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn3110
func Fn3110(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn3161
func Fn3161(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn3171
func Fn3171(*base.Module, int32, int32, int32) int32
//go:linkname Fn3176 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn3176
func Fn3176(*base.Module, int32, int32)
//go:linkname Fn3181 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn3181
func Fn3181(*base.Module, int32, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3224 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn3224
func Fn3224(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3419 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn3419
func Fn3419(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3603 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3603
func Fn3603(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn3726
func Fn3726(*base.Module, int32, int32, int32) int32
//go:linkname Fn3729 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn3729
func Fn3729(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3776
func Fn3776(*base.Module) int32
//go:linkname Fn3784 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3784
func Fn3784(*base.Module, int32, int32) int32
//go:linkname Fn4100 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4100
func Fn4100(*base.Module, int32, int32)
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4109 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4109
func Fn4109(*base.Module, int32)
//go:linkname Fn4110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32) int32
//go:linkname Fn4115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4133 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4138
func Fn4138(*base.Module, int32, int32) int32
//go:linkname Fn4141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4141
func Fn4141(*base.Module, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn4157
func Fn4157(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4217 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4217
func Fn4217(*base.Module, int32) int32
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4359
func Fn4359(*base.Module, int32, int32) int32
//go:linkname Fn4389 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4389
func Fn4389(*base.Module, int32, int32) int32
//go:linkname Fn4501 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4501
func Fn4501(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn4618
func Fn4618(*base.Module, int32, int32) int32
//go:linkname Fn4621 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn4621
func Fn4621(*base.Module, int32) int32
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4839 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn4839
func Fn4839(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4963 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn4963
func Fn4963(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4966 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p34.Fn4966
func Fn4966(*base.Module, int32, int32) int32
//go:linkname Fn4968 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn4968
func Fn4968(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4969 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn4969
func Fn4969(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5009 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn5009
func Fn5009(*base.Module, int32, int32) int32
//go:linkname Fn5019 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5019
func Fn5019(*base.Module, int32, int32, int32) int32
//go:linkname Fn5230 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5230
func Fn5230(*base.Module, int32, int32) int32
//go:linkname Fn6521 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn6521
func Fn6521(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6923 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn6923
func Fn6923(*base.Module) int32
//go:linkname Fn6954 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn6954
func Fn6954(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7031 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn7031
func Fn7031(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7074 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn7074
func Fn7074(*base.Module, int32, int32, int32) int32
//go:linkname Fn7645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn7645
func Fn7645(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn7646
func Fn7646(*base.Module, int32, int32, int32) int32
//go:linkname Fn7670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn7670
func Fn7670(*base.Module, int32, int32) int32
//go:linkname Fn8062 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8062
func Fn8062(*base.Module, int32, int32) int32
//go:linkname Fn8079 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn8079
func Fn8079(*base.Module, int32) int32
//go:linkname Fn8084 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p40.Fn8084
func Fn8084(*base.Module, int32, int32) int32
//go:linkname Fn8143 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25.Fn8143
func Fn8143(*base.Module, int32, int32)
//go:linkname Fn8250 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn8250
func Fn8250(*base.Module, int32, int32, int32) int32
//go:linkname Fn8346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn8346
func Fn8346(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn8563
func Fn8563(*base.Module)
//go:linkname Fn8564 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8564
func Fn8564(*base.Module, int32)
//go:linkname Fn8565 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8565
func Fn8565(*base.Module, int32, int32)
//go:linkname Fn8566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8568
func Fn8568(*base.Module, int32, int32, int32)
//go:linkname Fn8570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8570
func Fn8570(*base.Module, int32)
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8571
func Fn8571(*base.Module, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8616 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8616
func Fn8616(*base.Module, int32)
//go:linkname Fn8618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8618
func Fn8618(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8624
func Fn8624(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn8629
func Fn8629(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8634
func Fn8634(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn8657
func Fn8657(*base.Module, int32, int32, int32)
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8671 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn8671
func Fn8671(*base.Module, int32, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8796 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8796
func Fn8796(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8801
func Fn8801(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8802 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8802
func Fn8802(*base.Module, int32, int32)
//go:linkname Fn8816 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8816
func Fn8816(*base.Module, int32)
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn9339
func Fn9339(*base.Module, int32, int32, int32)
//go:linkname Fn9367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn9367
func Fn9367(*base.Module, int32, int32)
//go:linkname Fn9368 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn9368
func Fn9368(*base.Module, int32, int32)
//go:linkname Fn9370 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9370
func Fn9370(*base.Module, int32)
//go:linkname Fn9646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9646
func Fn9646(*base.Module, int32)
//go:linkname Fn9647 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9647
func Fn9647(*base.Module, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11242 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn11242
func Fn11242(*base.Module, int32, int32, int32)
//go:linkname Fn11349 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn11349
func Fn11349(*base.Module, int32)
//go:linkname Fn11364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn11364
func Fn11364(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11390 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn11390
func Fn11390(*base.Module, int32) int32
//go:linkname Fn11391 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11391
func Fn11391(*base.Module, int32)
//go:linkname Fn11404 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn11404
func Fn11404(*base.Module, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn11405
func Fn11405(*base.Module, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11525 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11525
func Fn11525(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn11568
func Fn11568(*base.Module, int32) int32
//go:linkname Fn11578 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn11578
func Fn11578(*base.Module, int32)
//go:linkname Fn11628 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn11628
func Fn11628(*base.Module, int32, int32)
//go:linkname Fn11657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn11657
func Fn11657(*base.Module, int32)
//go:linkname Fn11719 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn11719
func Fn11719(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23.Fn11721
func Fn11721(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn11723
func Fn11723(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12063 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn12139
func Fn12139(*base.Module, int32)
//go:linkname Fn12140 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn12140
func Fn12140(*base.Module, int32)
//go:linkname Fn12141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn12141
func Fn12141(*base.Module, int32)
//go:linkname Fn12142 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn12142
func Fn12142(*base.Module, int32)
//go:linkname Fn12152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn12152
func Fn12152(*base.Module, int32, int32)
//go:linkname Fn12172 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn12172
func Fn12172(*base.Module, int32, int32, int32)
//go:linkname Fn12311 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn12311
func Fn12311(*base.Module, int32, int32, int32) int32
//go:linkname Fn12315 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12315
func Fn12315(*base.Module, int32)
//go:linkname Fn12460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn12460
func Fn12460(*base.Module)
//go:linkname Fn12571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12571
func Fn12571(*base.Module, int32, float64) float64
//go:linkname Fn12586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn12586
func Fn12586(*base.Module, float64) float64
//go:linkname Fn12614 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12614
func Fn12614(*base.Module, int32) int32
//go:linkname Fn12615 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12615
func Fn12615(*base.Module, int32)
//go:linkname Fn12617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn12617
func Fn12617(*base.Module, int32) int32
//go:linkname Fn12621 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12621
func Fn12621(*base.Module)
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12628 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12628
func Fn12628(*base.Module, int32, int32) int32
//go:linkname Fn12634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12639 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn12639
func Fn12639(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12640 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12640
func Fn12640(*base.Module, int32) int32
//go:linkname Fn12646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12654
func Fn12654(*base.Module, int32, int64, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12717 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn12717
func Fn12717(*base.Module, int32, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
