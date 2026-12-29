//go:build !arm64 && !amd64

package p102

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
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn75 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn85 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn85
func Fn85(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn118 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn171 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn210 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn213 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn213
func Fn213(*base.Module, int32) int32
//go:linkname Fn269 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn269
func Fn269(*base.Module, int32) int32
//go:linkname Fn334 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn334
func Fn334(*base.Module, int32) int32
//go:linkname Fn344 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn344
func Fn344(*base.Module, int32) int32
//go:linkname Fn351 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn351
func Fn351(*base.Module, int32) int32
//go:linkname Fn382 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn382
func Fn382(*base.Module, int32) int32
//go:linkname Fn390 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn390
func Fn390(*base.Module, int32) int32
//go:linkname Fn395 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn395
func Fn395(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn505 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn644 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn644
func Fn644(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn850 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn882 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn882
func Fn882(*base.Module, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1550 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1550
func Fn1550(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1558 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1646 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1650 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1650
func Fn1650(*base.Module, int64) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1669 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1686 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn1686
func Fn1686(*base.Module, int32, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1778 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1778
func Fn1778(*base.Module, int32, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1793 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1793
func Fn1793(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn2009 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn2009
func Fn2009(*base.Module, int32, int32, int32) int32
//go:linkname Fn2045 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn2045
func Fn2045(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2138 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn2138
func Fn2138(*base.Module, int32) int32
//go:linkname Fn2141 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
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
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2171 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2179 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2179
func Fn2179(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2358 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32) int32
//go:linkname Fn2359 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2359
func Fn2359(*base.Module, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2366 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2366
func Fn2366(*base.Module, int32) int32
//go:linkname Fn2372 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2468 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2468
func Fn2468(*base.Module, int32, int32) int32
//go:linkname Fn2539 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2539
func Fn2539(*base.Module, int32) int32
//go:linkname Fn2540 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2540
func Fn2540(*base.Module, int32, int32, int32)
//go:linkname Fn2574 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2608 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2619 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2619
func Fn2619(*base.Module, int32) int32
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2642 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn2642
func Fn2642(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2678 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2678
func Fn2678(*base.Module, int32) int32
//go:linkname Fn2703 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2703
func Fn2703(*base.Module, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2995 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn2995
func Fn2995(*base.Module, int32) int32
//go:linkname Fn2996 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3004 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3004
func Fn3004(*base.Module, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3012 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3012
func Fn3012(*base.Module, int32) int32
//go:linkname Fn3039 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3039
func Fn3039(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3047 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn3047
func Fn3047(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3057 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3057
func Fn3057(*base.Module, int32, int32) int32
//go:linkname Fn3058 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3058
func Fn3058(*base.Module, int32, int32) int32
//go:linkname Fn3061 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3061
func Fn3061(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3074 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn3074
func Fn3074(*base.Module, int32, int32) int32
//go:linkname Fn3082 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3082
func Fn3082(*base.Module, int32, int32, int32) int32
//go:linkname Fn3092 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn3092
func Fn3092(*base.Module, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn3093
func Fn3093(*base.Module, int32, int32, int32) int32
//go:linkname Fn3094 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3094
func Fn3094(*base.Module, int32) int32
//go:linkname Fn3105 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn3105
func Fn3105(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3115 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3115
func Fn3115(*base.Module, int32) int32
//go:linkname Fn3123 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3123
func Fn3123(*base.Module, int32, int32, int32) int32
//go:linkname Fn3124 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3124
func Fn3124(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3367 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn3367
func Fn3367(*base.Module, int32)
//go:linkname Fn3490 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn3490
func Fn3490(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3517 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3517
func Fn3517(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3604 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3604
func Fn3604(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3792 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn3792
func Fn3792(*base.Module, int32) int32
//go:linkname Fn4027 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4027
func Fn4027(*base.Module, int32, int32, int32) int32
//go:linkname Fn4034 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn4034
func Fn4034(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4037 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn4037
func Fn4037(*base.Module, int32, int32, int32) int32
//go:linkname Fn4047 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4047
func Fn4047(*base.Module, int32) int32
//go:linkname Fn4050 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4050
func Fn4050(*base.Module, int32, int32) int32
//go:linkname Fn4071 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4071
func Fn4071(*base.Module, int32)
//go:linkname Fn4100 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4100
func Fn4100(*base.Module, int32, int32)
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
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4120 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4120
func Fn4120(*base.Module, int32, int32, int32)
//go:linkname Fn4122 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4133 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4139 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4141 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4141
func Fn4141(*base.Module, int32) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4187 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4187
func Fn4187(*base.Module, int32) int32
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4219
func Fn4219(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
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
//go:linkname Fn4282 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4282
func Fn4282(*base.Module, int32) int32
//go:linkname Fn4294 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn4294
func Fn4294(*base.Module, int32, int32, int32) int32
//go:linkname Fn4398 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn4398
func Fn4398(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4611 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4623 github.com/rin2yh/fastapi-go/internal/guest/p37.Fn4623
func Fn4623(*base.Module, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4665 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4665
func Fn4665(*base.Module, int32, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4699 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4699
func Fn4699(*base.Module, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4789 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4789
func Fn4789(*base.Module, int32) int32
//go:linkname Fn4805 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4821 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4821
func Fn4821(*base.Module, int32)
//go:linkname Fn4829 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn4836 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn4836
func Fn4836(*base.Module, int32, int32)
//go:linkname Fn4839 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn4839
func Fn4839(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5019 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5019
func Fn5019(*base.Module, int32, int32, int32) int32
//go:linkname Fn5122 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5122
func Fn5122(*base.Module, int32)
//go:linkname Fn5171 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn5171
func Fn5171(*base.Module, int32, int32, int32) int32
//go:linkname Fn5202 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn5202
func Fn5202(*base.Module, int32, int32) float64
//go:linkname Fn5205 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn5205
func Fn5205(*base.Module, int32, int32) int32
//go:linkname Fn5224 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn5224
func Fn5224(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5226 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn5226
func Fn5226(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5250 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn5250
func Fn5250(*base.Module, int32, int32, int32) int32
//go:linkname Fn6695 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6695
func Fn6695(*base.Module, int32, int32) int32
//go:linkname Fn6804 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn6804
func Fn6804(*base.Module, int32) int32
//go:linkname Fn6805 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn6805
func Fn6805(*base.Module, int32) int32
//go:linkname Fn6806 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn6806
func Fn6806(*base.Module, int32) int32
//go:linkname Fn6888 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn6888
func Fn6888(*base.Module, int32, int32, int32, int32, int32, int64, int32) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn6923
func Fn6923(*base.Module) int32
//go:linkname Fn6924 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn6953 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6954 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6954
func Fn6954(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7010 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn7010
func Fn7010(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7123 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7123
func Fn7123(*base.Module, int32)
//go:linkname Fn7666 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn7666
func Fn7666(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn8563 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8563
func Fn8563(*base.Module, int32, int32, int32)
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
//go:linkname Fn8614 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8614
func Fn8614(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8622 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8622
func Fn8622(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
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
//go:linkname Fn8741 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8741
func Fn8741(*base.Module, int32, int32, int32)
//go:linkname Fn8796 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8796
func Fn8796(*base.Module, int32, int32)
//go:linkname Fn8811 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8811
func Fn8811(*base.Module, int32, int32) int32
//go:linkname Fn8812 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8812
func Fn8812(*base.Module, int32, int32, int32) int32
//go:linkname Fn8815 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8815
func Fn8815(*base.Module) int32
//go:linkname Fn8897 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8897
func Fn8897(*base.Module, int32, int32) int32
//go:linkname Fn8968 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8968
func Fn8968(*base.Module, int32)
//go:linkname Fn8994 github.com/rin2yh/fastapi-go/internal/guest/p10.Fn8994
func Fn8994(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8995 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn8995
func Fn8995(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9008 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9008
func Fn9008(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9044 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9044
func Fn9044(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9145 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn9145
func Fn9145(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9147 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9147
func Fn9147(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9148 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9148
func Fn9148(*base.Module, int32, int32)
//go:linkname Fn9162 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9162
func Fn9162(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9213 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9213
func Fn9213(*base.Module, int32, int32, int32) int32
//go:linkname Fn9231 github.com/rin2yh/fastapi-go/internal/guest/p20.Fn9231
func Fn9231(*base.Module, int32, int32) int32
//go:linkname Fn9276 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9276
func Fn9276(*base.Module, int32, int32) int32
//go:linkname Fn9297 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9297
func Fn9297(*base.Module, int32, int32) int32
//go:linkname Fn9315 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9315
func Fn9315(*base.Module, int32, int32) int32
//go:linkname Fn9354 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9354
func Fn9354(*base.Module, int32)
//go:linkname Fn9355 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9355
func Fn9355(*base.Module, int32)
//go:linkname Fn9374 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn9374
func Fn9374(*base.Module, int32, int32) int32
//go:linkname Fn9488 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn9488
func Fn9488(*base.Module, int32, int32)
//go:linkname Fn9594 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9594
func Fn9594(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9642 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9642
func Fn9642(*base.Module, int32)
//go:linkname Fn9703 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9703
func Fn9703(*base.Module, int32, int32)
//go:linkname Fn9802 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9802
func Fn9802(*base.Module, int32, int32)
//go:linkname Fn9876 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn9876
func Fn9876(*base.Module, int32, int32) int32
//go:linkname Fn9889 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9889
func Fn9889(*base.Module, int32, int32) int32
//go:linkname Fn9909 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9909
func Fn9909(*base.Module, int32, int32) int32
//go:linkname Fn9917 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn9917
func Fn9917(*base.Module, int32, int32) int32
//go:linkname Fn9920 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9920
func Fn9920(*base.Module, int32, int32) int32
//go:linkname Fn9922 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9922
func Fn9922(*base.Module, int32, int32) int32
//go:linkname Fn9932 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9932
func Fn9932(*base.Module, int32, int32) int32
//go:linkname Fn9939 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9939
func Fn9939(*base.Module, int32, int32) int32
//go:linkname Fn9948 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9948
func Fn9948(*base.Module, int32, int32) int32
//go:linkname Fn9960 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn9960
func Fn9960(*base.Module, int32, int32) int32
//go:linkname Fn9965 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9965
func Fn9965(*base.Module, int32, int32) int32
//go:linkname Fn9986 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn9986
func Fn9986(*base.Module, int32, int32) int32
//go:linkname Fn10200 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10200
func Fn10200(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11157 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11157
func Fn11157(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11599 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn11599
func Fn11599(*base.Module, int32)
//go:linkname Fn11600 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11600
func Fn11600(*base.Module, int32)
//go:linkname Fn11736 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn11736
func Fn11736(*base.Module, int32, int32) int32
//go:linkname Fn11751 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn11751
func Fn11751(*base.Module, int32, int32) int32
//go:linkname Fn11752 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn11752
func Fn11752(*base.Module, int32, int32) int32
//go:linkname Fn11767 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11767
func Fn11767(*base.Module, int32, int32) int32
//go:linkname Fn11781 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11781
func Fn11781(*base.Module, int32, int32) int32
//go:linkname Fn12336 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12336
func Fn12336(*base.Module, int32, int32, int32) int32
//go:linkname Fn12346 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12346
func Fn12346(*base.Module, int32, int32) int32
//go:linkname Fn12347 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12347
func Fn12347(*base.Module, int32, int32) int32
//go:linkname Fn12348 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12348
func Fn12348(*base.Module, int32, int32) int32
//go:linkname Fn12423 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12423
func Fn12423(*base.Module, int32, int32, int32) int32
//go:linkname Fn12454 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12454
func Fn12454(*base.Module, int32, int32, int32) int32
//go:linkname Fn12480 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12480
func Fn12480(*base.Module, int32) int32
//go:linkname Fn12481 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12481
func Fn12481(*base.Module, int32) int32
//go:linkname Fn12489 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12489
func Fn12489(*base.Module, int32, int32) int32
//go:linkname Fn12491 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12491
func Fn12491(*base.Module, int32, int32, int32)
//go:linkname Fn12492 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12492
func Fn12492(*base.Module, int32, int32, int32)
//go:linkname Fn12505 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn12505
func Fn12505(*base.Module, int32, int32) int32
//go:linkname Fn12550 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn12550
func Fn12550(*base.Module, int32, int32) int32
//go:linkname Fn12581 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12581
func Fn12581(*base.Module, float64, int32) float64
//go:linkname Fn12596 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12596
func Fn12596(*base.Module, float64, int32) float64
//go:linkname Fn12625 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12646 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12649 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12649
func Fn12649(*base.Module) int32
//go:linkname Fn12650 github.com/rin2yh/fastapi-go/internal/guest/p17.Fn12650
func Fn12650(*base.Module)
//go:linkname Fn12657 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12661 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12661
func Fn12661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12699 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12699
func Fn12699(*base.Module, int32, int32) int32
//go:linkname Fn12700 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12700
func Fn12700(*base.Module, int32) int32
//go:linkname Fn12702 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12702
func Fn12702(*base.Module, int32, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12727 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12728 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
