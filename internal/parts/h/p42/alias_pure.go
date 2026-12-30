//go:build !arm64 && !amd64

package p42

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
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn257 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn257
func Fn257(*base.Module, int32)
//go:linkname Fn258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn258
func Fn258(*base.Module, int32) int32
//go:linkname Fn281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn281
func Fn281(*base.Module, int32)
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn508 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn508
func Fn508(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn519
func Fn519(*base.Module, int32)
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn540
func Fn540(*base.Module, int32, int32, int32) int32
//go:linkname Fn575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn575
func Fn575(*base.Module, int32) int32
//go:linkname Fn581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn581
func Fn581(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn610 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn610
func Fn610(*base.Module, int32, int32) int32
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
//go:linkname Fn817 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn817
func Fn817(*base.Module, int32, int32) int32
//go:linkname Fn888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn888
func Fn888(*base.Module, int32) int32
//go:linkname Fn889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn889
func Fn889(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn890 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn890
func Fn890(*base.Module, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn922 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn922
func Fn922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1056
func Fn1056(*base.Module, int32) int32
//go:linkname Fn1183 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn1183
func Fn1183(*base.Module, int32, int32) int32
//go:linkname Fn1187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1187
func Fn1187(*base.Module, int32, int32)
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1425 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1425
func Fn1425(*base.Module, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1534
func Fn1534(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1564 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1564
func Fn1564(*base.Module, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1700
func Fn1700(*base.Module, int32, int32) int32
//go:linkname Fn1701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1701
func Fn1701(*base.Module, int32, int32) int32
//go:linkname Fn1707 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1707
func Fn1707(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1709
func Fn1709(*base.Module, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1791
func Fn1791(*base.Module, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1792
func Fn1792(*base.Module, int32) int32
//go:linkname Fn1802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn1802
func Fn1802(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1829
func Fn1829(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1840 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1840
func Fn1840(*base.Module, int32, int32) float64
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
//go:linkname Fn1960 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1960
func Fn1960(*base.Module, int32, int32, int32) int32
//go:linkname Fn1964 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1964
func Fn1964(*base.Module, int32, int32, int32) int32
//go:linkname Fn1970 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1970
func Fn1970(*base.Module, int32, int32, int32) int32
//go:linkname Fn1976 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1976
func Fn1976(*base.Module, int32)
//go:linkname Fn1979 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1979
func Fn1979(*base.Module, int32, int32, int32) int32
//go:linkname Fn1983 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn1983
func Fn1983(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1989 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1989
func Fn1989(*base.Module, int32, int32) int32
//go:linkname Fn1993 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn1993
func Fn1993(*base.Module, int32) int32
//go:linkname Fn2030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2030
func Fn2030(*base.Module, int32, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2056
func Fn2056(*base.Module, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn2162
func Fn2162(*base.Module, int32, int32) int32
//go:linkname Fn2172 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn2172
func Fn2172(*base.Module, int32, int32, int32) int32
//go:linkname Fn2236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2236
func Fn2236(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2277
func Fn2277(*base.Module, int32) int32
//go:linkname Fn2281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2281
func Fn2281(*base.Module, int32) int32
//go:linkname Fn2315 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn2315
func Fn2315(*base.Module, int32) int32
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
//go:linkname Fn2368 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn2368
func Fn2368(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2373
func Fn2373(*base.Module, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2388 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2388
func Fn2388(*base.Module, int32)
//go:linkname Fn2465 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2465
func Fn2465(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2466 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn2466
func Fn2466(*base.Module, int32, int32)
//go:linkname Fn2515 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn2515
func Fn2515(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2517 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn2517
func Fn2517(*base.Module, int32, int32, int32)
//go:linkname Fn2575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2575
func Fn2575(*base.Module, int32) int32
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
//go:linkname Fn2584 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2584
func Fn2584(*base.Module, int32) int32
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2681 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2681
func Fn2681(*base.Module, int32) int32
//go:linkname Fn2690 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2690
func Fn2690(*base.Module, int32, int32) int32
//go:linkname Fn2792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2792
func Fn2792(*base.Module, int32) int32
//go:linkname Fn2793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2793
func Fn2793(*base.Module, int32) int32
//go:linkname Fn2800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2800
func Fn2800(*base.Module, int32, int32) int32
//go:linkname Fn2836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2836
func Fn2836(*base.Module, int32) int32
//go:linkname Fn2854 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2854
func Fn2854(*base.Module, int32)
//go:linkname Fn2857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2857
func Fn2857(*base.Module, int32) int32
//go:linkname Fn2863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2863
func Fn2863(*base.Module, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2867 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn2867
func Fn2867(*base.Module, int32, int32) int32
//go:linkname Fn2882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2882
func Fn2882(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2917 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn2917
func Fn2917(*base.Module, int32, int32, int32) int32
//go:linkname Fn2924 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn2924
func Fn2924(*base.Module, int32, int32, int32)
//go:linkname Fn2928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2928
func Fn2928(*base.Module, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3247 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn3247
func Fn3247(*base.Module, int32, int32, int32) int32
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3254 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3254
func Fn3254(*base.Module, int32, int32) int32
//go:linkname Fn3257 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn3257
func Fn3257(*base.Module, int32, int32, int32) int32
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3265 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3265
func Fn3265(*base.Module, int32) int32
//go:linkname Fn3273 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3273
func Fn3273(*base.Module, int32) int32
//go:linkname Fn3293 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn3293
func Fn3293(*base.Module, int32) int32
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
//go:linkname Fn3339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3339
func Fn3339(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3340 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn3340
func Fn3340(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3341
func Fn3341(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn3342
func Fn3342(*base.Module, int32, int32, int32) int32
//go:linkname Fn3358 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3358
func Fn3358(*base.Module, int32) int32
//go:linkname Fn3371 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn3371
func Fn3371(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3394 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn3394
func Fn3394(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3402 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn3402
func Fn3402(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3406 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn3406
func Fn3406(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3426 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn3426
func Fn3426(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3427
func Fn3427(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3428
func Fn3428(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3429 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3429
func Fn3429(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3605 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn3605
func Fn3605(*base.Module, int32, int32) int32
//go:linkname Fn3606 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn3606
func Fn3606(*base.Module, int32) int32
//go:linkname Fn3643 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3643
func Fn3643(*base.Module, int32, int32) int32
//go:linkname Fn3699 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn3699
func Fn3699(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3794 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3794
func Fn3794(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4014 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn4014
func Fn4014(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4015 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p1.Fn4015
func Fn4015(*base.Module, int32, int32, int32) int32
//go:linkname Fn4081 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4081
func Fn4081(*base.Module) int32
//go:linkname Fn4108 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4108
func Fn4108(*base.Module, int32, int32, int32) int32
//go:linkname Fn4341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4341
func Fn4341(*base.Module, int32)
//go:linkname Fn4451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4451
func Fn4451(*base.Module, int32, int32)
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
//go:linkname Fn4497 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4497
func Fn4497(*base.Module, int32) int32
//go:linkname Fn4499 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4499
func Fn4499(*base.Module, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn4610 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn4610
func Fn4610(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn4724 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4724
func Fn4724(*base.Module, int32, int32) int32
//go:linkname Fn4761 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4761
func Fn4761(*base.Module, int32, int32, int32) int32
//go:linkname Fn4798 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4798
func Fn4798(*base.Module, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5082 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5082
func Fn5082(*base.Module, int32)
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
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p2.Fn5249
func Fn5249(*base.Module, int32, int32, int32)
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
//go:linkname Fn5357 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5357
func Fn5357(*base.Module, int32, int32) int32
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5362
func Fn5362(*base.Module) int32
//go:linkname Fn5377 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn5377
func Fn5377(*base.Module, int32, int32, int32) int32
//go:linkname Fn5378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn5378
func Fn5378(*base.Module, int32, int32)
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5698
func Fn5698(*base.Module) int32
//go:linkname Fn5711 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5711
func Fn5711(*base.Module) int32
//go:linkname Fn5712 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5712
func Fn5712(*base.Module, int32)
//go:linkname Fn5818 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5818
func Fn5818(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5820 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5820
func Fn5820(*base.Module) int32
//go:linkname Fn5844 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5844
func Fn5844(*base.Module, int32, int32, int32) int32
//go:linkname Fn5862 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5862
func Fn5862(*base.Module, int32) int32
//go:linkname Fn6311 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn6311
func Fn6311(*base.Module, int32, int32, int32) int32
//go:linkname Fn6926 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn6926
func Fn6926(*base.Module, int32, int32) int32
//go:linkname Fn6951 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn6951
func Fn6951(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn7433
func Fn7433(*base.Module, int32, int32) int32
//go:linkname Fn7545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn7545
func Fn7545(*base.Module) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn7583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn7583
func Fn7583(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn7614
func Fn7614(*base.Module, int32) int32
//go:linkname Fn7671 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn7671
func Fn7671(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7672 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn7672
func Fn7672(*base.Module, int32, int32, int32) int32
//go:linkname Fn7838 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn7838
func Fn7838(*base.Module, int32, int32, int32) int32
//go:linkname Fn7847 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn7847
func Fn7847(*base.Module, int32, int32) int32
//go:linkname Fn8033 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn8033
func Fn8033(*base.Module, int32) int64
//go:linkname Fn8063 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn8063
func Fn8063(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8271 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn8271
func Fn8271(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8354 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn8354
func Fn8354(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8357 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn8357
func Fn8357(*base.Module, int32) int32
//go:linkname Fn8697 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8697
func Fn8697(*base.Module) int64
//go:linkname Fn8761 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p6.Fn8761
func Fn8761(*base.Module, int32, int32)
//go:linkname Fn8821 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn8821
func Fn8821(*base.Module, int32, int32, int32) int32
//go:linkname Fn8834 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn8834
func Fn8834(*base.Module, int32, int32, int32) int32
//go:linkname Fn8841 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn8841
func Fn8841(*base.Module, int32, int64)
//go:linkname Fn8855 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn8855
func Fn8855(*base.Module, int32) int32
//go:linkname Fn8856 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn8856
func Fn8856(*base.Module, int32, int32, int32)
//go:linkname Fn8870 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn8870
func Fn8870(*base.Module, int32, int32, int32) int32
//go:linkname Fn8881 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn8881
func Fn8881(*base.Module, int32, int32) int32
//go:linkname Fn8931 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn8931
func Fn8931(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn9165
func Fn9165(*base.Module, int32, int32, int32) int32
//go:linkname Fn9169 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9169
func Fn9169(*base.Module, int32)
//go:linkname Fn9173 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9173
func Fn9173(*base.Module, int32, int32) int32
//go:linkname Fn9175 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9175
func Fn9175(*base.Module, int32, int32) int32
//go:linkname Fn9177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9177
func Fn9177(*base.Module, int32, int32) int32
//go:linkname Fn9186 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9186
func Fn9186(*base.Module, int32, int32, int32) int32
//go:linkname Fn9189 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9189
func Fn9189(*base.Module, int32, int32, int32) int32
//go:linkname Fn9195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9195
func Fn9195(*base.Module, int32, int64, int32) int32
//go:linkname Fn9197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9197
func Fn9197(*base.Module, int32) int32
//go:linkname Fn9212 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9212
func Fn9212(*base.Module, int32, int32) int32
//go:linkname Fn9233 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9233
func Fn9233(*base.Module)
//go:linkname Fn9291 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9291
func Fn9291(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9293 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9293
func Fn9293(*base.Module)
//go:linkname Fn9306 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9306
func Fn9306(*base.Module, int32) int32
//go:linkname Fn9313 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9313
func Fn9313(*base.Module)
//go:linkname Fn9322 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn9322
func Fn9322(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9390 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9390
func Fn9390(*base.Module, int32, int32) int32
//go:linkname Fn9435 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9435
func Fn9435(*base.Module, float64, int32) float64
//go:linkname Fn9437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9437
func Fn9437(*base.Module, float64, int32) float64
//go:linkname Fn9450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9450
func Fn9450(*base.Module, float64, int32) float64
//go:linkname Fn9469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn9469
func Fn9469(*base.Module, int32) int32
//go:linkname Fn9470 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn9470
func Fn9470(*base.Module, int32)
//go:linkname Fn9476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9476
func Fn9476(*base.Module)
//go:linkname Fn9489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9489
func Fn9489(*base.Module, int32, int32, int32) int32
//go:linkname Fn9493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9493
func Fn9493(*base.Module, int32, int32) int32
//go:linkname Fn9494 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9494
func Fn9494(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9523 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9523
func Fn9523(*base.Module, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
//go:linkname Fn9531 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9531
func Fn9531(*base.Module, int32, int32, int32) int32
//go:linkname Fn9532 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9532
func Fn9532(*base.Module, int32, int32) int32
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
//go:linkname Fn9552 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9552
func Fn9552(*base.Module, int32, int32) int32
//go:linkname Fn9565 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9565
func Fn9565(*base.Module, int32, int32, int32) int32
//go:linkname Fn9572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn9572
func Fn9572(*base.Module, int32, int32, int32) int32
//go:linkname Fn9578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn9578
func Fn9578(*base.Module, int32) int32
//go:linkname Fn9581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9581
func Fn9581(*base.Module, int32)
