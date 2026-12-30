//go:build !arm64 && !amd64

package p113

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn79 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn79
func Fn79(*base.Module, int32) int32
//go:linkname Fn85 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn85
func Fn85(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn131 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn131
func Fn131(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn225 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn225
func Fn225(*base.Module, int32) int32
//go:linkname Fn226 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn226
func Fn226(*base.Module, int32) int32
//go:linkname Fn244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn244
func Fn244(*base.Module, int32) int32
//go:linkname Fn287 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn287
func Fn287(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn508 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn508
func Fn508(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn538 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn538
func Fn538(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn555 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn555
func Fn555(*base.Module, int32) int32
//go:linkname Fn556 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn556
func Fn556(*base.Module, int32) int32
//go:linkname Fn557 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn557
func Fn557(*base.Module, int32) int32
//go:linkname Fn558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn558
func Fn558(*base.Module, int32) int32
//go:linkname Fn559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn559
func Fn559(*base.Module, int32) int32
//go:linkname Fn561 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn561
func Fn561(*base.Module, int32) int32
//go:linkname Fn562 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn562
func Fn562(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn644
func Fn644(*base.Module, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn745 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn745
func Fn745(*base.Module, int32) int32
//go:linkname Fn747 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn747
func Fn747(*base.Module, int32)
//go:linkname Fn754 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn754
func Fn754(*base.Module, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn858 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn858
func Fn858(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1104 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1104
func Fn1104(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1254 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn1254
func Fn1254(*base.Module, int32, int32, int32) int32
//go:linkname Fn1269 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn1269
func Fn1269(*base.Module, int32, int32) int32
//go:linkname Fn1285 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn1285
func Fn1285(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1317 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn1317
func Fn1317(*base.Module, int32, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1401 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn1401
func Fn1401(*base.Module, int32) int32
//go:linkname Fn1530 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1530
func Fn1530(*base.Module, int32) int32
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1575
func Fn1575(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1650
func Fn1650(*base.Module, int64) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1657
func Fn1657(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1665
func Fn1665(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1671 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1671
func Fn1671(*base.Module, int32) int64
//go:linkname Fn1673 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1673
func Fn1673(*base.Module, int32, int32) int64
//go:linkname Fn1690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1690
func Fn1690(*base.Module, int64) int32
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
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn1789
func Fn1789(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1804
func Fn1804(*base.Module, int32, int32, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1813
func Fn1813(*base.Module, int32, int32, int32) int32
//go:linkname Fn1815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn1815
func Fn1815(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1821 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1821
func Fn1821(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1823 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn1823
func Fn1823(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1844 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1844
func Fn1844(*base.Module, int32, int32) int32
//go:linkname Fn1860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn1860
func Fn1860(*base.Module, int32) int32
//go:linkname Fn1869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1959 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1959
func Fn1959(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1960 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1960
func Fn1960(*base.Module, int32, int32, int32) int32
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2143 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2153 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2159 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn2608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2619 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2619
func Fn2619(*base.Module, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn2625
func Fn2625(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn2642
func Fn2642(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2661
func Fn2661(*base.Module, int32) int32
//go:linkname Fn2663 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2663
func Fn2663(*base.Module, int32, int32) int32
//go:linkname Fn2678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2678
func Fn2678(*base.Module, int32) int32
//go:linkname Fn2703 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2703
func Fn2703(*base.Module, int32, int32) int32
//go:linkname Fn2885 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn2885
func Fn2885(*base.Module, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3006 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn3006
func Fn3006(*base.Module, int32, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3047 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn3047
func Fn3047(*base.Module, int32, int32) int32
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
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3074 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn3074
func Fn3074(*base.Module, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn3112 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3112
func Fn3112(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3190 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p24.Fn3190
func Fn3190(*base.Module, int32, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3420 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn3420
func Fn3420(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3482 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3482
func Fn3482(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3483 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3483
func Fn3483(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3484 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3484
func Fn3484(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3535 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn3535
func Fn3535(*base.Module, int32) int32
//go:linkname Fn3627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn3627
func Fn3627(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3914 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn3914
func Fn3914(*base.Module, int32, int32) int32
//go:linkname Fn3916 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn3916
func Fn3916(*base.Module, int32, int32, int32) int32
//go:linkname Fn3921 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3921
func Fn3921(*base.Module, int32)
//go:linkname Fn3954 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn3954
func Fn3954(*base.Module, int32, int32) int32
//go:linkname Fn3957 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn3957
func Fn3957(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3958 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3958
func Fn3958(*base.Module, int32, int32) int32
//go:linkname Fn3959 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn3959
func Fn3959(*base.Module, int32)
//go:linkname Fn4017 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn4017
func Fn4017(*base.Module, int32, int32, int32) int32
//go:linkname Fn4071 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4071
func Fn4071(*base.Module, int32)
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
//go:linkname Fn4113 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4113
func Fn4113(*base.Module, int32, int32)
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
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4149 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn4149
func Fn4149(*base.Module, int32, int32, int32) int32
//go:linkname Fn4154 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn4154
func Fn4154(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn4157
func Fn4157(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4159 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn4159
func Fn4159(*base.Module, int32, int32, int32) int32
//go:linkname Fn4187 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4187
func Fn4187(*base.Module, int32) int32
//go:linkname Fn4191 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn4191
func Fn4191(*base.Module, int32, int32, int32) int32
//go:linkname Fn4207 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn4207
func Fn4207(*base.Module, int32, int32, int32) int32
//go:linkname Fn4215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4215
func Fn4215(*base.Module, int32)
//go:linkname Fn4217 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4217
func Fn4217(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4230 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn4230
func Fn4230(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4235 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn4235
func Fn4235(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4284 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn4284
func Fn4284(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4292 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4292
func Fn4292(*base.Module) int32
//go:linkname Fn4294 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn4294
func Fn4294(*base.Module, int32, int32, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4447 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn4447
func Fn4447(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4500 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn4500
func Fn4500(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4606 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4606
func Fn4606(*base.Module, int32)
//go:linkname Fn4609 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn4609
func Fn4609(*base.Module, int32) int32
//go:linkname Fn4610 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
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
//go:linkname Fn4674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4710 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p2.Fn4710
func Fn4710(*base.Module) int32
//go:linkname Fn4712 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4712
func Fn4712(*base.Module) int32
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4738 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4740
func Fn4740(*base.Module, int32, int32) int32
//go:linkname Fn4742 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4742
func Fn4742(*base.Module, int32, int32) int32
//go:linkname Fn4760 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4760
func Fn4760(*base.Module, int32)
//go:linkname Fn4763 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4763
func Fn4763(*base.Module, int32, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4789
func Fn4789(*base.Module, int32) int32
//go:linkname Fn4796 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4796
func Fn4796(*base.Module) int32
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4823 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4823
func Fn4823(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn4833 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn4833
func Fn4833(*base.Module, int32, int32, int32) int32
//go:linkname Fn4834 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn4834
func Fn4834(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4836 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn4836
func Fn4836(*base.Module, int32, int32)
//go:linkname Fn4870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4870
func Fn4870(*base.Module, int64) int64
//go:linkname Fn4901 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p16.Fn4901
func Fn4901(*base.Module, int32, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5019 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5019
func Fn5019(*base.Module, int32, int32, int32) int32
//go:linkname Fn5115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn5115
func Fn5115(*base.Module) int32
//go:linkname Fn5124 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5124
func Fn5124(*base.Module, int32)
//go:linkname Fn5125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn5147
func Fn5147(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5174 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn5174
func Fn5174(*base.Module, int32, int32)
//go:linkname Fn5226 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn5226
func Fn5226(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn5245
func Fn5245(*base.Module, int32, int32) int32
//go:linkname Fn5250 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn5250
func Fn5250(*base.Module, int32, int32, int32) int32
//go:linkname Fn5359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5359
func Fn5359(*base.Module, int32, int32, int64) int32
//go:linkname Fn5376 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn5376
func Fn5376(*base.Module, int32)
//go:linkname Fn5562 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn5562
func Fn5562(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5761 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn5761
func Fn5761(*base.Module, int32, int32) int32
//go:linkname Fn5774 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn5774
func Fn5774(*base.Module, int32, int32, int32) int32
//go:linkname Fn5782 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn5782
func Fn5782(*base.Module, int32, int32, int32) int32
//go:linkname Fn5785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5785
func Fn5785(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6206 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn6206
func Fn6206(*base.Module, int32, int32, int32) int32
//go:linkname Fn6327 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn6327
func Fn6327(*base.Module, int32) int32
//go:linkname Fn6404 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn6404
func Fn6404(*base.Module, int32, int32) int32
//go:linkname Fn6529 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn6529
func Fn6529(*base.Module, int32, int32, int32) int32
//go:linkname Fn6806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn6806
func Fn6806(*base.Module, int32) int32
//go:linkname Fn6906 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn6906
func Fn6906(*base.Module, int32, int32, int32) int32
//go:linkname Fn6924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn7435 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn7435
func Fn7435(*base.Module, int32, int32, int32) int32
//go:linkname Fn7806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn7806
func Fn7806(*base.Module, int32, int32) int32
//go:linkname Fn8061 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8061
func Fn8061(*base.Module, int32) int32
//go:linkname Fn8239 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8239
func Fn8239(*base.Module, int32) int32
//go:linkname Fn8251 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn8251
func Fn8251(*base.Module, int32) int32
//go:linkname Fn8309 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8309
func Fn8309(*base.Module, int32) int64
//go:linkname Fn8311 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8311
func Fn8311(*base.Module, int32) int64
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
//go:linkname Fn8573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn8573
func Fn8573(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8618
func Fn8618(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8795 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p58.Fn8795
func Fn8795(*base.Module, int32, int32)
//go:linkname Fn8801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8801
func Fn8801(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8802 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8802
func Fn8802(*base.Module, int32, int32)
//go:linkname Fn8835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn8835
func Fn8835(*base.Module, int32, int32)
//go:linkname Fn8944 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn8944
func Fn8944(*base.Module, int32, int32)
//go:linkname Fn8994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p7.Fn8994
func Fn8994(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p8.Fn8996
func Fn8996(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8997 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p10.Fn8997
func Fn8997(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn8998
func Fn8998(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn9364
func Fn9364(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn9805
func Fn9805(*base.Module, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10986 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn10986
func Fn10986(*base.Module, int32, int32)
//go:linkname Fn11016 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn11016
func Fn11016(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11023 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn11023
func Fn11023(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn11158
func Fn11158(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn11160
func Fn11160(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p40.Fn11203
func Fn11203(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11212 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn11212
func Fn11212(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn11216
func Fn11216(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn11219
func Fn11219(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11357 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn11357
func Fn11357(*base.Module, int32)
//go:linkname Fn11401 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn11401
func Fn11401(*base.Module, int32)
//go:linkname Fn11403 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn11403
func Fn11403(*base.Module) int32
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11412 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11505
func Fn11505(*base.Module, int32, int32)
//go:linkname Fn11560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11560
func Fn11560(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11562 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11562
func Fn11562(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11651 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn11651
func Fn11651(*base.Module, int32)
//go:linkname Fn11867 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn11867
func Fn11867(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12059 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn12059
func Fn12059(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12336
func Fn12336(*base.Module, int32, int32, int32) int32
//go:linkname Fn12339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12339
func Fn12339(*base.Module, int32, int32) int32
//go:linkname Fn12340 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12340
func Fn12340(*base.Module, int32, int32) int32
//go:linkname Fn12342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12342
func Fn12342(*base.Module, int32, int64, int32) int32
//go:linkname Fn12357 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12357
func Fn12357(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn12372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn12372
func Fn12372(*base.Module, int32)
//go:linkname Fn12408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p11.Fn12408
func Fn12408(*base.Module)
//go:linkname Fn12424 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12424
func Fn12424(*base.Module, int32, int32) int32
//go:linkname Fn12455 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p7.Fn12455
func Fn12455(*base.Module, int32, int32)
//go:linkname Fn12480 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12480
func Fn12480(*base.Module, int32) int32
//go:linkname Fn12486 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12486
func Fn12486(*base.Module, int32) int32
//go:linkname Fn12487 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12487
func Fn12487(*base.Module, int32, int32) int32
//go:linkname Fn12491 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12491
func Fn12491(*base.Module, int32, int32, int32)
//go:linkname Fn12492 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12492
func Fn12492(*base.Module, int32, int32, int32)
//go:linkname Fn12493 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12493
func Fn12493(*base.Module, int32) int32
//go:linkname Fn12494 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12494
func Fn12494(*base.Module, int32, int32) int32
//go:linkname Fn12503 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn12503
func Fn12503(*base.Module, int32, int32) int32
//go:linkname Fn12504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12504
func Fn12504(*base.Module, int32) int32
//go:linkname Fn12508 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12508
func Fn12508(*base.Module, int32) int32
//go:linkname Fn12520 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12520
func Fn12520(*base.Module, int32, int32) int32
//go:linkname Fn12523 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12523
func Fn12523(*base.Module, int32, int32) int32
//go:linkname Fn12590 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12590
func Fn12590(*base.Module, float64, int32) float64
//go:linkname Fn12595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12595
func Fn12595(*base.Module, float64) float64
//go:linkname Fn12596 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12596
func Fn12596(*base.Module, float64, int32) float64
//go:linkname Fn12620 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12620
func Fn12620(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12637
func Fn12637(*base.Module, int32, int32) int32
//go:linkname Fn12646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12687 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12687
func Fn12687(*base.Module, int32, int32, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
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
