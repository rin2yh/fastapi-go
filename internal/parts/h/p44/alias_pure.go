//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn79 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn79
func Fn79(*base.Module, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn132 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn132
func Fn132(*base.Module, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn269 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn269
func Fn269(*base.Module, int32) int32
//go:linkname Fn451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn451
func Fn451(*base.Module, int32, int32) int32
//go:linkname Fn485 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn485
func Fn485(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn550 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn550
func Fn550(*base.Module, int32, int32) int32
//go:linkname Fn574 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn574
func Fn574(*base.Module, int32) int32
//go:linkname Fn575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn575
func Fn575(*base.Module, int32) int32
//go:linkname Fn590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn590
func Fn590(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn594
func Fn594(*base.Module, int32, int32) int32
//go:linkname Fn617 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn617
func Fn617(*base.Module, int32, int32, int32) int32
//go:linkname Fn653 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn653
func Fn653(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn774 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn774
func Fn774(*base.Module, int32, int32) int32
//go:linkname Fn776 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn776
func Fn776(*base.Module, int32, int32) int32
//go:linkname Fn778 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn778
func Fn778(*base.Module, int32, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn816
func Fn816(*base.Module, int32, int32) int32
//go:linkname Fn889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn889
func Fn889(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn922 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn922
func Fn922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn989 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn989
func Fn989(*base.Module, int32, int32) int32
//go:linkname Fn1056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1056
func Fn1056(*base.Module, int32) int32
//go:linkname Fn1181 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1181
func Fn1181(*base.Module, int32) int32
//go:linkname Fn1182 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1182
func Fn1182(*base.Module, int32, int32) int32
//go:linkname Fn1183 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn1183
func Fn1183(*base.Module, int32, int32) int32
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1423 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1423
func Fn1423(*base.Module, int32, int32, int32) int32
//go:linkname Fn1424 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1424
func Fn1424(*base.Module, int32, int32) int32
//go:linkname Fn1425 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1425
func Fn1425(*base.Module, int32) int32
//go:linkname Fn1434 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1434
func Fn1434(*base.Module, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1510
func Fn1510(*base.Module, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1699 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1699
func Fn1699(*base.Module, int32, int32, int32) int32
//go:linkname Fn1700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1700
func Fn1700(*base.Module, int32, int32) int32
//go:linkname Fn1701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1701
func Fn1701(*base.Module, int32, int32) int32
//go:linkname Fn1707 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1707
func Fn1707(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1781
func Fn1781(*base.Module, int32) int32
//go:linkname Fn1783 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1783
func Fn1783(*base.Module, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn1785
func Fn1785(*base.Module, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1792
func Fn1792(*base.Module, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1813
func Fn1813(*base.Module, int32) int64
//go:linkname Fn1816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1816
func Fn1816(*base.Module, int32, int32) int64
//go:linkname Fn1829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1829
func Fn1829(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1849 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn1849
func Fn1849(*base.Module, int32, int32) int32
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1946
func Fn1946(*base.Module, int32, int32, int32) int32
//go:linkname Fn1954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1954
func Fn1954(*base.Module, int32, int32, int32) int32
//go:linkname Fn1956 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1956
func Fn1956(*base.Module, int32, int32) int32
//go:linkname Fn1960 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1960
func Fn1960(*base.Module, int32, int32, int32) int32
//go:linkname Fn1983 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn1983
func Fn1983(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1989 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1989
func Fn1989(*base.Module, int32, int32) int32
//go:linkname Fn1997 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn1997
func Fn1997(*base.Module, int32, int32, int32) int32
//go:linkname Fn2003 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2003
func Fn2003(*base.Module, int32, int32) int32
//go:linkname Fn2030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2030
func Fn2030(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2065 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2065
func Fn2065(*base.Module, int32, int32, int32) int32
//go:linkname Fn2068 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2068
func Fn2068(*base.Module, int32)
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn2162
func Fn2162(*base.Module, int32, int32) int32
//go:linkname Fn2172 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn2172
func Fn2172(*base.Module, int32, int32, int32) int32
//go:linkname Fn2192 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn2192
func Fn2192(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2236
func Fn2236(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2318
func Fn2318(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2320 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2320
func Fn2320(*base.Module, int32)
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn2332
func Fn2332(*base.Module, int32, int32, int32) int32
//go:linkname Fn2333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2333
func Fn2333(*base.Module, int32) int32
//go:linkname Fn2334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2334
func Fn2334(*base.Module, int32) int32
//go:linkname Fn2340 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2340
func Fn2340(*base.Module, int32, int32, int32) int32
//go:linkname Fn2341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2341
func Fn2341(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn2355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2355
func Fn2355(*base.Module, int32, int32, int32) int32
//go:linkname Fn2373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2373
func Fn2373(*base.Module, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn2428
func Fn2428(*base.Module, int32)
//go:linkname Fn2429 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2429
func Fn2429(*base.Module, int32, int32, int32)
//go:linkname Fn2558 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn2558
func Fn2558(*base.Module, int32) int32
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
//go:linkname Fn2584 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2584
func Fn2584(*base.Module, int32) int32
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2657
func Fn2657(*base.Module, int32, int32, int32) int32
//go:linkname Fn2663 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2663
func Fn2663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2681 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2681
func Fn2681(*base.Module, int32) int32
//go:linkname Fn2682 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2682
func Fn2682(*base.Module, int32) int32
//go:linkname Fn2690 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2690
func Fn2690(*base.Module, int32, int32) int32
//go:linkname Fn2705 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn2705
func Fn2705(*base.Module, int32, int32) int32
//go:linkname Fn2792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2792
func Fn2792(*base.Module, int32) int32
//go:linkname Fn2863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2863
func Fn2863(*base.Module, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2867 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn2867
func Fn2867(*base.Module, int32, int32) int32
//go:linkname Fn2970 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2970
func Fn2970(*base.Module, int32, int32, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3247 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn3247
func Fn3247(*base.Module, int32, int32, int32) int32
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3257 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn3257
func Fn3257(*base.Module, int32, int32, int32) int32
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3298 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn3298
func Fn3298(*base.Module, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn3330 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3330
func Fn3330(*base.Module, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3388 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn3388
func Fn3388(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3392 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn3392
func Fn3392(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3436 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3436
func Fn3436(*base.Module, int32, int32) int32
//go:linkname Fn3437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn3437
func Fn3437(*base.Module, int32, int32, int32) int32
//go:linkname Fn3504 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3504
func Fn3504(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3633 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3633
func Fn3633(*base.Module, int32, int32, int32) int32
//go:linkname Fn3643 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3643
func Fn3643(*base.Module, int32, int32) int32
//go:linkname Fn3647 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn3647
func Fn3647(*base.Module, int32, int32) int32
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4105
func Fn4105(*base.Module, int32) int32
//go:linkname Fn4119 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4119
func Fn4119(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4148 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4148
func Fn4148(*base.Module, int32, int32) int32
//go:linkname Fn4150 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p4.Fn4150
func Fn4150(*base.Module, int32, int32) int32
//go:linkname Fn4177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p3.Fn4177
func Fn4177(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4183 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4183
func Fn4183(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4234 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4234
func Fn4234(*base.Module, int32, int32) int32
//go:linkname Fn4236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4236
func Fn4236(*base.Module, int32, int32, int32) int32
//go:linkname Fn4261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4261
func Fn4261(*base.Module, int32) int32
//go:linkname Fn4266 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4266
func Fn4266(*base.Module, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4272
func Fn4272(*base.Module, int32) int32
//go:linkname Fn4454 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4454
func Fn4454(*base.Module, int32, int32, int32) int32
//go:linkname Fn4456 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4456
func Fn4456(*base.Module, int32)
//go:linkname Fn4458 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn4458
func Fn4458(*base.Module, int32, int32, int32)
//go:linkname Fn4459 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4459
func Fn4459(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4460 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4460
func Fn4460(*base.Module, int32)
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
//go:linkname Fn4472 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn4472
func Fn4472(*base.Module, int32, int32, int32)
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
//go:linkname Fn4497 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4497
func Fn4497(*base.Module, int32) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4588
func Fn4588(*base.Module, int32) int32
//go:linkname Fn4589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4589
func Fn4589(*base.Module, int32, int32) int32
//go:linkname Fn4590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4590
func Fn4590(*base.Module, int32, int32) int32
//go:linkname Fn4600 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn4600
func Fn4600(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4610 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn4610
func Fn4610(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4663 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4663
func Fn4663(*base.Module, int32) int32
//go:linkname Fn4741 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4741
func Fn4741(*base.Module, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4821 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4821
func Fn4821(*base.Module, int32, int32) int32
//go:linkname Fn4951 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn4951
func Fn4951(*base.Module, int32, int32) int32
//go:linkname Fn4952 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn4952
func Fn4952(*base.Module, int32, int32) int32
//go:linkname Fn4953 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn4953
func Fn4953(*base.Module, int32, int32, int32) int32
//go:linkname Fn5004 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn5004
func Fn5004(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5066 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5066
func Fn5066(*base.Module, int32, int32, int32) int32
//go:linkname Fn5083 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5083
func Fn5083(*base.Module, int32)
//go:linkname Fn5100 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn5100
func Fn5100(*base.Module, int32) int32
//go:linkname Fn5126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5126
func Fn5126(*base.Module, int32, int32) int32
//go:linkname Fn5127 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn5127
func Fn5127(*base.Module, int32, int32) int32
//go:linkname Fn5128 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5128
func Fn5128(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5156 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn5156
func Fn5156(*base.Module, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5185 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5185
func Fn5185(*base.Module, int32)
//go:linkname Fn5193 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn5193
func Fn5193(*base.Module, int32, int32, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5202 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5202
func Fn5202(*base.Module, int32, int32) int32
//go:linkname Fn5211 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5211
func Fn5211(*base.Module) int32
//go:linkname Fn5216 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5216
func Fn5216(*base.Module, int32) int32
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5292 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5292
func Fn5292(*base.Module, int32) int32
//go:linkname Fn5319 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5319
func Fn5319(*base.Module) int32
//go:linkname Fn5327 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5327
func Fn5327(*base.Module, int32)
//go:linkname Fn5328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5328
func Fn5328(*base.Module, int32)
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn5336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5336
func Fn5336(*base.Module) int32
//go:linkname Fn5348 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5348
func Fn5348(*base.Module) int32
//go:linkname Fn5351 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5351
func Fn5351(*base.Module, int32)
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5362
func Fn5362(*base.Module) int32
//go:linkname Fn5378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn5378
func Fn5378(*base.Module, int32, int32)
//go:linkname Fn5397 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn5397
func Fn5397(*base.Module, int32, int32) int32
//go:linkname Fn5442 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn5442
func Fn5442(*base.Module, int64, int32, int32, int32)
//go:linkname Fn5450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5450
func Fn5450(*base.Module, int32, int32)
//go:linkname Fn5580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5580
func Fn5580(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5581
func Fn5581(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5583
func Fn5583(*base.Module, int32, int32, int32) int32
//go:linkname Fn5697 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn5697
func Fn5697(*base.Module) int64
//go:linkname Fn5698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5698
func Fn5698(*base.Module) int32
//go:linkname Fn5977 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5977
func Fn5977(*base.Module, int32, int32, int64) int32
//go:linkname Fn6232 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn6232
func Fn6232(*base.Module, int32) int64
//go:linkname Fn6235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn6235
func Fn6235(*base.Module, int32, int32) int32
//go:linkname Fn6236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn6236
func Fn6236(*base.Module, int32, int32, int32) int32
//go:linkname Fn6635 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn6635
func Fn6635(*base.Module, int32, float64, float64)
//go:linkname Fn6824 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn6824
func Fn6824(*base.Module, int32, int32, int32) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn7579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn7579
func Fn7579(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7580
func Fn7580(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7609 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn7609
func Fn7609(*base.Module, int32) int32
//go:linkname Fn7696 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn7696
func Fn7696(*base.Module, int32, int32) int32
//go:linkname Fn7704 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7704
func Fn7704(*base.Module, int32, int32, int64, int32, int32) int32
//go:linkname Fn7724 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn7724
func Fn7724(*base.Module, int64) int32
//go:linkname Fn8271 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn8271
func Fn8271(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8292 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn8292
func Fn8292(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn8296
func Fn8296(*base.Module, int32, int32) int32
//go:linkname Fn8761 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p6.Fn8761
func Fn8761(*base.Module, int32, int32)
//go:linkname Fn8770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p9.Fn8770
func Fn8770(*base.Module, int32, int32)
//go:linkname Fn8797 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn8797
func Fn8797(*base.Module, int32, int32)
//go:linkname Fn8817 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn8817
func Fn8817(*base.Module, int32, int32, int32, int32, int64, int32)
//go:linkname Fn8830 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn8830
func Fn8830(*base.Module, int32, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8876 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn8876
func Fn8876(*base.Module, int32, int32) int32
//go:linkname Fn8926 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn8926
func Fn8926(*base.Module, int32) int32
//go:linkname Fn8927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn8927
func Fn8927(*base.Module, int32, int32) int32
//go:linkname Fn8928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn8928
func Fn8928(*base.Module, int32, int32, int32) int32
//go:linkname Fn8933 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn8933
func Fn8933(*base.Module, int32) int32
//go:linkname Fn8936 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8936
func Fn8936(*base.Module, int32) int64
//go:linkname Fn8938 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8938
func Fn8938(*base.Module, int32) int64
//go:linkname Fn9169 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9169
func Fn9169(*base.Module, int32)
//go:linkname Fn9177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9177
func Fn9177(*base.Module, int32, int32) int32
//go:linkname Fn9203 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9203
func Fn9203(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9216
func Fn9216(*base.Module, int32, int32, int32, int64, int64, int32) int32
//go:linkname Fn9261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9261
func Fn9261(*base.Module)
//go:linkname Fn9293 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9293
func Fn9293(*base.Module)
//go:linkname Fn9307 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn9307
func Fn9307(*base.Module, int32, int32, int32) int32
//go:linkname Fn9313 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9313
func Fn9313(*base.Module)
//go:linkname Fn9315 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9315
func Fn9315(*base.Module, int32)
//go:linkname Fn9331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9331
func Fn9331(*base.Module, int32) int32
//go:linkname Fn9332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9332
func Fn9332(*base.Module, int32, int32) int32
//go:linkname Fn9334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9334
func Fn9334(*base.Module, int32) int32
//go:linkname Fn9342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9342
func Fn9342(*base.Module) int32
//go:linkname Fn9345 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9345
func Fn9345(*base.Module, int32, int32, int32)
//go:linkname Fn9355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn9355
func Fn9355(*base.Module, int32, int32, int32) int32
//go:linkname Fn9359 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn9359
func Fn9359(*base.Module, int32, int32) int32
//go:linkname Fn9398 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9398
func Fn9398(*base.Module, int32, int32) int32
//go:linkname Fn9404 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn9404
func Fn9404(*base.Module, int32, int32) int32
//go:linkname Fn9472 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9472
func Fn9472(*base.Module, int32) int32
//go:linkname Fn9475 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9475
func Fn9475(*base.Module, int32) int32
//go:linkname Fn9476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9476
func Fn9476(*base.Module)
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9489
func Fn9489(*base.Module, int32, int32, int32) int32
//go:linkname Fn9492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9492
func Fn9492(*base.Module, int32, int32) int32
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9501
func Fn9501(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9506
func Fn9506(*base.Module, int32) int32
//go:linkname Fn9529 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9529
func Fn9529(*base.Module, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
//go:linkname Fn9532 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9532
func Fn9532(*base.Module, int32, int32) int32
//go:linkname Fn9533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9533
func Fn9533(*base.Module, int32, int32) int32
//go:linkname Fn9535 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9535
func Fn9535(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9542 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9542
func Fn9542(*base.Module, int32, int32, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
//go:linkname Fn9566 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9566
func Fn9566(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9567 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9567
func Fn9567(*base.Module, int32, int32, int32) int32
//go:linkname Fn9572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn9572
func Fn9572(*base.Module, int32, int32, int32) int32
//go:linkname Fn9577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn9577
func Fn9577(*base.Module, int32) int32
//go:linkname Fn9583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn9583
func Fn9583(*base.Module, int32, int32) int32
//go:linkname Fn9588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9588
func Fn9588(*base.Module, int32, int64, int64, int64, int64)
//go:linkname Fn9591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9591
func Fn9591(*base.Module, int32, int64, int64, int64, int64)
