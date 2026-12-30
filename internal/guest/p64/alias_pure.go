//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn84 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn84
func Fn84(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn138
func Fn138(*base.Module, int32, int32, int32) int32
//go:linkname Fn140 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn140
func Fn140(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn142 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn145
func Fn145(*base.Module, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn224 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn224
func Fn224(*base.Module, int32) int32
//go:linkname Fn225 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn225
func Fn225(*base.Module, int32) int32
//go:linkname Fn256 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn256
func Fn256(*base.Module, int32) int32
//go:linkname Fn295 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn295
func Fn295(*base.Module, int32) int32
//go:linkname Fn297 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn297
func Fn297(*base.Module, int32) int32
//go:linkname Fn319 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn319
func Fn319(*base.Module, int32) int32
//go:linkname Fn354 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn354
func Fn354(*base.Module, int32) int32
//go:linkname Fn355 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn355
func Fn355(*base.Module, int32) int32
//go:linkname Fn356 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn356
func Fn356(*base.Module, int32) int32
//go:linkname Fn440 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn440
func Fn440(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn566
func Fn566(*base.Module, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn585 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn585
func Fn585(*base.Module, int32, int32) int32
//go:linkname Fn586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn640 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn640
func Fn640(*base.Module, int32, int32) int32
//go:linkname Fn643 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn643
func Fn643(*base.Module, int32, int32) int32
//go:linkname Fn644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn644
func Fn644(*base.Module, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn760 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn760
func Fn760(*base.Module, int32, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn864 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn864
func Fn864(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn869
func Fn869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1100 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1100
func Fn1100(*base.Module, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1327 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn1327
func Fn1327(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1401 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn1401
func Fn1401(*base.Module, int32) int32
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1650
func Fn1650(*base.Module, int64) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1662 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1662
func Fn1662(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1689 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1689
func Fn1689(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn1789
func Fn1789(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn1815
func Fn1815(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1830 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn1830
func Fn1830(*base.Module, int32, int32, int32) int32
//go:linkname Fn1844 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1844
func Fn1844(*base.Module, int32, int32) int32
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
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2179 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn2179
func Fn2179(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn2216
func Fn2216(*base.Module, int32)
//go:linkname Fn2218 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn2218
func Fn2218(*base.Module, int32, int32)
//go:linkname Fn2219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn2219
func Fn2219(*base.Module, int32, int32, int32)
//go:linkname Fn2220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2220
func Fn2220(*base.Module, int32)
//go:linkname Fn2230 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn2230
func Fn2230(*base.Module, int32, int32)
//go:linkname Fn2238 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2238
func Fn2238(*base.Module, int32)
//go:linkname Fn2252 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn2252
func Fn2252(*base.Module, int32, int32)
//go:linkname Fn2260 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn2260
func Fn2260(*base.Module, int32, int32)
//go:linkname Fn2279 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn2279
func Fn2279(*base.Module, int32)
//go:linkname Fn2280 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn2280
func Fn2280(*base.Module)
//go:linkname Fn2281 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn2281
func Fn2281(*base.Module)
//go:linkname Fn2282 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn2282
func Fn2282(*base.Module) int32
//go:linkname Fn2285 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn2285
func Fn2285(*base.Module, int32)
//go:linkname Fn2316 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn2316
func Fn2316(*base.Module, int32, int32, int32)
//go:linkname Fn2358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32) int32
//go:linkname Fn2359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2359
func Fn2359(*base.Module, int32, int32) int32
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
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2452 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn2452
func Fn2452(*base.Module, int32, int32) int32
//go:linkname Fn2453 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn2453
func Fn2453(*base.Module, int32, int32) int32
//go:linkname Fn2470 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2472 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2472
func Fn2472(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn2575
func Fn2575(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn3165
func Fn3165(*base.Module, int32, int32) int32
//go:linkname Fn3172 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3172
func Fn3172(*base.Module, int32, int32) int32
//go:linkname Fn3442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3442
func Fn3442(*base.Module, int32, int32) int32
//go:linkname Fn3498 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3498
func Fn3498(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3499 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3499
func Fn3499(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3502 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3502
func Fn3502(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3504
func Fn3504(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3506
func Fn3506(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3603 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3603
func Fn3603(*base.Module, int32, int32) int32
//go:linkname Fn3611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p44.Fn3611
func Fn3611(*base.Module, int32, int32) int32
//go:linkname Fn3624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn3624
func Fn3624(*base.Module, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3723
func Fn3723(*base.Module, int32, int32) int32
//go:linkname Fn4050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn4050
func Fn4050(*base.Module, int32, int32) int32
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
//go:linkname Fn4110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32) int32
//go:linkname Fn4112 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4112
func Fn4112(*base.Module, int32)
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
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4215
func Fn4215(*base.Module, int32)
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
//go:linkname Fn4359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4359
func Fn4359(*base.Module, int32, int32) int32
//go:linkname Fn4395 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4501 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4501
func Fn4501(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4699 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4699
func Fn4699(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4839 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn4839
func Fn4839(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5009 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn5009
func Fn5009(*base.Module, int32, int32) int32
//go:linkname Fn5019 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5019
func Fn5019(*base.Module, int32, int32, int32) int32
//go:linkname Fn8094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn8094
func Fn8094(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8095 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p26.Fn8095
func Fn8095(*base.Module, int32, int32) int32
//go:linkname Fn8097 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8097
func Fn8097(*base.Module, int32) int32
//go:linkname Fn8193 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn8193
func Fn8193(*base.Module, int32, int32, int32) int32
//go:linkname Fn8194 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn8194
func Fn8194(*base.Module, int32, int32, int32) int32
//go:linkname Fn8206 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn8206
func Fn8206(*base.Module, int32, int32, int32) int32
//go:linkname Fn8207 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn8207
func Fn8207(*base.Module, int32, int32, int32) int32
//go:linkname Fn8544 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8544
func Fn8544(*base.Module, int32)
//go:linkname Fn8545 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8545
func Fn8545(*base.Module, int32)
//go:linkname Fn8547 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8547
func Fn8547(*base.Module, int32)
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
//go:linkname Fn8602 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8602
func Fn8602(*base.Module, int32, int32, int32)
//go:linkname Fn8611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8611
func Fn8611(*base.Module, int32, int32, int32)
//go:linkname Fn8624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8624
func Fn8624(*base.Module, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8678
func Fn8678(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8711 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8711
func Fn8711(*base.Module, int32)
//go:linkname Fn8714 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8714
func Fn8714(*base.Module, int32) int32
//go:linkname Fn8715 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8715
func Fn8715(*base.Module, int32) int32
//go:linkname Fn8716 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8716
func Fn8716(*base.Module, int32) int32
//go:linkname Fn8717 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8717
func Fn8717(*base.Module, int32) int32
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8829
func Fn8829(*base.Module, int32, int32, int32)
//go:linkname Fn8835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn8835
func Fn8835(*base.Module, int32, int32)
//go:linkname Fn8868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8868
func Fn8868(*base.Module, int32)
//go:linkname Fn8928 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8928
func Fn8928(*base.Module, int32)
//go:linkname Fn8971 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8971
func Fn8971(*base.Module, int32)
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn9162
func Fn9162(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9216
func Fn9216(*base.Module, int32, int32, int32) int32
//go:linkname Fn9226 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn9226
func Fn9226(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9338 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn9338
func Fn9338(*base.Module, int32, int32, int32)
//go:linkname Fn9344 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9344
func Fn9344(*base.Module, int32, int32, int32)
//go:linkname Fn9402 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn9402
func Fn9402(*base.Module, int32, int32, int32)
//go:linkname Fn9425 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9425
func Fn9425(*base.Module, int32, int32, int32)
//go:linkname Fn9426 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9426
func Fn9426(*base.Module, int32, int32)
//go:linkname Fn9427 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9427
func Fn9427(*base.Module, int32, int32)
//go:linkname Fn9428 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn9428
func Fn9428(*base.Module, int32, int32, int32)
//go:linkname Fn9429 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn9429
func Fn9429(*base.Module, int32, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9706 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9706
func Fn9706(*base.Module, int32, int32)
//go:linkname Fn9754 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9754
func Fn9754(*base.Module, int32)
//go:linkname Fn10083 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn10083
func Fn10083(*base.Module, int32, int32, int32)
//go:linkname Fn10174 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn10174
func Fn10174(*base.Module, int32, int32, int32)
//go:linkname Fn10201 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10201
func Fn10201(*base.Module, int32, int32, int32)
//go:linkname Fn10267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10267
func Fn10267(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn10346
func Fn10346(*base.Module, int32, int32) int32
//go:linkname Fn10379 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10379
func Fn10379(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10380 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn10380
func Fn10380(*base.Module, int32, int32, int32)
//go:linkname Fn10456 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10456
func Fn10456(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10496 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn10496
func Fn10496(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10497 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn10497
func Fn10497(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10499 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn10499
func Fn10499(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10501 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p22.Fn10501
func Fn10501(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10502 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn10502
func Fn10502(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10503 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p3.Fn10503
func Fn10503(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10505
func Fn10505(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn10507
func Fn10507(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10508 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn10508
func Fn10508(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10509 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn10509
func Fn10509(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn10510
func Fn10510(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10511 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p12.Fn10511
func Fn10511(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10512 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn10512
func Fn10512(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10513 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn10513
func Fn10513(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10514 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn10514
func Fn10514(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn10515
func Fn10515(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p34.Fn10516
func Fn10516(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10517 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p46.Fn10517
func Fn10517(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10518 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn10518
func Fn10518(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10519 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn10519
func Fn10519(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10520 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn10520
func Fn10520(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10522 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn10522
func Fn10522(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10523 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn10523
func Fn10523(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn10524
func Fn10524(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10525 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn10525
func Fn10525(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10526 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn10526
func Fn10526(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10530 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn10530
func Fn10530(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10531 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn10531
func Fn10531(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10532 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn10532
func Fn10532(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10533 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn10533
func Fn10533(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10536 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn10536
func Fn10536(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10537 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn10537
func Fn10537(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10538 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn10538
func Fn10538(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10539 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn10539
func Fn10539(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10540 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn10540
func Fn10540(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10541 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p40.Fn10541
func Fn10541(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10545 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p15.Fn10545
func Fn10545(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10546 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p21.Fn10546
func Fn10546(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10550 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn10550
func Fn10550(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10552 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn10552
func Fn10552(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10553 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn10553
func Fn10553(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10554 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p32.Fn10554
func Fn10554(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10555 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn10555
func Fn10555(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn10557
func Fn10557(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23.Fn10558
func Fn10558(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn10559
func Fn10559(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn10563
func Fn10563(*base.Module, int32, int32)
//go:linkname Fn10574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p17.Fn10574
func Fn10574(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10579 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10579
func Fn10579(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10581 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn10581
func Fn10581(*base.Module, int32, int32, int32)
//go:linkname Fn10595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn10595
func Fn10595(*base.Module, int32, int32, int32)
//go:linkname Fn10598 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn10598
func Fn10598(*base.Module, int32, int32, int32)
//go:linkname Fn10607 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn10607
func Fn10607(*base.Module, int32, int32, int32)
//go:linkname Fn10633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn10633
func Fn10633(*base.Module, int32, int32, int32)
//go:linkname Fn11030 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn11030
func Fn11030(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11033 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn11033
func Fn11033(*base.Module, int32, int32, int32)
//go:linkname Fn11044 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11044
func Fn11044(*base.Module, int32)
//go:linkname Fn11119 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn11119
func Fn11119(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11297 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn11297
func Fn11297(*base.Module, int32)
//go:linkname Fn11346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn11346
func Fn11346(*base.Module, int32)
//go:linkname Fn11347 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn11347
func Fn11347(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn11364
func Fn11364(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11666 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p46.Fn11666
func Fn11666(*base.Module, int32, int32) int32
//go:linkname Fn11759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn11759
func Fn11759(*base.Module, int32, int32, int32)
//go:linkname Fn12088 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn12088
func Fn12088(*base.Module, int32, int32) int32
//go:linkname Fn12089 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12089
func Fn12089(*base.Module, int32, int32) int32
//go:linkname Fn12090 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12090
func Fn12090(*base.Module, int32, int32) int32
//go:linkname Fn12314 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12314
func Fn12314(*base.Module) int32
//go:linkname Fn12334 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12334
func Fn12334(*base.Module, int32) int32
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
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
