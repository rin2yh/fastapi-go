//go:build !arm64 && !amd64

package p78

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn242 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn242
func Fn242(*base.Module, int32) int32
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn508 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn508
func Fn508(*base.Module, int32, int32, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn562 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn562
func Fn562(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn574
func Fn574(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn869
func Fn869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn974 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn974
func Fn974(*base.Module, int32) int32
//go:linkname Fn1104 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1104
func Fn1104(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1575
func Fn1575(*base.Module, int32, int32) int32
//go:linkname Fn1586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn1586
func Fn1586(*base.Module, int32, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1649
func Fn1649(*base.Module, int32) int32
//go:linkname Fn1650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1650
func Fn1650(*base.Module, int64) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1662 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1662
func Fn1662(*base.Module, int32) int32
//go:linkname Fn1670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1670
func Fn1670(*base.Module, int32) int32
//go:linkname Fn1690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1690
func Fn1690(*base.Module, int64) int32
//go:linkname Fn1707 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1707
func Fn1707(*base.Module, int32, int32, int32) int32
//go:linkname Fn1712 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1712
func Fn1712(*base.Module, int32, int32) int32
//go:linkname Fn1713 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn1713
func Fn1713(*base.Module, int32, int32) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1813
func Fn1813(*base.Module, int32, int32, int32) int32
//go:linkname Fn1822 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1822
func Fn1822(*base.Module, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1897 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn1897
func Fn1897(*base.Module, int32, int32, int32) int32
//go:linkname Fn1899 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn1899
func Fn1899(*base.Module, int32, int32) int32
//go:linkname Fn1900 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn1900
func Fn1900(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1901 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1901
func Fn1901(*base.Module, int32) int32
//go:linkname Fn2091 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2091
func Fn2091(*base.Module, int32) int32
//go:linkname Fn2103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2103
func Fn2103(*base.Module, int32) int32
//go:linkname Fn2105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2106
func Fn2106(*base.Module, int32) int32
//go:linkname Fn2138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn2138
func Fn2138(*base.Module, int32) int32
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2143 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2154 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2154
func Fn2154(*base.Module, int32) int32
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
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2199 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2199
func Fn2199(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2476 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn2476
func Fn2476(*base.Module, int32, int32) int32
//go:linkname Fn2477 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn2477
func Fn2477(*base.Module, int32, int32) int32
//go:linkname Fn2478 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2478
func Fn2478(*base.Module, int32, int32) int32
//go:linkname Fn2608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2617
func Fn2617(*base.Module, int32, int32) int32
//go:linkname Fn2619 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2619
func Fn2619(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn2632
func Fn2632(*base.Module, int32, int32, int32) int32
//go:linkname Fn2642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn2642
func Fn2642(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25.Fn2667
func Fn2667(*base.Module, int32, int32, int32) int32
//go:linkname Fn2678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2678
func Fn2678(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3056 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3070 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3070
func Fn3070(*base.Module, int32, int32) int32
//go:linkname Fn3115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3115
func Fn3115(*base.Module, int32) int32
//go:linkname Fn3163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn3163
func Fn3163(*base.Module, int32, int32, int32) int32
//go:linkname Fn3172 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3172
func Fn3172(*base.Module, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3418 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3418
func Fn3418(*base.Module, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3727 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn3727
func Fn3727(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p1.Fn3728
func Fn3728(*base.Module, int32, int32, int32) int32
//go:linkname Fn3784 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3784
func Fn3784(*base.Module, int32, int32) int32
//go:linkname Fn3828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3914 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn3914
func Fn3914(*base.Module, int32, int32) int32
//go:linkname Fn3941 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3941
func Fn3941(*base.Module, int32) int32
//go:linkname Fn3952 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3952
func Fn3952(*base.Module, int32) int32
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
//go:linkname Fn4111 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4111
func Fn4111(*base.Module, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4120 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn4120
func Fn4120(*base.Module, int32, int32, int32)
//go:linkname Fn4122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4141
func Fn4141(*base.Module, int32) int32
//go:linkname Fn4146 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4146
func Fn4146(*base.Module, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4217 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4217
func Fn4217(*base.Module, int32) int32
//go:linkname Fn4218 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4218
func Fn4218(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4219
func Fn4219(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4230 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn4230
func Fn4230(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4282 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4282
func Fn4282(*base.Module, int32) int32
//go:linkname Fn4336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn4336
func Fn4336(*base.Module, int32, int32, int32) int32
//go:linkname Fn4337 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4337
func Fn4337(*base.Module, int32, int32) int32
//go:linkname Fn4359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4359
func Fn4359(*base.Module, int32, int32) int32
//go:linkname Fn4368 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn4368
func Fn4368(*base.Module, int32, int32)
//go:linkname Fn4377 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn4377
func Fn4377(*base.Module, int32, int32, int32) int32
//go:linkname Fn4378 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn4378
func Fn4378(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4385 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn4385
func Fn4385(*base.Module, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4446 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn4446
func Fn4446(*base.Module, int32)
//go:linkname Fn4448 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4448
func Fn4448(*base.Module, int32, int32) int32
//go:linkname Fn4542 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4542
func Fn4542(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4703 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4703
func Fn4703(*base.Module, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4724 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn4724
func Fn4724(*base.Module) int32
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4735 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn4735
func Fn4735(*base.Module, int32) int32
//go:linkname Fn4738 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4767 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4767
func Fn4767(*base.Module, int32)
//go:linkname Fn4769 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4769
func Fn4769(*base.Module, int32) int32
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn4845 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn4845
func Fn4845(*base.Module, int32) int32
//go:linkname Fn4849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn4849
func Fn4849(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4870
func Fn4870(*base.Module, int64) int64
//go:linkname Fn4890 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn4890
func Fn4890(*base.Module, int32, int32) int32
//go:linkname Fn4995 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4995
func Fn4995(*base.Module, int32) int32
//go:linkname Fn4997 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4997
func Fn4997(*base.Module, int32, int32, int32) int32
//go:linkname Fn5009 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn5009
func Fn5009(*base.Module, int32, int32) int32
//go:linkname Fn5016 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn5016
func Fn5016(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5019 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5019
func Fn5019(*base.Module, int32, int32, int32) int32
//go:linkname Fn5038 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn5038
func Fn5038(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn5115
func Fn5115(*base.Module) int32
//go:linkname Fn5123 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5123
func Fn5123(*base.Module, int32, int64, int32) int32
//go:linkname Fn5125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn5516
func Fn5516(*base.Module, int32, int32, int32) int32
//go:linkname Fn6206 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn6206
func Fn6206(*base.Module, int32, int32, int32) int32
//go:linkname Fn6270 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn6270
func Fn6270(*base.Module, int32, int32, int64, int64, int32)
//go:linkname Fn6325 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn6325
func Fn6325(*base.Module, int32, int32, int32) int32
//go:linkname Fn6404 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn6404
func Fn6404(*base.Module, int32, int32) int32
//go:linkname Fn6812 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn6812
func Fn6812(*base.Module, int32, int32) int32
//go:linkname Fn6924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn6957 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn6957
func Fn6957(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6964 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn6964
func Fn6964(*base.Module, int32, int32) int32
//go:linkname Fn8062 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8062
func Fn8062(*base.Module, int32, int32) int32
//go:linkname Fn8083 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn8083
func Fn8083(*base.Module, int32)
//go:linkname Fn8105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn8105
func Fn8105(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8124 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn8124
func Fn8124(*base.Module, int32, int32, int32)
//go:linkname Fn8125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn8125
func Fn8125(*base.Module, int32, int64, int32, int32)
//go:linkname Fn8134 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn8134
func Fn8134(*base.Module, int32, int32)
//go:linkname Fn8156 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn8156
func Fn8156(*base.Module, int32, int32, int32)
//go:linkname Fn8158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn8158
func Fn8158(*base.Module, int32, int32, int32)
//go:linkname Fn8300 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8300
func Fn8300(*base.Module, int32, int32) int32
//go:linkname Fn8301 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn8301
func Fn8301(*base.Module, int32, int32, int32) int32
//go:linkname Fn8306 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8306
func Fn8306(*base.Module, int32) int32
//go:linkname Fn8309 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8309
func Fn8309(*base.Module, int32) int64
//go:linkname Fn8311 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8311
func Fn8311(*base.Module, int32) int64
//go:linkname Fn8315 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8315
func Fn8315(*base.Module, int32) int32
//go:linkname Fn8544 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8544
func Fn8544(*base.Module, int32)
//go:linkname Fn8563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn8563
func Fn8563(*base.Module)
//go:linkname Fn8564 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8564
func Fn8564(*base.Module, int32)
//go:linkname Fn8565 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8565
func Fn8565(*base.Module, int32, int32)
//go:linkname Fn8566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8566
func Fn8566(*base.Module, int32)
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
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8678
func Fn8678(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8816 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8816
func Fn8816(*base.Module, int32)
//go:linkname Fn8824 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn8824
func Fn8824(*base.Module, int32) int32
//go:linkname Fn8825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8825
func Fn8825(*base.Module, int32, int32, int32)
//go:linkname Fn8835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn8835
func Fn8835(*base.Module, int32, int32)
//go:linkname Fn8900 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn8900
func Fn8900(*base.Module, int32, int32) int32
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn9165
func Fn9165(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9216
func Fn9216(*base.Module, int32, int32, int32) int32
//go:linkname Fn9276 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn9276
func Fn9276(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9306 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn9306
func Fn9306(*base.Module, int32, int32) int32
//go:linkname Fn9323 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9323
func Fn9323(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9646
func Fn9646(*base.Module, int32)
//go:linkname Fn9647 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9647
func Fn9647(*base.Module, int32)
//go:linkname Fn10190 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn10190
func Fn10190(*base.Module, int32, int32, int32)
//go:linkname Fn10249 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10249
func Fn10249(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10252 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10252
func Fn10252(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10267
func Fn10267(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p17.Fn10363
func Fn10363(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn10559
func Fn10559(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn10563
func Fn10563(*base.Module, int32, int32)
//go:linkname Fn10574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p17.Fn10574
func Fn10574(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10592 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10592
func Fn10592(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10596 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p58.Fn10596
func Fn10596(*base.Module, int32, int32)
//go:linkname Fn10721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10721
func Fn10721(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10902 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p16.Fn10902
func Fn10902(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11349 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn11349
func Fn11349(*base.Module, int32)
//go:linkname Fn11358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn11358
func Fn11358(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn11364
func Fn11364(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11505
func Fn11505(*base.Module, int32, int32)
//go:linkname Fn11518 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11518
func Fn11518(*base.Module, int32)
//go:linkname Fn11525 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11525
func Fn11525(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn11627
func Fn11627(*base.Module, int32)
//go:linkname Fn11636 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn11636
func Fn11636(*base.Module, int32, int32) int32
//go:linkname Fn11637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn11637
func Fn11637(*base.Module, int32, int32, int32)
//go:linkname Fn12063 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12311 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn12311
func Fn12311(*base.Module, int32, int32, int32) int32
//go:linkname Fn12323 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12323
func Fn12323(*base.Module, int32, int32) int32
//go:linkname Fn12324 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12344 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn12344
func Fn12344(*base.Module, int32) int32
//go:linkname Fn12381 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn12381
func Fn12381(*base.Module, int32, int32, int32) int32
//go:linkname Fn12401 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12401
func Fn12401(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12405 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12405
func Fn12405(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12420 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12420
func Fn12420(*base.Module, int32, int32, int32) int32
//go:linkname Fn12432 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn12432
func Fn12432(*base.Module, int32, int32) int32
//go:linkname Fn12440 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn12440
func Fn12440(*base.Module)
//go:linkname Fn12462 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12462
func Fn12462(*base.Module, int32)
//go:linkname Fn12477 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12477
func Fn12477(*base.Module, int32) int32
//go:linkname Fn12478 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12478
func Fn12478(*base.Module, int32, int32) int32
//go:linkname Fn12488 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12488
func Fn12488(*base.Module) int32
//go:linkname Fn12557 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12557
func Fn12557(*base.Module, float64) float64
//go:linkname Fn12561 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12561
func Fn12561(*base.Module, float64, float64) float64
//go:linkname Fn12563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn12563
func Fn12563(*base.Module, float64, int32) int32
//go:linkname Fn12564 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12564
func Fn12564(*base.Module, float64, float64, int32) float64
//go:linkname Fn12572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12572
func Fn12572(*base.Module, int32) float64
//go:linkname Fn12573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12573
func Fn12573(*base.Module, int32) float64
//go:linkname Fn12575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12575
func Fn12575(*base.Module, float64, int64, int64) float64
//go:linkname Fn12583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12583
func Fn12583(*base.Module, float64, int32) float64
//go:linkname Fn12586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn12586
func Fn12586(*base.Module, float64) float64
//go:linkname Fn12620 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12620
func Fn12620(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
