//go:build !arm64 && !amd64

package p58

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
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn118 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn119 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn119
func Fn119(*base.Module, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn246 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn246
func Fn246(*base.Module, int32) int32
//go:linkname Fn257 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn257
func Fn257(*base.Module, int32)
//go:linkname Fn258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn258
func Fn258(*base.Module, int32) int32
//go:linkname Fn334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn334
func Fn334(*base.Module, int32) int32
//go:linkname Fn343 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn343
func Fn343(*base.Module, int32) int32
//go:linkname Fn344 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn344
func Fn344(*base.Module, int32) int32
//go:linkname Fn372 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn372
func Fn372(*base.Module, int32) int32
//go:linkname Fn382 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn382
func Fn382(*base.Module, int32) int32
//go:linkname Fn385 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn385
func Fn385(*base.Module, int32) int32
//go:linkname Fn390 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn390
func Fn390(*base.Module, int32) int32
//go:linkname Fn395 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn395
func Fn395(*base.Module, int32) int32
//go:linkname Fn441 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn441
func Fn441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn445 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn445
func Fn445(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn512
func Fn512(*base.Module, int32, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn514
func Fn514(*base.Module, int32, int32) int32
//go:linkname Fn519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn519
func Fn519(*base.Module, int32)
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn554 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn554
func Fn554(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn575
func Fn575(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn614
func Fn614(*base.Module, int32, int32, int32) int32
//go:linkname Fn667 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn667
func Fn667(*base.Module, int32, int32, int32)
//go:linkname Fn674 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn674
func Fn674(*base.Module, int32, int32) int32
//go:linkname Fn765 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn765
func Fn765(*base.Module, int32, int32, int32)
//go:linkname Fn770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn770
func Fn770(*base.Module, int32, int32) int32
//go:linkname Fn790 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn790
func Fn790(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn799
func Fn799(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn816
func Fn816(*base.Module, int32, int32) int32
//go:linkname Fn830 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn830
func Fn830(*base.Module, int32, int32, int32)
//go:linkname Fn888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn888
func Fn888(*base.Module, int32) int32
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
//go:linkname Fn915 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn915
func Fn915(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1056
func Fn1056(*base.Module, int32) int32
//go:linkname Fn1185 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1185
func Fn1185(*base.Module, int32, int32)
//go:linkname Fn1187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1187
func Fn1187(*base.Module, int32, int32)
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1387 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn1387
func Fn1387(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1423 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1423
func Fn1423(*base.Module, int32, int32, int32) int32
//go:linkname Fn1425 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1425
func Fn1425(*base.Module, int32) int32
//go:linkname Fn1432 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn1432
func Fn1432(*base.Module, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1462 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn1462
func Fn1462(*base.Module, float64, int32, int32) int32
//go:linkname Fn1510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1510
func Fn1510(*base.Module, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1701
func Fn1701(*base.Module, int32, int32) int32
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
//go:linkname Fn1791 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1791
func Fn1791(*base.Module, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1792
func Fn1792(*base.Module, int32) int32
//go:linkname Fn1793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn1793
func Fn1793(*base.Module, int32) int32
//go:linkname Fn1802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn1802
func Fn1802(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1812 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1812
func Fn1812(*base.Module, int32) int32
//go:linkname Fn1927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1927
func Fn1927(*base.Module) int32
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1930 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn1930
func Fn1930(*base.Module, int32, int32, int32) int32
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1938 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1938
func Fn1938(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1961 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1961
func Fn1961(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1962 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1962
func Fn1962(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1970 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1970
func Fn1970(*base.Module, int32, int32, int32) int32
//go:linkname Fn1976 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1976
func Fn1976(*base.Module, int32)
//go:linkname Fn1978 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1978
func Fn1978(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1983 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn1983
func Fn1983(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1995 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn1995
func Fn1995(*base.Module, int32) int32
//go:linkname Fn2003 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2003
func Fn2003(*base.Module, int32, int32) int32
//go:linkname Fn2030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2030
func Fn2030(*base.Module, int32, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2055 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2055
func Fn2055(*base.Module, int32) int32
//go:linkname Fn2135 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn2135
func Fn2135(*base.Module, int32, int32) int32
//go:linkname Fn2137 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2137
func Fn2137(*base.Module, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2277
func Fn2277(*base.Module, int32) int32
//go:linkname Fn2281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2281
func Fn2281(*base.Module, int32) int32
//go:linkname Fn2318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2318
func Fn2318(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2333
func Fn2333(*base.Module, int32) int32
//go:linkname Fn2339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn2339
func Fn2339(*base.Module, int32) int32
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
//go:linkname Fn2355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2355
func Fn2355(*base.Module, int32, int32, int32) int32
//go:linkname Fn2369 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2369
func Fn2369(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2373
func Fn2373(*base.Module, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2427
func Fn2427(*base.Module, int32, int32, int32)
//go:linkname Fn2463 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn2463
func Fn2463(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2525 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn2525
func Fn2525(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2526 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn2526
func Fn2526(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2575
func Fn2575(*base.Module, int32) int32
//go:linkname Fn2576 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2576
func Fn2576(*base.Module, int32, int32) int32
//go:linkname Fn2577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2577
func Fn2577(*base.Module, int32, int32) int32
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
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2592
func Fn2592(*base.Module, int32)
//go:linkname Fn2597 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn2597
func Fn2597(*base.Module, int32)
//go:linkname Fn2657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2657
func Fn2657(*base.Module, int32, int32, int32) int32
//go:linkname Fn2658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn2658
func Fn2658(*base.Module, int32, int32) int32
//go:linkname Fn2691 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2691
func Fn2691(*base.Module, int32, int32) int32
//go:linkname Fn2697 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn2697
func Fn2697(*base.Module, int32, int32) int32
//go:linkname Fn2705 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn2705
func Fn2705(*base.Module, int32, int32) int32
//go:linkname Fn2707 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn2707
func Fn2707(*base.Module, int32, int32) int32
//go:linkname Fn2792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2792
func Fn2792(*base.Module, int32) int32
//go:linkname Fn2836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2836
func Fn2836(*base.Module, int32) int32
//go:linkname Fn2851 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2851
func Fn2851(*base.Module, int32, int32) int32
//go:linkname Fn2857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2857
func Fn2857(*base.Module, int32) int32
//go:linkname Fn2863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2863
func Fn2863(*base.Module, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2871
func Fn2871(*base.Module, int32, int32, int32) int32
//go:linkname Fn2873 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2873
func Fn2873(*base.Module, int32, int32, int32) int32
//go:linkname Fn2882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2882
func Fn2882(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2899 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn2899
func Fn2899(*base.Module, int32, int32) int32
//go:linkname Fn2902 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2902
func Fn2902(*base.Module, int32) int32
//go:linkname Fn2928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2928
func Fn2928(*base.Module, int32) int32
//go:linkname Fn2989 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn2989
func Fn2989(*base.Module, int32, int32, int32) int32
//go:linkname Fn3230 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3230
func Fn3230(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3231 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn3231
func Fn3231(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3234 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3234
func Fn3234(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3238 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn3238
func Fn3238(*base.Module, int32, int32, int32) int32
//go:linkname Fn3241 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn3241
func Fn3241(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3254 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3254
func Fn3254(*base.Module, int32, int32) int32
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3290 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3290
func Fn3290(*base.Module) int32
//go:linkname Fn3295 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn3295
func Fn3295(*base.Module, int32) int32
//go:linkname Fn3296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn3296
func Fn3296(*base.Module, int32, int32) int32
//go:linkname Fn3297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3297
func Fn3297(*base.Module, int32, int32) int32
//go:linkname Fn3305 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn3305
func Fn3305(*base.Module, int32, int32) int32
//go:linkname Fn3308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3310
func Fn3310(*base.Module, int32) int32
//go:linkname Fn3316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn3316
func Fn3316(*base.Module, int32, int32, int32) int32
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3330 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3330
func Fn3330(*base.Module, int32, int32) int32
//go:linkname Fn3334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3334
func Fn3334(*base.Module, int32, int32) int32
//go:linkname Fn3339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3339
func Fn3339(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3371 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn3371
func Fn3371(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3376 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn3376
func Fn3376(*base.Module, int32, int32) int32
//go:linkname Fn3378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3378
func Fn3378(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3394 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn3394
func Fn3394(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3439 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn3439
func Fn3439(*base.Module, int32, int32) int32
//go:linkname Fn3446 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn3446
func Fn3446(*base.Module, int32, int32, int32) int32
//go:linkname Fn3456 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn3456
func Fn3456(*base.Module, int32, int32, int32) int32
//go:linkname Fn3457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3457
func Fn3457(*base.Module, int32) int32
//go:linkname Fn3509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn3509
func Fn3509(*base.Module, int32, int32, int32)
//go:linkname Fn3514 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn3514
func Fn3514(*base.Module, int32, int32, int32)
//go:linkname Fn3519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn3519
func Fn3519(*base.Module, int32, int32, int32)
//go:linkname Fn3533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn3533
func Fn3533(*base.Module, int32, int32) int32
//go:linkname Fn3649 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3649
func Fn3649(*base.Module, int32)
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn3703
func Fn3703(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3783 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3783
func Fn3783(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3784
func Fn3784(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3915 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn3915
func Fn3915(*base.Module, int32, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4105
func Fn4105(*base.Module, int32) int32
//go:linkname Fn4350 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4350
func Fn4350(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4494 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4494
func Fn4494(*base.Module, int32, int32) int32
//go:linkname Fn4495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4495
func Fn4495(*base.Module, int32, int32, int32) int32
//go:linkname Fn4497 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4497
func Fn4497(*base.Module, int32) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4520 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4520
func Fn4520(*base.Module, int32, int32, int32) int32
//go:linkname Fn4522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4522
func Fn4522(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4565 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4565
func Fn4565(*base.Module, int32, int32) int32
//go:linkname Fn4583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4583
func Fn4583(*base.Module, int32)
//go:linkname Fn4585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4585
func Fn4585(*base.Module, int32) int32
//go:linkname Fn4587 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4587
func Fn4587(*base.Module, int32)
//go:linkname Fn4588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4588
func Fn4588(*base.Module, int32) int32
//go:linkname Fn4589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4589
func Fn4589(*base.Module, int32, int32) int32
//go:linkname Fn4600 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn4600
func Fn4600(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4610 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn4610
func Fn4610(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4614
func Fn4614(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4657
func Fn4657(*base.Module) int32
//go:linkname Fn4658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4658
func Fn4658(*base.Module, int32)
//go:linkname Fn4664 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn4664
func Fn4664(*base.Module, int32, int32) int32
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4669
func Fn4669(*base.Module, int32) int32
//go:linkname Fn4730 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4730
func Fn4730(*base.Module, int32)
//go:linkname Fn4741 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4741
func Fn4741(*base.Module, int32) int32
//go:linkname Fn4747 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4747
func Fn4747(*base.Module, int32, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn4802
func Fn4802(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn4871
func Fn4871(*base.Module, int32, int32, int32) int32
//go:linkname Fn4941 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn4941
func Fn4941(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4953 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn4953
func Fn4953(*base.Module, int32, int32, int32) int32
//go:linkname Fn4954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4954
func Fn4954(*base.Module, int32, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5082 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5082
func Fn5082(*base.Module, int32)
//go:linkname Fn5083 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5083
func Fn5083(*base.Module, int32)
//go:linkname Fn5086 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn5086
func Fn5086(*base.Module, int32, int32)
//go:linkname Fn5097 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5097
func Fn5097(*base.Module, int32) int32
//go:linkname Fn5126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5126
func Fn5126(*base.Module, int32, int32) int32
//go:linkname Fn5127 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn5127
func Fn5127(*base.Module, int32, int32) int32
//go:linkname Fn5128 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5128
func Fn5128(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5133 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn5133
func Fn5133(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5134 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5134
func Fn5134(*base.Module, int32, int32, int32) int32
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5188 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5188
func Fn5188(*base.Module, int32, int32)
//go:linkname Fn5195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn5195
func Fn5195(*base.Module) int32
//go:linkname Fn5196 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5196
func Fn5196(*base.Module, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5217 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn5217
func Fn5217(*base.Module, int32, int32, int32)
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p2.Fn5249
func Fn5249(*base.Module, int32, int32, int32)
//go:linkname Fn5269 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5269
func Fn5269(*base.Module, int32, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5310
func Fn5310(*base.Module, int32) int32
//go:linkname Fn5327 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5327
func Fn5327(*base.Module, int32)
//go:linkname Fn5328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5328
func Fn5328(*base.Module, int32)
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn5336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5336
func Fn5336(*base.Module) int32
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5362
func Fn5362(*base.Module) int32
//go:linkname Fn5375 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5375
func Fn5375(*base.Module, int32, int32, int32) int32
//go:linkname Fn5378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn5378
func Fn5378(*base.Module, int32, int32)
//go:linkname Fn5381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn5381
func Fn5381(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5397 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn5397
func Fn5397(*base.Module, int32, int32) int32
//go:linkname Fn5436 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5436
func Fn5436(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5580
func Fn5580(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5583
func Fn5583(*base.Module, int32, int32, int32) int32
//go:linkname Fn5698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5698
func Fn5698(*base.Module) int32
//go:linkname Fn5711 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5711
func Fn5711(*base.Module) int32
//go:linkname Fn5766 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn5766
func Fn5766(*base.Module, int32, int32, int32) int32
//go:linkname Fn5768 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn5768
func Fn5768(*base.Module)
//go:linkname Fn5818 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5818
func Fn5818(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5820 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5820
func Fn5820(*base.Module) int32
//go:linkname Fn5870 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5870
func Fn5870(*base.Module, int32, int32, int32) int32
//go:linkname Fn6177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn6177
func Fn6177(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn6522
func Fn6522(*base.Module, int32, int32, int32) int32
//go:linkname Fn6526 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn6526
func Fn6526(*base.Module, int32, int32, int32) int32
//go:linkname Fn7314 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn7314
func Fn7314(*base.Module, int32, int32, int32) int32
//go:linkname Fn7522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn7522
func Fn7522(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn7530
func Fn7530(*base.Module, int32, int32, int32) int32
//go:linkname Fn7545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn7545
func Fn7545(*base.Module) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn7591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7591
func Fn7591(*base.Module, int32, int32, int32) int32
//go:linkname Fn7739 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn7739
func Fn7739(*base.Module, int32) int32
//go:linkname Fn7847 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn7847
func Fn7847(*base.Module, int32, int32) int32
//go:linkname Fn8029 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn8029
func Fn8029(*base.Module, int32, int32, int32) int32
//go:linkname Fn8271 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn8271
func Fn8271(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8695 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn8695
func Fn8695(*base.Module) int32
//go:linkname Fn8804 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn8804
func Fn8804(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9000 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9000
func Fn9000(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn9165
func Fn9165(*base.Module, int32, int32, int32) int32
//go:linkname Fn9169 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9169
func Fn9169(*base.Module, int32)
//go:linkname Fn9191 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9191
func Fn9191(*base.Module, int32) int32
//go:linkname Fn9195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9195
func Fn9195(*base.Module, int32, int64, int32) int32
//go:linkname Fn9199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9199
func Fn9199(*base.Module, int32, int32) int32
//go:linkname Fn9208 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9208
func Fn9208(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9209 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9209
func Fn9209(*base.Module, int32, int32, int32, int64, int32) int32
//go:linkname Fn9213 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9213
func Fn9213(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9214 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9214
func Fn9214(*base.Module, int32, int32) int32
//go:linkname Fn9215 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9215
func Fn9215(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9216
func Fn9216(*base.Module, int32, int32, int32, int64, int64, int32) int32
//go:linkname Fn9218 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9218
func Fn9218(*base.Module, int32, int32, int32, int32, int64, int64, int32, int32) int32
//go:linkname Fn9219 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9219
func Fn9219(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9220 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9220
func Fn9220(*base.Module, int32, int32) int32
//go:linkname Fn9221 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9221
func Fn9221(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9222 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9222
func Fn9222(*base.Module, int32, int32, int32) int32
//go:linkname Fn9223 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9223
func Fn9223(*base.Module, int32, int32) int32
//go:linkname Fn9228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9228
func Fn9228(*base.Module, int32, int32, int32) int32
//go:linkname Fn9233 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9233
func Fn9233(*base.Module)
//go:linkname Fn9234 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9234
func Fn9234(*base.Module, int32, int32, int32) int32
//go:linkname Fn9261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9261
func Fn9261(*base.Module)
//go:linkname Fn9262 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9262
func Fn9262(*base.Module)
//go:linkname Fn9296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn9296
func Fn9296(*base.Module, int32, int32, int32) int32
//go:linkname Fn9313 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9313
func Fn9313(*base.Module)
//go:linkname Fn9332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9332
func Fn9332(*base.Module, int32, int32) int32
//go:linkname Fn9334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9334
func Fn9334(*base.Module, int32) int32
//go:linkname Fn9339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9339
func Fn9339(*base.Module, int32) int32
//go:linkname Fn9345 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9345
func Fn9345(*base.Module, int32, int32, int32)
//go:linkname Fn9363 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9363
func Fn9363(*base.Module, int32) int32
//go:linkname Fn9366 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9366
func Fn9366(*base.Module, int32) int32
//go:linkname Fn9397 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9397
func Fn9397(*base.Module, int32) int32
//go:linkname Fn9398 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9398
func Fn9398(*base.Module, int32, int32) int32
//go:linkname Fn9415 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9415
func Fn9415(*base.Module, float64, float64) float64
//go:linkname Fn9417 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn9417
func Fn9417(*base.Module, float64, int32) int32
//go:linkname Fn9426 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9426
func Fn9426(*base.Module, int32) float64
//go:linkname Fn9427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9427
func Fn9427(*base.Module, int32) float64
//go:linkname Fn9428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9428
func Fn9428(*base.Module, float64) float64
//go:linkname Fn9440 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn9440
func Fn9440(*base.Module, float64) float64
//go:linkname Fn9442 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9442
func Fn9442(*base.Module, float64) float64
//go:linkname Fn9462 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9462
func Fn9462(*base.Module, int32, int32) int32
//go:linkname Fn9469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn9469
func Fn9469(*base.Module, int32) int32
//go:linkname Fn9470 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn9470
func Fn9470(*base.Module, int32)
//go:linkname Fn9472 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9472
func Fn9472(*base.Module, int32) int32
//go:linkname Fn9475 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9475
func Fn9475(*base.Module, int32) int32
//go:linkname Fn9476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9476
func Fn9476(*base.Module)
//go:linkname Fn9477 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9477
func Fn9477(*base.Module, int32) int32
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9483 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9483
func Fn9483(*base.Module, int32, int32) int32
//go:linkname Fn9489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9489
func Fn9489(*base.Module, int32, int32, int32) int32
//go:linkname Fn9500 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn9500
func Fn9500(*base.Module, int32, int32, int32) int32
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9501
func Fn9501(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn9542 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9542
func Fn9542(*base.Module, int32, int32, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
//go:linkname Fn9550 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9550
func Fn9550(*base.Module, int32, int32) int32
//go:linkname Fn9551 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn9551
func Fn9551(*base.Module, int32, int32) int32
//go:linkname Fn9565 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9565
func Fn9565(*base.Module, int32, int32, int32) int32
//go:linkname Fn9572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn9572
func Fn9572(*base.Module, int32, int32, int32) int32
//go:linkname Fn9577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn9577
func Fn9577(*base.Module, int32) int32
//go:linkname Fn9578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn9578
func Fn9578(*base.Module, int32) int32
//go:linkname Fn9580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9580
func Fn9580(*base.Module, int32)
//go:linkname Fn9581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9581
func Fn9581(*base.Module, int32)
//go:linkname Fn9583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn9583
func Fn9583(*base.Module, int32, int32) int32
//go:linkname Fn9587 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn9587
func Fn9587(*base.Module, int32, int64, int64, int64, int64, int32)
//go:linkname Fn9590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn9590
func Fn9590(*base.Module, int32, int64, int64, int64, int64, int32)
