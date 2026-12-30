//go:build !arm64 && !amd64

package p110

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn69 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn69
func Fn69(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn111 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn111
func Fn111(*base.Module, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn508 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn508
func Fn508(*base.Module, int32, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn514
func Fn514(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn532 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn532
func Fn532(*base.Module, int32, int32) int32
//go:linkname Fn559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn559
func Fn559(*base.Module, int32) int32
//go:linkname Fn564 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn564
func Fn564(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn583
func Fn583(*base.Module, int32, int32) int32
//go:linkname Fn623 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn623
func Fn623(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn624
func Fn624(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn631 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn631
func Fn631(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn662 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn662
func Fn662(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn760 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn760
func Fn760(*base.Module, int32, int32, int32) int32
//go:linkname Fn850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn853 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn853
func Fn853(*base.Module, int32) int32
//go:linkname Fn859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn882 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn882
func Fn882(*base.Module, int32, int32) int32
//go:linkname Fn974 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn974
func Fn974(*base.Module, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1133 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1133
func Fn1133(*base.Module, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1569 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1569
func Fn1569(*base.Module, int32, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn1574
func Fn1574(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1575
func Fn1575(*base.Module, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1649
func Fn1649(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1655 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1657
func Fn1657(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1670
func Fn1670(*base.Module, int32) int32
//go:linkname Fn1684 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1684
func Fn1684(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1686 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn1686
func Fn1686(*base.Module, int32, int32, int32) int32
//go:linkname Fn1695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1695
func Fn1695(*base.Module, int32, int32) float64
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
//go:linkname Fn1804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1804
func Fn1804(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1822 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1822
func Fn1822(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1837 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn1837
func Fn1837(*base.Module, int32) int32
//go:linkname Fn1838 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1838
func Fn1838(*base.Module, int32, int32, int32) int32
//go:linkname Fn1839 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1839
func Fn1839(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1844 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1844
func Fn1844(*base.Module, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn2068 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2068
func Fn2068(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2147
func Fn2147(*base.Module, int32) int32
//go:linkname Fn2149 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2149
func Fn2149(*base.Module, int32)
//go:linkname Fn2150 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn2150
func Fn2150(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2153 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2159 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
//go:linkname Fn2161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn2161
func Fn2161(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2174 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2174
func Fn2174(*base.Module, int32, int32) int32
//go:linkname Fn2179 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn2179
func Fn2179(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2183 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2183
func Fn2183(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2232 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn2232
func Fn2232(*base.Module, int32, int32, int32)
//go:linkname Fn2273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2273
func Fn2273(*base.Module, int32, int32)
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
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2375 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2375
func Fn2375(*base.Module, int32)
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2476 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn2476
func Fn2476(*base.Module, int32, int32) int32
//go:linkname Fn2477 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn2477
func Fn2477(*base.Module, int32, int32) int32
//go:linkname Fn2478 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2478
func Fn2478(*base.Module, int32, int32) int32
//go:linkname Fn2484 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2484
func Fn2484(*base.Module, int32, int32) int32
//go:linkname Fn2492 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn2492
func Fn2492(*base.Module, int32, int32)
//go:linkname Fn2572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2572
func Fn2572(*base.Module, int32, int32) int32
//go:linkname Fn2608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2617
func Fn2617(*base.Module, int32, int32) int32
//go:linkname Fn2619 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2619
func Fn2619(*base.Module, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn2625
func Fn2625(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2628 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2628
func Fn2628(*base.Module, int32, int32) int32
//go:linkname Fn2632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn2632
func Fn2632(*base.Module, int32, int32, int32) int32
//go:linkname Fn2634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn2634
func Fn2634(*base.Module, int32, int32, int32) int32
//go:linkname Fn2635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2635
func Fn2635(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn2642
func Fn2642(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2652 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2652
func Fn2652(*base.Module, int32, int32, int32) int32
//go:linkname Fn2678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2678
func Fn2678(*base.Module, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3003 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3003
func Fn3003(*base.Module, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3043 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn3043
func Fn3043(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3044 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3044
func Fn3044(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3074 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn3074
func Fn3074(*base.Module, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3082 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn3082
func Fn3082(*base.Module, int32, int32, int32) int32
//go:linkname Fn3094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3094
func Fn3094(*base.Module, int32) int32
//go:linkname Fn3105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn3105
func Fn3105(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3169 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn3169
func Fn3169(*base.Module, int32, int32) int32
//go:linkname Fn3185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn3185
func Fn3185(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn3367
func Fn3367(*base.Module, int32)
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3610 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3610
func Fn3610(*base.Module, int32) int32
//go:linkname Fn3611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p44.Fn3611
func Fn3611(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn4017 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn4017
func Fn4017(*base.Module, int32, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn4119 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4120 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn4120
func Fn4120(*base.Module, int32, int32, int32)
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
//go:linkname Fn4139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4143 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4143
func Fn4143(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4186 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4186
func Fn4186(*base.Module, int32, int32, int32) int32
//go:linkname Fn4194 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4194
func Fn4194(*base.Module, int32, int32, int32) int32
//go:linkname Fn4215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4215
func Fn4215(*base.Module, int32)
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
//go:linkname Fn4235 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn4235
func Fn4235(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4243
func Fn4243(*base.Module, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4246 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4246
func Fn4246(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4266 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn4266
func Fn4266(*base.Module, int32)
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4282 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4282
func Fn4282(*base.Module, int32) int32
//go:linkname Fn4287 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn4287
func Fn4287(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4292 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4292
func Fn4292(*base.Module) int32
//go:linkname Fn4342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn4342
func Fn4342(*base.Module, int32)
//go:linkname Fn4386 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn4386
func Fn4386(*base.Module, int32, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4463 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4463
func Fn4463(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4473 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn4473
func Fn4473(*base.Module, int32, int32, int32) int32
//go:linkname Fn4511 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn4511
func Fn4511(*base.Module, int32, int32) int32
//go:linkname Fn4515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn4515
func Fn4515(*base.Module, int32, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4594
func Fn4594(*base.Module, int32, int32) int32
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
//go:linkname Fn4659 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4659
func Fn4659(*base.Module, int32, int32) int32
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
//go:linkname Fn4789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4789
func Fn4789(*base.Module, int32) int32
//go:linkname Fn4796 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4796
func Fn4796(*base.Module) int32
//go:linkname Fn4803 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4803
func Fn4803(*base.Module, int32)
//go:linkname Fn4804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4804
func Fn4804(*base.Module, int32)
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5019 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5019
func Fn5019(*base.Module, int32, int32, int32) int32
//go:linkname Fn5146 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn5146
func Fn5146(*base.Module, int32, int32, int32)
//go:linkname Fn5147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn5147
func Fn5147(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5242 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5242
func Fn5242(*base.Module, int32, int32, int32) int32
//go:linkname Fn5591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn5591
func Fn5591(*base.Module, int32, int32, int32) int32
//go:linkname Fn5614 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn5614
func Fn5614(*base.Module, int32) int64
//go:linkname Fn5617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn5617
func Fn5617(*base.Module, int32, int32) int32
//go:linkname Fn5643 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p13.Fn5643
func Fn5643(*base.Module, int32, int32) int32
//go:linkname Fn5785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5785
func Fn5785(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6003 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn6003
func Fn6003(*base.Module, int32, float64, float64)
//go:linkname Fn6023 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn6023
func Fn6023(*base.Module, int32, float64, float64)
//go:linkname Fn6027 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn6027
func Fn6027(*base.Module, int32, float64, float64)
//go:linkname Fn6784 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn6784
func Fn6784(*base.Module, int32) int32
//go:linkname Fn6924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn7358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn7358
func Fn7358(*base.Module, int32, int32) int32
//go:linkname Fn7362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn7362
func Fn7362(*base.Module, int32, int32) int32
//go:linkname Fn7456 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn7456
func Fn7456(*base.Module, int32) int32
//go:linkname Fn7460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn7460
func Fn7460(*base.Module, int32, int32) int32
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
//go:linkname Fn8573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn8573
func Fn8573(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8596
func Fn8596(*base.Module, int32, int32, int32)
//go:linkname Fn8599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8599
func Fn8599(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8618
func Fn8618(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8624
func Fn8624(*base.Module, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8678
func Fn8678(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8694 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn8694
func Fn8694(*base.Module, int32, int32, int32) int32
//go:linkname Fn8695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn8695
func Fn8695(*base.Module, int32, int32) int32
//go:linkname Fn8725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8725
func Fn8725(*base.Module, int32, int32)
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8827 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn8827
func Fn8827(*base.Module, int32, int32)
//go:linkname Fn8828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p2.Fn8828
func Fn8828(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8865 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8865
func Fn8865(*base.Module, int32)
//go:linkname Fn8866 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8866
func Fn8866(*base.Module, int32)
//go:linkname Fn8867 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8867
func Fn8867(*base.Module, int32, int32)
//go:linkname Fn8928 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8928
func Fn8928(*base.Module, int32)
//go:linkname Fn8982 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn8982
func Fn8982(*base.Module, int32, int32, int32)
//go:linkname Fn9074 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9074
func Fn9074(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn9145
func Fn9145(*base.Module, int32, int32, int32)
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9323 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9323
func Fn9323(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn9690
func Fn9690(*base.Module, int32, int32)
//go:linkname Fn9754 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9754
func Fn9754(*base.Module, int32)
//go:linkname Fn10073 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn10073
func Fn10073(*base.Module, int32, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10264 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn10264
func Fn10264(*base.Module, int32) int32
//go:linkname Fn10460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10460
func Fn10460(*base.Module, int32, int32, int32)
//go:linkname Fn10491 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn10491
func Fn10491(*base.Module, int32, int32)
//go:linkname Fn10751 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn10751
func Fn10751(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn10764
func Fn10764(*base.Module, int32, int32, int32)
//go:linkname Fn10958 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn10958
func Fn10958(*base.Module, int32, int32)
//go:linkname Fn11010 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn11010
func Fn11010(*base.Module, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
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
//go:linkname Fn11408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11578 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn11578
func Fn11578(*base.Module, int32)
//go:linkname Fn11583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn11583
func Fn11583(*base.Module, int32)
//go:linkname Fn11830 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn11830
func Fn11830(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11831 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn11831
func Fn11831(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11847 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11847
func Fn11847(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11867 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn11867
func Fn11867(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12224 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12224
func Fn12224(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12315 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12315
func Fn12315(*base.Module, int32)
//go:linkname Fn12325 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn12325
func Fn12325(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12336
func Fn12336(*base.Module, int32, int32, int32) int32
//go:linkname Fn12342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12342
func Fn12342(*base.Module, int32, int64, int32) int32
//go:linkname Fn12344 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn12344
func Fn12344(*base.Module, int32) int32
//go:linkname Fn12355 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12355
func Fn12355(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12359
func Fn12359(*base.Module, int32, int32) int32
//go:linkname Fn12373 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn12373
func Fn12373(*base.Module) int32
//go:linkname Fn12440 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn12440
func Fn12440(*base.Module)
//go:linkname Fn12460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn12460
func Fn12460(*base.Module)
//go:linkname Fn12472 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn12472
func Fn12472(*base.Module, int32) int32
//go:linkname Fn12473 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p29.Fn12473
func Fn12473(*base.Module, int32, int32) int32
//go:linkname Fn12474 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p15.Fn12474
func Fn12474(*base.Module, int32, int32, int32) int32
//go:linkname Fn12479 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12479
func Fn12479(*base.Module, int32, int32) int32
//go:linkname Fn12488 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12488
func Fn12488(*base.Module) int32
//go:linkname Fn12489 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12489
func Fn12489(*base.Module, int32, int32) int32
//go:linkname Fn12563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn12563
func Fn12563(*base.Module, float64, int32) int32
//go:linkname Fn12579 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12579
func Fn12579(*base.Module, float64, float64, float64) float64
//go:linkname Fn12583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12583
func Fn12583(*base.Module, float64, int32) float64
//go:linkname Fn12621 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12621
func Fn12621(*base.Module)
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12687 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12687
func Fn12687(*base.Module, int32, int32, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12698
func Fn12698(*base.Module, int32, int32) int32
//go:linkname Fn12711 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12711
func Fn12711(*base.Module, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn12731 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn12731
func Fn12731(*base.Module, int32, int32) int32
