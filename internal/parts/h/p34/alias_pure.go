//go:build !arm64 && !amd64

package p34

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
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn96 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn96
func Fn96(*base.Module, int32, int32) int32
//go:linkname Fn111 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn111
func Fn111(*base.Module, int32, int32, int32) int32
//go:linkname Fn162 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn162
func Fn162(*base.Module, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn209 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn209
func Fn209(*base.Module, int32) int32
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn231 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn231
func Fn231(*base.Module, int32) int32
//go:linkname Fn241 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn241
func Fn241(*base.Module, int32) int32
//go:linkname Fn279 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn279
func Fn279(*base.Module, int32) int32
//go:linkname Fn280 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn280
func Fn280(*base.Module, int32) int32
//go:linkname Fn288 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn288
func Fn288(*base.Module, int32) int32
//go:linkname Fn402 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn402
func Fn402(*base.Module, int32) int32
//go:linkname Fn405 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn405
func Fn405(*base.Module, int32) int32
//go:linkname Fn445 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn445
func Fn445(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn450
func Fn450(*base.Module, int32, int32) int32
//go:linkname Fn486 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn486
func Fn486(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn499 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn499
func Fn499(*base.Module, int32, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn512
func Fn512(*base.Module, int32, int32, int32) int32
//go:linkname Fn517 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn517
func Fn517(*base.Module, int32) int32
//go:linkname Fn519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn519
func Fn519(*base.Module, int32)
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn540
func Fn540(*base.Module, int32, int32, int32) int32
//go:linkname Fn547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn547
func Fn547(*base.Module, int32, int32) int32
//go:linkname Fn575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn575
func Fn575(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn617 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn617
func Fn617(*base.Module, int32, int32, int32) int32
//go:linkname Fn670 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn670
func Fn670(*base.Module, int32, int32) int32
//go:linkname Fn673 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn673
func Fn673(*base.Module, int32, int32) int32
//go:linkname Fn770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn770
func Fn770(*base.Module, int32, int32) int32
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
//go:linkname Fn888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn888
func Fn888(*base.Module, int32) int32
//go:linkname Fn889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn889
func Fn889(*base.Module, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn1013 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn1013
func Fn1013(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1026 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1026
func Fn1026(*base.Module, int32)
//go:linkname Fn1056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1056
func Fn1056(*base.Module, int32) int32
//go:linkname Fn1185 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1185
func Fn1185(*base.Module, int32, int32)
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1239
func Fn1239(*base.Module, int32)
//go:linkname Fn1240 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1240
func Fn1240(*base.Module, int32)
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1460 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1460
func Fn1460(*base.Module, int32)
//go:linkname Fn1699 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1699
func Fn1699(*base.Module, int32, int32, int32) int32
//go:linkname Fn1700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1700
func Fn1700(*base.Module, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1781
func Fn1781(*base.Module, int32) int32
//go:linkname Fn1783 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1783
func Fn1783(*base.Module, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1790 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1790
func Fn1790(*base.Module, int32) int32
//go:linkname Fn1803 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn1803
func Fn1803(*base.Module, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1816
func Fn1816(*base.Module, int32, int32) int64
//go:linkname Fn1868 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1868
func Fn1868(*base.Module, int32)
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1930 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn1930
func Fn1930(*base.Module, int32, int32, int32) int32
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1942 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn1942
func Fn1942(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1945 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1945
func Fn1945(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1946
func Fn1946(*base.Module, int32, int32, int32) int32
//go:linkname Fn1954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1954
func Fn1954(*base.Module, int32, int32, int32) int32
//go:linkname Fn1964 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1964
func Fn1964(*base.Module, int32, int32, int32) int32
//go:linkname Fn1998 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1998
func Fn1998(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2007
func Fn2007(*base.Module, int32) int32
//go:linkname Fn2016 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2016
func Fn2016(*base.Module, int32, int32) int32
//go:linkname Fn2030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2030
func Fn2030(*base.Module, int32, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2058 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2058
func Fn2058(*base.Module, int32, int32, int32) int32
//go:linkname Fn2262 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2262
func Fn2262(*base.Module, int32) int32
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2277
func Fn2277(*base.Module, int32) int32
//go:linkname Fn2318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2318
func Fn2318(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2331
func Fn2331(*base.Module, int32) int32
//go:linkname Fn2338 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2338
func Fn2338(*base.Module, int32, int32)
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
//go:linkname Fn2355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2355
func Fn2355(*base.Module, int32, int32, int32) int32
//go:linkname Fn2373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2373
func Fn2373(*base.Module, int32) int32
//go:linkname Fn2385 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2385
func Fn2385(*base.Module, int32)
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2553 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2553
func Fn2553(*base.Module, int32)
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
//go:linkname Fn2585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2585
func Fn2585(*base.Module, int32) int32
//go:linkname Fn2588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2588
func Fn2588(*base.Module, int32)
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2592
func Fn2592(*base.Module, int32)
//go:linkname Fn2657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2657
func Fn2657(*base.Module, int32, int32, int32) int32
//go:linkname Fn2658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn2658
func Fn2658(*base.Module, int32, int32) int32
//go:linkname Fn2793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2793
func Fn2793(*base.Module, int32) int32
//go:linkname Fn2800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2800
func Fn2800(*base.Module, int32, int32) int32
//go:linkname Fn2847 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2847
func Fn2847(*base.Module, int32)
//go:linkname Fn2865 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2865
func Fn2865(*base.Module, int32, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2929 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2929
func Fn2929(*base.Module, int32)
//go:linkname Fn2933 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2933
func Fn2933(*base.Module, int32)
//go:linkname Fn3152 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn3152
func Fn3152(*base.Module, int32)
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3247 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn3247
func Fn3247(*base.Module, int32, int32, int32) int32
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3297
func Fn3297(*base.Module, int32, int32) int32
//go:linkname Fn3299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3299
func Fn3299(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3330 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3330
func Fn3330(*base.Module, int32, int32) int32
//go:linkname Fn3339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3339
func Fn3339(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3354 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn3354
func Fn3354(*base.Module, int32, int32, int32) int32
//go:linkname Fn3356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn3356
func Fn3356(*base.Module, int32, int32, int32) int32
//go:linkname Fn3357 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn3357
func Fn3357(*base.Module, int32, int32, int32) int32
//go:linkname Fn3358 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3358
func Fn3358(*base.Module, int32) int32
//go:linkname Fn3359 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3359
func Fn3359(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3360 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn3360
func Fn3360(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3373
func Fn3373(*base.Module, int32) int32
//go:linkname Fn3377 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3377
func Fn3377(*base.Module, int32, int32) int32
//go:linkname Fn3378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3378
func Fn3378(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3379 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn3379
func Fn3379(*base.Module, int32, int32, int32) int32
//go:linkname Fn3397 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3397
func Fn3397(*base.Module, int32) int32
//go:linkname Fn3426 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn3426
func Fn3426(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3427
func Fn3427(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3428
func Fn3428(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3429 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3429
func Fn3429(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3457
func Fn3457(*base.Module, int32) int32
//go:linkname Fn3491 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn3491
func Fn3491(*base.Module, int32)
//go:linkname Fn3498 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3498
func Fn3498(*base.Module, int32)
//go:linkname Fn3499 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn3499
func Fn3499(*base.Module, int32)
//go:linkname Fn3649 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3649
func Fn3649(*base.Module, int32)
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3802
func Fn3802(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3824 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn3824
func Fn3824(*base.Module, int32, int32, int32) int32
//go:linkname Fn3825 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p11.Fn3825
func Fn3825(*base.Module, int32, int32) int32
//go:linkname Fn3888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3888
func Fn3888(*base.Module, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4013 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4013
func Fn4013(*base.Module, int32, int32, int32) int32
//go:linkname Fn4081 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4081
func Fn4081(*base.Module) int32
//go:linkname Fn4088 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn4088
func Fn4088(*base.Module, int32, int32, int32) int32
//go:linkname Fn4108 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4108
func Fn4108(*base.Module, int32, int32, int32) int32
//go:linkname Fn4148 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4148
func Fn4148(*base.Module, int32, int32) int32
//go:linkname Fn4261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4261
func Fn4261(*base.Module, int32) int32
//go:linkname Fn4341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4341
func Fn4341(*base.Module, int32)
//go:linkname Fn4342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4342
func Fn4342(*base.Module, int32)
//go:linkname Fn4364 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4364
func Fn4364(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4368 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4368
func Fn4368(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4383 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4383
func Fn4383(*base.Module, int32, int32) int32
//go:linkname Fn4393 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4393
func Fn4393(*base.Module, int32) int32
//go:linkname Fn4439 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4439
func Fn4439(*base.Module, int32)
//go:linkname Fn4441 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4441
func Fn4441(*base.Module, int32)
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
//go:linkname Fn4458 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn4458
func Fn4458(*base.Module, int32, int32, int32)
//go:linkname Fn4459 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4459
func Fn4459(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn4474 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4474
func Fn4474(*base.Module, int32) int32
//go:linkname Fn4477 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4477
func Fn4477(*base.Module) int32
//go:linkname Fn4479 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4479
func Fn4479(*base.Module)
//go:linkname Fn4486 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4486
func Fn4486(*base.Module, int32, int32)
//go:linkname Fn4489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4489
func Fn4489(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4492
func Fn4492(*base.Module) int32
//go:linkname Fn4493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4493
func Fn4493(*base.Module) int32
//go:linkname Fn4499 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4499
func Fn4499(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4501
func Fn4501(*base.Module, int32, int32, int32) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4511 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4511
func Fn4511(*base.Module, int32)
//go:linkname Fn4554 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn4554
func Fn4554(*base.Module, int32)
//go:linkname Fn4559 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn4559
func Fn4559(*base.Module, int32, int32, int32) int32
//go:linkname Fn4575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn4575
func Fn4575(*base.Module, int32, int32, int32) int32
//go:linkname Fn4583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4583
func Fn4583(*base.Module, int32)
//go:linkname Fn4588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4588
func Fn4588(*base.Module, int32) int32
//go:linkname Fn4589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4589
func Fn4589(*base.Module, int32, int32) int32
//go:linkname Fn4590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4590
func Fn4590(*base.Module, int32, int32) int32
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4632 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4632
func Fn4632(*base.Module)
//go:linkname Fn4651 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn4651
func Fn4651(*base.Module, int32, int32, int32)
//go:linkname Fn4653 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4653
func Fn4653(*base.Module, int32)
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4654
func Fn4654(*base.Module, int32, int32, int32)
//go:linkname Fn4730 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4730
func Fn4730(*base.Module, int32)
//go:linkname Fn4747 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4747
func Fn4747(*base.Module, int32, int32) int32
//go:linkname Fn4785 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4785
func Fn4785(*base.Module, int32, int32)
//go:linkname Fn4787 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4787
func Fn4787(*base.Module, int32, int32) int32
//go:linkname Fn4818 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn4818
func Fn4818(*base.Module, int32)
//go:linkname Fn4819 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4819
func Fn4819(*base.Module, int32)
//go:linkname Fn4822 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4822
func Fn4822(*base.Module, int32)
//go:linkname Fn4938 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4938
func Fn4938(*base.Module, int32, int32) int32
//go:linkname Fn4939 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4939
func Fn4939(*base.Module, int32, int32, int32)
//go:linkname Fn5004 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn5004
func Fn5004(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5083 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5083
func Fn5083(*base.Module, int32)
//go:linkname Fn5094 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5094
func Fn5094(*base.Module, int32, int32) int32
//go:linkname Fn5098 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5098
func Fn5098(*base.Module, int32, int32) int32
//go:linkname Fn5101 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5101
func Fn5101(*base.Module, int32, int32) int32
//go:linkname Fn5126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5126
func Fn5126(*base.Module, int32, int32) int32
//go:linkname Fn5127 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn5127
func Fn5127(*base.Module, int32, int32) int32
//go:linkname Fn5128 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5128
func Fn5128(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5134 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5134
func Fn5134(*base.Module, int32, int32, int32) int32
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5176 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5176
func Fn5176(*base.Module)
//go:linkname Fn5195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn5195
func Fn5195(*base.Module) int32
//go:linkname Fn5196 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5196
func Fn5196(*base.Module, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5234 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn5234
func Fn5234(*base.Module, int32, int32)
//go:linkname Fn5235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5235
func Fn5235(*base.Module) int32
//go:linkname Fn5236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn5236
func Fn5236(*base.Module, int32)
//go:linkname Fn5237 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5237
func Fn5237(*base.Module, int32)
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5256 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5256
func Fn5256(*base.Module, int32, int32) int32
//go:linkname Fn5278 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5278
func Fn5278(*base.Module, int32)
//go:linkname Fn5279 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn5279
func Fn5279(*base.Module, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5298 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5298
func Fn5298(*base.Module, int32, int32) int32
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5310
func Fn5310(*base.Module, int32) int32
//go:linkname Fn5311 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5311
func Fn5311(*base.Module, int32)
//go:linkname Fn5315 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn5315
func Fn5315(*base.Module, int32) int32
//go:linkname Fn5316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5316
func Fn5316(*base.Module, int32, int32)
//go:linkname Fn5317 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5317
func Fn5317(*base.Module, int32)
//go:linkname Fn5324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5324
func Fn5324(*base.Module, int32)
//go:linkname Fn5326 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5326
func Fn5326(*base.Module, int32)
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn5336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5336
func Fn5336(*base.Module) int32
//go:linkname Fn5343 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5343
func Fn5343(*base.Module, int32)
//go:linkname Fn5404 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5404
func Fn5404(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5424 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5424
func Fn5424(*base.Module, int64, int64) int64
//go:linkname Fn5433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5433
func Fn5433(*base.Module, int64) int64
//go:linkname Fn5445 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5445
func Fn5445(*base.Module, int64, int32)
//go:linkname Fn5448 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5448
func Fn5448(*base.Module, int32) int32
//go:linkname Fn5452 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5452
func Fn5452(*base.Module, int32) int32
//go:linkname Fn5464 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5464
func Fn5464(*base.Module, int32, int32, int32) int32
//go:linkname Fn5467 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5467
func Fn5467(*base.Module)
//go:linkname Fn5524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn5524
func Fn5524(*base.Module, int32, int32, int32) int32
//go:linkname Fn5578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5578
func Fn5578(*base.Module, int32, int32, int32) int32
//go:linkname Fn5580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5580
func Fn5580(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn5585
func Fn5585(*base.Module, int32)
//go:linkname Fn5614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5614
func Fn5614(*base.Module, int32)
//go:linkname Fn5698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5698
func Fn5698(*base.Module) int32
//go:linkname Fn5700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5700
func Fn5700(*base.Module)
//go:linkname Fn5712 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5712
func Fn5712(*base.Module, int32)
//go:linkname Fn5714 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5714
func Fn5714(*base.Module, int32)
//go:linkname Fn5724 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5724
func Fn5724(*base.Module, int32)
//go:linkname Fn5772 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn5772
func Fn5772(*base.Module)
//go:linkname Fn5815 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn5815
func Fn5815(*base.Module, int32)
//go:linkname Fn5845 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5845
func Fn5845(*base.Module, int32, int32, int32) int32
//go:linkname Fn5846 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5846
func Fn5846(*base.Module, int32, int32, int32) int32
//go:linkname Fn5849 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn5849
func Fn5849(*base.Module, int32, int32) int32
//go:linkname Fn5868 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5868
func Fn5868(*base.Module) int32
//go:linkname Fn5977 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5977
func Fn5977(*base.Module, int32, int32, int64) int32
//go:linkname Fn6239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn6239
func Fn6239(*base.Module, int64, int64, int32) int32
//go:linkname Fn6240 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn6240
func Fn6240(*base.Module, int32, int64, int32) int32
//go:linkname Fn6255 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn6255
func Fn6255(*base.Module, int32, int32, int32) int32
//go:linkname Fn6261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p3.Fn6261
func Fn6261(*base.Module, int32, int32) int32
//go:linkname Fn7399 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn7399
func Fn7399(*base.Module)
//go:linkname Fn7400 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn7400
func Fn7400(*base.Module)
//go:linkname Fn7433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn7433
func Fn7433(*base.Module, int32, int32) int32
//go:linkname Fn8689 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8689
func Fn8689(*base.Module, int32, int32) int32
//go:linkname Fn8699 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn8699
func Fn8699(*base.Module, int32, int32, int32) int32
//go:linkname Fn8710 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn8710
func Fn8710(*base.Module, int32)
//go:linkname Fn8789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn8789
func Fn8789(*base.Module, int32, int32, int32) int32
//go:linkname Fn8878 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn8878
func Fn8878(*base.Module, int32) int32
//go:linkname Fn8879 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn8879
func Fn8879(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8884 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn8884
func Fn8884(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8953 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p8.Fn8953
func Fn8953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8976 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p2.Fn8976
func Fn8976(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9114 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9142 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn9142
func Fn9142(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn9349 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9349
func Fn9349(*base.Module, int32) int32
//go:linkname Fn9355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn9355
func Fn9355(*base.Module, int32, int32, int32) int32
//go:linkname Fn9356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn9356
func Fn9356(*base.Module, int32, int32) int32
//go:linkname Fn9358 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9358
func Fn9358(*base.Module, int32) int32
//go:linkname Fn9359 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn9359
func Fn9359(*base.Module, int32, int32) int32
//go:linkname Fn9362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9362
func Fn9362(*base.Module, int32) int32
//go:linkname Fn9411 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn9411
func Fn9411(*base.Module, float64) float64
//go:linkname Fn9436 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9436
func Fn9436(*base.Module, float64, float64) float64
//go:linkname Fn9440 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn9440
func Fn9440(*base.Module, float64) float64
//go:linkname Fn9450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9450
func Fn9450(*base.Module, float64, int32) float64
//go:linkname Fn9475 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9475
func Fn9475(*base.Module, int32) int32
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
//go:linkname Fn9535 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9535
func Fn9535(*base.Module, int32, int32) int32
//go:linkname Fn9536 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9536
func Fn9536(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9552 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9552
func Fn9552(*base.Module, int32, int32) int32
//go:linkname Fn9553 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9553
func Fn9553(*base.Module, int32, int32) int32
//go:linkname Fn9555 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9555
func Fn9555(*base.Module, int32) int32
//go:linkname Fn9557 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9557
func Fn9557(*base.Module, int32, int32, int32) int32
//go:linkname Fn9558 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9558
func Fn9558(*base.Module, int32, int32) int32
//go:linkname Fn9572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn9572
func Fn9572(*base.Module, int32, int32, int32) int32
//go:linkname Fn9577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn9577
func Fn9577(*base.Module, int32) int32
//go:linkname Fn9580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9580
func Fn9580(*base.Module, int32)
//go:linkname Fn9582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9582
func Fn9582(*base.Module, int32, int32) int32
