//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn68 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn88 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn91 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn91
func Fn91(*base.Module, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn226 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn226
func Fn226(*base.Module, int32) int32
//go:linkname Fn238 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn238
func Fn238(*base.Module, int32) int32
//go:linkname Fn240 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn240
func Fn240(*base.Module, int32) int32
//go:linkname Fn241 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn241
func Fn241(*base.Module, int32) int32
//go:linkname Fn246 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn246
func Fn246(*base.Module, int32) int32
//go:linkname Fn440 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn440
func Fn440(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn507
func Fn507(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn519
func Fn519(*base.Module, int32)
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn540
func Fn540(*base.Module, int32, int32, int32) int32
//go:linkname Fn547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn547
func Fn547(*base.Module, int32, int32) int32
//go:linkname Fn548 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn548
func Fn548(*base.Module, int32, int32) int32
//go:linkname Fn590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn590
func Fn590(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn617 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn617
func Fn617(*base.Module, int32, int32, int32) int32
//go:linkname Fn670 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn670
func Fn670(*base.Module, int32, int32) int32
//go:linkname Fn673 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn673
func Fn673(*base.Module, int32, int32) int32
//go:linkname Fn674 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn674
func Fn674(*base.Module, int32, int32) int32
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
//go:linkname Fn889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn889
func Fn889(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn900
func Fn900(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn909 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn909
func Fn909(*base.Module, int32, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn913 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn913
func Fn913(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn921 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn921
func Fn921(*base.Module, int32, int32, int32) int32
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1242 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn1242
func Fn1242(*base.Module, int32, int32) int32
//go:linkname Fn1265 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn1265
func Fn1265(*base.Module, int32, int32, int32) int32
//go:linkname Fn1423 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1423
func Fn1423(*base.Module, int32, int32, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1590
func Fn1590(*base.Module, int32, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1700
func Fn1700(*base.Module, int32, int32) int32
//go:linkname Fn1701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1701
func Fn1701(*base.Module, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1781
func Fn1781(*base.Module, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn1785
func Fn1785(*base.Module, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1790 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1790
func Fn1790(*base.Module, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1792
func Fn1792(*base.Module, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1809 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1809
func Fn1809(*base.Module, int32) int32
//go:linkname Fn1811 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1811
func Fn1811(*base.Module, int64) int32
//go:linkname Fn1812 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1812
func Fn1812(*base.Module, int32) int32
//go:linkname Fn1829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1829
func Fn1829(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1835 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1835
func Fn1835(*base.Module, int64) int32
//go:linkname Fn1840 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1840
func Fn1840(*base.Module, int32, int32) float64
//go:linkname Fn1846 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn1846
func Fn1846(*base.Module, int32, int64) int32
//go:linkname Fn1848 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn1848
func Fn1848(*base.Module, int32, int64) int32
//go:linkname Fn1855 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn1855
func Fn1855(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn1857
func Fn1857(*base.Module, int32, int32) int32
//go:linkname Fn1858 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn1858
func Fn1858(*base.Module, int32, int32) int32
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1946
func Fn1946(*base.Module, int32, int32, int32) int32
//go:linkname Fn1954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1954
func Fn1954(*base.Module, int32, int32, int32) int32
//go:linkname Fn1964 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1964
func Fn1964(*base.Module, int32, int32, int32) int32
//go:linkname Fn1998 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1998
func Fn1998(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2003 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2003
func Fn2003(*base.Module, int32, int32) int32
//go:linkname Fn2029 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2029
func Fn2029(*base.Module, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2277
func Fn2277(*base.Module, int32) int32
//go:linkname Fn2281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2281
func Fn2281(*base.Module, int32) int32
//go:linkname Fn2318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2318
func Fn2318(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2328
func Fn2328(*base.Module, int32) int32
//go:linkname Fn2333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2333
func Fn2333(*base.Module, int32) int32
//go:linkname Fn2334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2334
func Fn2334(*base.Module, int32) int32
//go:linkname Fn2336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn2336
func Fn2336(*base.Module, int32) int32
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
//go:linkname Fn2373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2373
func Fn2373(*base.Module, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2390 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2390
func Fn2390(*base.Module, int32)
//go:linkname Fn2427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2427
func Fn2427(*base.Module, int32, int32, int32)
//go:linkname Fn2428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn2428
func Fn2428(*base.Module, int32)
//go:linkname Fn2429 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2429
func Fn2429(*base.Module, int32, int32, int32)
//go:linkname Fn2448 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn2448
func Fn2448(*base.Module, int32)
//go:linkname Fn2455 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn2455
func Fn2455(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2462 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn2462
func Fn2462(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2464 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2464
func Fn2464(*base.Module, int32, int32)
//go:linkname Fn2466 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn2466
func Fn2466(*base.Module, int32, int32)
//go:linkname Fn2474 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn2474
func Fn2474(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2494 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn2494
func Fn2494(*base.Module) int32
//go:linkname Fn2496 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2496
func Fn2496(*base.Module, int32)
//go:linkname Fn2524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn2524
func Fn2524(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2525 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn2525
func Fn2525(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2575
func Fn2575(*base.Module, int32) int32
//go:linkname Fn2576 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2576
func Fn2576(*base.Module, int32, int32) int32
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
//go:linkname Fn2587 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2587
func Fn2587(*base.Module, int32)
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2663 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2663
func Fn2663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2818 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn2818
func Fn2818(*base.Module, int32, int32) int32
//go:linkname Fn2863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2863
func Fn2863(*base.Module, int32, int32) int32
//go:linkname Fn2864 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2864
func Fn2864(*base.Module, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2882
func Fn2882(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3247 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn3247
func Fn3247(*base.Module, int32, int32, int32) int32
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3254 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3254
func Fn3254(*base.Module, int32, int32) int32
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3283 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3283
func Fn3283(*base.Module, int32, int32) int32
//go:linkname Fn3287 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3287
func Fn3287(*base.Module, int32) int32
//go:linkname Fn3288 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3288
func Fn3288(*base.Module, int32) int32
//go:linkname Fn3290 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3290
func Fn3290(*base.Module) int32
//go:linkname Fn3293 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn3293
func Fn3293(*base.Module, int32) int32
//go:linkname Fn3295 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn3295
func Fn3295(*base.Module, int32) int32
//go:linkname Fn3296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn3296
func Fn3296(*base.Module, int32, int32) int32
//go:linkname Fn3308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3310
func Fn3310(*base.Module, int32) int32
//go:linkname Fn3312 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3312
func Fn3312(*base.Module, int32, int32, int32) int32
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3347 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn3347
func Fn3347(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3371 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn3371
func Fn3371(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3381
func Fn3381(*base.Module, int32) int32
//go:linkname Fn3447 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3447
func Fn3447(*base.Module, int32, int32) int32
//go:linkname Fn3490 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3490
func Fn3490(*base.Module, int32) int32
//go:linkname Fn3633 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3633
func Fn3633(*base.Module, int32, int32, int32) int32
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3888
func Fn3888(*base.Module, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4238 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn4238
func Fn4238(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn4239
func Fn4239(*base.Module, int32)
//go:linkname Fn4368 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4368
func Fn4368(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4370 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn4370
func Fn4370(*base.Module, int32, int32, int32) int32
//go:linkname Fn4372 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4372
func Fn4372(*base.Module, int32, int32, int32) int32
//go:linkname Fn4373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4373
func Fn4373(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4376 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4376
func Fn4376(*base.Module, int32, int32)
//go:linkname Fn4382 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4382
func Fn4382(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4384 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn4384
func Fn4384(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4385 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4385
func Fn4385(*base.Module, int32, int32, int32) int32
//go:linkname Fn4399 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn4399
func Fn4399(*base.Module, int32, int32) int32
//go:linkname Fn4411 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn4411
func Fn4411(*base.Module, int32) int32
//go:linkname Fn4415 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn4415
func Fn4415(*base.Module, int32, int32) int32
//go:linkname Fn4418 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn4418
func Fn4418(*base.Module, int32, int32) int32
//go:linkname Fn4421 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4421
func Fn4421(*base.Module, int32)
//go:linkname Fn4422 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4422
func Fn4422(*base.Module, int32)
//go:linkname Fn4451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4451
func Fn4451(*base.Module, int32, int32)
//go:linkname Fn4452 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4452
func Fn4452(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4453 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn4453
func Fn4453(*base.Module, int32, int32) int32
//go:linkname Fn4454 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4454
func Fn4454(*base.Module, int32, int32, int32) int32
//go:linkname Fn4456 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4456
func Fn4456(*base.Module, int32)
//go:linkname Fn4459 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4459
func Fn4459(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4460 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4460
func Fn4460(*base.Module, int32)
//go:linkname Fn4461 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p5.Fn4461
func Fn4461(*base.Module, int32) int32
//go:linkname Fn4462 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4462
func Fn4462(*base.Module, int32, int32)
//go:linkname Fn4466 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4466
func Fn4466(*base.Module, int32, int32, int32)
//go:linkname Fn4467 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4467
func Fn4467(*base.Module, int32, int32)
//go:linkname Fn4469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4469
func Fn4469(*base.Module) int32
//go:linkname Fn4470 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4470
func Fn4470(*base.Module, int32, int32) int32
//go:linkname Fn4471 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4471
func Fn4471(*base.Module, int32, int32)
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
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4508 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4508
func Fn4508(*base.Module, int32, int32, int32) int32
//go:linkname Fn4518 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn4518
func Fn4518(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4521 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4521
func Fn4521(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4583
func Fn4583(*base.Module, int32)
//go:linkname Fn4588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4588
func Fn4588(*base.Module, int32) int32
//go:linkname Fn4589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4589
func Fn4589(*base.Module, int32, int32) int32
//go:linkname Fn4590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4590
func Fn4590(*base.Module, int32, int32) int32
//go:linkname Fn4600 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn4600
func Fn4600(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4620 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p9.Fn4620
func Fn4620(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4657
func Fn4657(*base.Module) int32
//go:linkname Fn4658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4658
func Fn4658(*base.Module, int32)
//go:linkname Fn4660 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn4660
func Fn4660(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5083 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5083
func Fn5083(*base.Module, int32)
//go:linkname Fn5125 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5126
func Fn5126(*base.Module, int32, int32) int32
//go:linkname Fn5127 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn5127
func Fn5127(*base.Module, int32, int32) int32
//go:linkname Fn5128 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5128
func Fn5128(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5134 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5134
func Fn5134(*base.Module, int32, int32, int32) int32
//go:linkname Fn5135 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5135
func Fn5135(*base.Module, int32, int32, int32) int32
//go:linkname Fn5138 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5138
func Fn5138(*base.Module, int32, int32, int32) int32
//go:linkname Fn5139 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5139
func Fn5139(*base.Module, int32, int32, int32) int32
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5202 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5202
func Fn5202(*base.Module, int32, int32) int32
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5246 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5246
func Fn5246(*base.Module, int32) int32
//go:linkname Fn5249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p2.Fn5249
func Fn5249(*base.Module, int32, int32, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5284 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5284
func Fn5284(*base.Module, int32)
//go:linkname Fn5287 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5287
func Fn5287(*base.Module, int32) int32
//go:linkname Fn5288 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5288
func Fn5288(*base.Module, int32) int32
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5303 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5303
func Fn5303(*base.Module) int32
//go:linkname Fn5304 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5304
func Fn5304(*base.Module, int64) int32
//go:linkname Fn5305 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn5305
func Fn5305(*base.Module, int32) int32
//go:linkname Fn5312 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5312
func Fn5312(*base.Module, int32)
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn5332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5332
func Fn5332(*base.Module, int32) int32
//go:linkname Fn5378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn5378
func Fn5378(*base.Module, int32, int32)
//go:linkname Fn5433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5433
func Fn5433(*base.Module, int64) int64
//go:linkname Fn5529 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn5529
func Fn5529(*base.Module, int32, int32) int32
//go:linkname Fn5532 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5532
func Fn5532(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5698
func Fn5698(*base.Module) int32
//go:linkname Fn5713 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5713
func Fn5713(*base.Module, int32, int64, int32) int32
//go:linkname Fn5715 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5715
func Fn5715(*base.Module, int32, int32) int32
//go:linkname Fn5800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p8.Fn5800
func Fn5800(*base.Module, int32, int32) float64
//go:linkname Fn5812 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p11.Fn5812
func Fn5812(*base.Module, float64, int32, int32, int32, int32, int32) int32
//go:linkname Fn5954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn5954
func Fn5954(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6411 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn6411
func Fn6411(*base.Module, int32, int32) int32
//go:linkname Fn6530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn6530
func Fn6530(*base.Module, int32, int32) int32
//go:linkname Fn6877 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn6877
func Fn6877(*base.Module, int32) int32
//go:linkname Fn6881 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn6881
func Fn6881(*base.Module, int32, int32) int32
//go:linkname Fn7545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn7545
func Fn7545(*base.Module) int32
//go:linkname Fn7580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7580
func Fn7580(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn7590
func Fn7590(*base.Module, int32, int32) int32
//go:linkname Fn7886 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn7886
func Fn7886(*base.Module, int32, int32) int64
//go:linkname Fn8012 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn8012
func Fn8012(*base.Module, int32, int32, int32) int32
//go:linkname Fn8014 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn8014
func Fn8014(*base.Module, int32, int64, int32) int64
//go:linkname Fn8015 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn8015
func Fn8015(*base.Module, int32, int32, int32) int32
//go:linkname Fn8697 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8697
func Fn8697(*base.Module) int64
//go:linkname Fn8699 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn8699
func Fn8699(*base.Module, int32, int32, int32) int32
//go:linkname Fn8702 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn8702
func Fn8702(*base.Module, int32, int32, int32) int32
//go:linkname Fn8705 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn8705
func Fn8705(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8706 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn8706
func Fn8706(*base.Module, int32) int32
//go:linkname Fn8711 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn8711
func Fn8711(*base.Module, int32, int32) int32
//go:linkname Fn8867 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn8867
func Fn8867(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8878 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn8878
func Fn8878(*base.Module, int32) int32
//go:linkname Fn8945 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn8945
func Fn8945(*base.Module) int32
//go:linkname Fn9168 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9168
func Fn9168(*base.Module) int32
//go:linkname Fn9177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9177
func Fn9177(*base.Module, int32, int32) int32
//go:linkname Fn9187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9187
func Fn9187(*base.Module, int32) int32
//go:linkname Fn9306 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9306
func Fn9306(*base.Module, int32) int32
//go:linkname Fn9311 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9311
func Fn9311(*base.Module, int32) int32
//go:linkname Fn9331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9331
func Fn9331(*base.Module, int32) int32
//go:linkname Fn9332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9332
func Fn9332(*base.Module, int32, int32) int32
//go:linkname Fn9342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9342
func Fn9342(*base.Module) int32
//go:linkname Fn9403 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn9403
func Fn9403(*base.Module, int32, int32) int32
//go:linkname Fn9435 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9435
func Fn9435(*base.Module, float64, int32) float64
//go:linkname Fn9437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9437
func Fn9437(*base.Module, float64, int32) float64
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9489
func Fn9489(*base.Module, int32, int32, int32) int32
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9501
func Fn9501(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9523 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9523
func Fn9523(*base.Module, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
//go:linkname Fn9533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9533
func Fn9533(*base.Module, int32, int32) int32
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9534
func Fn9534(*base.Module, int32, int32) int32
//go:linkname Fn9537 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9537
func Fn9537(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
