//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn67 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn67
func Fn67(*base.Module, int32, int32, int32) int32
//go:linkname Fn68 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn88 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn96 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn96
func Fn96(*base.Module, int32, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn297
func Fn297(*base.Module, int32) int32
//go:linkname Fn303 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn303
func Fn303(*base.Module, int32) int32
//go:linkname Fn345 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn345
func Fn345(*base.Module, int32) int32
//go:linkname Fn346 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn346
func Fn346(*base.Module, int32) int32
//go:linkname Fn347 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn347
func Fn347(*base.Module, int32) int32
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn507
func Fn507(*base.Module, int32, int32) int32
//go:linkname Fn508 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn508
func Fn508(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn512
func Fn512(*base.Module, int32, int32, int32) int32
//go:linkname Fn519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn519
func Fn519(*base.Module, int32)
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn533
func Fn533(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn574 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn574
func Fn574(*base.Module, int32) int32
//go:linkname Fn578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn578
func Fn578(*base.Module, int32) int32
//go:linkname Fn581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn581
func Fn581(*base.Module, int32) int32
//go:linkname Fn594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn594
func Fn594(*base.Module, int32, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn614
func Fn614(*base.Module, int32, int32, int32) int32
//go:linkname Fn774 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn774
func Fn774(*base.Module, int32, int32) int32
//go:linkname Fn776 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn776
func Fn776(*base.Module, int32, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn816
func Fn816(*base.Module, int32, int32) int32
//go:linkname Fn888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn888
func Fn888(*base.Module, int32) int32
//go:linkname Fn900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn900
func Fn900(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn901 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn901
func Fn901(*base.Module, int32, int32, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn913 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn913
func Fn913(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn922 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn922
func Fn922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn990 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn990
func Fn990(*base.Module, int32, int32) int32
//go:linkname Fn1185 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1185
func Fn1185(*base.Module, int32, int32)
//go:linkname Fn1187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1187
func Fn1187(*base.Module, int32, int32)
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1698
func Fn1698(*base.Module, int32, int32, int32) int32
//go:linkname Fn1699 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1699
func Fn1699(*base.Module, int32, int32, int32) int32
//go:linkname Fn1700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1700
func Fn1700(*base.Module, int32, int32) int32
//go:linkname Fn1701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1701
func Fn1701(*base.Module, int32, int32) int32
//go:linkname Fn1709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1709
func Fn1709(*base.Module, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1792
func Fn1792(*base.Module, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1841 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1841
func Fn1841(*base.Module, int32) float64
//go:linkname Fn1927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1927
func Fn1927(*base.Module) int32
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1938 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1938
func Fn1938(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1940 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1940
func Fn1940(*base.Module, int32)
//go:linkname Fn1942 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn1942
func Fn1942(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1946
func Fn1946(*base.Module, int32, int32, int32) int32
//go:linkname Fn1961 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1961
func Fn1961(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1962 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1962
func Fn1962(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1972 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1972
func Fn1972(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1983 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn1983
func Fn1983(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2030
func Fn2030(*base.Module, int32, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2072 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2072
func Fn2072(*base.Module, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn2162
func Fn2162(*base.Module, int32, int32) int32
//go:linkname Fn2263 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn2263
func Fn2263(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2277
func Fn2277(*base.Module, int32) int32
//go:linkname Fn2281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2281
func Fn2281(*base.Module, int32) int32
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2328
func Fn2328(*base.Module, int32) int32
//go:linkname Fn2333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2333
func Fn2333(*base.Module, int32) int32
//go:linkname Fn2340 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2340
func Fn2340(*base.Module, int32, int32, int32) int32
//go:linkname Fn2345 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2345
func Fn2345(*base.Module, int32) int32
//go:linkname Fn2347 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn2347
func Fn2347(*base.Module, int32) int32
//go:linkname Fn2349 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2349
func Fn2349(*base.Module, int32, int32) int32
//go:linkname Fn2354 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2354
func Fn2354(*base.Module, int32, int32, int32) int32
//go:linkname Fn2355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2355
func Fn2355(*base.Module, int32, int32, int32) int32
//go:linkname Fn2368 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn2368
func Fn2368(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2390 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2390
func Fn2390(*base.Module, int32)
//go:linkname Fn2414 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2414
func Fn2414(*base.Module, int32) int32
//go:linkname Fn2427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2427
func Fn2427(*base.Module, int32, int32, int32)
//go:linkname Fn2486 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2486
func Fn2486(*base.Module, int32, int32) int32
//go:linkname Fn2487 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2487
func Fn2487(*base.Module, int32, int32)
//go:linkname Fn2518 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn2518
func Fn2518(*base.Module, int32, int32) int32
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
//go:linkname Fn2663 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2663
func Fn2663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2673 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn2673
func Fn2673(*base.Module, int32, int32) int32
//go:linkname Fn2689 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2689
func Fn2689(*base.Module, int32, int32) int32
//go:linkname Fn2691 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2691
func Fn2691(*base.Module, int32, int32) int32
//go:linkname Fn2774 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn2774
func Fn2774(*base.Module, int32, int32) int32
//go:linkname Fn2863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2863
func Fn2863(*base.Module, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2882
func Fn2882(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2967 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2967
func Fn2967(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3297
func Fn3297(*base.Module, int32, int32) int32
//go:linkname Fn3298 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn3298
func Fn3298(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3305 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn3305
func Fn3305(*base.Module, int32, int32) int32
//go:linkname Fn3308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3310
func Fn3310(*base.Module, int32) int32
//go:linkname Fn3312 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3312
func Fn3312(*base.Module, int32, int32, int32) int32
//go:linkname Fn3316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn3316
func Fn3316(*base.Module, int32, int32, int32) int32
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn3336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn3336
func Fn3336(*base.Module, int32) int32
//go:linkname Fn3342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn3342
func Fn3342(*base.Module, int32, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3435 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn3435
func Fn3435(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn3437
func Fn3437(*base.Module, int32, int32, int32) int32
//go:linkname Fn3449 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3449
func Fn3449(*base.Module, int32, int32) int32
//go:linkname Fn3451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn3451
func Fn3451(*base.Module, int32, int32)
//go:linkname Fn3456 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn3456
func Fn3456(*base.Module, int32, int32, int32) int32
//go:linkname Fn3457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3457
func Fn3457(*base.Module, int32) int32
//go:linkname Fn3496 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn3496
func Fn3496(*base.Module, int32, int32)
//go:linkname Fn3704 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn3704
func Fn3704(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3844 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn3844
func Fn3844(*base.Module, int32, int32) int32
//go:linkname Fn3888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3888
func Fn3888(*base.Module, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4095 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4095
func Fn4095(*base.Module, int32, int32) int32
//go:linkname Fn4451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4451
func Fn4451(*base.Module, int32, int32)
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
//go:linkname Fn4461 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p5.Fn4461
func Fn4461(*base.Module, int32) int32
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
//go:linkname Fn4474 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4474
func Fn4474(*base.Module, int32) int32
//go:linkname Fn4477 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4477
func Fn4477(*base.Module) int32
//go:linkname Fn4479 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4479
func Fn4479(*base.Module)
//go:linkname Fn4486 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4486
func Fn4486(*base.Module, int32, int32)
//go:linkname Fn4492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4492
func Fn4492(*base.Module) int32
//go:linkname Fn4493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4493
func Fn4493(*base.Module) int32
//go:linkname Fn4497 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4497
func Fn4497(*base.Module, int32) int32
//go:linkname Fn4501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4501
func Fn4501(*base.Module, int32, int32, int32) int32
//go:linkname Fn4502 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4502
func Fn4502(*base.Module, int32) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4520 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4520
func Fn4520(*base.Module, int32, int32, int32) int32
//go:linkname Fn4552 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4552
func Fn4552(*base.Module, int32) int32
//go:linkname Fn4557 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4557
func Fn4557(*base.Module, int32) int32
//go:linkname Fn4583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4583
func Fn4583(*base.Module, int32)
//go:linkname Fn4588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4588
func Fn4588(*base.Module, int32) int32
//go:linkname Fn4590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4590
func Fn4590(*base.Module, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4594
func Fn4594(*base.Module, int32) int32
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn4723
func Fn4723(*base.Module, int32, int32, int32) int32
//go:linkname Fn4733 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4733
func Fn4733(*base.Module, int32) int32
//go:linkname Fn4798 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4798
func Fn4798(*base.Module, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4821 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4821
func Fn4821(*base.Module, int32, int32) int32
//go:linkname Fn4891 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4891
func Fn4891(*base.Module, int32, int32, int32)
//go:linkname Fn4947 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn4947
func Fn4947(*base.Module, int32, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5066 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5066
func Fn5066(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5158 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn5158
func Fn5158(*base.Module, int32)
//go:linkname Fn5163 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5163
func Fn5163(*base.Module, int32, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn5261
func Fn5261(*base.Module, int32, int32)
//go:linkname Fn5263 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn5263
func Fn5263(*base.Module, int32, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5310
func Fn5310(*base.Module, int32) int32
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn5378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn5378
func Fn5378(*base.Module, int32, int32)
//go:linkname Fn5384 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5384
func Fn5384(*base.Module)
//go:linkname Fn5393 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5393
func Fn5393(*base.Module, int32)
//go:linkname Fn5464 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5464
func Fn5464(*base.Module, int32, int32, int32) int32
//go:linkname Fn5571 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5571
func Fn5571(*base.Module, int32) int32
//go:linkname Fn5579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5579
func Fn5579(*base.Module, int32, int32)
//go:linkname Fn5603 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn5603
func Fn5603(*base.Module, int32) int32
//go:linkname Fn5621 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5621
func Fn5621(*base.Module, int32, int32)
//go:linkname Fn5697 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn5697
func Fn5697(*base.Module) int64
//go:linkname Fn5758 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5758
func Fn5758(*base.Module, int32) int32
//go:linkname Fn5801 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn5801
func Fn5801(*base.Module, int32, int32, int32) int32
//go:linkname Fn5803 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5803
func Fn5803(*base.Module, int32, int32) int32
//go:linkname Fn5804 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5804
func Fn5804(*base.Module, int32, int32) int32
//go:linkname Fn7508 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn7508
func Fn7508(*base.Module) int32
//go:linkname Fn7551 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn7551
func Fn7551(*base.Module, int32) int32
//go:linkname Fn7579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn7579
func Fn7579(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7580
func Fn7580(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn7581
func Fn7581(*base.Module, int32, int32) int32
//go:linkname Fn7696 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn7696
func Fn7696(*base.Module, int32, int32) int32
//go:linkname Fn7702 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn7702
func Fn7702(*base.Module, int32) int32
//go:linkname Fn8061 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn8061
func Fn8061(*base.Module, int32, int32, int32) int32
//go:linkname Fn8063 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn8063
func Fn8063(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8092 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn8092
func Fn8092(*base.Module, int32) int32
//go:linkname Fn8093 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn8093
func Fn8093(*base.Module, int32, int32) int32
//go:linkname Fn8517 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn8517
func Fn8517(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8699 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn8699
func Fn8699(*base.Module, int32, int32, int32) int32
//go:linkname Fn8722 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn8722
func Fn8722(*base.Module, int32, int32) int32
//go:linkname Fn8724 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn8724
func Fn8724(*base.Module, int32) int32
//go:linkname Fn9079 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn9079
func Fn9079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9168 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9168
func Fn9168(*base.Module) int32
//go:linkname Fn9177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9177
func Fn9177(*base.Module, int32, int32) int32
//go:linkname Fn9178 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn9178
func Fn9178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9226 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9226
func Fn9226(*base.Module) int32
//go:linkname Fn9392 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9392
func Fn9392(*base.Module, int32) int32
//go:linkname Fn9404 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn9404
func Fn9404(*base.Module, int32, int32) int32
//go:linkname Fn9411 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn9411
func Fn9411(*base.Module, float64) float64
//go:linkname Fn9415 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9415
func Fn9415(*base.Module, float64, float64) float64
//go:linkname Fn9417 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn9417
func Fn9417(*base.Module, float64, int32) int32
//go:linkname Fn9418 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9418
func Fn9418(*base.Module, float64, float64, int32) float64
//go:linkname Fn9426 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9426
func Fn9426(*base.Module, int32) float64
//go:linkname Fn9427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9427
func Fn9427(*base.Module, int32) float64
//go:linkname Fn9429 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9429
func Fn9429(*base.Module, float64, int64, int64) float64
//go:linkname Fn9440 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn9440
func Fn9440(*base.Module, float64) float64
//go:linkname Fn9446 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn9446
func Fn9446(*base.Module, float64, float64) float64
//go:linkname Fn9450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9450
func Fn9450(*base.Module, float64, int32) float64
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9501
func Fn9501(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9520 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9520
func Fn9520(*base.Module, int32, int64)
//go:linkname Fn9522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9522
func Fn9522(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9534
func Fn9534(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
