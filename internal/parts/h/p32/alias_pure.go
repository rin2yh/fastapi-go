//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn239
func Fn239(*base.Module, int32) int32
//go:linkname Fn242 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn242
func Fn242(*base.Module, int32) int32
//go:linkname Fn264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn264
func Fn264(*base.Module, int32) int32
//go:linkname Fn266 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn266
func Fn266(*base.Module, int32) int32
//go:linkname Fn370 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn370
func Fn370(*base.Module, int32) int32
//go:linkname Fn441 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn441
func Fn441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn501
func Fn501(*base.Module, int32) int32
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
//go:linkname Fn583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn583
func Fn583(*base.Module, int32, int32) int32
//go:linkname Fn590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn590
func Fn590(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn594
func Fn594(*base.Module, int32, int32) int32
//go:linkname Fn774 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn774
func Fn774(*base.Module, int32, int32) int32
//go:linkname Fn776 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn776
func Fn776(*base.Module, int32, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn899 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn899
func Fn899(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn900
func Fn900(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn913 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn913
func Fn913(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn922 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn922
func Fn922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn988 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn988
func Fn988(*base.Module, int32, int32, int32) int32
//go:linkname Fn1056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1056
func Fn1056(*base.Module, int32) int32
//go:linkname Fn1187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1187
func Fn1187(*base.Module, int32, int32)
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1242 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn1242
func Fn1242(*base.Module, int32, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1511 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn1511
func Fn1511(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1673 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn1673
func Fn1673(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1678 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn1678
func Fn1678(*base.Module, int32, int32, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1700
func Fn1700(*base.Module, int32, int32) int32
//go:linkname Fn1709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1709
func Fn1709(*base.Module, int32, int32) int32
//go:linkname Fn1720 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn1720
func Fn1720(*base.Module, int32, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1781
func Fn1781(*base.Module, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn1785
func Fn1785(*base.Module, int32) int32
//go:linkname Fn1786 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1786
func Fn1786(*base.Module, int64) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1792
func Fn1792(*base.Module, int32) int32
//go:linkname Fn1803 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn1803
func Fn1803(*base.Module, int32) int32
//go:linkname Fn1835 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1835
func Fn1835(*base.Module, int64) int32
//go:linkname Fn1840 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1840
func Fn1840(*base.Module, int32, int32) float64
//go:linkname Fn1852 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn1852
func Fn1852(*base.Module, int32, int32, int32) int32
//go:linkname Fn1857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn1857
func Fn1857(*base.Module, int32, int32) int32
//go:linkname Fn1858 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn1858
func Fn1858(*base.Module, int32, int32) int32
//go:linkname Fn1927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1927
func Fn1927(*base.Module) int32
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1938 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1938
func Fn1938(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1946
func Fn1946(*base.Module, int32, int32, int32) int32
//go:linkname Fn1954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1954
func Fn1954(*base.Module, int32, int32, int32) int32
//go:linkname Fn1956 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1956
func Fn1956(*base.Module, int32, int32) int32
//go:linkname Fn1964 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1964
func Fn1964(*base.Module, int32, int32, int32) int32
//go:linkname Fn1979 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1979
func Fn1979(*base.Module, int32, int32, int32) int32
//go:linkname Fn1983 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn1983
func Fn1983(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1989 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1989
func Fn1989(*base.Module, int32, int32) int32
//go:linkname Fn2003 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2003
func Fn2003(*base.Module, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2262 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2262
func Fn2262(*base.Module, int32) int32
//go:linkname Fn2273 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn2273
func Fn2273(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2275 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2275
func Fn2275(*base.Module, int32) int32
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2277
func Fn2277(*base.Module, int32) int32
//go:linkname Fn2281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2281
func Fn2281(*base.Module, int32) int32
//go:linkname Fn2315 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn2315
func Fn2315(*base.Module, int32) int32
//go:linkname Fn2318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2318
func Fn2318(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2320 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2320
func Fn2320(*base.Module, int32)
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2328
func Fn2328(*base.Module, int32) int32
//go:linkname Fn2333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2333
func Fn2333(*base.Module, int32) int32
//go:linkname Fn2336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn2336
func Fn2336(*base.Module, int32) int32
//go:linkname Fn2340 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2340
func Fn2340(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn2464 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2464
func Fn2464(*base.Module, int32, int32)
//go:linkname Fn2465 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2465
func Fn2465(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2466 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn2466
func Fn2466(*base.Module, int32, int32)
//go:linkname Fn2489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn2489
func Fn2489(*base.Module, int32, int32)
//go:linkname Fn2517 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn2517
func Fn2517(*base.Module, int32, int32, int32)
//go:linkname Fn2579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2579
func Fn2579(*base.Module, int32) int32
//go:linkname Fn2581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2581
func Fn2581(*base.Module, int32, int32) int32
//go:linkname Fn2582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2582
func Fn2582(*base.Module, int32)
//go:linkname Fn2585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2585
func Fn2585(*base.Module, int32) int32
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2800
func Fn2800(*base.Module, int32, int32) int32
//go:linkname Fn2836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2836
func Fn2836(*base.Module, int32) int32
//go:linkname Fn2851 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2851
func Fn2851(*base.Module, int32, int32) int32
//go:linkname Fn2857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2857
func Fn2857(*base.Module, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2871
func Fn2871(*base.Module, int32, int32, int32) int32
//go:linkname Fn2882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2882
func Fn2882(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2917 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn2917
func Fn2917(*base.Module, int32, int32, int32) int32
//go:linkname Fn2928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2928
func Fn2928(*base.Module, int32) int32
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
//go:linkname Fn3308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3310
func Fn3310(*base.Module, int32) int32
//go:linkname Fn3312 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3312
func Fn3312(*base.Module, int32, int32, int32) int32
//go:linkname Fn3316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn3316
func Fn3316(*base.Module, int32, int32, int32) int32
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3330 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3330
func Fn3330(*base.Module, int32, int32) int32
//go:linkname Fn3378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3378
func Fn3378(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3381
func Fn3381(*base.Module, int32) int32
//go:linkname Fn3402 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn3402
func Fn3402(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn3437
func Fn3437(*base.Module, int32, int32, int32) int32
//go:linkname Fn3443 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3443
func Fn3443(*base.Module, int32, int32) int32
//go:linkname Fn3447 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3447
func Fn3447(*base.Module, int32, int32) int32
//go:linkname Fn3457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3457
func Fn3457(*base.Module, int32) int32
//go:linkname Fn3484 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p0.Fn3484
func Fn3484(*base.Module)
//go:linkname Fn3702 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3702
func Fn3702(*base.Module, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4014 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn4014
func Fn4014(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4015 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p1.Fn4015
func Fn4015(*base.Module, int32, int32, int32) int32
//go:linkname Fn4095 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4095
func Fn4095(*base.Module, int32, int32) int32
//go:linkname Fn4341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4341
func Fn4341(*base.Module, int32)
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
//go:linkname Fn4472 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn4472
func Fn4472(*base.Module, int32, int32, int32)
//go:linkname Fn4474 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4474
func Fn4474(*base.Module, int32) int32
//go:linkname Fn4477 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4477
func Fn4477(*base.Module) int32
//go:linkname Fn4479 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4479
func Fn4479(*base.Module)
//go:linkname Fn4487 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4487
func Fn4487(*base.Module, int32)
//go:linkname Fn4491 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4491
func Fn4491(*base.Module, int32, int32, int32) int32
//go:linkname Fn4492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4492
func Fn4492(*base.Module) int32
//go:linkname Fn4493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4493
func Fn4493(*base.Module) int32
//go:linkname Fn4495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4495
func Fn4495(*base.Module, int32, int32, int32) int32
//go:linkname Fn4497 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4497
func Fn4497(*base.Module, int32) int32
//go:linkname Fn4502 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4502
func Fn4502(*base.Module, int32) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4583
func Fn4583(*base.Module, int32)
//go:linkname Fn4587 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4587
func Fn4587(*base.Module, int32)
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
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4654
func Fn4654(*base.Module, int32, int32, int32)
//go:linkname Fn4657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4657
func Fn4657(*base.Module) int32
//go:linkname Fn4658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4658
func Fn4658(*base.Module, int32)
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4669
func Fn4669(*base.Module, int32) int32
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn4723
func Fn4723(*base.Module, int32, int32, int32) int32
//go:linkname Fn4724 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4724
func Fn4724(*base.Module, int32, int32) int32
//go:linkname Fn4726 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4726
func Fn4726(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4747 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4747
func Fn4747(*base.Module, int32, int32) int32
//go:linkname Fn4750 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4750
func Fn4750(*base.Module) int32
//go:linkname Fn4762 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4762
func Fn4762(*base.Module, int32, int32)
//go:linkname Fn4765 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn4765
func Fn4765(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4772 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4772
func Fn4772(*base.Module, int32, int32, int32) int32
//go:linkname Fn4786 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4786
func Fn4786(*base.Module, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn4829
func Fn4829(*base.Module, int32, int32, int32) int32
//go:linkname Fn4852 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4852
func Fn4852(*base.Module, int32)
//go:linkname Fn4854 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4854
func Fn4854(*base.Module, int32, int32) int32
//go:linkname Fn4859 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn4859
func Fn4859(*base.Module, int32, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5083 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5083
func Fn5083(*base.Module, int32)
//go:linkname Fn5126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5126
func Fn5126(*base.Module, int32, int32) int32
//go:linkname Fn5127 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn5127
func Fn5127(*base.Module, int32, int32) int32
//go:linkname Fn5128 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5128
func Fn5128(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5134 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5134
func Fn5134(*base.Module, int32, int32, int32) int32
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5202 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5202
func Fn5202(*base.Module, int32, int32) int32
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5233 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn5233
func Fn5233(*base.Module) int32
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5246 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5246
func Fn5246(*base.Module, int32) int32
//go:linkname Fn5249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p2.Fn5249
func Fn5249(*base.Module, int32, int32, int32)
//go:linkname Fn5277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5277
func Fn5277(*base.Module, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5284 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5284
func Fn5284(*base.Module, int32)
//go:linkname Fn5286 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5286
func Fn5286(*base.Module, int32) int32
//go:linkname Fn5298 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5298
func Fn5298(*base.Module, int32, int32) int32
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5312 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5312
func Fn5312(*base.Module, int32)
//go:linkname Fn5332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5332
func Fn5332(*base.Module, int32) int32
//go:linkname Fn5336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5336
func Fn5336(*base.Module) int32
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5362
func Fn5362(*base.Module) int32
//go:linkname Fn5392 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn5392
func Fn5392(*base.Module, int32) int32
//go:linkname Fn5395 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5395
func Fn5395(*base.Module, int32)
//go:linkname Fn5396 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn5396
func Fn5396(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5433
func Fn5433(*base.Module, int64) int64
//go:linkname Fn5572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn5572
func Fn5572(*base.Module, int32, int32) int32
//go:linkname Fn5580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5580
func Fn5580(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5583
func Fn5583(*base.Module, int32, int32, int32) int32
//go:linkname Fn5620 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn5620
func Fn5620(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5698
func Fn5698(*base.Module) int32
//go:linkname Fn5713 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5713
func Fn5713(*base.Module, int32, int64, int32) int32
//go:linkname Fn5715 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5715
func Fn5715(*base.Module, int32, int32) int32
//go:linkname Fn5731 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn5731
func Fn5731(*base.Module, int32) int32
//go:linkname Fn5916 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5916
func Fn5916(*base.Module, int32) int32
//go:linkname Fn6261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p3.Fn6261
func Fn6261(*base.Module, int32, int32) int32
//go:linkname Fn6560 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn6560
func Fn6560(*base.Module, int32, int32, float64, int32) float64
//go:linkname Fn6824 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn6824
func Fn6824(*base.Module, int32, int32, int32) int32
//go:linkname Fn6888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn6888
func Fn6888(*base.Module, int32, int32, int64, int64, int32)
//go:linkname Fn6943 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn6943
func Fn6943(*base.Module, int32, int32, int32) int32
//go:linkname Fn7022 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn7022
func Fn7022(*base.Module, int32, int32) int32
//go:linkname Fn7137 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn7137
func Fn7137(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn7433
func Fn7433(*base.Module, int32, int32) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn7583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn7583
func Fn7583(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn7590
func Fn7590(*base.Module, int32, int32) int32
//go:linkname Fn7591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7591
func Fn7591(*base.Module, int32, int32, int32) int32
//go:linkname Fn8689 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8689
func Fn8689(*base.Module, int32, int32) int32
//go:linkname Fn8710 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn8710
func Fn8710(*base.Module, int32)
//go:linkname Fn8721 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn8721
func Fn8721(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8725 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn8725
func Fn8725(*base.Module, int32, int32, int32) int32
//go:linkname Fn8732 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn8732
func Fn8732(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8761 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p6.Fn8761
func Fn8761(*base.Module, int32, int32)
//go:linkname Fn8783 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn8783
func Fn8783(*base.Module, int32, int32, int32)
//go:linkname Fn8785 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn8785
func Fn8785(*base.Module, int32, int32, int32)
//go:linkname Fn8870 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn8870
func Fn8870(*base.Module, int32, int32, int32) int32
//go:linkname Fn8878 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn8878
func Fn8878(*base.Module, int32) int32
//go:linkname Fn8879 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn8879
func Fn8879(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn8942 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn8942
func Fn8942(*base.Module, int32) int32
//go:linkname Fn9054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn9054
func Fn9054(*base.Module, int32) int32
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn9165
func Fn9165(*base.Module, int32, int32, int32) int32
//go:linkname Fn9177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9177
func Fn9177(*base.Module, int32, int32) int32
//go:linkname Fn9195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9195
func Fn9195(*base.Module, int32, int64, int32) int32
//go:linkname Fn9197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9197
func Fn9197(*base.Module, int32) int32
//go:linkname Fn9234 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9234
func Fn9234(*base.Module, int32, int32, int32) int32
//go:linkname Fn9239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9239
func Fn9239(*base.Module, int32, int32) int32
//go:linkname Fn9254 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9254
func Fn9254(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn9258
func Fn9258(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9261
func Fn9261(*base.Module)
//go:linkname Fn9273 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9273
func Fn9273(*base.Module, int32, int32, int32) int32
//go:linkname Fn9285 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9285
func Fn9285(*base.Module, int32, int32) int32
//go:linkname Fn9293 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9293
func Fn9293(*base.Module)
//go:linkname Fn9297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9297
func Fn9297(*base.Module, int32) int32
//go:linkname Fn9315 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9315
func Fn9315(*base.Module, int32)
//go:linkname Fn9331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9331
func Fn9331(*base.Module, int32) int32
//go:linkname Fn9332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9332
func Fn9332(*base.Module, int32, int32) int32
//go:linkname Fn9342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9342
func Fn9342(*base.Module) int32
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
//go:linkname Fn9437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9437
func Fn9437(*base.Module, float64, int32) float64
//go:linkname Fn9440 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn9440
func Fn9440(*base.Module, float64) float64
//go:linkname Fn9475 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9475
func Fn9475(*base.Module, int32) int32
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9501
func Fn9501(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9518 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9518
func Fn9518(*base.Module, int32, int32, int32) int32
//go:linkname Fn9520 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9520
func Fn9520(*base.Module, int32, int64)
//go:linkname Fn9522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9522
func Fn9522(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn9533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9533
func Fn9533(*base.Module, int32, int32) int32
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9534
func Fn9534(*base.Module, int32, int32) int32
//go:linkname Fn9535 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9535
func Fn9535(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9542 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9542
func Fn9542(*base.Module, int32, int32, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
