//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn88 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn140 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn140
func Fn140(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn141 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn141
func Fn141(*base.Module, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn226 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn226
func Fn226(*base.Module, int32) int32
//go:linkname Fn233 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn233
func Fn233(*base.Module, int32) int32
//go:linkname Fn238 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn238
func Fn238(*base.Module, int32) int32
//go:linkname Fn239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn239
func Fn239(*base.Module, int32) int32
//go:linkname Fn240 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn240
func Fn240(*base.Module, int32) int32
//go:linkname Fn283 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn283
func Fn283(*base.Module, int32) int32
//go:linkname Fn284 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn284
func Fn284(*base.Module, int32) int32
//go:linkname Fn285 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn285
func Fn285(*base.Module, int32) int32
//go:linkname Fn286 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn286
func Fn286(*base.Module, int32) int32
//go:linkname Fn505 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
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
//go:linkname Fn547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn547
func Fn547(*base.Module, int32, int32) int32
//go:linkname Fn590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn590
func Fn590(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn594
func Fn594(*base.Module, int32, int32) int32
//go:linkname Fn674 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn674
func Fn674(*base.Module, int32, int32) int32
//go:linkname Fn692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn692
func Fn692(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn774 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn774
func Fn774(*base.Module, int32, int32) int32
//go:linkname Fn776 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn776
func Fn776(*base.Module, int32, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn816
func Fn816(*base.Module, int32, int32) int32
//go:linkname Fn900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn900
func Fn900(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn901 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn901
func Fn901(*base.Module, int32, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn922 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn922
func Fn922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1056
func Fn1056(*base.Module, int32) int32
//go:linkname Fn1184 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1184
func Fn1184(*base.Module, int32) int32
//go:linkname Fn1185 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1185
func Fn1185(*base.Module, int32, int32)
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1568 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1568
func Fn1568(*base.Module, int32) int32
//go:linkname Fn1700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1700
func Fn1700(*base.Module, int32, int32) int32
//go:linkname Fn1703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn1703
func Fn1703(*base.Module, int32, int32, int32) int32
//go:linkname Fn1708 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn1708
func Fn1708(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn1785
func Fn1785(*base.Module, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1790 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1790
func Fn1790(*base.Module, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1829
func Fn1829(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn1961 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1961
func Fn1961(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1962 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1962
func Fn1962(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1978 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1978
func Fn1978(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1989 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1989
func Fn1989(*base.Module, int32, int32) int32
//go:linkname Fn1998 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1998
func Fn1998(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2030
func Fn2030(*base.Module, int32, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2184 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2184
func Fn2184(*base.Module, int32, int32) int32
//go:linkname Fn2186 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2186
func Fn2186(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2188 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2188
func Fn2188(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2328
func Fn2328(*base.Module, int32) int32
//go:linkname Fn2333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2333
func Fn2333(*base.Module, int32) int32
//go:linkname Fn2340 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2340
func Fn2340(*base.Module, int32, int32, int32) int32
//go:linkname Fn2343 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn2343
func Fn2343(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn2485 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2485
func Fn2485(*base.Module, int32, int32)
//go:linkname Fn2486 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2486
func Fn2486(*base.Module, int32, int32) int32
//go:linkname Fn2487 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2487
func Fn2487(*base.Module, int32, int32)
//go:linkname Fn2488 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn2488
func Fn2488(*base.Module, int32, int32)
//go:linkname Fn2489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn2489
func Fn2489(*base.Module, int32, int32)
//go:linkname Fn2513 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn2513
func Fn2513(*base.Module, int32, int32, int32) int32
//go:linkname Fn2515 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn2515
func Fn2515(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn2585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2585
func Fn2585(*base.Module, int32) int32
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2592
func Fn2592(*base.Module, int32)
//go:linkname Fn2657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2657
func Fn2657(*base.Module, int32, int32, int32) int32
//go:linkname Fn2663 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2663
func Fn2663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2682 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2682
func Fn2682(*base.Module, int32) int32
//go:linkname Fn2697 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn2697
func Fn2697(*base.Module, int32, int32) int32
//go:linkname Fn2711 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn2711
func Fn2711(*base.Module, int32, int32) int32
//go:linkname Fn2745 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn2745
func Fn2745(*base.Module, int32, int32, int32) int32
//go:linkname Fn2764 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2764
func Fn2764(*base.Module, int32, int32) int32
//go:linkname Fn2800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2800
func Fn2800(*base.Module, int32, int32) int32
//go:linkname Fn2863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2863
func Fn2863(*base.Module, int32, int32) int32
//go:linkname Fn2865 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2865
func Fn2865(*base.Module, int32, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2868 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn2868
func Fn2868(*base.Module, int32, int32, int32) int32
//go:linkname Fn2871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2871
func Fn2871(*base.Module, int32, int32, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3254 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3254
func Fn3254(*base.Module, int32, int32) int32
//go:linkname Fn3258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn3258
func Fn3258(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3297
func Fn3297(*base.Module, int32, int32) int32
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
//go:linkname Fn3356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn3356
func Fn3356(*base.Module, int32, int32, int32) int32
//go:linkname Fn3361 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn3361
func Fn3361(*base.Module, int32, int32, int32) int32
//go:linkname Fn3362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn3362
func Fn3362(*base.Module, int32, int32, int32) int32
//go:linkname Fn3363 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn3363
func Fn3363(*base.Module, int32, int32, int32) int32
//go:linkname Fn3378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3378
func Fn3378(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3381
func Fn3381(*base.Module, int32) int32
//go:linkname Fn3437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn3437
func Fn3437(*base.Module, int32, int32, int32) int32
//go:linkname Fn3457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3457
func Fn3457(*base.Module, int32) int32
//go:linkname Fn3649 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3649
func Fn3649(*base.Module, int32)
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3702 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3702
func Fn3702(*base.Module, int32, int32, int32) int32
//go:linkname Fn3790 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3790
func Fn3790(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3822 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p11.Fn3822
func Fn3822(*base.Module, int32, int32) int32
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
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4105
func Fn4105(*base.Module, int32) int32
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4117
func Fn4117(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4120 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn4120
func Fn4120(*base.Module, int32, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4125
func Fn4125(*base.Module, int32) int32
//go:linkname Fn4297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4297
func Fn4297(*base.Module, int32, int32) int32
//go:linkname Fn4341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4341
func Fn4341(*base.Module, int32)
//go:linkname Fn4342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4342
func Fn4342(*base.Module, int32)
//go:linkname Fn4355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4355
func Fn4355(*base.Module, int32, int32, int32) int32
//go:linkname Fn4393 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4393
func Fn4393(*base.Module, int32) int32
//go:linkname Fn4410 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn4410
func Fn4410(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4414 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn4414
func Fn4414(*base.Module, int32, int32) int32
//go:linkname Fn4425 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn4425
func Fn4425(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4486 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4486
func Fn4486(*base.Module, int32, int32)
//go:linkname Fn4487 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4487
func Fn4487(*base.Module, int32)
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
//go:linkname Fn4586 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4586
func Fn4586(*base.Module, int32)
//go:linkname Fn4587 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4587
func Fn4587(*base.Module, int32)
//go:linkname Fn4588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4588
func Fn4588(*base.Module, int32) int32
//go:linkname Fn4590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4590
func Fn4590(*base.Module, int32, int32) int32
//go:linkname Fn4600 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn4600
func Fn4600(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4602 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4602
func Fn4602(*base.Module, int32, int32, int32) int32
//go:linkname Fn4611 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4611
func Fn4611(*base.Module, int32, int32) int32
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4653 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4653
func Fn4653(*base.Module, int32)
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4654
func Fn4654(*base.Module, int32, int32, int32)
//go:linkname Fn4663 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4663
func Fn4663(*base.Module, int32) int32
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4669
func Fn4669(*base.Module, int32) int32
//go:linkname Fn4724 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4724
func Fn4724(*base.Module, int32, int32) int32
//go:linkname Fn4741 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4741
func Fn4741(*base.Module, int32) int32
//go:linkname Fn4819 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4819
func Fn4819(*base.Module, int32)
//go:linkname Fn4822 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4822
func Fn4822(*base.Module, int32)
//go:linkname Fn4926 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn4926
func Fn4926(*base.Module, int32, int32) int32
//go:linkname Fn4951 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn4951
func Fn4951(*base.Module, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5066 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5066
func Fn5066(*base.Module, int32, int32, int32) int32
//go:linkname Fn5083 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5083
func Fn5083(*base.Module, int32)
//go:linkname Fn5125 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5156 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn5156
func Fn5156(*base.Module, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn5236
func Fn5236(*base.Module, int32)
//go:linkname Fn5237 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5237
func Fn5237(*base.Module, int32)
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p2.Fn5249
func Fn5249(*base.Module, int32, int32, int32)
//go:linkname Fn5277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5277
func Fn5277(*base.Module, int32)
//go:linkname Fn5279 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn5279
func Fn5279(*base.Module, int32)
//go:linkname Fn5280 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn5280
func Fn5280(*base.Module, int32, int32, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5298 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5298
func Fn5298(*base.Module, int32, int32) int32
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5310
func Fn5310(*base.Module, int32) int32
//go:linkname Fn5315 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn5315
func Fn5315(*base.Module, int32) int32
//go:linkname Fn5316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5316
func Fn5316(*base.Module, int32, int32)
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
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5362
func Fn5362(*base.Module) int32
//go:linkname Fn5393 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5393
func Fn5393(*base.Module, int32)
//go:linkname Fn5436 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5436
func Fn5436(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5577
func Fn5577(*base.Module, int32, int32, int32) int32
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5601 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn5601
func Fn5601(*base.Module, int32, int32) int32
//go:linkname Fn5692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn5692
func Fn5692(*base.Module, int32, int32, int32) int32
//go:linkname Fn5698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5698
func Fn5698(*base.Module) int32
//go:linkname Fn5714 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5714
func Fn5714(*base.Module, int32)
//go:linkname Fn5715 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5715
func Fn5715(*base.Module, int32, int32) int32
//go:linkname Fn5769 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5769
func Fn5769(*base.Module, int32, int32)
//go:linkname Fn5862 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5862
func Fn5862(*base.Module, int32) int32
//go:linkname Fn6265 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p4.Fn6265
func Fn6265(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6295 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn6295
func Fn6295(*base.Module, int32, int32, int32) int32
//go:linkname Fn7015 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn7015
func Fn7015(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7017 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn7017
func Fn7017(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn7389 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn7389
func Fn7389(*base.Module, int32)
//go:linkname Fn7402 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn7402
func Fn7402(*base.Module, int32) int32
//go:linkname Fn7433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn7433
func Fn7433(*base.Module, int32, int32) int32
//go:linkname Fn7545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn7545
func Fn7545(*base.Module) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn8741 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn8741
func Fn8741(*base.Module, int32, int32, int32)
//go:linkname Fn8751 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn8751
func Fn8751(*base.Module, int32, int32, int32)
//go:linkname Fn8760 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn8760
func Fn8760(*base.Module, int32, int32, int32)
//go:linkname Fn8765 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn8765
func Fn8765(*base.Module, int32, int32, int32)
//go:linkname Fn8769 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn8769
func Fn8769(*base.Module, int32, int32, int32)
//go:linkname Fn8774 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn8774
func Fn8774(*base.Module, int32, int32, int32)
//go:linkname Fn8796 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn8796
func Fn8796(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn8816
func Fn8816(*base.Module, int32, int32, int32, int64, int32, int32)
//go:linkname Fn8829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8829
func Fn8829(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8854 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn8854
func Fn8854(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8855 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn8855
func Fn8855(*base.Module, int32) int32
//go:linkname Fn8857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn8857
func Fn8857(*base.Module, int32, int32, int32) int32
//go:linkname Fn8860 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn8860
func Fn8860(*base.Module, int32, int32, int32)
//go:linkname Fn8861 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn8861
func Fn8861(*base.Module, int32, int32, int64, int32, int32)
//go:linkname Fn8862 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn8862
func Fn8862(*base.Module, int32, int32, int32)
//go:linkname Fn8870 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn8870
func Fn8870(*base.Module, int32, int32, int32) int32
//go:linkname Fn8874 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn8874
func Fn8874(*base.Module, int32, int32, int32)
//go:linkname Fn8965 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn8965
func Fn8965(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9169 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9169
func Fn9169(*base.Module, int32)
//go:linkname Fn9173 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9173
func Fn9173(*base.Module, int32, int32) int32
//go:linkname Fn9177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9177
func Fn9177(*base.Module, int32, int32) int32
//go:linkname Fn9195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9195
func Fn9195(*base.Module, int32, int64, int32) int32
//go:linkname Fn9236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9236
func Fn9236(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9243 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9243
func Fn9243(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn9258
func Fn9258(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9291 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9291
func Fn9291(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9313 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9313
func Fn9313(*base.Module)
//go:linkname Fn9315 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9315
func Fn9315(*base.Module, int32)
//go:linkname Fn9331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9331
func Fn9331(*base.Module, int32) int32
//go:linkname Fn9332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9332
func Fn9332(*base.Module, int32, int32) int32
//go:linkname Fn9377 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9377
func Fn9377(*base.Module, int32, int32) int32
//go:linkname Fn9386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn9386
func Fn9386(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn9469
func Fn9469(*base.Module, int32) int32
//go:linkname Fn9470 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn9470
func Fn9470(*base.Module, int32)
//go:linkname Fn9475 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9475
func Fn9475(*base.Module, int32) int32
//go:linkname Fn9476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9476
func Fn9476(*base.Module)
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9489
func Fn9489(*base.Module, int32, int32, int32) int32
//go:linkname Fn9491 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9491
func Fn9491(*base.Module, int32, int32) int32
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9501
func Fn9501(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9529 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9529
func Fn9529(*base.Module, int32, int32, int32) int32
//go:linkname Fn9533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9533
func Fn9533(*base.Module, int32, int32) int32
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9534
func Fn9534(*base.Module, int32, int32) int32
//go:linkname Fn9536 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9536
func Fn9536(*base.Module, int32, int32) int32
//go:linkname Fn9538 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9538
func Fn9538(*base.Module, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
//go:linkname Fn9569 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9569
func Fn9569(*base.Module, int32) int32
//go:linkname Fn9572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn9572
func Fn9572(*base.Module, int32, int32, int32) int32
//go:linkname Fn9577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn9577
func Fn9577(*base.Module, int32) int32
//go:linkname Fn9581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9581
func Fn9581(*base.Module, int32)
