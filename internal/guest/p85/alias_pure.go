//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn142 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn145
func Fn145(*base.Module, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn242 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn242
func Fn242(*base.Module, int32) int32
//go:linkname Fn256 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn256
func Fn256(*base.Module, int32) int32
//go:linkname Fn261 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn261
func Fn261(*base.Module, int32) int32
//go:linkname Fn263 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn263
func Fn263(*base.Module, int32) int32
//go:linkname Fn267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn267
func Fn267(*base.Module, int32) int32
//go:linkname Fn268 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn268
func Fn268(*base.Module, int32) int32
//go:linkname Fn348 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn348
func Fn348(*base.Module, int32) int32
//go:linkname Fn369 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn369
func Fn369(*base.Module, int32) int32
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn518 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn518
func Fn518(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn590 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn590
func Fn590(*base.Module, int32, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn591
func Fn591(*base.Module, int32, int32) int32
//go:linkname Fn638 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn638
func Fn638(*base.Module, int32, int32, int32)
//go:linkname Fn640 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn640
func Fn640(*base.Module, int32, int32) int32
//go:linkname Fn643 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn643
func Fn643(*base.Module, int32, int32) int32
//go:linkname Fn735 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn735
func Fn735(*base.Module, int32, int32, int32)
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn791 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn791
func Fn791(*base.Module, int32, int32, int32)
//go:linkname Fn849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn865 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn865
func Fn865(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn867
func Fn867(*base.Module, int32, int32, int32) int32
//go:linkname Fn948 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn948
func Fn948(*base.Module, int32) int32
//go:linkname Fn974 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn974
func Fn974(*base.Module, int32) int32
//go:linkname Fn1104 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1104
func Fn1104(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1696 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1696
func Fn1696(*base.Module, int32) float64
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
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1813
func Fn1813(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1838 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1838
func Fn1838(*base.Module, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1902 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn1902
func Fn1902(*base.Module, int32, int32, int32) int32
//go:linkname Fn1907 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn1907
func Fn1907(*base.Module, int32)
//go:linkname Fn1996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1996
func Fn1996(*base.Module, int32, int32) int32
//go:linkname Fn2101 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn2101
func Fn2101(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2106
func Fn2106(*base.Module, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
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
//go:linkname Fn2184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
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
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2375 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2375
func Fn2375(*base.Module, int32)
//go:linkname Fn2470 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn2575
func Fn2575(*base.Module, int32, int32) int32
//go:linkname Fn2608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2619 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2619
func Fn2619(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2628 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2628
func Fn2628(*base.Module, int32, int32) int32
//go:linkname Fn2642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn2642
func Fn2642(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25.Fn2667
func Fn2667(*base.Module, int32, int32, int32) int32
//go:linkname Fn2678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2678
func Fn2678(*base.Module, int32) int32
//go:linkname Fn2740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2740
func Fn2740(*base.Module, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3043 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn3043
func Fn3043(*base.Module, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn3070 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3070
func Fn3070(*base.Module, int32, int32) int32
//go:linkname Fn3082 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn3082
func Fn3082(*base.Module, int32, int32, int32) int32
//go:linkname Fn3110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn3110
func Fn3110(*base.Module, int32, int32) int32
//go:linkname Fn3112 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3112
func Fn3112(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3115
func Fn3115(*base.Module, int32) int32
//go:linkname Fn3182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3229 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn3229
func Fn3229(*base.Module, int32, int32, int32)
//go:linkname Fn3309 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn3309
func Fn3309(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3353 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn3353
func Fn3353(*base.Module, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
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
//go:linkname Fn4115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4120 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn4120
func Fn4120(*base.Module, int32, int32, int32)
//go:linkname Fn4122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4133 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4134 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn4134
func Fn4134(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4138
func Fn4138(*base.Module, int32, int32) int32
//go:linkname Fn4141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4141
func Fn4141(*base.Module, int32) int32
//go:linkname Fn4143 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4143
func Fn4143(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4145
func Fn4145(*base.Module, int32, int32, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4156 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4156
func Fn4156(*base.Module, int32, int32, int32)
//go:linkname Fn4218 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4218
func Fn4218(*base.Module, int32)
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
//go:linkname Fn4336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn4336
func Fn4336(*base.Module, int32, int32, int32) int32
//go:linkname Fn4367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4367
func Fn4367(*base.Module, int32, int32, int32) int32
//go:linkname Fn4378 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn4378
func Fn4378(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4386 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn4386
func Fn4386(*base.Module, int32, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4423 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn4423
func Fn4423(*base.Module, int32, int32, int32) int32
//go:linkname Fn4447 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn4447
func Fn4447(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4610 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4612 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn4612
func Fn4612(*base.Module, int32, int32)
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn4653
func Fn4653(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn4789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4789
func Fn4789(*base.Module, int32) int32
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4824 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4824
func Fn4824(*base.Module, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5019 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5019
func Fn5019(*base.Module, int32, int32, int32) int32
//go:linkname Fn5039 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5039
func Fn5039(*base.Module, int32, int32)
//go:linkname Fn5194 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn5194
func Fn5194(*base.Module, int32, int32) float64
//go:linkname Fn5202 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p31.Fn5202
func Fn5202(*base.Module, int32, int32) float64
//go:linkname Fn5265 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn5265
func Fn5265(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6000 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6000
func Fn6000(*base.Module, int32, float64, float64)
//go:linkname Fn6695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn6695
func Fn6695(*base.Module, int32, int32) int32
//go:linkname Fn6923 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn6923
func Fn6923(*base.Module) int32
//go:linkname Fn6953 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6954 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn6954
func Fn6954(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6969 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn6969
func Fn6969(*base.Module, int32, int32, int32) int32
//go:linkname Fn8084 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p40.Fn8084
func Fn8084(*base.Module, int32, int32) int32
//go:linkname Fn8170 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn8170
func Fn8170(*base.Module, int32, int32)
//go:linkname Fn8171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn8171
func Fn8171(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8186 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8186
func Fn8186(*base.Module, int32, int32, int32)
//go:linkname Fn8203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p32.Fn8203
func Fn8203(*base.Module, int32, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8214 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8214
func Fn8214(*base.Module, int32, int64)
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
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8599
func Fn8599(*base.Module, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8626 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn8626
func Fn8626(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8632
func Fn8632(*base.Module)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn8641
func Fn8641(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8648
func Fn8648(*base.Module, int32, int32) int32
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8720 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn8720
func Fn8720(*base.Module, int32, int32, int32) int32
//go:linkname Fn8793 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn8793
func Fn8793(*base.Module, int32, int32, int32)
//go:linkname Fn8796 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8796
func Fn8796(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8802 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8802
func Fn8802(*base.Module, int32, int32)
//go:linkname Fn8814 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8814
func Fn8814(*base.Module, int32, int32) int32
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8816 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8816
func Fn8816(*base.Module, int32)
//go:linkname Fn8823 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn8823
func Fn8823(*base.Module, int32, int32)
//go:linkname Fn8860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn8860
func Fn8860(*base.Module, int32, int32)
//go:linkname Fn9145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn9145
func Fn9145(*base.Module, int32, int32, int32)
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9226 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn9226
func Fn9226(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9351 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn9351
func Fn9351(*base.Module, int32, int32, int32)
//go:linkname Fn9372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9372
func Fn9372(*base.Module, int32, int32)
//go:linkname Fn9373 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn9373
func Fn9373(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9391 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9391
func Fn9391(*base.Module, int32)
//go:linkname Fn9392 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9392
func Fn9392(*base.Module, int32)
//go:linkname Fn9468 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9468
func Fn9468(*base.Module, int32, int32, int32)
//go:linkname Fn9511 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9511
func Fn9511(*base.Module, int32, int32, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9647 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9647
func Fn9647(*base.Module, int32)
//go:linkname Fn9750 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9750
func Fn9750(*base.Module, int32)
//go:linkname Fn9752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9752
func Fn9752(*base.Module, int32)
//go:linkname Fn10138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn10138
func Fn10138(*base.Module, int32, int32) int32
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10249 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10249
func Fn10249(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10267
func Fn10267(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10416
func Fn10416(*base.Module, int32, int32, int32)
//go:linkname Fn10417 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn10417
func Fn10417(*base.Module, int32, int32, int32)
//go:linkname Fn10418 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10418
func Fn10418(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10420 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn10420
func Fn10420(*base.Module, int32)
//go:linkname Fn10425 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn10425
func Fn10425(*base.Module, int32, int32, int32)
//go:linkname Fn10491 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn10491
func Fn10491(*base.Module, int32, int32)
//go:linkname Fn10559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn10559
func Fn10559(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10607 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn10607
func Fn10607(*base.Module, int32, int32, int32)
//go:linkname Fn10622 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn10622
func Fn10622(*base.Module, int32, int32)
//go:linkname Fn10717 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn10717
func Fn10717(*base.Module, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11247 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn11247
func Fn11247(*base.Module, int32, int32, int32)
//go:linkname Fn11390 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn11390
func Fn11390(*base.Module, int32) int32
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11584 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn11584
func Fn11584(*base.Module, int32)
//go:linkname Fn11667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn11667
func Fn11667(*base.Module, int32, int32)
//go:linkname Fn11668 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn11668
func Fn11668(*base.Module, int32)
//go:linkname Fn11694 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn11694
func Fn11694(*base.Module, int32, int32)
//go:linkname Fn12081 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn12081
func Fn12081(*base.Module, int32)
//go:linkname Fn12311 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn12311
func Fn12311(*base.Module, int32, int32, int32) int32
//go:linkname Fn12462 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12462
func Fn12462(*base.Module, int32)
//go:linkname Fn12528 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn12528
func Fn12528(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn12557 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12557
func Fn12557(*base.Module, float64) float64
//go:linkname Fn12586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn12586
func Fn12586(*base.Module, float64) float64
//go:linkname Fn12588 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12588
func Fn12588(*base.Module, float64) float64
//go:linkname Fn12603 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn12603
func Fn12603(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn12617
func Fn12617(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12628 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12628
func Fn12628(*base.Module, int32, int32) int32
//go:linkname Fn12634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12665
func Fn12665(*base.Module, int32, int64)
//go:linkname Fn12667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn12667
func Fn12667(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn12670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12670
func Fn12670(*base.Module, int32) int32
//go:linkname Fn12680 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12680
func Fn12680(*base.Module, int32, int32) int32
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
//go:linkname Fn12728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
