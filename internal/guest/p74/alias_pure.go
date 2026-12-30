//go:build !arm64 && !amd64

package p74

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn68 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn142 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn209 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn209
func Fn209(*base.Module, int32) int32
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn261 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn261
func Fn261(*base.Module, int32) int32
//go:linkname Fn450 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn450
func Fn450(*base.Module, int32, int32) int32
//go:linkname Fn486 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn486
func Fn486(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn495 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn495
func Fn495(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn496 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn496
func Fn496(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn508 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn508
func Fn508(*base.Module, int32, int32, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn512 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn512
func Fn512(*base.Module, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn566
func Fn566(*base.Module, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn577 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn577
func Fn577(*base.Module, int32, int32) int32
//go:linkname Fn640 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn640
func Fn640(*base.Module, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn867
func Fn867(*base.Module, int32, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn925 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn925
func Fn925(*base.Module, int32, int32, int32) int32
//go:linkname Fn927 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn927
func Fn927(*base.Module, int32, int32) int32
//go:linkname Fn948 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn948
func Fn948(*base.Module, int32) int32
//go:linkname Fn950 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn950
func Fn950(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1146 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn1146
func Fn1146(*base.Module, int32, int32) int32
//go:linkname Fn1402 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1402
func Fn1402(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1690
func Fn1690(*base.Module, int64) int32
//go:linkname Fn1695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1695
func Fn1695(*base.Module, int32, int32) float64
//go:linkname Fn1703 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn1703
func Fn1703(*base.Module, int32, int64) int32
//go:linkname Fn1710 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn1710
func Fn1710(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1712 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1712
func Fn1712(*base.Module, int32, int32) int32
//go:linkname Fn1713 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn1713
func Fn1713(*base.Module, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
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
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1822 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1822
func Fn1822(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1839 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1839
func Fn1839(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1897 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn1897
func Fn1897(*base.Module, int32, int32, int32) int32
//go:linkname Fn2091 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2091
func Fn2091(*base.Module, int32) int32
//go:linkname Fn2105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2106
func Fn2106(*base.Module, int32) int32
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn2161
func Fn2161(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2180 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn2180
func Fn2180(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2461 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2617
func Fn2617(*base.Module, int32, int32) int32
//go:linkname Fn2618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2618
func Fn2618(*base.Module, int32)
//go:linkname Fn2619 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2619
func Fn2619(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn2632
func Fn2632(*base.Module, int32, int32, int32) int32
//go:linkname Fn2642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn2642
func Fn2642(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2678
func Fn2678(*base.Module, int32) int32
//go:linkname Fn2744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn2744
func Fn2744(*base.Module, int32, int32, int32) int32
//go:linkname Fn2992 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn2992
func Fn2992(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3019 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3019
func Fn3019(*base.Module, int32) int32
//go:linkname Fn3036 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3036
func Fn3036(*base.Module) int32
//go:linkname Fn3040 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn3040
func Fn3040(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3043 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn3043
func Fn3043(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3044 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3044
func Fn3044(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn3049 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3056 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3076 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn3076
func Fn3076(*base.Module, int32) int32
//go:linkname Fn3078 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn3078
func Fn3078(*base.Module, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3099 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn3099
func Fn3099(*base.Module, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3123 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3123
func Fn3123(*base.Module, int32, int32, int32) int32
//go:linkname Fn3169 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn3169
func Fn3169(*base.Module, int32, int32) int32
//go:linkname Fn3176 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn3176
func Fn3176(*base.Module, int32, int32)
//go:linkname Fn3182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3603 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3603
func Fn3603(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn3726
func Fn3726(*base.Module, int32, int32, int32) int32
//go:linkname Fn3752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn3752
func Fn3752(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3776
func Fn3776(*base.Module) int32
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
//go:linkname Fn4120 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn4120
func Fn4120(*base.Module, int32, int32, int32)
//go:linkname Fn4121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32, int32) int32
//go:linkname Fn4122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4131 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4131
func Fn4131(*base.Module, int32)
//go:linkname Fn4135 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4135
func Fn4135(*base.Module, int32, int32, int32) int32
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4190 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4190
func Fn4190(*base.Module, int32) int32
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
//go:linkname Fn4245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4397 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn4397
func Fn4397(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4403 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn4403
func Fn4403(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4453 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn4453
func Fn4453(*base.Module, int32, int32, int32) int32
//go:linkname Fn4506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4506
func Fn4506(*base.Module, int32, int32, int32) int32
//go:linkname Fn4647 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn5136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn5136
func Fn5136(*base.Module, int32) int32
//go:linkname Fn5144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn5144
func Fn5144(*base.Module, int32, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn5197
func Fn5197(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn5298 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn5298
func Fn5298(*base.Module, int32) int32
//go:linkname Fn5715 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn5715
func Fn5715(*base.Module, int32) int32
//go:linkname Fn6206 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn6206
func Fn6206(*base.Module, int32, int32, int32) int32
//go:linkname Fn6519 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn6519
func Fn6519(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6521 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn6521
func Fn6521(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6784 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn6784
func Fn6784(*base.Module, int32) int32
//go:linkname Fn6953 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8078 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn8078
func Fn8078(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8082 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn8082
func Fn8082(*base.Module, int32, int32, int32) int32
//go:linkname Fn8112 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8112
func Fn8112(*base.Module, int32)
//go:linkname Fn8114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn8114
func Fn8114(*base.Module, int32, int32, int32)
//go:linkname Fn8122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8122
func Fn8122(*base.Module, int32)
//go:linkname Fn8124 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn8124
func Fn8124(*base.Module, int32, int32, int32)
//go:linkname Fn8125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn8125
func Fn8125(*base.Module, int32, int64, int32, int32)
//go:linkname Fn8132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn8132
func Fn8132(*base.Module, int32)
//go:linkname Fn8133 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8133
func Fn8133(*base.Module, int32, int32, int32)
//go:linkname Fn8137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn8137
func Fn8137(*base.Module, int32)
//go:linkname Fn8138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8138
func Fn8138(*base.Module, int32, int32, int32)
//go:linkname Fn8141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8141
func Fn8141(*base.Module, int32)
//go:linkname Fn8142 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8142
func Fn8142(*base.Module, int32, int32, int32)
//go:linkname Fn8146 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8146
func Fn8146(*base.Module, int32)
//go:linkname Fn8147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8147
func Fn8147(*base.Module, int32, int32, int32)
//go:linkname Fn8156 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn8156
func Fn8156(*base.Module, int32, int32, int32)
//go:linkname Fn8158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn8158
func Fn8158(*base.Module, int32, int32, int32)
//go:linkname Fn8165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn8165
func Fn8165(*base.Module, int32, int32, int32)
//go:linkname Fn8167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn8167
func Fn8167(*base.Module, int32, int32, int32)
//go:linkname Fn8168 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8168
func Fn8168(*base.Module, int32, int32)
//go:linkname Fn8169 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn8169
func Fn8169(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8175 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn8175
func Fn8175(*base.Module, int32, int32, int32) int32
//go:linkname Fn8184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn8184
func Fn8184(*base.Module, int32, int32, int32)
//go:linkname Fn8185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn8185
func Fn8185(*base.Module, int32, int32, int32)
//go:linkname Fn8186 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8186
func Fn8186(*base.Module, int32, int32, int32)
//go:linkname Fn8187 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn8187
func Fn8187(*base.Module, int32, int32, int32)
//go:linkname Fn8188 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8188
func Fn8188(*base.Module, int32, int32, int32)
//go:linkname Fn8189 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn8189
func Fn8189(*base.Module, int32, int32, int32, int64, int32, int32)
//go:linkname Fn8200 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn8200
func Fn8200(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8201 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn8201
func Fn8201(*base.Module, int32, int32, int32)
//go:linkname Fn8202 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8202
func Fn8202(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8212 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8212
func Fn8212(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8214 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8214
func Fn8214(*base.Module, int32, int64)
//go:linkname Fn8243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8243
func Fn8243(*base.Module, int32, int32, int32) int32
//go:linkname Fn8329 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn8329
func Fn8329(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8335 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8335
func Fn8335(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn8346
func Fn8346(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8354 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn8354
func Fn8354(*base.Module, int32) int64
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
//go:linkname Fn8599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8599
func Fn8599(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8609 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn8609
func Fn8609(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8611
func Fn8611(*base.Module, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8634
func Fn8634(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn8810 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn8810
func Fn8810(*base.Module, int32, int32)
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8830 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn8830
func Fn8830(*base.Module, int32, int32, int32)
//go:linkname Fn8832 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn8832
func Fn8832(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8847 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn8847
func Fn8847(*base.Module, int32, int32)
//go:linkname Fn8868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8868
func Fn8868(*base.Module, int32)
//go:linkname Fn8891 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn8891
func Fn8891(*base.Module, int32, int32) int32
//go:linkname Fn8991 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8991
func Fn8991(*base.Module, int32) int32
//go:linkname Fn9035 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9035
func Fn9035(*base.Module, int32)
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9216
func Fn9216(*base.Module, int32, int32, int32) int32
//go:linkname Fn9339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn9339
func Fn9339(*base.Module, int32, int32, int32)
//go:linkname Fn9350 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9350
func Fn9350(*base.Module, int32, int32, int32)
//go:linkname Fn9427 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9427
func Fn9427(*base.Module, int32, int32)
//go:linkname Fn9433 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn9433
func Fn9433(*base.Module, int32, int32, int32)
//go:linkname Fn9434 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9434
func Fn9434(*base.Module, int32, int32)
//go:linkname Fn9436 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn9436
func Fn9436(*base.Module, int32, int32)
//go:linkname Fn9752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9752
func Fn9752(*base.Module, int32)
//go:linkname Fn9804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9804
func Fn9804(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn9805
func Fn9805(*base.Module, int32, int32)
//go:linkname Fn9890 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn9890
func Fn9890(*base.Module, int32, int32) int32
//go:linkname Fn10106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10106
func Fn10106(*base.Module, int32, int32)
//go:linkname Fn10195 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn10195
func Fn10195(*base.Module, int32, int32, int32)
//go:linkname Fn10196 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn10196
func Fn10196(*base.Module, int32, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10249 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10249
func Fn10249(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10252 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10252
func Fn10252(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10369 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn10369
func Fn10369(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10370 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn10370
func Fn10370(*base.Module, int32, int32)
//go:linkname Fn10416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10416
func Fn10416(*base.Module, int32, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn10563
func Fn10563(*base.Module, int32, int32)
//go:linkname Fn10570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn10570
func Fn10570(*base.Module, int32, int32, int32)
//go:linkname Fn10576 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn10576
func Fn10576(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn10728
func Fn10728(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn11158
func Fn11158(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11378 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn11378
func Fn11378(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11379 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn11379
func Fn11379(*base.Module, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11584 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn11584
func Fn11584(*base.Module, int32)
//go:linkname Fn11704 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn11704
func Fn11704(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11706 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn11706
func Fn11706(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11712 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn11712
func Fn11712(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12203
func Fn12203(*base.Module, int32, int32, int32)
//go:linkname Fn12274 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn12274
func Fn12274(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12277 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn12277
func Fn12277(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12290 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn12290
func Fn12290(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12315 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12315
func Fn12315(*base.Module, int32)
//go:linkname Fn12336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12336
func Fn12336(*base.Module, int32, int32, int32) int32
//go:linkname Fn12342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12342
func Fn12342(*base.Module, int32, int64, int32) int32
//go:linkname Fn12438 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn12438
func Fn12438(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn12460
func Fn12460(*base.Module)
//go:linkname Fn12462 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12462
func Fn12462(*base.Module, int32)
//go:linkname Fn12581 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12581
func Fn12581(*base.Module, float64, int32) float64
//go:linkname Fn12583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12583
func Fn12583(*base.Module, float64, int32) float64
//go:linkname Fn12596 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12596
func Fn12596(*base.Module, float64, int32) float64
//go:linkname Fn12621 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12621
func Fn12621(*base.Module)
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12626 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12626
func Fn12626(*base.Module, int32)
//go:linkname Fn12634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12644
func Fn12644(*base.Module, int32)
//go:linkname Fn12648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12648
func Fn12648(*base.Module, int32) int32
//go:linkname Fn12660 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12660
func Fn12660(*base.Module, int32, int32) int32
//go:linkname Fn12681 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23.Fn12681
func Fn12681(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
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
//go:linkname Fn12727 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
