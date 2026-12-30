//go:build !arm64 && !amd64

package p50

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
//go:linkname Fn69 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn69
func Fn69(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn83 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn83
func Fn83(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn110 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn118 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn140 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn140
func Fn140(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn142 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn145 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn145
func Fn145(*base.Module, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn303 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn303
func Fn303(*base.Module, int32) int32
//go:linkname Fn307 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn307
func Fn307(*base.Module, int32) int32
//go:linkname Fn366 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn366
func Fn366(*base.Module, int32) int32
//go:linkname Fn426 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn460 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn460
func Fn460(*base.Module) int32
//go:linkname Fn461 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn461
func Fn461(*base.Module, int32)
//go:linkname Fn477 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn477
func Fn477(*base.Module, int32, int32, int32) int32
//go:linkname Fn490 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn490
func Fn490(*base.Module, int32)
//go:linkname Fn492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn492
func Fn492(*base.Module, int32, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn507
func Fn507(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn514
func Fn514(*base.Module, int32, int32) int32
//go:linkname Fn519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn519
func Fn519(*base.Module, int32)
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn540
func Fn540(*base.Module, int32, int32, int32) int32
//go:linkname Fn578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn578
func Fn578(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn619 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn619
func Fn619(*base.Module, int32, int32) int32
//go:linkname Fn770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn770
func Fn770(*base.Module, int32, int32) int32
//go:linkname Fn776 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn776
func Fn776(*base.Module, int32, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn889
func Fn889(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn891 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn891
func Fn891(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn899 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn899
func Fn899(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn900
func Fn900(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn901 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn901
func Fn901(*base.Module, int32, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1181 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1181
func Fn1181(*base.Module, int32) int32
//go:linkname Fn1182 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1182
func Fn1182(*base.Module, int32, int32) int32
//go:linkname Fn1185 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1185
func Fn1185(*base.Module, int32, int32)
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1353 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1353
func Fn1353(*base.Module, int32, int32) int32
//go:linkname Fn1434 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1434
func Fn1434(*base.Module, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1504 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1504
func Fn1504(*base.Module, int32) int32
//go:linkname Fn1533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn1533
func Fn1533(*base.Module, int32, int32, int32) int32
//go:linkname Fn1534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1534
func Fn1534(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1678 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn1678
func Fn1678(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn1710 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn1710
func Fn1710(*base.Module, int32, int32) int32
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
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1809 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1809
func Fn1809(*base.Module, int32) int32
//go:linkname Fn1812 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1812
func Fn1812(*base.Module, int32) int32
//go:linkname Fn1831 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn1831
func Fn1831(*base.Module, int32, int32, int32) int32
//go:linkname Fn1927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1927
func Fn1927(*base.Module) int32
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1938 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1938
func Fn1938(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1942 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn1942
func Fn1942(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1945 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1945
func Fn1945(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1946
func Fn1946(*base.Module, int32, int32, int32) int32
//go:linkname Fn1954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1954
func Fn1954(*base.Module, int32, int32, int32) int32
//go:linkname Fn1956 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1956
func Fn1956(*base.Module, int32, int32) int32
//go:linkname Fn1960 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1960
func Fn1960(*base.Module, int32, int32, int32) int32
//go:linkname Fn1962 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1962
func Fn1962(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1964 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1964
func Fn1964(*base.Module, int32, int32, int32) int32
//go:linkname Fn1970 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1970
func Fn1970(*base.Module, int32, int32, int32) int32
//go:linkname Fn1979 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1979
func Fn1979(*base.Module, int32, int32, int32) int32
//go:linkname Fn1988 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn1988
func Fn1988(*base.Module, int32, int32, int32) int32
//go:linkname Fn2030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2030
func Fn2030(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2058 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2058
func Fn2058(*base.Module, int32, int32, int32) int32
//go:linkname Fn2060 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn2060
func Fn2060(*base.Module, int32, int32) int32
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn2171
func Fn2171(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2236
func Fn2236(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2318
func Fn2318(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2320 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2320
func Fn2320(*base.Module, int32)
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2328
func Fn2328(*base.Module, int32) int32
//go:linkname Fn2331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2331
func Fn2331(*base.Module, int32) int32
//go:linkname Fn2332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn2332
func Fn2332(*base.Module, int32, int32, int32) int32
//go:linkname Fn2333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2333
func Fn2333(*base.Module, int32) int32
//go:linkname Fn2334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2334
func Fn2334(*base.Module, int32) int32
//go:linkname Fn2339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn2339
func Fn2339(*base.Module, int32) int32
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
//go:linkname Fn2575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2575
func Fn2575(*base.Module, int32) int32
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
//go:linkname Fn2681 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2681
func Fn2681(*base.Module, int32) int32
//go:linkname Fn2690 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2690
func Fn2690(*base.Module, int32, int32) int32
//go:linkname Fn2691 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2691
func Fn2691(*base.Module, int32, int32) int32
//go:linkname Fn2792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2792
func Fn2792(*base.Module, int32) int32
//go:linkname Fn2836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2836
func Fn2836(*base.Module, int32) int32
//go:linkname Fn2857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2857
func Fn2857(*base.Module, int32) int32
//go:linkname Fn2863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2863
func Fn2863(*base.Module, int32, int32) int32
//go:linkname Fn2865 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2865
func Fn2865(*base.Module, int32, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2873 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2873
func Fn2873(*base.Module, int32, int32, int32) int32
//go:linkname Fn2874 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2874
func Fn2874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2882
func Fn2882(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2928
func Fn2928(*base.Module, int32) int32
//go:linkname Fn3231 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn3231
func Fn3231(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3238 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn3238
func Fn3238(*base.Module, int32, int32, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3247 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn3247
func Fn3247(*base.Module, int32, int32, int32) int32
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3267 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3267
func Fn3267(*base.Module, int32) int32
//go:linkname Fn3273 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3273
func Fn3273(*base.Module, int32) int32
//go:linkname Fn3297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3297
func Fn3297(*base.Module, int32, int32) int32
//go:linkname Fn3299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3299
func Fn3299(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn3308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3310
func Fn3310(*base.Module, int32) int32
//go:linkname Fn3316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn3316
func Fn3316(*base.Module, int32, int32, int32) int32
//go:linkname Fn3317 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3317
func Fn3317(*base.Module, int32, int32) int32
//go:linkname Fn3318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn3318
func Fn3318(*base.Module, int32, int32) int32
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn3356
func Fn3356(*base.Module, int32, int32, int32) int32
//go:linkname Fn3363 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn3363
func Fn3363(*base.Module, int32, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3390 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn3390
func Fn3390(*base.Module, int32, int32) int32
//go:linkname Fn3394 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn3394
func Fn3394(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3405 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3405
func Fn3405(*base.Module, int32) int32
//go:linkname Fn3408 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn3408
func Fn3408(*base.Module, int32) int32
//go:linkname Fn3457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3457
func Fn3457(*base.Module, int32) int32
//go:linkname Fn3605 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn3605
func Fn3605(*base.Module, int32, int32) int32
//go:linkname Fn3606 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn3606
func Fn3606(*base.Module, int32) int32
//go:linkname Fn3633 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3633
func Fn3633(*base.Module, int32, int32, int32) int32
//go:linkname Fn3649 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3649
func Fn3649(*base.Module, int32)
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3713 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn3713
func Fn3713(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3715 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn3715
func Fn3715(*base.Module, int32, int32, int32) int32
//go:linkname Fn3727 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3727
func Fn3727(*base.Module, int32, int32) int32
//go:linkname Fn3789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3789
func Fn3789(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3802
func Fn3802(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3825 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p11.Fn3825
func Fn3825(*base.Module, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4010 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4010
func Fn4010(*base.Module, int32, int32) int32
//go:linkname Fn4013 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4013
func Fn4013(*base.Module, int32, int32, int32) int32
//go:linkname Fn4048 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn4048
func Fn4048(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4105
func Fn4105(*base.Module, int32) int32
//go:linkname Fn4148 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4148
func Fn4148(*base.Module, int32, int32) int32
//go:linkname Fn4234 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4234
func Fn4234(*base.Module, int32, int32) int32
//go:linkname Fn4236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4236
func Fn4236(*base.Module, int32, int32, int32) int32
//go:linkname Fn4359 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn4359
func Fn4359(*base.Module, int32, int32) int32
//go:linkname Fn4364 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4364
func Fn4364(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4430 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn4430
func Fn4430(*base.Module, int32)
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
//go:linkname Fn4508 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4508
func Fn4508(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4594
func Fn4594(*base.Module, int32) int32
//go:linkname Fn4600 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn4600
func Fn4600(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4666 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4666
func Fn4666(*base.Module) int32
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4669
func Fn4669(*base.Module, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn4802
func Fn4802(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4821 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4821
func Fn4821(*base.Module, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5060 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5060
func Fn5060(*base.Module, int32)
//go:linkname Fn5061 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5061
func Fn5061(*base.Module, int32)
//go:linkname Fn5062 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5062
func Fn5062(*base.Module, int32) int32
//go:linkname Fn5065 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5065
func Fn5065(*base.Module, int32, int64, int32) int32
//go:linkname Fn5066 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5066
func Fn5066(*base.Module, int32, int32, int32) int32
//go:linkname Fn5082 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5082
func Fn5082(*base.Module, int32)
//go:linkname Fn5083 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5083
func Fn5083(*base.Module, int32)
//go:linkname Fn5102 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p11.Fn5102
func Fn5102(*base.Module, int32, int32, int32) int32
//go:linkname Fn5125 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5126
func Fn5126(*base.Module, int32, int32) int32
//go:linkname Fn5127 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn5127
func Fn5127(*base.Module, int32, int32) int32
//go:linkname Fn5130 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5130
func Fn5130(*base.Module, int32, int32) int32
//go:linkname Fn5134 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5134
func Fn5134(*base.Module, int32, int32, int32) int32
//go:linkname Fn5152 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5152
func Fn5152(*base.Module, int32)
//go:linkname Fn5153 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn5153
func Fn5153(*base.Module, int32)
//go:linkname Fn5154 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn5154
func Fn5154(*base.Module, int32, int64) int32
//go:linkname Fn5155 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5155
func Fn5155(*base.Module, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5210 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn5210
func Fn5210(*base.Module) int32
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5298 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5298
func Fn5298(*base.Module, int32, int32) int32
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5319 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5319
func Fn5319(*base.Module) int32
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn5336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5336
func Fn5336(*base.Module) int32
//go:linkname Fn5351 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5351
func Fn5351(*base.Module, int32)
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5362
func Fn5362(*base.Module) int32
//go:linkname Fn5378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn5378
func Fn5378(*base.Module, int32, int32)
//go:linkname Fn5397 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn5397
func Fn5397(*base.Module, int32, int32) int32
//go:linkname Fn5430 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn5430
func Fn5430(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5620 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn5620
func Fn5620(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5696 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5696
func Fn5696(*base.Module, int32) int32
//go:linkname Fn5697 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn5697
func Fn5697(*base.Module) int64
//go:linkname Fn5712 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5712
func Fn5712(*base.Module, int32)
//go:linkname Fn5795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn5795
func Fn5795(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn5797 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn5797
func Fn5797(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p8.Fn5800
func Fn5800(*base.Module, int32, int32) float64
//go:linkname Fn5844 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5844
func Fn5844(*base.Module, int32, int32, int32) int32
//go:linkname Fn5871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5871
func Fn5871(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6232 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn6232
func Fn6232(*base.Module, int32) int64
//go:linkname Fn6235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn6235
func Fn6235(*base.Module, int32, int32) int32
//go:linkname Fn6824 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn6824
func Fn6824(*base.Module, int32, int32, int32) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn7580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7580
func Fn7580(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7606 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7606
func Fn7606(*base.Module, int32, int32) int32
//go:linkname Fn7609 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn7609
func Fn7609(*base.Module, int32) int32
//go:linkname Fn7643 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn7643
func Fn7643(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7684 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn7684
func Fn7684(*base.Module, int32, int32) int32
//go:linkname Fn7847 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn7847
func Fn7847(*base.Module, int32, int32) int32
//go:linkname Fn8699 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn8699
func Fn8699(*base.Module, int32, int32, int32) int32
//go:linkname Fn8956 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn8956
func Fn8956(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8965 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn8965
func Fn8965(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8976 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p2.Fn8976
func Fn8976(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9169 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9169
func Fn9169(*base.Module, int32)
//go:linkname Fn9187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9187
func Fn9187(*base.Module, int32) int32
//go:linkname Fn9189 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9189
func Fn9189(*base.Module, int32, int32, int32) int32
//go:linkname Fn9199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9199
func Fn9199(*base.Module, int32, int32) int32
//go:linkname Fn9205 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9205
func Fn9205(*base.Module, int32, int32) int32
//go:linkname Fn9206 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9206
func Fn9206(*base.Module, int32, int32, int32) int32
//go:linkname Fn9207 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9207
func Fn9207(*base.Module, int32, int32, int32, int64, int32) int32
//go:linkname Fn9213 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9213
func Fn9213(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9233 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9233
func Fn9233(*base.Module)
//go:linkname Fn9294 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn9294
func Fn9294(*base.Module, int32, int32) int32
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
//go:linkname Fn9356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn9356
func Fn9356(*base.Module, int32, int32) int32
//go:linkname Fn9358 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9358
func Fn9358(*base.Module, int32) int32
//go:linkname Fn9359 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn9359
func Fn9359(*base.Module, int32, int32) int32
//go:linkname Fn9362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9362
func Fn9362(*base.Module, int32) int32
//go:linkname Fn9374 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9374
func Fn9374(*base.Module, int32, int32) int32
//go:linkname Fn9423 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn9423
func Fn9423(*base.Module, int32, float64) float64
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
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9533
func Fn9533(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
//go:linkname Fn9551 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn9551
func Fn9551(*base.Module, int32, int32) int32
//go:linkname Fn9572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn9572
func Fn9572(*base.Module, int32, int32, int32) int32
//go:linkname Fn9577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn9577
func Fn9577(*base.Module, int32) int32
//go:linkname Fn9578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn9578
func Fn9578(*base.Module, int32) int32
//go:linkname Fn9580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9580
func Fn9580(*base.Module, int32)
//go:linkname Fn9582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9582
func Fn9582(*base.Module, int32, int32) int32
//go:linkname Fn9583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn9583
func Fn9583(*base.Module, int32, int32) int32
