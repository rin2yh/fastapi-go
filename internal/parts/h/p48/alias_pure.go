//go:build !arm64 && !amd64

package p48

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn85 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn85
func Fn85(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn118 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn209 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn209
func Fn209(*base.Module, int32) int32
//go:linkname Fn213 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn213
func Fn213(*base.Module, int32) int32
//go:linkname Fn233 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn233
func Fn233(*base.Module, int32) int32
//go:linkname Fn236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn236
func Fn236(*base.Module, int32) int32
//go:linkname Fn258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn258
func Fn258(*base.Module, int32) int32
//go:linkname Fn269 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn269
func Fn269(*base.Module, int32) int32
//go:linkname Fn395 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn395
func Fn395(*base.Module, int32) int32
//go:linkname Fn498 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn498
func Fn498(*base.Module, int32, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn507
func Fn507(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn512
func Fn512(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn515
func Fn515(*base.Module, int32, int32) int32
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
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn674 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn674
func Fn674(*base.Module, int32, int32) int32
//go:linkname Fn774 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn774
func Fn774(*base.Module, int32, int32) int32
//go:linkname Fn776 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn776
func Fn776(*base.Module, int32, int32) int32
//go:linkname Fn777 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn777
func Fn777(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn779
func Fn779(*base.Module, int32)
//go:linkname Fn780 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn780
func Fn780(*base.Module, int32, int32) int32
//go:linkname Fn788 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn788
func Fn788(*base.Module, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn816
func Fn816(*base.Module, int32, int32) int32
//go:linkname Fn817 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn817
func Fn817(*base.Module, int32, int32) int32
//go:linkname Fn889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn889
func Fn889(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn891 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn891
func Fn891(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn899 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn899
func Fn899(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn909 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn909
func Fn909(*base.Module, int32, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn922 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn922
func Fn922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1013 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn1013
func Fn1013(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1194 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn1194
func Fn1194(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1684 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn1684
func Fn1684(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1701
func Fn1701(*base.Module, int32, int32) int32
//go:linkname Fn1707 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1707
func Fn1707(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1709
func Fn1709(*base.Module, int32, int32) int32
//go:linkname Fn1710 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn1710
func Fn1710(*base.Module, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1781
func Fn1781(*base.Module, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1786 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1786
func Fn1786(*base.Module, int64) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1792
func Fn1792(*base.Module, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1813
func Fn1813(*base.Module, int32) int64
//go:linkname Fn1831 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn1831
func Fn1831(*base.Module, int32, int32, int32) int32
//go:linkname Fn1840 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1840
func Fn1840(*base.Module, int32, int32) float64
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1946
func Fn1946(*base.Module, int32, int32, int32) int32
//go:linkname Fn1948 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1948
func Fn1948(*base.Module, int32, int32, int32) int32
//go:linkname Fn1954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1954
func Fn1954(*base.Module, int32, int32, int32) int32
//go:linkname Fn1960 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1960
func Fn1960(*base.Module, int32, int32, int32) int32
//go:linkname Fn1979 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1979
func Fn1979(*base.Module, int32, int32, int32) int32
//go:linkname Fn1983 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn1983
func Fn1983(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2003 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2003
func Fn2003(*base.Module, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2176 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2176
func Fn2176(*base.Module, int32, int32, int32) int32
//go:linkname Fn2212 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2212
func Fn2212(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2262 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2262
func Fn2262(*base.Module, int32) int32
//go:linkname Fn2276 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn2276
func Fn2276(*base.Module, int32, int32) int32
//go:linkname Fn2287 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2287
func Fn2287(*base.Module, int32) int32
//go:linkname Fn2315 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn2315
func Fn2315(*base.Module, int32) int32
//go:linkname Fn2318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2318
func Fn2318(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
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
//go:linkname Fn2355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2355
func Fn2355(*base.Module, int32, int32, int32) int32
//go:linkname Fn2368 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn2368
func Fn2368(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2373
func Fn2373(*base.Module, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2427
func Fn2427(*base.Module, int32, int32, int32)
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
//go:linkname Fn2583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2583
func Fn2583(*base.Module, int32) int32
//go:linkname Fn2585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2585
func Fn2585(*base.Module, int32) int32
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2592
func Fn2592(*base.Module, int32)
//go:linkname Fn2762 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2762
func Fn2762(*base.Module, int32) int32
//go:linkname Fn2763 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2763
func Fn2763(*base.Module, int32, int32, int32)
//go:linkname Fn2765 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn2765
func Fn2765(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2836
func Fn2836(*base.Module, int32) int32
//go:linkname Fn2854 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2854
func Fn2854(*base.Module, int32)
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2909 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2909
func Fn2909(*base.Module, int32, int32) int32
//go:linkname Fn2955 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn2955
func Fn2955(*base.Module, int32, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3246 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn3246
func Fn3246(*base.Module, int32) int32
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3255 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3255
func Fn3255(*base.Module, int32, int32) int32
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3265 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3265
func Fn3265(*base.Module, int32) int32
//go:linkname Fn3293 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn3293
func Fn3293(*base.Module, int32) int32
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
//go:linkname Fn3312 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3312
func Fn3312(*base.Module, int32, int32, int32) int32
//go:linkname Fn3317 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3317
func Fn3317(*base.Module, int32, int32) int32
//go:linkname Fn3318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn3318
func Fn3318(*base.Module, int32, int32) int32
//go:linkname Fn3321 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3321
func Fn3321(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3330 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3330
func Fn3330(*base.Module, int32, int32) int32
//go:linkname Fn3334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3334
func Fn3334(*base.Module, int32, int32) int32
//go:linkname Fn3342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn3342
func Fn3342(*base.Module, int32, int32, int32) int32
//go:linkname Fn3356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn3356
func Fn3356(*base.Module, int32, int32, int32) int32
//go:linkname Fn3357 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn3357
func Fn3357(*base.Module, int32, int32, int32) int32
//go:linkname Fn3358 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3358
func Fn3358(*base.Module, int32) int32
//go:linkname Fn3371 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn3371
func Fn3371(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3372 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3372
func Fn3372(*base.Module, int32, int32) int32
//go:linkname Fn3373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3373
func Fn3373(*base.Module, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3381
func Fn3381(*base.Module, int32) int32
//go:linkname Fn3391 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3391
func Fn3391(*base.Module, int32, int32, int32) int32
//go:linkname Fn3396 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn3396
func Fn3396(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3415 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn3415
func Fn3415(*base.Module, int32, int32, int32) int32
//go:linkname Fn3460 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn3460
func Fn3460(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3486 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3486
func Fn3486(*base.Module, int32, int32)
//go:linkname Fn3540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn3540
func Fn3540(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3649 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3649
func Fn3649(*base.Module, int32)
//go:linkname Fn3704 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn3704
func Fn3704(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3775 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn3775
func Fn3775(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3794 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3794
func Fn3794(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3802
func Fn3802(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4105
func Fn4105(*base.Module, int32) int32
//go:linkname Fn4342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4342
func Fn4342(*base.Module, int32)
//go:linkname Fn4372 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4372
func Fn4372(*base.Module, int32, int32, int32) int32
//go:linkname Fn4382 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4382
func Fn4382(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4385 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4385
func Fn4385(*base.Module, int32, int32, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4422 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4422
func Fn4422(*base.Module, int32)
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
//go:linkname Fn4474 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4474
func Fn4474(*base.Module, int32) int32
//go:linkname Fn4477 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4477
func Fn4477(*base.Module) int32
//go:linkname Fn4479 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4479
func Fn4479(*base.Module)
//go:linkname Fn4489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4489
func Fn4489(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4490 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4490
func Fn4490(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4492
func Fn4492(*base.Module) int32
//go:linkname Fn4493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4493
func Fn4493(*base.Module) int32
//go:linkname Fn4495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4495
func Fn4495(*base.Module, int32, int32, int32) int32
//go:linkname Fn4497 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4497
func Fn4497(*base.Module, int32) int32
//go:linkname Fn4499 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4499
func Fn4499(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4552 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4552
func Fn4552(*base.Module, int32) int32
//go:linkname Fn4587 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4587
func Fn4587(*base.Module, int32)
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
//go:linkname Fn4651 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn4651
func Fn4651(*base.Module, int32, int32, int32)
//go:linkname Fn4653 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4653
func Fn4653(*base.Module, int32)
//go:linkname Fn4657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4657
func Fn4657(*base.Module) int32
//go:linkname Fn4658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4658
func Fn4658(*base.Module, int32)
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4669
func Fn4669(*base.Module, int32) int32
//go:linkname Fn4681 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn4681
func Fn4681(*base.Module, int32, int32, int32) int32
//go:linkname Fn4761 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4761
func Fn4761(*base.Module, int32, int32, int32) int32
//go:linkname Fn4773 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn4773
func Fn4773(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn4802
func Fn4802(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn4829
func Fn4829(*base.Module, int32, int32, int32) int32
//go:linkname Fn4871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn4871
func Fn4871(*base.Module, int32, int32, int32) int32
//go:linkname Fn4878 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn4878
func Fn4878(*base.Module, int32)
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5068 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5068
func Fn5068(*base.Module, int32)
//go:linkname Fn5071 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5071
func Fn5071(*base.Module, int32) int32
//go:linkname Fn5082 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5082
func Fn5082(*base.Module, int32)
//go:linkname Fn5083 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5083
func Fn5083(*base.Module, int32)
//go:linkname Fn5100 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn5100
func Fn5100(*base.Module, int32) int32
//go:linkname Fn5102 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p11.Fn5102
func Fn5102(*base.Module, int32, int32, int32) int32
//go:linkname Fn5126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5126
func Fn5126(*base.Module, int32, int32) int32
//go:linkname Fn5127 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn5127
func Fn5127(*base.Module, int32, int32) int32
//go:linkname Fn5128 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5128
func Fn5128(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5148 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5148
func Fn5148(*base.Module, int32, int32, int32) int32
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5188 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5188
func Fn5188(*base.Module, int32, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5198
func Fn5198(*base.Module, int32, int32) int32
//go:linkname Fn5217 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn5217
func Fn5217(*base.Module, int32, int32, int32)
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5269 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5269
func Fn5269(*base.Module, int32, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5298 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5298
func Fn5298(*base.Module, int32, int32) int32
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5310
func Fn5310(*base.Module, int32) int32
//go:linkname Fn5319 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5319
func Fn5319(*base.Module) int32
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn5336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5336
func Fn5336(*base.Module) int32
//go:linkname Fn5357 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5357
func Fn5357(*base.Module, int32, int32) int32
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5362
func Fn5362(*base.Module) int32
//go:linkname Fn5381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn5381
func Fn5381(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5580
func Fn5580(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5583
func Fn5583(*base.Module, int32, int32, int32) int32
//go:linkname Fn5621 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5621
func Fn5621(*base.Module, int32, int32)
//go:linkname Fn5712 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5712
func Fn5712(*base.Module, int32)
//go:linkname Fn5797 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn5797
func Fn5797(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p8.Fn5800
func Fn5800(*base.Module, int32, int32) float64
//go:linkname Fn5803 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5803
func Fn5803(*base.Module, int32, int32) int32
//go:linkname Fn5822 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn5822
func Fn5822(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5825 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn5825
func Fn5825(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5853 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn5853
func Fn5853(*base.Module, int32, int32, int32) int32
//go:linkname Fn6182 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn6182
func Fn6182(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6400 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn6400
func Fn6400(*base.Module, int32, int32, int32) int32
//go:linkname Fn6524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn6524
func Fn6524(*base.Module, int32, int32, int32) int32
//go:linkname Fn6560 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn6560
func Fn6560(*base.Module, int32, int32, float64, int32) float64
//go:linkname Fn7265 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn7265
func Fn7265(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn7313 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7313
func Fn7313(*base.Module, int32, int32) int32
//go:linkname Fn7423 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn7423
func Fn7423(*base.Module, int32) int32
//go:linkname Fn7424 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn7424
func Fn7424(*base.Module, int32) int32
//go:linkname Fn7427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn7427
func Fn7427(*base.Module, int32) int32
//go:linkname Fn7545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn7545
func Fn7545(*base.Module) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn7580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7580
func Fn7580(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7598 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn7598
func Fn7598(*base.Module, int32, int32, int32, int32)
//go:linkname Fn7636 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn7636
func Fn7636(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7684 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn7684
func Fn7684(*base.Module, int32, int32) int32
//go:linkname Fn7833 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn7833
func Fn7833(*base.Module, int32) int32
//go:linkname Fn7834 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn7834
func Fn7834(*base.Module, int32, int32, int32) int32
//go:linkname Fn8292 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn8292
func Fn8292(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn8296
func Fn8296(*base.Module, int32, int32) int32
//go:linkname Fn8689 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8689
func Fn8689(*base.Module, int32, int32) int32
//go:linkname Fn9178 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn9178
func Fn9178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9189 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9189
func Fn9189(*base.Module, int32, int32, int32) int32
//go:linkname Fn9194 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9194
func Fn9194(*base.Module, int32, int32) int32
//go:linkname Fn9195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9195
func Fn9195(*base.Module, int32, int64, int32) int32
//go:linkname Fn9196 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9196
func Fn9196(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn9199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9199
func Fn9199(*base.Module, int32, int32) int32
//go:linkname Fn9200 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9200
func Fn9200(*base.Module, int32, int32) int32
//go:linkname Fn9201 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9201
func Fn9201(*base.Module, int32, int32) int32
//go:linkname Fn9204 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9204
func Fn9204(*base.Module, int32, int32, int32, int64, int32) int32
//go:linkname Fn9226 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9226
func Fn9226(*base.Module) int32
//go:linkname Fn9276 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9276
func Fn9276(*base.Module, int32, int32, int32) int32
//go:linkname Fn9307 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn9307
func Fn9307(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn9346 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9346
func Fn9346(*base.Module, int32, int32, int32)
//go:linkname Fn9359 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn9359
func Fn9359(*base.Module, int32, int32) int32
//go:linkname Fn9377 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9377
func Fn9377(*base.Module, int32, int32) int32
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
//go:linkname Fn9419 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn9419
func Fn9419(*base.Module, float64) float64
//go:linkname Fn9423 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn9423
func Fn9423(*base.Module, int32, float64) float64
//go:linkname Fn9426 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9426
func Fn9426(*base.Module, int32) float64
//go:linkname Fn9427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9427
func Fn9427(*base.Module, int32) float64
//go:linkname Fn9428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9428
func Fn9428(*base.Module, float64) float64
//go:linkname Fn9429 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9429
func Fn9429(*base.Module, float64, int64, int64) float64
//go:linkname Fn9437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9437
func Fn9437(*base.Module, float64, int32) float64
//go:linkname Fn9440 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn9440
func Fn9440(*base.Module, float64) float64
//go:linkname Fn9446 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn9446
func Fn9446(*base.Module, float64, float64) float64
//go:linkname Fn9451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9451
func Fn9451(*base.Module, float64) float64
//go:linkname Fn9469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn9469
func Fn9469(*base.Module, int32) int32
//go:linkname Fn9470 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn9470
func Fn9470(*base.Module, int32)
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9501
func Fn9501(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9504 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9504
func Fn9504(*base.Module) int32
//go:linkname Fn9505 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn9505
func Fn9505(*base.Module)
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9529 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9529
func Fn9529(*base.Module, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
//go:linkname Fn9533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9533
func Fn9533(*base.Module, int32, int32) int32
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9534
func Fn9534(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
//go:linkname Fn9554 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9554
func Fn9554(*base.Module, int32, int32) int32
//go:linkname Fn9555 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9555
func Fn9555(*base.Module, int32) int32
//go:linkname Fn9557 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9557
func Fn9557(*base.Module, int32, int32, int32) int32
//go:linkname Fn9577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn9577
func Fn9577(*base.Module, int32) int32
//go:linkname Fn9578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn9578
func Fn9578(*base.Module, int32) int32
//go:linkname Fn9580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9580
func Fn9580(*base.Module, int32)
//go:linkname Fn9581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9581
func Fn9581(*base.Module, int32)
//go:linkname Fn9582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9582
func Fn9582(*base.Module, int32, int32) int32
