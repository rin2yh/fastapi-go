//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn68 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn263 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn263
func Fn263(*base.Module, int32) int32
//go:linkname Fn296 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn296
func Fn296(*base.Module, int32) int32
//go:linkname Fn440 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn440
func Fn440(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn486 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn486
func Fn486(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn495 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn495
func Fn495(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn496 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn496
func Fn496(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn503 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn565 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn565
func Fn565(*base.Module, int32) int32
//go:linkname Fn566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn566
func Fn566(*base.Module, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn581 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn581
func Fn581(*base.Module, int32, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn760 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn760
func Fn760(*base.Module, int32, int32, int32) int32
//go:linkname Fn765 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn765
func Fn765(*base.Module, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn882 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn882
func Fn882(*base.Module, int32, int32) int32
//go:linkname Fn974 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn974
func Fn974(*base.Module, int32) int32
//go:linkname Fn983 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn983
func Fn983(*base.Module, int32, int32, int32) int32
//go:linkname Fn1104 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1104
func Fn1104(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1254 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn1254
func Fn1254(*base.Module, int32, int32, int32) int32
//go:linkname Fn1285 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn1285
func Fn1285(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1787 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1787
func Fn1787(*base.Module, int32)
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1837 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn1837
func Fn1837(*base.Module, int32) int32
//go:linkname Fn1839 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1839
func Fn1839(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1844 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1844
func Fn1844(*base.Module, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1911 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn1911
func Fn1911(*base.Module, int32, int32) int32
//go:linkname Fn1971 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn1971
func Fn1971(*base.Module, int32, int32) int32
//go:linkname Fn1972 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn1972
func Fn1972(*base.Module, int32) int32
//go:linkname Fn2068 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2068
func Fn2068(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2092 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2092
func Fn2092(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2153 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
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
//go:linkname Fn2201 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2201
func Fn2201(*base.Module, int32)
//go:linkname Fn2220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2220
func Fn2220(*base.Module, int32)
//go:linkname Fn2221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2221
func Fn2221(*base.Module, int32)
//go:linkname Fn2223 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2223
func Fn2223(*base.Module, int32, int32, int32) int32
//go:linkname Fn2224 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn2224
func Fn2224(*base.Module, int32, int32)
//go:linkname Fn2274 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn2274
func Fn2274(*base.Module, int32, int32) int32
//go:linkname Fn2275 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn2275
func Fn2275(*base.Module, int32, int32)
//go:linkname Fn2276 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn2276
func Fn2276(*base.Module, int32, int32)
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn2277
func Fn2277(*base.Module, int32, int32)
//go:linkname Fn2358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32) int32
//go:linkname Fn2361 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2366 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2366
func Fn2366(*base.Module, int32) int32
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2380 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn2380
func Fn2380(*base.Module, int32)
//go:linkname Fn2470 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2573
func Fn2573(*base.Module, int32, int32) int32
//go:linkname Fn2575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn2575
func Fn2575(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2629 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn2629
func Fn2629(*base.Module, int32, int32, int32) int32
//go:linkname Fn2725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2725
func Fn2725(*base.Module, int32) int32
//go:linkname Fn3014 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3014
func Fn3014(*base.Module, int32) int32
//go:linkname Fn3019 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3019
func Fn3019(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3062 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn3062
func Fn3062(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3129 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3129
func Fn3129(*base.Module, int32) int32
//go:linkname Fn3163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn3163
func Fn3163(*base.Module, int32, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn3181
func Fn3181(*base.Module, int32, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3506
func Fn3506(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3666 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn3666
func Fn3666(*base.Module, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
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
//go:linkname Fn4114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4114
func Fn4114(*base.Module, int32)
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
//go:linkname Fn4131 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4131
func Fn4131(*base.Module, int32)
//go:linkname Fn4133 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4134 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn4134
func Fn4134(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4149 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn4149
func Fn4149(*base.Module, int32, int32, int32) int32
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4162
func Fn4162(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4215
func Fn4215(*base.Module, int32)
//go:linkname Fn4217 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4217
func Fn4217(*base.Module, int32) int32
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4225 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4225
func Fn4225(*base.Module, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4337 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4337
func Fn4337(*base.Module, int32, int32) int32
//go:linkname Fn4338 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn4338
func Fn4338(*base.Module, int32, int32, int32) int32
//go:linkname Fn4339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4339
func Fn4339(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4343 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4343
func Fn4343(*base.Module, int32)
//go:linkname Fn4370 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn4370
func Fn4370(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4403 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn4403
func Fn4403(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4458 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4458
func Fn4458(*base.Module, int32) int32
//go:linkname Fn4459 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4459
func Fn4459(*base.Module, int32)
//go:linkname Fn4490 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn4490
func Fn4490(*base.Module, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4669
func Fn4669(*base.Module, int32)
//go:linkname Fn4670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4670
func Fn4670(*base.Module, int32)
//go:linkname Fn4671 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn4671
func Fn4671(*base.Module, int32, int64) int32
//go:linkname Fn4672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4672
func Fn4672(*base.Module, int32)
//go:linkname Fn4674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4699 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4699
func Fn4699(*base.Module, int32, int32) int32
//go:linkname Fn4729 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4729
func Fn4729(*base.Module, int32, int32, int32)
//go:linkname Fn4733 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4733
func Fn4733(*base.Module, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4738 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4760 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4760
func Fn4760(*base.Module, int32)
//go:linkname Fn4762 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn4762
func Fn4762(*base.Module, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4770 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4770
func Fn4770(*base.Module, int32) int32
//go:linkname Fn4772 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4772
func Fn4772(*base.Module, int32, int32)
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4782 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4782
func Fn4782(*base.Module, int32, int32) int32
//go:linkname Fn4791 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4791
func Fn4791(*base.Module, int32)
//go:linkname Fn4797 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4797
func Fn4797(*base.Module, int32) int32
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn4806
func Fn4806(*base.Module, int32) int32
//go:linkname Fn4861 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn4861
func Fn4861(*base.Module, int64, int64) int64
//go:linkname Fn4882 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4882
func Fn4882(*base.Module, int64, int32)
//go:linkname Fn4885 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4885
func Fn4885(*base.Module, int32) int32
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5196 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn5196
func Fn5196(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7514 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn7514
func Fn7514(*base.Module, int32, int32, int32) int32
//go:linkname Fn7645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn7645
func Fn7645(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8153 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8153
func Fn8153(*base.Module, int32, int32, int32) int32
//go:linkname Fn8203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p32.Fn8203
func Fn8203(*base.Module, int32, int32, int32, int32, int64, int64, int32)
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
//go:linkname Fn8567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn8567
func Fn8567(*base.Module, int32, int32, int32)
//go:linkname Fn8570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8570
func Fn8570(*base.Module, int32)
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8571
func Fn8571(*base.Module, int32, int32)
//go:linkname Fn8573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn8573
func Fn8573(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8586
func Fn8586(*base.Module, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8599
func Fn8599(*base.Module, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8602 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8602
func Fn8602(*base.Module, int32, int32, int32)
//go:linkname Fn8624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8624
func Fn8624(*base.Module, int32)
//go:linkname Fn8626 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn8626
func Fn8626(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8634
func Fn8634(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn8641
func Fn8641(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8678
func Fn8678(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8816 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8816
func Fn8816(*base.Module, int32)
//go:linkname Fn8848 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn8848
func Fn8848(*base.Module, int32, int32)
//go:linkname Fn8853 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn8853
func Fn8853(*base.Module, int32, int32)
//go:linkname Fn8854 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn8854
func Fn8854(*base.Module, int32, int32)
//go:linkname Fn8855 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn8855
func Fn8855(*base.Module, int32, int32) int32
//go:linkname Fn8856 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn8856
func Fn8856(*base.Module, int32, int32)
//go:linkname Fn8857 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn8857
func Fn8857(*base.Module, int32, int32)
//go:linkname Fn8927 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8927
func Fn8927(*base.Module, int32)
//go:linkname Fn8928 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8928
func Fn8928(*base.Module, int32)
//go:linkname Fn8932 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn8932
func Fn8932(*base.Module, int32) int32
//go:linkname Fn8999 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn8999
func Fn8999(*base.Module, int32, int32)
//go:linkname Fn9052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9052
func Fn9052(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9121
func Fn9121(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9199 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn9199
func Fn9199(*base.Module, float64, int32) int32
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9216
func Fn9216(*base.Module, int32, int32, int32) int32
//go:linkname Fn9339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn9339
func Fn9339(*base.Module, int32, int32, int32)
//go:linkname Fn9400 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9400
func Fn9400(*base.Module, int32, int32, int32)
//go:linkname Fn9402 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn9402
func Fn9402(*base.Module, int32, int32, int32)
//go:linkname Fn9405 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn9405
func Fn9405(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9641
func Fn9641(*base.Module, int32, int32)
//go:linkname Fn9690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn9690
func Fn9690(*base.Module, int32, int32)
//go:linkname Fn9720 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn9720
func Fn9720(*base.Module, int32) int32
//go:linkname Fn9752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9752
func Fn9752(*base.Module, int32)
//go:linkname Fn9804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9804
func Fn9804(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10163
func Fn10163(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10190 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn10190
func Fn10190(*base.Module, int32, int32, int32)
//go:linkname Fn10191 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn10191
func Fn10191(*base.Module, int32, int32)
//go:linkname Fn10201 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10201
func Fn10201(*base.Module, int32, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10345 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn10345
func Fn10345(*base.Module, int32, int32, int32) int32
//go:linkname Fn10633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn10633
func Fn10633(*base.Module, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn11158
func Fn11158(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11177 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn11177
func Fn11177(*base.Module, int32, int32, int32)
//go:linkname Fn11178 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn11178
func Fn11178(*base.Module, int32, int32, int32)
//go:linkname Fn11185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn11185
func Fn11185(*base.Module, int32, int32) int32
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11505
func Fn11505(*base.Module, int32, int32)
//go:linkname Fn11533 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn11533
func Fn11533(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11534 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p24.Fn11534
func Fn11534(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11557 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn11557
func Fn11557(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn11558
func Fn11558(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12314 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12314
func Fn12314(*base.Module) int32
//go:linkname Fn12325 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn12325
func Fn12325(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12336
func Fn12336(*base.Module, int32, int32, int32) int32
//go:linkname Fn12373 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn12373
func Fn12373(*base.Module) int32
//go:linkname Fn12480 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12480
func Fn12480(*base.Module, int32) int32
//go:linkname Fn12489 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12489
func Fn12489(*base.Module, int32, int32) int32
//go:linkname Fn12490 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn12490
func Fn12490(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12491 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12491
func Fn12491(*base.Module, int32, int32, int32)
//go:linkname Fn12501 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn12501
func Fn12501(*base.Module, int32, int32, int32) int32
//go:linkname Fn12503 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn12503
func Fn12503(*base.Module, int32, int32) int32
//go:linkname Fn12504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12504
func Fn12504(*base.Module, int32) int32
//go:linkname Fn12505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn12505
func Fn12505(*base.Module, int32, int32) int32
//go:linkname Fn12508 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12508
func Fn12508(*base.Module, int32) int32
//go:linkname Fn12561 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12561
func Fn12561(*base.Module, float64, float64) float64
//go:linkname Fn12563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn12563
func Fn12563(*base.Module, float64, int32) int32
//go:linkname Fn12564 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12564
func Fn12564(*base.Module, float64, float64, int32) float64
//go:linkname Fn12566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12566
func Fn12566(*base.Module, float64) float64
//go:linkname Fn12574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12574
func Fn12574(*base.Module, float64) float64
//go:linkname Fn12578 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn12578
func Fn12578(*base.Module, float64) float64
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12700 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12700
func Fn12700(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12727 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
