//go:build !arm64 && !amd64

package p103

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
//go:linkname Fn76 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn98 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn98
func Fn98(*base.Module, int32, int32, int32) int32
//go:linkname Fn118 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn307 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn307
func Fn307(*base.Module, int32) int32
//go:linkname Fn408 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn408
func Fn408(*base.Module, int32) int32
//go:linkname Fn409 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn409
func Fn409(*base.Module, int32) int32
//go:linkname Fn410 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn410
func Fn410(*base.Module, int32) int32
//go:linkname Fn505 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn508 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn508
func Fn508(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn559 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn559
func Fn559(*base.Module, int32) int32
//go:linkname Fn565 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn565
func Fn565(*base.Module, int32) int32
//go:linkname Fn569 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn569
func Fn569(*base.Module, int32, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn574 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn574
func Fn574(*base.Module, int32, int32) int32
//go:linkname Fn586 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn600 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn600
func Fn600(*base.Module, int32) int32
//go:linkname Fn644 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn644
func Fn644(*base.Module, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn850 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn851 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn851
func Fn851(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn861
func Fn861(*base.Module, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn865 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn865
func Fn865(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1113 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn1113
func Fn1113(*base.Module, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1259 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1259
func Fn1259(*base.Module, int32) int32
//go:linkname Fn1285 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn1285
func Fn1285(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1322 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1322
func Fn1322(*base.Module, int32) int32
//go:linkname Fn1395 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1395
func Fn1395(*base.Module, int32) int32
//go:linkname Fn1401 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1401
func Fn1401(*base.Module, int32) int32
//go:linkname Fn1414 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn1414
func Fn1414(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1558 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1567 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1569 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1569
func Fn1569(*base.Module, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn1574
func Fn1574(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1576 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn1576
func Fn1576(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1661 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn1661
func Fn1661(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1665 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1665
func Fn1665(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1673 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1673
func Fn1673(*base.Module, int32, int32) int64
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1821 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1821
func Fn1821(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1839 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1839
func Fn1839(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1959 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1959
func Fn1959(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1960 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1960
func Fn1960(*base.Module, int32, int32, int32) int32
//go:linkname Fn2004 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn2004
func Fn2004(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2009 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn2009
func Fn2009(*base.Module, int32, int32, int32) int32
//go:linkname Fn2045 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn2045
func Fn2045(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2046 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2046
func Fn2046(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2147 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2147
func Fn2147(*base.Module, int32) int32
//go:linkname Fn2149 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2149
func Fn2149(*base.Module, int32)
//go:linkname Fn2150 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn2150
func Fn2150(*base.Module, int32) int32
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
//go:linkname Fn2171 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2216 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn2216
func Fn2216(*base.Module, int32)
//go:linkname Fn2217 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2217
func Fn2217(*base.Module, int32, int32, int32)
//go:linkname Fn2250 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn2250
func Fn2250(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2252 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn2252
func Fn2252(*base.Module, int32, int32)
//go:linkname Fn2262 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn2262
func Fn2262(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2274 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2274
func Fn2274(*base.Module, int32, int32) int32
//go:linkname Fn2275 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn2275
func Fn2275(*base.Module, int32, int32)
//go:linkname Fn2276 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn2276
func Fn2276(*base.Module, int32, int32)
//go:linkname Fn2277 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn2277
func Fn2277(*base.Module, int32, int32)
//go:linkname Fn2300 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn2300
func Fn2300(*base.Module, int32)
//go:linkname Fn2308 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn2308
func Fn2308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2358 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32) int32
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
//go:linkname Fn2369 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn2369
func Fn2369(*base.Module, int32, int32, int32)
//go:linkname Fn2372 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2375 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2375
func Fn2375(*base.Module, int32)
//go:linkname Fn2416 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2416
func Fn2416(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2442 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2484 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2484
func Fn2484(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2635 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2635
func Fn2635(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2663 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn2663
func Fn2663(*base.Module, int32, int32) int32
//go:linkname Fn2676 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn2676
func Fn2676(*base.Module, int32, int32, int32) int32
//go:linkname Fn2996 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn3042 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3043 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn3043
func Fn3043(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3047 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn3047
func Fn3047(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3056 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3076 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn3076
func Fn3076(*base.Module, int32) int32
//go:linkname Fn3079 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3090 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn3090
func Fn3090(*base.Module, int32, int32, int32) int32
//go:linkname Fn3092 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn3092
func Fn3092(*base.Module, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn3093
func Fn3093(*base.Module, int32, int32, int32) int32
//go:linkname Fn3094 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3094
func Fn3094(*base.Module, int32) int32
//go:linkname Fn3097 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3097
func Fn3097(*base.Module, int32, int32, int32) int32
//go:linkname Fn3098 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn3098
func Fn3098(*base.Module, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3126 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn3126
func Fn3126(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3163 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3163
func Fn3163(*base.Module, int32, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3172 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3172
func Fn3172(*base.Module, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3310 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn3310
func Fn3310(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3367 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn3367
func Fn3367(*base.Module, int32)
//go:linkname Fn3416 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3421 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3421
func Fn3421(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3517 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3517
func Fn3517(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3641 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3641
func Fn3641(*base.Module, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3792 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn3792
func Fn3792(*base.Module, int32) int32
//go:linkname Fn3805 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3805
func Fn3805(*base.Module, int32) int32
//go:linkname Fn3828 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3830 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn3830
func Fn3830(*base.Module, int32, int32) int32
//go:linkname Fn3914 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3914
func Fn3914(*base.Module, int32, int32) int32
//go:linkname Fn3915 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3915
func Fn3915(*base.Module, int32, int32) int32
//go:linkname Fn3916 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3916
func Fn3916(*base.Module, int32, int32, int32) int32
//go:linkname Fn3941 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3941
func Fn3941(*base.Module, int32) int32
//go:linkname Fn4009 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn4009
func Fn4009(*base.Module, int32)
//go:linkname Fn4010 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4010
func Fn4010(*base.Module, int32)
//go:linkname Fn4047 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4047
func Fn4047(*base.Module, int32) int32
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4111 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4111
func Fn4111(*base.Module, int32, int32)
//go:linkname Fn4114 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4114
func Fn4114(*base.Module, int32)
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
//go:linkname Fn4134 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn4134
func Fn4134(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4139 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4141 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4141
func Fn4141(*base.Module, int32) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4207 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn4207
func Fn4207(*base.Module, int32, int32, int32) int32
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4268 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4268
func Fn4268(*base.Module, int32)
//go:linkname Fn4269 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4269
func Fn4269(*base.Module, int32, int32, int32)
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4353 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn4353
func Fn4353(*base.Module, int32) int32
//go:linkname Fn4396 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4542 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4542
func Fn4542(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4601 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4601
func Fn4601(*base.Module, int32)
//go:linkname Fn4610 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4611 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4651 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4651
func Fn4651(*base.Module, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4776 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4776
func Fn4776(*base.Module, int32) int64
//go:linkname Fn4789 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4789
func Fn4789(*base.Module, int32) int32
//go:linkname Fn4805 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn4879 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn4879
func Fn4879(*base.Module, int64, int32, int32, int32)
//go:linkname Fn4956 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn4956
func Fn4956(*base.Module, int32, int32) int32
//go:linkname Fn4994 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4994
func Fn4994(*base.Module, int32, int32) int32
//go:linkname Fn4997 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4997
func Fn4997(*base.Module, int32, int32, int32) int32
//go:linkname Fn4998 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn4998
func Fn4998(*base.Module, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5024 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn5024
func Fn5024(*base.Module, int32, int32) int32
//go:linkname Fn5115 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5115
func Fn5115(*base.Module) int32
//go:linkname Fn5122 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5122
func Fn5122(*base.Module, int32)
//go:linkname Fn5124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5124
func Fn5124(*base.Module, int32)
//go:linkname Fn5125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5174 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn5174
func Fn5174(*base.Module, int32, int32)
//go:linkname Fn5220 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5220
func Fn5220(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5222 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5222
func Fn5222(*base.Module) int32
//go:linkname Fn5376 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn5376
func Fn5376(*base.Module, int32)
//go:linkname Fn5618 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5618
func Fn5618(*base.Module, int32, int32, int32) int32
//go:linkname Fn5782 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn5782
func Fn5782(*base.Module, int32, int32, int32) int32
//go:linkname Fn6806 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn6806
func Fn6806(*base.Module, int32) int32
//go:linkname Fn6924 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn6954 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6954
func Fn6954(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8143 github.com/rin2yh/fastapi-go/internal/guest/p25.Fn8143
func Fn8143(*base.Module, int32, int32)
//go:linkname Fn8203 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn8203
func Fn8203(*base.Module, int32, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8251 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn8251
func Fn8251(*base.Module, int32) int32
//go:linkname Fn8252 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn8252
func Fn8252(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8338 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8338
func Fn8338(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn8569 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8569
func Fn8569(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8607 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8607
func Fn8607(*base.Module, int32, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8645 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8645
func Fn8645(*base.Module, int32, int32) int32
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8691 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn8691
func Fn8691(*base.Module, int32, int32, int32) int32
//go:linkname Fn8692 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn8692
func Fn8692(*base.Module, int32, int32) int32
//go:linkname Fn8811 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8811
func Fn8811(*base.Module, int32, int32) int32
//go:linkname Fn8812 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8812
func Fn8812(*base.Module, int32, int32, int32) int32
//go:linkname Fn8862 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8862
func Fn8862(*base.Module, int32)
//go:linkname Fn8863 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8863
func Fn8863(*base.Module, int32)
//go:linkname Fn8865 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8865
func Fn8865(*base.Module, int32)
//go:linkname Fn8921 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8921
func Fn8921(*base.Module, int32, int32)
//go:linkname Fn8967 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8967
func Fn8967(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn8984
func Fn8984(*base.Module, int32, int32, int32)
//go:linkname Fn8985 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8985
func Fn8985(*base.Module, int32)
//go:linkname Fn8990 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8990
func Fn8990(*base.Module, int32, int32) int32
//go:linkname Fn9146 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9146
func Fn9146(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9154 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9154
func Fn9154(*base.Module, int32, int32)
//go:linkname Fn9157 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9157
func Fn9157(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9213 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9213
func Fn9213(*base.Module, int32, int32, int32) int32
//go:linkname Fn9223 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9223
func Fn9223(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9310 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9310
func Fn9310(*base.Module, int32, int32) int32
//go:linkname Fn9315 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9315
func Fn9315(*base.Module, int32, int32) int32
//go:linkname Fn9335 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9335
func Fn9335(*base.Module, int32, int32, int32)
//go:linkname Fn9354 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9354
func Fn9354(*base.Module, int32)
//go:linkname Fn9643 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9643
func Fn9643(*base.Module, int32)
//go:linkname Fn9644 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9644
func Fn9644(*base.Module, int32)
//go:linkname Fn9663 github.com/rin2yh/fastapi-go/internal/guest/p22.Fn9663
func Fn9663(*base.Module, int32, int32)
//go:linkname Fn9747 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9747
func Fn9747(*base.Module, int32)
//go:linkname Fn9805 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn9805
func Fn9805(*base.Module, int32, int32) int32
//go:linkname Fn9943 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9943
func Fn9943(*base.Module, int32, int32) int32
//go:linkname Fn9946 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9946
func Fn9946(*base.Module, int32, int32) int32
//go:linkname Fn10157 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn10157
func Fn10157(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10200 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10200
func Fn10200(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10223 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10223
func Fn10223(*base.Module, int32)
//go:linkname Fn10224 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10224
func Fn10224(*base.Module, int32)
//go:linkname Fn10229 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10229
func Fn10229(*base.Module, int32)
//go:linkname Fn10230 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10230
func Fn10230(*base.Module, int32)
//go:linkname Fn10264 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10264
func Fn10264(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10397 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10397
func Fn10397(*base.Module, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn11027 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn11027
func Fn11027(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11028 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn11028
func Fn11028(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11065 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn11065
func Fn11065(*base.Module, int32, int32) int32
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11195 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn11195
func Fn11195(*base.Module, int32, int64)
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
//go:linkname Fn11408 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11430 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn11430
func Fn11430(*base.Module, int32, int32, int32)
//go:linkname Fn11525 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11525
func Fn11525(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11533 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11533
func Fn11533(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11534 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn11534
func Fn11534(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11584 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn11584
func Fn11584(*base.Module, int32)
//go:linkname Fn11710 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn11710
func Fn11710(*base.Module, int32, int32, int32) int32
//go:linkname Fn12063 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12324 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12325 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn12325
func Fn12325(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12348 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12348
func Fn12348(*base.Module, int32, int32) int32
//go:linkname Fn12360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12360
func Fn12360(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12362 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12362
func Fn12362(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12373 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn12373
func Fn12373(*base.Module) int32
//go:linkname Fn12387 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12387
func Fn12387(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12405 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12405
func Fn12405(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12480 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12480
func Fn12480(*base.Module, int32) int32
//go:linkname Fn12491 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12491
func Fn12491(*base.Module, int32, int32, int32)
//go:linkname Fn12492 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12492
func Fn12492(*base.Module, int32, int32, int32)
//go:linkname Fn12520 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12520
func Fn12520(*base.Module, int32, int32) int32
//go:linkname Fn12571 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12571
func Fn12571(*base.Module, int32, float64) float64
//go:linkname Fn12620 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12620
func Fn12620(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12634 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12637 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12637
func Fn12637(*base.Module, int32, int32) int32
//go:linkname Fn12663 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12663
func Fn12663(*base.Module, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12692 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12712 github.com/rin2yh/fastapi-go/internal/guest/p24.Fn12712
func Fn12712(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
//go:linkname Fn12731 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12731
func Fn12731(*base.Module, int32, int32) int32
