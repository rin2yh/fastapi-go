//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn507
func Fn507(*base.Module, int32, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn561 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn561
func Fn561(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn643 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn643
func Fn643(*base.Module, int32, int32) int32
//go:linkname Fn739 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn739
func Fn739(*base.Module, int32, int32) int32
//go:linkname Fn742 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn742
func Fn742(*base.Module, int32, int32) int32
//go:linkname Fn745 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn745
func Fn745(*base.Module, int32, int32) int32
//go:linkname Fn858 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn858
func Fn858(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn874
func Fn874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1568 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1568
func Fn1568(*base.Module, int32, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1574
func Fn1574(*base.Module, int32, int32) int32
//go:linkname Fn1620 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn1620
func Fn1620(*base.Module, int32, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1681 github.com/rin2yh/fastapi-go/internal/guest/p40.Fn1681
func Fn1681(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1682 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn1682
func Fn1682(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1842 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1842
func Fn1842(*base.Module, int32) int32
//go:linkname Fn1843 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1843
func Fn1843(*base.Module, int32, int32) int32
//go:linkname Fn1868 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1868
func Fn1868(*base.Module, int32, int32, int32) int32
//go:linkname Fn1995 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn1995
func Fn1995(*base.Module, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2165
func Fn2165(*base.Module, int32, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2178 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2178
func Fn2178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2183 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2183
func Fn2183(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2207 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2207
func Fn2207(*base.Module, int32) int32
//go:linkname Fn2214 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2214
func Fn2214(*base.Module, int32, int32, int32)
//go:linkname Fn2215 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn2215
func Fn2215(*base.Module, int32)
//go:linkname Fn2219 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2219
func Fn2219(*base.Module, int32)
//go:linkname Fn2220 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2220
func Fn2220(*base.Module, int32)
//go:linkname Fn2222 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2222
func Fn2222(*base.Module, int32, int32, int32) int32
//go:linkname Fn2223 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2223
func Fn2223(*base.Module, int32, int32)
//go:linkname Fn2235 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn2235
func Fn2235(*base.Module, int32)
//go:linkname Fn2236 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn2236
func Fn2236(*base.Module, int32) int32
//go:linkname Fn2253 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn2253
func Fn2253(*base.Module, int32, int32)
//go:linkname Fn2259 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn2259
func Fn2259(*base.Module, int32, int32)
//go:linkname Fn2272 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2272
func Fn2272(*base.Module, int32, int32)
//go:linkname Fn2273 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2273
func Fn2273(*base.Module, int32, int32) int32
//go:linkname Fn2274 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn2274
func Fn2274(*base.Module, int32, int32)
//go:linkname Fn2275 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn2275
func Fn2275(*base.Module, int32, int32)
//go:linkname Fn2276 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn2276
func Fn2276(*base.Module, int32, int32)
//go:linkname Fn2277 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn2277
func Fn2277(*base.Module, int32, int32, int32)
//go:linkname Fn2307 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn2307
func Fn2307(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2367 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2367
func Fn2367(*base.Module, int32) int32
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2441 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2441
func Fn2441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2469 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2620 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn2620
func Fn2620(*base.Module, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2662 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn2662
func Fn2662(*base.Module, int32, int32) int32
//go:linkname Fn2979 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn2979
func Fn2979(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2984 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn2984
func Fn2984(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2985 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2985
func Fn2985(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2986 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn2986
func Fn2986(*base.Module, int32, int32, int32) int32
//go:linkname Fn2995 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn3035 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3035
func Fn3035(*base.Module) int32
//go:linkname Fn3039 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn3039
func Fn3039(*base.Module, int32) int32
//go:linkname Fn3040 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3040
func Fn3040(*base.Module, int32, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3043 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3043
func Fn3043(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3055 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3055
func Fn3055(*base.Module, int32, int32, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3074 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3074
func Fn3074(*base.Module, int32) int32
//go:linkname Fn3079 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3081 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3081
func Fn3081(*base.Module, int32, int32, int32) int32
//go:linkname Fn3086 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3086
func Fn3086(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3100 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3100
func Fn3100(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3101 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3101
func Fn3101(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn3111 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3111
func Fn3111(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3112 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn3112
func Fn3112(*base.Module, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3137 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3137
func Fn3137(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3138 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn3138
func Fn3138(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3170 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn3170
func Fn3170(*base.Module, int32, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3181
func Fn3181(*base.Module, int32) int32
//go:linkname Fn3232 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn3232
func Fn3232(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3233 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn3233
func Fn3233(*base.Module, int32, int32, int32)
//go:linkname Fn3234 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn3234
func Fn3234(*base.Module, int32, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3725 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn3725
func Fn3725(*base.Module, int32, int32, int32) int32
//go:linkname Fn3761 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3761
func Fn3761(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3777 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn3777
func Fn3777(*base.Module) int32
//go:linkname Fn3779 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3779
func Fn3779(*base.Module, int32) int32
//go:linkname Fn3780 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn3780
func Fn3780(*base.Module, int32, int32, int32) int32
//go:linkname Fn3783 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3783
func Fn3783(*base.Module, int32, int32) int32
//go:linkname Fn3791 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn3791
func Fn3791(*base.Module, int32) int32
//go:linkname Fn3798 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn3798
func Fn3798(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3799 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn3799
func Fn3799(*base.Module, int32, int32) int32
//go:linkname Fn3804 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3804
func Fn3804(*base.Module, int32) int32
//go:linkname Fn3805 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3805
func Fn3805(*base.Module, int32) int32
//go:linkname Fn3820 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3820
func Fn3820(*base.Module, int32, int32, int32) int32
//go:linkname Fn3961 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn3961
func Fn3961(*base.Module) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4106 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4106
func Fn4106(*base.Module, int32, int32, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4107
func Fn4107(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4108
func Fn4108(*base.Module, int32)
//go:linkname Fn4114 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4114
func Fn4114(*base.Module, int32, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4117
func Fn4117(*base.Module, int32, int32) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4118
func Fn4118(*base.Module, int32, int32)
//go:linkname Fn4120 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn4120
func Fn4120(*base.Module, int32, int32) int32
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
//go:linkname Fn4135 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4135
func Fn4135(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4214 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4214
func Fn4214(*base.Module, int32)
//go:linkname Fn4216 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4216
func Fn4216(*base.Module, int32) int32
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4224 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4224
func Fn4224(*base.Module, int32) int32
//go:linkname Fn4243 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4243
func Fn4243(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4353 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn4353
func Fn4353(*base.Module, int32, int32, int32) int32
//go:linkname Fn4354 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4354
func Fn4354(*base.Module, int32)
//go:linkname Fn4396 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn4396
func Fn4396(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4398 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn4398
func Fn4398(*base.Module, int32, int32, int32) int32
//go:linkname Fn4399 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn4399
func Fn4399(*base.Module, int32, int32, int32) int32
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4788 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4788
func Fn4788(*base.Module, int32) int32
//go:linkname Fn4842 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn4842
func Fn4842(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5254 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn5254
func Fn5254(*base.Module, int32, int32, int32) int32
//go:linkname Fn5613 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn5613
func Fn5613(*base.Module, int32) int64
//go:linkname Fn5616 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn5616
func Fn5616(*base.Module, int32, int32) int32
//go:linkname Fn6716 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn6716
func Fn6716(*base.Module, int32, int32) int32
//go:linkname Fn6747 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn6747
func Fn6747(*base.Module, int32, int32, int32) int32
//go:linkname Fn8082 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn8082
func Fn8082(*base.Module, int32)
//go:linkname Fn8104 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn8104
func Fn8104(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8250 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn8250
func Fn8250(*base.Module, int32) int32
//go:linkname Fn8251 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn8251
func Fn8251(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8341 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn8341
func Fn8341(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8344 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8344
func Fn8344(*base.Module, int32, int32)
//go:linkname Fn8345 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn8345
func Fn8345(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8539 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8539
func Fn8539(*base.Module, int32)
//go:linkname Fn8558 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8558
func Fn8558(*base.Module)
//go:linkname Fn8559 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8559
func Fn8559(*base.Module, int32)
//go:linkname Fn8560 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8560
func Fn8560(*base.Module, int32, int32)
//go:linkname Fn8561 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8561
func Fn8561(*base.Module, int32)
//go:linkname Fn8562 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8562
func Fn8562(*base.Module, int32, int32, int32)
//go:linkname Fn8565 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8565
func Fn8565(*base.Module, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8566
func Fn8566(*base.Module, int32, int32)
//go:linkname Fn8568 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8568
func Fn8568(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8586 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8586
func Fn8586(*base.Module, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8606 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8606
func Fn8606(*base.Module, int32, int32, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8637 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8637
func Fn8637(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8984
func Fn8984(*base.Module, int32) int32
//go:linkname Fn9149 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9149
func Fn9149(*base.Module, int32, int32) int32
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9155 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn9155
func Fn9155(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9186 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9186
func Fn9186(*base.Module, int32, int32)
//go:linkname Fn9187 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn9187
func Fn9187(*base.Module, int32, int32, int32)
//go:linkname Fn9209 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9209
func Fn9209(*base.Module, int32, int32, int32) int32
//go:linkname Fn9522 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn9522
func Fn9522(*base.Module, int32, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9711 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9711
func Fn9711(*base.Module, int32, int32, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10471 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn10471
func Fn10471(*base.Module, int32)
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10590 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10590
func Fn10590(*base.Module, int32, int32, int32) int32
//go:linkname Fn10617 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10617
func Fn10617(*base.Module, int32)
//go:linkname Fn10619 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn10619
func Fn10619(*base.Module, int32, int32) int32
//go:linkname Fn10979 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn10979
func Fn10979(*base.Module, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11118 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11118
func Fn11118(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11154 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11154
func Fn11154(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11196 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn11196
func Fn11196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11389 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn11389
func Fn11389(*base.Module, int32) int32
//go:linkname Fn11390 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11390
func Fn11390(*base.Module, int32)
//go:linkname Fn11403 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn11403
func Fn11403(*base.Module, int32, int32)
//go:linkname Fn11404 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn11404
func Fn11404(*base.Module, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11407 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11407
func Fn11407(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11701 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn11701
func Fn11701(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11702 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn11702
func Fn11702(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11703 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn11703
func Fn11703(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11705 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn11705
func Fn11705(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12062 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12062
func Fn12062(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12313 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12313
func Fn12313(*base.Module) int32
//go:linkname Fn12323 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12323
func Fn12323(*base.Module, int32, int32) int32
//go:linkname Fn12324 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn12324
func Fn12324(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12341 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12341
func Fn12341(*base.Module, int32, int64, int32) int32
//go:linkname Fn12372 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn12372
func Fn12372(*base.Module) int32
//go:linkname Fn12545 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12545
func Fn12545(*base.Module) int32
//go:linkname Fn12622 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12622
func Fn12622(*base.Module, int32) int32
//go:linkname Fn12633 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12633
func Fn12633(*base.Module, int32, int32, int32) int32
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12691 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12691
func Fn12691(*base.Module, int32, int32) int32
//go:linkname Fn12716 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12716
func Fn12716(*base.Module, int32, int32, int32) int32
//go:linkname Fn12721 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12721
func Fn12721(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12724 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12724
func Fn12724(*base.Module, int32)
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12730
func Fn12730(*base.Module, int32, int32) int32
