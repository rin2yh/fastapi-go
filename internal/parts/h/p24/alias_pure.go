//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn68 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn88 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn90 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn90
func Fn90(*base.Module, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn142 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn145 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn145
func Fn145(*base.Module, int32, int32) int32
//go:linkname Fn149 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn149
func Fn149(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn224 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn224
func Fn224(*base.Module, int32) int32
//go:linkname Fn225 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn225
func Fn225(*base.Module, int32) int32
//go:linkname Fn256 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn256
func Fn256(*base.Module, int32) int32
//go:linkname Fn269 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn269
func Fn269(*base.Module, int32) int32
//go:linkname Fn296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn296
func Fn296(*base.Module, int32) int32
//go:linkname Fn297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn297
func Fn297(*base.Module, int32) int32
//go:linkname Fn319 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn319
func Fn319(*base.Module, int32) int32
//go:linkname Fn332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn332
func Fn332(*base.Module, int32) int32
//go:linkname Fn336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn336
func Fn336(*base.Module, int32) int32
//go:linkname Fn339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn339
func Fn339(*base.Module, int32) int32
//go:linkname Fn354 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn354
func Fn354(*base.Module, int32) int32
//go:linkname Fn355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn355
func Fn355(*base.Module, int32) int32
//go:linkname Fn372 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn372
func Fn372(*base.Module, int32) int32
//go:linkname Fn377 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn377
func Fn377(*base.Module, int32) int32
//go:linkname Fn442 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn442
func Fn442(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn519
func Fn519(*base.Module, int32)
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn616 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn616
func Fn616(*base.Module, int32, int32) int32
//go:linkname Fn617 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn617
func Fn617(*base.Module, int32, int32, int32) int32
//go:linkname Fn666 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn666
func Fn666(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn667 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn667
func Fn667(*base.Module, int32, int32, int32)
//go:linkname Fn668 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn668
func Fn668(*base.Module, int32, int32, int32) int32
//go:linkname Fn670 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn670
func Fn670(*base.Module, int32, int32) int32
//go:linkname Fn673 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn673
func Fn673(*base.Module, int32, int32) int32
//go:linkname Fn764 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn764
func Fn764(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn765 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn765
func Fn765(*base.Module, int32, int32, int32)
//go:linkname Fn766 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn766
func Fn766(*base.Module, int32, int32, int32) int32
//go:linkname Fn770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn770
func Fn770(*base.Module, int32, int32) int32
//go:linkname Fn774 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn774
func Fn774(*base.Module, int32, int32) int32
//go:linkname Fn776 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn776
func Fn776(*base.Module, int32, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn816
func Fn816(*base.Module, int32, int32) int32
//go:linkname Fn829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn829
func Fn829(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn830 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn830
func Fn830(*base.Module, int32, int32, int32)
//go:linkname Fn831 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn831
func Fn831(*base.Module, int32, int32, int32) int32
//go:linkname Fn888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn888
func Fn888(*base.Module, int32) int32
//go:linkname Fn889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn889
func Fn889(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn899 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn899
func Fn899(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn913 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn913
func Fn913(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1568 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1568
func Fn1568(*base.Module, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1697 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1697
func Fn1697(*base.Module, int32, int32, int32) int32
//go:linkname Fn1701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1701
func Fn1701(*base.Module, int32, int32) int32
//go:linkname Fn1709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1709
func Fn1709(*base.Module, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1781
func Fn1781(*base.Module, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1791
func Fn1791(*base.Module, int32) int32
//go:linkname Fn1803 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn1803
func Fn1803(*base.Module, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1834 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn1834
func Fn1834(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1927
func Fn1927(*base.Module) int32
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1938 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1938
func Fn1938(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1942 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn1942
func Fn1942(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1946
func Fn1946(*base.Module, int32, int32, int32) int32
//go:linkname Fn1972 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1972
func Fn1972(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2003 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2003
func Fn2003(*base.Module, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2068 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2068
func Fn2068(*base.Module, int32)
//go:linkname Fn2236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2236
func Fn2236(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2318
func Fn2318(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2331
func Fn2331(*base.Module, int32) int32
//go:linkname Fn2340 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2340
func Fn2340(*base.Module, int32, int32, int32) int32
//go:linkname Fn2344 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2344
func Fn2344(*base.Module, int32, int32, int32) int32
//go:linkname Fn2345 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2345
func Fn2345(*base.Module, int32) int32
//go:linkname Fn2347 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn2347
func Fn2347(*base.Module, int32) int32
//go:linkname Fn2348 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2348
func Fn2348(*base.Module, int32, int32) int32
//go:linkname Fn2349 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2349
func Fn2349(*base.Module, int32, int32) int32
//go:linkname Fn2354 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2354
func Fn2354(*base.Module, int32, int32, int32) int32
//go:linkname Fn2368 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn2368
func Fn2368(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2373
func Fn2373(*base.Module, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2427
func Fn2427(*base.Module, int32, int32, int32)
//go:linkname Fn2428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn2428
func Fn2428(*base.Module, int32)
//go:linkname Fn2430 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2430
func Fn2430(*base.Module, int32, int32)
//go:linkname Fn2431 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2431
func Fn2431(*base.Module, int32, int32, int32)
//go:linkname Fn2432 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2432
func Fn2432(*base.Module, int32)
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn2442
func Fn2442(*base.Module, int32, int32)
//go:linkname Fn2450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2450
func Fn2450(*base.Module, int32)
//go:linkname Fn2464 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2464
func Fn2464(*base.Module, int32, int32)
//go:linkname Fn2472 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn2472
func Fn2472(*base.Module, int32, int32)
//go:linkname Fn2491 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn2491
func Fn2491(*base.Module, int32)
//go:linkname Fn2492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn2492
func Fn2492(*base.Module)
//go:linkname Fn2493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn2493
func Fn2493(*base.Module)
//go:linkname Fn2494 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn2494
func Fn2494(*base.Module) int32
//go:linkname Fn2497 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn2497
func Fn2497(*base.Module, int32)
//go:linkname Fn2528 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn2528
func Fn2528(*base.Module, int32, int32, int32)
//go:linkname Fn2578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2578
func Fn2578(*base.Module, int32)
//go:linkname Fn2579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2579
func Fn2579(*base.Module, int32) int32
//go:linkname Fn2580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2580
func Fn2580(*base.Module, int32, int32) int32
//go:linkname Fn2581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2581
func Fn2581(*base.Module, int32, int32) int32
//go:linkname Fn2582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2582
func Fn2582(*base.Module, int32)
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn2658
func Fn2658(*base.Module, int32, int32) int32
//go:linkname Fn2663 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2663
func Fn2663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2673 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn2673
func Fn2673(*base.Module, int32, int32) int32
//go:linkname Fn2674 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn2674
func Fn2674(*base.Module, int32, int32) int32
//go:linkname Fn2681 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2681
func Fn2681(*base.Module, int32) int32
//go:linkname Fn2682 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2682
func Fn2682(*base.Module, int32) int32
//go:linkname Fn2687 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2687
func Fn2687(*base.Module, int32, int32) int32
//go:linkname Fn2690 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2690
func Fn2690(*base.Module, int32, int32) int32
//go:linkname Fn2691 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2691
func Fn2691(*base.Module, int32, int32) int32
//go:linkname Fn2692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn2692
func Fn2692(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2705 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn2705
func Fn2705(*base.Module, int32, int32) int32
//go:linkname Fn2802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn2802
func Fn2802(*base.Module, int32, int32) int32
//go:linkname Fn2834 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2834
func Fn2834(*base.Module, int32, int32) int32
//go:linkname Fn2863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2863
func Fn2863(*base.Module, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2868 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn2868
func Fn2868(*base.Module, int32, int32, int32) int32
//go:linkname Fn3247 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn3247
func Fn3247(*base.Module, int32, int32, int32) int32
//go:linkname Fn3297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3297
func Fn3297(*base.Module, int32, int32) int32
//go:linkname Fn3305 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn3305
func Fn3305(*base.Module, int32, int32) int32
//go:linkname Fn3307 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3307
func Fn3307(*base.Module, int32, int32) int32
//go:linkname Fn3308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3310
func Fn3310(*base.Module, int32) int32
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn3447 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3447
func Fn3447(*base.Module, int32, int32) int32
//go:linkname Fn3508 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn3508
func Fn3508(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn3509
func Fn3509(*base.Module, int32, int32, int32)
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn3510
func Fn3510(*base.Module, int32, int32, int32) int32
//go:linkname Fn3633 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3633
func Fn3633(*base.Module, int32, int32, int32) int32
//go:linkname Fn3643 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3643
func Fn3643(*base.Module, int32, int32) int32
//go:linkname Fn3647 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn3647
func Fn3647(*base.Module, int32, int32) int32
//go:linkname Fn3783 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3783
func Fn3783(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3784
func Fn3784(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3789
func Fn3789(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3791 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3791
func Fn3791(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3794 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3794
func Fn3794(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3802
func Fn3802(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3888
func Fn3888(*base.Module, int32, int32) int32
//go:linkname Fn3896 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn3896
func Fn3896(*base.Module, int32, int32) int32
//go:linkname Fn3909 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn3909
func Fn3909(*base.Module, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4010 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4010
func Fn4010(*base.Module, int32, int32) int32
//go:linkname Fn4013 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4013
func Fn4013(*base.Module, int32, int32, int32) int32
//go:linkname Fn4454 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4454
func Fn4454(*base.Module, int32, int32, int32) int32
//go:linkname Fn4456 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4456
func Fn4456(*base.Module, int32)
//go:linkname Fn4458 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn4458
func Fn4458(*base.Module, int32, int32, int32)
//go:linkname Fn4459 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4459
func Fn4459(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4462 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4462
func Fn4462(*base.Module, int32, int32)
//go:linkname Fn4463 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4463
func Fn4463(*base.Module, int32)
//go:linkname Fn4466 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4466
func Fn4466(*base.Module, int32, int32, int32)
//go:linkname Fn4467 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4467
func Fn4467(*base.Module, int32, int32)
//go:linkname Fn4469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4469
func Fn4469(*base.Module) int32
//go:linkname Fn4470 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4470
func Fn4470(*base.Module, int32, int32) int32
//go:linkname Fn4472 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn4472
func Fn4472(*base.Module, int32, int32, int32)
//go:linkname Fn4473 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4473
func Fn4473(*base.Module, int32, int32) int32
//go:linkname Fn4474 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4474
func Fn4474(*base.Module, int32) int32
//go:linkname Fn4477 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4477
func Fn4477(*base.Module) int32
//go:linkname Fn4479 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4479
func Fn4479(*base.Module)
//go:linkname Fn4489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4489
func Fn4489(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4492
func Fn4492(*base.Module) int32
//go:linkname Fn4493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4493
func Fn4493(*base.Module) int32
//go:linkname Fn4495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4495
func Fn4495(*base.Module, int32, int32, int32) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4587 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4587
func Fn4587(*base.Module, int32)
//go:linkname Fn4588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4588
func Fn4588(*base.Module, int32) int32
//go:linkname Fn4589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4589
func Fn4589(*base.Module, int32, int32) int32
//go:linkname Fn4590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4590
func Fn4590(*base.Module, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4594
func Fn4594(*base.Module, int32) int32
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4669
func Fn4669(*base.Module, int32) int32
//go:linkname Fn4798 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4798
func Fn4798(*base.Module, int32) int32
//go:linkname Fn4886 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4886
func Fn4886(*base.Module, int32, int32, int32) int32
//go:linkname Fn4888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn4888
func Fn4888(*base.Module, int32, int32) int32
//go:linkname Fn5097 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5097
func Fn5097(*base.Module, int32) int32
//go:linkname Fn5134 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5134
func Fn5134(*base.Module, int32, int32, int32) int32
//go:linkname Fn5162 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5162
func Fn5162(*base.Module, int32, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5198
func Fn5198(*base.Module, int32, int32) int32
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn5336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5336
func Fn5336(*base.Module) int32
//go:linkname Fn5355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5355
func Fn5355(*base.Module, int32) int32
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5362
func Fn5362(*base.Module) int32
//go:linkname Fn5436 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5436
func Fn5436(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5442 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn5442
func Fn5442(*base.Module, int64, int32, int32, int32)
//go:linkname Fn5823 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5823
func Fn5823(*base.Module, int32, int32) int32
//go:linkname Fn6658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn6658
func Fn6658(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7225 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn7225
func Fn7225(*base.Module, int32, int32, int32) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn7580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7580
func Fn7580(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7591
func Fn7591(*base.Module, int32, int32, int32) int32
//go:linkname Fn7724 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn7724
func Fn7724(*base.Module, int64) int32
//go:linkname Fn7725 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn7725
func Fn7725(*base.Module, int32) int32
//go:linkname Fn7729 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn7729
func Fn7729(*base.Module, int64) int64
//go:linkname Fn8471 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn8471
func Fn8471(*base.Module, int32, int32) int32
//go:linkname Fn8710 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn8710
func Fn8710(*base.Module, int32)
//go:linkname Fn8721 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn8721
func Fn8721(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8722 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn8722
func Fn8722(*base.Module, int32, int32) int32
//go:linkname Fn8724 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn8724
func Fn8724(*base.Module, int32) int32
//go:linkname Fn8732 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn8732
func Fn8732(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8817 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn8817
func Fn8817(*base.Module, int32, int32, int32, int32, int64, int32)
//go:linkname Fn8820 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn8820
func Fn8820(*base.Module, int32, int32, int32) int32
//go:linkname Fn8821 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn8821
func Fn8821(*base.Module, int32, int32, int32) int32
//go:linkname Fn8827 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn8827
func Fn8827(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8833 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn8833
func Fn8833(*base.Module, int32, int32, int32) int32
//go:linkname Fn8834 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn8834
func Fn8834(*base.Module, int32, int32, int32) int32
//go:linkname Fn8841 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn8841
func Fn8841(*base.Module, int32, int64)
//go:linkname Fn9168 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9168
func Fn9168(*base.Module) int32
//go:linkname Fn9171 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn9171
func Fn9171(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9177
func Fn9177(*base.Module, int32, int32) int32
//go:linkname Fn9187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9187
func Fn9187(*base.Module, int32) int32
//go:linkname Fn9306 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9306
func Fn9306(*base.Module, int32) int32
//go:linkname Fn9310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9310
func Fn9310(*base.Module, int32) int32
//go:linkname Fn9334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9334
func Fn9334(*base.Module, int32) int32
//go:linkname Fn9345 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9345
func Fn9345(*base.Module, int32, int32, int32)
//go:linkname Fn9351 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9351
func Fn9351(*base.Module)
//go:linkname Fn9359 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn9359
func Fn9359(*base.Module, int32, int32) int32
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
//go:linkname Fn9535 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9535
func Fn9535(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9566 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9566
func Fn9566(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9567 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9567
func Fn9567(*base.Module, int32, int32, int32) int32
