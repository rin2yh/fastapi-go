//go:build !arm64 && !amd64

package p38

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
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn117 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn117
func Fn117(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn118 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn142 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn145 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn145
func Fn145(*base.Module, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn191 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn191
func Fn191(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn228
func Fn228(*base.Module, int32) int32
//go:linkname Fn284 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn284
func Fn284(*base.Module, int32) int32
//go:linkname Fn286 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn286
func Fn286(*base.Module, int32) int32
//go:linkname Fn348 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn348
func Fn348(*base.Module, int32) int32
//go:linkname Fn372 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn372
func Fn372(*base.Module, int32) int32
//go:linkname Fn374 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn374
func Fn374(*base.Module, int32) int32
//go:linkname Fn395 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn395
func Fn395(*base.Module, int32) int32
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn507
func Fn507(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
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
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn590
func Fn590(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn613 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn613
func Fn613(*base.Module, int32, int32) int32
//go:linkname Fn770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn770
func Fn770(*base.Module, int32, int32) int32
//go:linkname Fn774 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn774
func Fn774(*base.Module, int32, int32) int32
//go:linkname Fn776 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn776
func Fn776(*base.Module, int32, int32) int32
//go:linkname Fn889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn889
func Fn889(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn899 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn899
func Fn899(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn900
func Fn900(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn928
func Fn928(*base.Module, int32, int32) int32
//go:linkname Fn1053 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn1053
func Fn1053(*base.Module, int32) int32
//go:linkname Fn1185 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1185
func Fn1185(*base.Module, int32, int32)
//go:linkname Fn1187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1187
func Fn1187(*base.Module, int32, int32)
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1445 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn1445
func Fn1445(*base.Module, float64) int32
//go:linkname Fn1504 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1504
func Fn1504(*base.Module, int32) int32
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
//go:linkname Fn1703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn1703
func Fn1703(*base.Module, int32, int32, int32) int32
//go:linkname Fn1707 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1707
func Fn1707(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1709
func Fn1709(*base.Module, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1781
func Fn1781(*base.Module, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1790 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1790
func Fn1790(*base.Module, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1792
func Fn1792(*base.Module, int32) int32
//go:linkname Fn1802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn1802
func Fn1802(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1803 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn1803
func Fn1803(*base.Module, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1831 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn1831
func Fn1831(*base.Module, int32, int32, int32) int32
//go:linkname Fn1840 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1840
func Fn1840(*base.Module, int32, int32) float64
//go:linkname Fn1854 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1854
func Fn1854(*base.Module, int32, int32) int32
//go:linkname Fn1927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1927
func Fn1927(*base.Module) int32
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1939 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1939
func Fn1939(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1942 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn1942
func Fn1942(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1946
func Fn1946(*base.Module, int32, int32, int32) int32
//go:linkname Fn1956 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1956
func Fn1956(*base.Module, int32, int32) int32
//go:linkname Fn1960 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1960
func Fn1960(*base.Module, int32, int32, int32) int32
//go:linkname Fn1983 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn1983
func Fn1983(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1988 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn1988
func Fn1988(*base.Module, int32, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2318
func Fn2318(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2328
func Fn2328(*base.Module, int32) int32
//go:linkname Fn2337 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2337
func Fn2337(*base.Module, int32) int32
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
//go:linkname Fn2496 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2496
func Fn2496(*base.Module, int32)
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
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2657
func Fn2657(*base.Module, int32, int32, int32) int32
//go:linkname Fn2658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn2658
func Fn2658(*base.Module, int32, int32) int32
//go:linkname Fn2691 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2691
func Fn2691(*base.Module, int32, int32) int32
//go:linkname Fn2697 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn2697
func Fn2697(*base.Module, int32, int32) int32
//go:linkname Fn2718 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2718
func Fn2718(*base.Module, int32, int32) int32
//go:linkname Fn2770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn2770
func Fn2770(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2800
func Fn2800(*base.Module, int32, int32) int32
//go:linkname Fn2836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2836
func Fn2836(*base.Module, int32) int32
//go:linkname Fn2863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2863
func Fn2863(*base.Module, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2867 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn2867
func Fn2867(*base.Module, int32, int32) int32
//go:linkname Fn2868 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn2868
func Fn2868(*base.Module, int32, int32, int32) int32
//go:linkname Fn2882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2882
func Fn2882(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2967 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2967
func Fn2967(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3305 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn3305
func Fn3305(*base.Module, int32, int32) int32
//go:linkname Fn3308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3310
func Fn3310(*base.Module, int32) int32
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3330 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3330
func Fn3330(*base.Module, int32, int32) int32
//go:linkname Fn3339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3339
func Fn3339(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3358 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3358
func Fn3358(*base.Module, int32) int32
//go:linkname Fn3359 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3359
func Fn3359(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3360 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn3360
func Fn3360(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3371 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn3371
func Fn3371(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3423 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn3423
func Fn3423(*base.Module, int32) int32
//go:linkname Fn3444 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn3444
func Fn3444(*base.Module, int32, int32) int32
//go:linkname Fn3451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn3451
func Fn3451(*base.Module, int32, int32)
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3702 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3702
func Fn3702(*base.Module, int32, int32, int32) int32
//go:linkname Fn3704 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn3704
func Fn3704(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3827 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn3827
func Fn3827(*base.Module, int32, int32, int32) int32
//go:linkname Fn3895 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn3895
func Fn3895(*base.Module, int32) int32
//go:linkname Fn3896 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn3896
func Fn3896(*base.Module, int32, int32) int32
//go:linkname Fn3912 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3912
func Fn3912(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4095 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4095
func Fn4095(*base.Module, int32, int32) int32
//go:linkname Fn4148 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4148
func Fn4148(*base.Module, int32, int32) int32
//go:linkname Fn4149 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4149
func Fn4149(*base.Module, int32, int32) int32
//go:linkname Fn4176 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4176
func Fn4176(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4182 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4182
func Fn4182(*base.Module, int32, int32) int32
//go:linkname Fn4190 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn4190
func Fn4190(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4235
func Fn4235(*base.Module, int32, int32) int32
//go:linkname Fn4239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn4239
func Fn4239(*base.Module, int32)
//go:linkname Fn4261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4261
func Fn4261(*base.Module, int32) int32
//go:linkname Fn4274 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn4274
func Fn4274(*base.Module, int32, int32) int32
//go:linkname Fn4279 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4279
func Fn4279(*base.Module, int32)
//go:linkname Fn4397 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4397
func Fn4397(*base.Module, int32) int32
//go:linkname Fn4403 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn4403
func Fn4403(*base.Module, int32) int32
//go:linkname Fn4451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4451
func Fn4451(*base.Module, int32, int32)
//go:linkname Fn4452 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4452
func Fn4452(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn4473 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4473
func Fn4473(*base.Module, int32, int32) int32
//go:linkname Fn4475 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4475
func Fn4475(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn4495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4495
func Fn4495(*base.Module, int32, int32, int32) int32
//go:linkname Fn4499 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4499
func Fn4499(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4501
func Fn4501(*base.Module, int32, int32, int32) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4552 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4552
func Fn4552(*base.Module, int32) int32
//go:linkname Fn4559 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn4559
func Fn4559(*base.Module, int32, int32, int32) int32
//go:linkname Fn4583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4583
func Fn4583(*base.Module, int32)
//go:linkname Fn4585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4585
func Fn4585(*base.Module, int32) int32
//go:linkname Fn4586 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4586
func Fn4586(*base.Module, int32)
//go:linkname Fn4588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4588
func Fn4588(*base.Module, int32) int32
//go:linkname Fn4589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4589
func Fn4589(*base.Module, int32, int32) int32
//go:linkname Fn4590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4590
func Fn4590(*base.Module, int32, int32) int32
//go:linkname Fn4600 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn4600
func Fn4600(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4651 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn4651
func Fn4651(*base.Module, int32, int32, int32)
//go:linkname Fn4671 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn4671
func Fn4671(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4679 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4679
func Fn4679(*base.Module) int32
//go:linkname Fn4681 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn4681
func Fn4681(*base.Module, int32, int32, int32) int32
//go:linkname Fn4787 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4787
func Fn4787(*base.Module, int32, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4878 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn4878
func Fn4878(*base.Module, int32)
//go:linkname Fn4952 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn4952
func Fn4952(*base.Module, int32, int32) int32
//go:linkname Fn5004 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn5004
func Fn5004(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5008 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5008
func Fn5008(*base.Module, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5066 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5066
func Fn5066(*base.Module, int32, int32, int32) int32
//go:linkname Fn5098 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5098
func Fn5098(*base.Module, int32, int32) int32
//go:linkname Fn5126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5126
func Fn5126(*base.Module, int32, int32) int32
//go:linkname Fn5127 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn5127
func Fn5127(*base.Module, int32, int32) int32
//go:linkname Fn5128 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5128
func Fn5128(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5148 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5148
func Fn5148(*base.Module, int32, int32, int32) int32
//go:linkname Fn5149 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn5149
func Fn5149(*base.Module, int32, int32, int32) int32
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5158 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn5158
func Fn5158(*base.Module, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5247 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn5247
func Fn5247(*base.Module, int32, int32)
//go:linkname Fn5249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p2.Fn5249
func Fn5249(*base.Module, int32, int32, int32)
//go:linkname Fn5273 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn5273
func Fn5273(*base.Module, int32, int32, int64, int32)
//go:linkname Fn5277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5277
func Fn5277(*base.Module, int32)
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
//go:linkname Fn5319 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5319
func Fn5319(*base.Module) int32
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn5336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5336
func Fn5336(*base.Module) int32
//go:linkname Fn5356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5356
func Fn5356(*base.Module) int32
//go:linkname Fn5378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn5378
func Fn5378(*base.Module, int32, int32)
//go:linkname Fn5392 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn5392
func Fn5392(*base.Module, int32) int32
//go:linkname Fn5524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn5524
func Fn5524(*base.Module, int32, int32, int32) int32
//go:linkname Fn5525 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5525
func Fn5525(*base.Module, int32)
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn5692
func Fn5692(*base.Module, int32, int32, int32) int32
//go:linkname Fn5697 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn5697
func Fn5697(*base.Module) int64
//go:linkname Fn5741 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn5741
func Fn5741(*base.Module, int32, int32, int32)
//go:linkname Fn5742 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn5742
func Fn5742(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5793
func Fn5793(*base.Module, int32, int32, int32) float64
//go:linkname Fn5794 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn5794
func Fn5794(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5844 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5844
func Fn5844(*base.Module, int32, int32, int32) int32
//go:linkname Fn6110 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn6110
func Fn6110(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn6113 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn6113
func Fn6113(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7312 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn7312
func Fn7312(*base.Module, int32, int32, int32) int32
//go:linkname Fn7433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn7433
func Fn7433(*base.Module, int32, int32) int32
//go:linkname Fn7606 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7606
func Fn7606(*base.Module, int32, int32) int32
//go:linkname Fn7609 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn7609
func Fn7609(*base.Module, int32) int32
//go:linkname Fn8271 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn8271
func Fn8271(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn8355
func Fn8355(*base.Module, int32)
//go:linkname Fn8418 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn8418
func Fn8418(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8688 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn8688
func Fn8688(*base.Module, int32) int32
//go:linkname Fn8706 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn8706
func Fn8706(*base.Module, int32) int32
//go:linkname Fn8708 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn8708
func Fn8708(*base.Module, int32) int32
//go:linkname Fn8797 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn8797
func Fn8797(*base.Module, int32, int32)
//go:linkname Fn8798 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn8798
func Fn8798(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8811 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn8811
func Fn8811(*base.Module, int32, int32, int32)
//go:linkname Fn8812 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn8812
func Fn8812(*base.Module, int32, int32, int32)
//go:linkname Fn8857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn8857
func Fn8857(*base.Module, int32, int32, int32) int32
//go:linkname Fn8953 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p8.Fn8953
func Fn8953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8973 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn8973
func Fn8973(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8989 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn8989
func Fn8989(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9189 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9189
func Fn9189(*base.Module, int32, int32, int32) int32
//go:linkname Fn9209 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9209
func Fn9209(*base.Module, int32, int32, int32, int64, int32) int32
//go:linkname Fn9233 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9233
func Fn9233(*base.Module)
//go:linkname Fn9236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9236
func Fn9236(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9241 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9241
func Fn9241(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn9258
func Fn9258(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9276 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9276
func Fn9276(*base.Module, int32, int32, int32) int32
//go:linkname Fn9288 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9288
func Fn9288(*base.Module, int32, int32, int32) int32
//go:linkname Fn9315 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9315
func Fn9315(*base.Module, int32)
//go:linkname Fn9419 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn9419
func Fn9419(*base.Module, float64) float64
//go:linkname Fn9426 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9426
func Fn9426(*base.Module, int32) float64
//go:linkname Fn9427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9427
func Fn9427(*base.Module, int32) float64
//go:linkname Fn9429 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9429
func Fn9429(*base.Module, float64, int64, int64) float64
//go:linkname Fn9435 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9435
func Fn9435(*base.Module, float64, int32) float64
//go:linkname Fn9437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9437
func Fn9437(*base.Module, float64, int32) float64
//go:linkname Fn9446 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn9446
func Fn9446(*base.Module, float64, float64) float64
//go:linkname Fn9449 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9449
func Fn9449(*base.Module, float64) float64
//go:linkname Fn9451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9451
func Fn9451(*base.Module, float64) float64
//go:linkname Fn9475 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9475
func Fn9475(*base.Module, int32) int32
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9489
func Fn9489(*base.Module, int32, int32, int32) int32
//go:linkname Fn9492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9492
func Fn9492(*base.Module, int32, int32) int32
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9501
func Fn9501(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
//go:linkname Fn9533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9533
func Fn9533(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
//go:linkname Fn9572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn9572
func Fn9572(*base.Module, int32, int32, int32) int32
//go:linkname Fn9583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn9583
func Fn9583(*base.Module, int32, int32) int32
