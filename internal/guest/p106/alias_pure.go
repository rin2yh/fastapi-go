//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn68 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn225 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn225
func Fn225(*base.Module, int32) int32
//go:linkname Fn226 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn226
func Fn226(*base.Module, int32) int32
//go:linkname Fn269 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn269
func Fn269(*base.Module, int32) int32
//go:linkname Fn307 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn307
func Fn307(*base.Module, int32) int32
//go:linkname Fn385 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn385
func Fn385(*base.Module, int32) int32
//go:linkname Fn485 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn485
func Fn485(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn513 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn513
func Fn513(*base.Module, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn534 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn534
func Fn534(*base.Module, int32, int32) int32
//go:linkname Fn559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn559
func Fn559(*base.Module, int32) int32
//go:linkname Fn564 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn564
func Fn564(*base.Module, int32) int32
//go:linkname Fn588 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn588
func Fn588(*base.Module, int32, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn644
func Fn644(*base.Module, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn851 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn851
func Fn851(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn855 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn855
func Fn855(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn869
func Fn869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn882 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn882
func Fn882(*base.Module, int32, int32) int32
//go:linkname Fn952 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn952
func Fn952(*base.Module, int32)
//go:linkname Fn1104 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1104
func Fn1104(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1143 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1143
func Fn1143(*base.Module, int32)
//go:linkname Fn1144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1144
func Fn1144(*base.Module, int32)
//go:linkname Fn1259 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1259
func Fn1259(*base.Module, int32) int32
//go:linkname Fn1351 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1351
func Fn1351(*base.Module, int32)
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn1599
func Fn1599(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1665
func Fn1665(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1671 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1671
func Fn1671(*base.Module, int32) int64
//go:linkname Fn1684 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1684
func Fn1684(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1701 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn1701
func Fn1701(*base.Module, int32, int64) int32
//go:linkname Fn1723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1723
func Fn1723(*base.Module, int32)
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1787 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1787
func Fn1787(*base.Module, int32)
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn1789
func Fn1789(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1804
func Fn1804(*base.Module, int32, int32, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn1815
func Fn1815(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1821 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1821
func Fn1821(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1837 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn1837
func Fn1837(*base.Module, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1911 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn1911
func Fn1911(*base.Module, int32, int32) int32
//go:linkname Fn1969 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn1969
func Fn1969(*base.Module, int32, int32) int32
//go:linkname Fn1971 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn1971
func Fn1971(*base.Module, int32, int32) int32
//go:linkname Fn2009 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn2009
func Fn2009(*base.Module, int32, int32, int32) int32
//go:linkname Fn2092 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2092
func Fn2092(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn2156 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p26.Fn2156
func Fn2156(*base.Module, int32, int32)
//go:linkname Fn2157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2157
func Fn2157(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2159 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2179 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn2179
func Fn2179(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2180 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn2180
func Fn2180(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2201 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2201
func Fn2201(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2236 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn2236
func Fn2236(*base.Module, int32)
//go:linkname Fn2281 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn2281
func Fn2281(*base.Module)
//go:linkname Fn2282 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn2282
func Fn2282(*base.Module) int32
//go:linkname Fn2284 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn2284
func Fn2284(*base.Module, int32)
//go:linkname Fn2316 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn2316
func Fn2316(*base.Module, int32, int32, int32)
//go:linkname Fn2356 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2356
func Fn2356(*base.Module, int32) int32
//go:linkname Fn2359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2359
func Fn2359(*base.Module, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2368 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2368
func Fn2368(*base.Module, int32) int32
//go:linkname Fn2371 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2371
func Fn2371(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2375 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2375
func Fn2375(*base.Module, int32)
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2452 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn2452
func Fn2452(*base.Module, int32, int32) int32
//go:linkname Fn2468 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2468
func Fn2468(*base.Module, int32, int32) int32
//go:linkname Fn2470 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2476 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn2476
func Fn2476(*base.Module, int32, int32) int32
//go:linkname Fn2477 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn2477
func Fn2477(*base.Module, int32, int32) int32
//go:linkname Fn2478 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2478
func Fn2478(*base.Module, int32, int32) int32
//go:linkname Fn2539 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2539
func Fn2539(*base.Module, int32) int32
//go:linkname Fn2540 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2540
func Fn2540(*base.Module, int32, int32, int32)
//go:linkname Fn2591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn2591
func Fn2591(*base.Module, int32, int32) int32
//go:linkname Fn2616 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2616
func Fn2616(*base.Module, int32)
//go:linkname Fn2618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2618
func Fn2618(*base.Module, int32)
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn2634
func Fn2634(*base.Module, int32, int32, int32) int32
//go:linkname Fn2659 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p58.Fn2659
func Fn2659(*base.Module, int32, int32) int32
//go:linkname Fn2663 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2663
func Fn2663(*base.Module, int32, int32) int32
//go:linkname Fn2679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2679
func Fn2679(*base.Module, int32)
//go:linkname Fn2683 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn2683
func Fn2683(*base.Module, int32)
//go:linkname Fn2901 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2901
func Fn2901(*base.Module, int32)
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3003 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3003
func Fn3003(*base.Module, int32, int32) int32
//go:linkname Fn3006 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn3006
func Fn3006(*base.Module, int32, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3039 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3039
func Fn3039(*base.Module, int32) int32
//go:linkname Fn3043 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn3043
func Fn3043(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3059 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn3059
func Fn3059(*base.Module, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3069 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn3069
func Fn3069(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3086 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn3086
func Fn3086(*base.Module, int32, int32, int32) int32
//go:linkname Fn3090 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn3090
func Fn3090(*base.Module, int32, int32, int32) int32
//go:linkname Fn3092 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn3092
func Fn3092(*base.Module, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn3093
func Fn3093(*base.Module, int32, int32, int32) int32
//go:linkname Fn3094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3094
func Fn3094(*base.Module, int32) int32
//go:linkname Fn3105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn3105
func Fn3105(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3109 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn3109
func Fn3109(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3157
func Fn3157(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn3167
func Fn3167(*base.Module, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3172 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3172
func Fn3172(*base.Module, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn3181
func Fn3181(*base.Module, int32, int32, int32) int32
//go:linkname Fn3212 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn3212
func Fn3212(*base.Module, int32)
//go:linkname Fn3219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3219
func Fn3219(*base.Module, int32)
//go:linkname Fn3220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3220
func Fn3220(*base.Module, int32)
//go:linkname Fn3367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn3367
func Fn3367(*base.Module, int32)
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3420 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn3420
func Fn3420(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3511 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3511
func Fn3511(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3919 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn3919
func Fn3919(*base.Module, int32)
//go:linkname Fn4009 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn4009
func Fn4009(*base.Module, int32)
//go:linkname Fn4088 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4088
func Fn4088(*base.Module, int32)
//go:linkname Fn4090 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4090
func Fn4090(*base.Module, int32)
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
//go:linkname Fn4120 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn4120
func Fn4120(*base.Module, int32, int32, int32)
//go:linkname Fn4122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4134 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn4134
func Fn4134(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4152
func Fn4152(*base.Module, int32)
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4207 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn4207
func Fn4207(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4251 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4251
func Fn4251(*base.Module)
//go:linkname Fn4269 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4269
func Fn4269(*base.Module, int32, int32, int32)
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4287 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn4287
func Fn4287(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4292 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4292
func Fn4292(*base.Module) int32
//go:linkname Fn4337 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4337
func Fn4337(*base.Module, int32, int32) int32
//go:linkname Fn4345 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4345
func Fn4345(*base.Module, int32) int32
//go:linkname Fn4353 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn4353
func Fn4353(*base.Module, int32) int32
//go:linkname Fn4368 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn4368
func Fn4368(*base.Module, int32, int32)
//go:linkname Fn4377 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn4377
func Fn4377(*base.Module, int32, int32, int32) int32
//go:linkname Fn4378 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn4378
func Fn4378(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4395 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4412 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4412
func Fn4412(*base.Module, int32)
//go:linkname Fn4442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn4442
func Fn4442(*base.Module, int32, int32, int32)
//go:linkname Fn4446 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn4446
func Fn4446(*base.Module, int32)
//go:linkname Fn4448 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4448
func Fn4448(*base.Module, int32, int32) int32
//go:linkname Fn4514 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn4514
func Fn4514(*base.Module, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4606 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4606
func Fn4606(*base.Module, int32)
//go:linkname Fn4609 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn4609
func Fn4609(*base.Module, int32) int32
//go:linkname Fn4611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4680 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4680
func Fn4680(*base.Module)
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn4725
func Fn4725(*base.Module, int32, int32)
//go:linkname Fn4727 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn4727
func Fn4727(*base.Module, int32)
//go:linkname Fn4730 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn4730
func Fn4730(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4735 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn4735
func Fn4735(*base.Module, int32) int32
//go:linkname Fn4738 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4760 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4760
func Fn4760(*base.Module, int32)
//go:linkname Fn4761 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4761
func Fn4761(*base.Module, int32)
//go:linkname Fn4762 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn4762
func Fn4762(*base.Module, int32)
//go:linkname Fn4763 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4763
func Fn4763(*base.Module, int32, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4789
func Fn4789(*base.Module, int32) int32
//go:linkname Fn4790 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4790
func Fn4790(*base.Module, int32)
//go:linkname Fn4794 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn4794
func Fn4794(*base.Module, int32, int32)
//go:linkname Fn4796 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4796
func Fn4796(*base.Module) int32
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4821 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4821
func Fn4821(*base.Module, int32)
//go:linkname Fn4869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4869
func Fn4869(*base.Module, int32) int64
//go:linkname Fn4872 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4872
func Fn4872(*base.Module, int32, int32, int32) int32
//go:linkname Fn4876 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn4876
func Fn4876(*base.Module, int64, int32) int64
//go:linkname Fn4904 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p21.Fn4904
func Fn4904(*base.Module)
//go:linkname Fn4998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn4998
func Fn4998(*base.Module, int32, int32) int32
//go:linkname Fn5014 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn5014
func Fn5014(*base.Module, int32, int32, int32) int32
//go:linkname Fn5016 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn5016
func Fn5016(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5020 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn5020
func Fn5020(*base.Module, int32)
//go:linkname Fn5037 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5037
func Fn5037(*base.Module, int32)
//go:linkname Fn5113 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5113
func Fn5113(*base.Module, int32) int32
//go:linkname Fn5114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn5114
func Fn5114(*base.Module) int64
//go:linkname Fn5124 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5124
func Fn5124(*base.Module, int32)
//go:linkname Fn5125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5129 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5129
func Fn5129(*base.Module, int32)
//go:linkname Fn5177 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn5177
func Fn5177(*base.Module, int32, int32, int32) int32
//go:linkname Fn5217 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn5217
func Fn5217(*base.Module, int32)
//go:linkname Fn5263 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5263
func Fn5263(*base.Module) int32
//go:linkname Fn5386 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn5386
func Fn5386(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5693 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn5693
func Fn5693(*base.Module, int32, int32, int32) int32
//go:linkname Fn5785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5785
func Fn5785(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6329 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn6329
func Fn6329(*base.Module, int32, int32) int32
//go:linkname Fn6399 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn6399
func Fn6399(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn6647 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn6647
func Fn6647(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn6804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn6804
func Fn6804(*base.Module, int32) int32
//go:linkname Fn6805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn6805
func Fn6805(*base.Module, int32) int32
//go:linkname Fn6806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn6806
func Fn6806(*base.Module, int32) int32
//go:linkname Fn6888 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn6888
func Fn6888(*base.Module, int32, int32, int32, int32, int32, int64, int32) int32
//go:linkname Fn6954 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn6954
func Fn6954(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6980 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn6980
func Fn6980(*base.Module, int32, int32) int32
//go:linkname Fn6983 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn6983
func Fn6983(*base.Module, int32) int32
//go:linkname Fn7645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn7645
func Fn7645(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn7672
func Fn7672(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8062 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8062
func Fn8062(*base.Module, int32, int32) int32
//go:linkname Fn8124 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn8124
func Fn8124(*base.Module, int32, int32, int32)
//go:linkname Fn8200 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn8200
func Fn8200(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8254 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn8254
func Fn8254(*base.Module, int32, int32) int32
//go:linkname Fn8447 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn8447
func Fn8447(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8452 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8452
func Fn8452(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8611
func Fn8611(*base.Module, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8678
func Fn8678(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8714 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8714
func Fn8714(*base.Module, int32) int32
//go:linkname Fn8715 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8715
func Fn8715(*base.Module, int32) int32
//go:linkname Fn8799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8799
func Fn8799(*base.Module, int32, int32)
//go:linkname Fn8802 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8802
func Fn8802(*base.Module, int32, int32)
//go:linkname Fn8816 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8816
func Fn8816(*base.Module, int32)
//go:linkname Fn8818 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn8818
func Fn8818(*base.Module) int32
//go:linkname Fn8866 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8866
func Fn8866(*base.Module, int32)
//go:linkname Fn8868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8868
func Fn8868(*base.Module, int32)
//go:linkname Fn8971 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8971
func Fn8971(*base.Module, int32)
//go:linkname Fn8994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p7.Fn8994
func Fn8994(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p8.Fn8996
func Fn8996(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9023 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9023
func Fn9023(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9052
func Fn9052(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn9132
func Fn9132(*base.Module, int32, int32) int32
//go:linkname Fn9157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn9157
func Fn9157(*base.Module, int32, int32)
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9216
func Fn9216(*base.Module, int32, int32, int32) int32
//go:linkname Fn9323 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9323
func Fn9323(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9376 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p29.Fn9376
func Fn9376(*base.Module, int32, int32, int32)
//go:linkname Fn9690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn9690
func Fn9690(*base.Module, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10961 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10961
func Fn10961(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11010 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn11010
func Fn11010(*base.Module, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn11158
func Fn11158(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn11525 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11525
func Fn11525(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11830 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn11830
func Fn11830(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11831 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn11831
func Fn11831(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11847 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11847
func Fn11847(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11867 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn11867
func Fn11867(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12314 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12314
func Fn12314(*base.Module) int32
//go:linkname Fn12315 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12315
func Fn12315(*base.Module, int32)
//go:linkname Fn12334 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12334
func Fn12334(*base.Module, int32) int32
//go:linkname Fn12342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12342
func Fn12342(*base.Module, int32, int64, int32) int32
//go:linkname Fn12388 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12388
func Fn12388(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12405 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12405
func Fn12405(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p11.Fn12408
func Fn12408(*base.Module)
//go:linkname Fn12409 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn12409
func Fn12409(*base.Module)
//go:linkname Fn12435 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12435
func Fn12435(*base.Module, int32, int32, int32) int32
//go:linkname Fn12460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn12460
func Fn12460(*base.Module)
//go:linkname Fn12489 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12489
func Fn12489(*base.Module, int32, int32) int32
//go:linkname Fn12498 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p12.Fn12498
func Fn12498(*base.Module, int32, int32) int32
//go:linkname Fn12550 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn12550
func Fn12550(*base.Module, int32, int32) int32
//go:linkname Fn12621 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12621
func Fn12621(*base.Module)
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12665
func Fn12665(*base.Module, int32, int64)
//go:linkname Fn12667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn12667
func Fn12667(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12677 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn12677
func Fn12677(*base.Module, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12687 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12687
func Fn12687(*base.Module, int32, int32, int32) int32
//go:linkname Fn12688 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12688
func Fn12688(*base.Module, int32, int32, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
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
