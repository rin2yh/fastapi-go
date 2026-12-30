//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn74
func Fn74(*base.Module, int32) int32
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
//go:linkname Fn225 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn225
func Fn225(*base.Module, int32) int32
//go:linkname Fn226 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn226
func Fn226(*base.Module, int32) int32
//go:linkname Fn244 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn244
func Fn244(*base.Module, int32) int32
//go:linkname Fn261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn261
func Fn261(*base.Module, int32) int32
//go:linkname Fn287 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn287
func Fn287(*base.Module, int32) int32
//go:linkname Fn505 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn507
func Fn507(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn517 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn517
func Fn517(*base.Module, int32) int32
//go:linkname Fn519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn519
func Fn519(*base.Module, int32)
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn540
func Fn540(*base.Module, int32, int32, int32) int32
//go:linkname Fn554 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn554
func Fn554(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn575
func Fn575(*base.Module, int32) int32
//go:linkname Fn577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn577
func Fn577(*base.Module, int32) int32
//go:linkname Fn578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn578
func Fn578(*base.Module, int32) int32
//go:linkname Fn590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn590
func Fn590(*base.Module, int32) int32
//go:linkname Fn614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn614
func Fn614(*base.Module, int32, int32, int32) int32
//go:linkname Fn652 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn652
func Fn652(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn653 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn653
func Fn653(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn660 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn660
func Fn660(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn674 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn674
func Fn674(*base.Module, int32, int32) int32
//go:linkname Fn770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn770
func Fn770(*base.Module, int32, int32) int32
//go:linkname Fn774 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn774
func Fn774(*base.Module, int32, int32) int32
//go:linkname Fn776 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn776
func Fn776(*base.Module, int32, int32) int32
//go:linkname Fn777 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn777
func Fn777(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn779
func Fn779(*base.Module, int32)
//go:linkname Fn788 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn788
func Fn788(*base.Module, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn804 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn804
func Fn804(*base.Module, int32) int32
//go:linkname Fn816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn816
func Fn816(*base.Module, int32, int32) int32
//go:linkname Fn817 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn817
func Fn817(*base.Module, int32, int32) int32
//go:linkname Fn888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn888
func Fn888(*base.Module, int32) int32
//go:linkname Fn898 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn898
func Fn898(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn899 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn899
func Fn899(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn900
func Fn900(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn909 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn909
func Fn909(*base.Module, int32, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn921 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn921
func Fn921(*base.Module, int32, int32, int32) int32
//go:linkname Fn989 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn989
func Fn989(*base.Module, int32, int32) int32
//go:linkname Fn1169 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1169
func Fn1169(*base.Module, int32, int32, int32) int32
//go:linkname Fn1182 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1182
func Fn1182(*base.Module, int32, int32) int32
//go:linkname Fn1187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1187
func Fn1187(*base.Module, int32, int32)
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1351 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1351
func Fn1351(*base.Module, int32, int32, int32) int32
//go:linkname Fn1370 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn1370
func Fn1370(*base.Module, int32, int32)
//go:linkname Fn1371 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn1371
func Fn1371(*base.Module, int32, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1510
func Fn1510(*base.Module, int32) int32
//go:linkname Fn1663 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1663
func Fn1663(*base.Module, int32) int32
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
//go:linkname Fn1710 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn1710
func Fn1710(*base.Module, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1781
func Fn1781(*base.Module, int32) int32
//go:linkname Fn1783 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1783
func Fn1783(*base.Module, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1786 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1786
func Fn1786(*base.Module, int64) int32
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
//go:linkname Fn1811 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1811
func Fn1811(*base.Module, int64) int32
//go:linkname Fn1812 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1812
func Fn1812(*base.Module, int32) int32
//go:linkname Fn1813 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1813
func Fn1813(*base.Module, int32) int64
//go:linkname Fn1829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1829
func Fn1829(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1835 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1835
func Fn1835(*base.Module, int64) int32
//go:linkname Fn1857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn1857
func Fn1857(*base.Module, int32, int32) int32
//go:linkname Fn1858 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn1858
func Fn1858(*base.Module, int32, int32) int32
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1930 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn1930
func Fn1930(*base.Module, int32, int32, int32) int32
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1939 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1939
func Fn1939(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn1976 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1976
func Fn1976(*base.Module, int32)
//go:linkname Fn1978 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1978
func Fn1978(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1980 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1980
func Fn1980(*base.Module, int32, int32, int32) int32
//go:linkname Fn2003 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2003
func Fn2003(*base.Module, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2124 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2124
func Fn2124(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2125 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2125
func Fn2125(*base.Module, int32, int32, int32) int32
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2277
func Fn2277(*base.Module, int32) int32
//go:linkname Fn2281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2281
func Fn2281(*base.Module, int32) int32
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
//go:linkname Fn2373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2373
func Fn2373(*base.Module, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn2428
func Fn2428(*base.Module, int32)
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
//go:linkname Fn2592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2592
func Fn2592(*base.Module, int32)
//go:linkname Fn2657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2657
func Fn2657(*base.Module, int32, int32, int32) int32
//go:linkname Fn2658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn2658
func Fn2658(*base.Module, int32, int32) int32
//go:linkname Fn2691 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2691
func Fn2691(*base.Module, int32, int32) int32
//go:linkname Fn2804 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn2804
func Fn2804(*base.Module, int32, int32) int32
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
//go:linkname Fn2882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2882
func Fn2882(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2902 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2902
func Fn2902(*base.Module, int32) int32
//go:linkname Fn2907 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn2907
func Fn2907(*base.Module, int32, int32) int32
//go:linkname Fn2928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2928
func Fn2928(*base.Module, int32) int32
//go:linkname Fn2953 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2953
func Fn2953(*base.Module, int32, int32) int32
//go:linkname Fn3136 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn3136
func Fn3136(*base.Module, int32, int32) int32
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
//go:linkname Fn3296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn3296
func Fn3296(*base.Module, int32, int32) int32
//go:linkname Fn3297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3297
func Fn3297(*base.Module, int32, int32) int32
//go:linkname Fn3299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3299
func Fn3299(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn3319 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn3319
func Fn3319(*base.Module, int32, int32, int32) int32
//go:linkname Fn3320 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn3320
func Fn3320(*base.Module, int32) int32
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3334
func Fn3334(*base.Module, int32, int32) int32
//go:linkname Fn3354 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn3354
func Fn3354(*base.Module, int32, int32, int32) int32
//go:linkname Fn3356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn3356
func Fn3356(*base.Module, int32, int32, int32) int32
//go:linkname Fn3357 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn3357
func Fn3357(*base.Module, int32, int32, int32) int32
//go:linkname Fn3358 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3358
func Fn3358(*base.Module, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3442 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn3442
func Fn3442(*base.Module, int32, int32) int32
//go:linkname Fn3443 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3443
func Fn3443(*base.Module, int32, int32) int32
//go:linkname Fn3465 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p9.Fn3465
func Fn3465(*base.Module, int32, int32, int32) int32
//go:linkname Fn3469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p9.Fn3469
func Fn3469(*base.Module, int32, int32, int32) int32
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3704 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn3704
func Fn3704(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3767 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3767
func Fn3767(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3768 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3768
func Fn3768(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3769 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3769
func Fn3769(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4148 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4148
func Fn4148(*base.Module, int32, int32) int32
//go:linkname Fn4234 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4234
func Fn4234(*base.Module, int32, int32) int32
//go:linkname Fn4236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4236
func Fn4236(*base.Module, int32, int32, int32) int32
//go:linkname Fn4358 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn4358
func Fn4358(*base.Module, int32, int32, int32) int32
//go:linkname Fn4368 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4368
func Fn4368(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4422 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4422
func Fn4422(*base.Module, int32)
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
//go:linkname Fn4508 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4508
func Fn4508(*base.Module, int32, int32, int32) int32
//go:linkname Fn4513 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn4513
func Fn4513(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4518 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn4518
func Fn4518(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4520 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4520
func Fn4520(*base.Module, int32, int32, int32) int32
//go:linkname Fn4551 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4551
func Fn4551(*base.Module, int32, int32, int32) int32
//go:linkname Fn4552 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4552
func Fn4552(*base.Module, int32) int32
//go:linkname Fn4562 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4562
func Fn4562(*base.Module, int32, int32, int32) int32
//go:linkname Fn4583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4583
func Fn4583(*base.Module, int32)
//go:linkname Fn4589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4589
func Fn4589(*base.Module, int32, int32) int32
//go:linkname Fn4590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4590
func Fn4590(*base.Module, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4594
func Fn4594(*base.Module, int32) int32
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
//go:linkname Fn4671 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn4671
func Fn4671(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4679 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4679
func Fn4679(*base.Module) int32
//go:linkname Fn4720 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4720
func Fn4720(*base.Module, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4821 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4821
func Fn4821(*base.Module, int32, int32) int32
//go:linkname Fn4853 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4853
func Fn4853(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4953 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn4953
func Fn4953(*base.Module, int32, int32, int32) int32
//go:linkname Fn4955 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4955
func Fn4955(*base.Module, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5066 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5066
func Fn5066(*base.Module, int32, int32, int32) int32
//go:linkname Fn5068 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5068
func Fn5068(*base.Module, int32)
//go:linkname Fn5071 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5071
func Fn5071(*base.Module, int32) int32
//go:linkname Fn5082 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5082
func Fn5082(*base.Module, int32)
//go:linkname Fn5083 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5083
func Fn5083(*base.Module, int32)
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
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5188 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5188
func Fn5188(*base.Module, int32, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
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
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5362
func Fn5362(*base.Module) int32
//go:linkname Fn5433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5433
func Fn5433(*base.Module, int64) int64
//go:linkname Fn5464 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5464
func Fn5464(*base.Module, int32, int32, int32) int32
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5601 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn5601
func Fn5601(*base.Module, int32, int32) int32
//go:linkname Fn5742 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn5742
func Fn5742(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5769 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5769
func Fn5769(*base.Module, int32, int32)
//go:linkname Fn5822 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn5822
func Fn5822(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5848 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5848
func Fn5848(*base.Module, int32, int32) int32
//go:linkname Fn5853 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn5853
func Fn5853(*base.Module, int32, int32, int32) int32
//go:linkname Fn6180 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn6180
func Fn6180(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6379 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn6379
func Fn6379(*base.Module, int32, int32) int32
//go:linkname Fn6392 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn6392
func Fn6392(*base.Module, int32, int32, int32) int32
//go:linkname Fn6403 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn6403
func Fn6403(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6824 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn6824
func Fn6824(*base.Module, int32, int32, int32) int32
//go:linkname Fn7147 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn7147
func Fn7147(*base.Module, int32, int32, int32) int32
//go:linkname Fn7427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn7427
func Fn7427(*base.Module, int32) int32
//go:linkname Fn7527 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn7527
func Fn7527(*base.Module, int32, int32, int32) int32
//go:linkname Fn7545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn7545
func Fn7545(*base.Module) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn7886 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn7886
func Fn7886(*base.Module, int32, int32) int64
//go:linkname Fn8007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn8007
func Fn8007(*base.Module, int32, int32) int32
//go:linkname Fn8014 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn8014
func Fn8014(*base.Module, int32, int64, int32) int64
//go:linkname Fn8015 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn8015
func Fn8015(*base.Module, int32, int32, int32) int32
//go:linkname Fn8061 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn8061
func Fn8061(*base.Module, int32, int32, int32) int32
//go:linkname Fn8318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn8318
func Fn8318(*base.Module, int32, int32) int32
//go:linkname Fn8432 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn8432
func Fn8432(*base.Module, int32, int32) int32
//go:linkname Fn8700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn8700
func Fn8700(*base.Module, int32, int32, int32) int32
//go:linkname Fn8703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn8703
func Fn8703(*base.Module, int32, int32, int32) int32
//go:linkname Fn8727 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn8727
func Fn8727(*base.Module, int32)
//go:linkname Fn8866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn8866
func Fn8866(*base.Module, int32) int32
//go:linkname Fn8878 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn8878
func Fn8878(*base.Module, int32) int32
//go:linkname Fn8936 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8936
func Fn8936(*base.Module, int32) int64
//go:linkname Fn8938 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8938
func Fn8938(*base.Module, int32) int64
//go:linkname Fn8953 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p8.Fn8953
func Fn8953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8963 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn8963
func Fn8963(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn9165
func Fn9165(*base.Module, int32, int32, int32) int32
//go:linkname Fn9177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9177
func Fn9177(*base.Module, int32, int32) int32
//go:linkname Fn9189 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9189
func Fn9189(*base.Module, int32, int32, int32) int32
//go:linkname Fn9195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9195
func Fn9195(*base.Module, int32, int64, int32) int32
//go:linkname Fn9197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9197
func Fn9197(*base.Module, int32) int32
//go:linkname Fn9199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9199
func Fn9199(*base.Module, int32, int32) int32
//go:linkname Fn9200 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9200
func Fn9200(*base.Module, int32, int32) int32
//go:linkname Fn9210 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9210
func Fn9210(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn9225 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn9225
func Fn9225(*base.Module, int32)
//go:linkname Fn9234 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9234
func Fn9234(*base.Module, int32, int32, int32) int32
//go:linkname Fn9258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn9258
func Fn9258(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9261
func Fn9261(*base.Module)
//go:linkname Fn9262 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9262
func Fn9262(*base.Module)
//go:linkname Fn9266 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9266
func Fn9266(*base.Module, int32) int32
//go:linkname Fn9293 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9293
func Fn9293(*base.Module)
//go:linkname Fn9308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9308
func Fn9308(*base.Module, int32, int32)
//go:linkname Fn9331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9331
func Fn9331(*base.Module, int32) int32
//go:linkname Fn9332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9332
func Fn9332(*base.Module, int32, int32) int32
//go:linkname Fn9334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9334
func Fn9334(*base.Module, int32) int32
//go:linkname Fn9345 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9345
func Fn9345(*base.Module, int32, int32, int32)
//go:linkname Fn9346 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9346
func Fn9346(*base.Module, int32, int32, int32)
//go:linkname Fn9355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn9355
func Fn9355(*base.Module, int32, int32, int32) int32
//go:linkname Fn9359 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn9359
func Fn9359(*base.Module, int32, int32) int32
//go:linkname Fn9368 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn9368
func Fn9368(*base.Module, int32, int32) int32
//go:linkname Fn9374 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9374
func Fn9374(*base.Module, int32, int32) int32
//go:linkname Fn9449 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9449
func Fn9449(*base.Module, float64) float64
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
//go:linkname Fn9506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9506
func Fn9506(*base.Module, int32) int32
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9522
func Fn9522(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn9529 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9529
func Fn9529(*base.Module, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
//go:linkname Fn9532 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9532
func Fn9532(*base.Module, int32, int32) int32
//go:linkname Fn9533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9533
func Fn9533(*base.Module, int32, int32) int32
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9534
func Fn9534(*base.Module, int32, int32) int32
//go:linkname Fn9542 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9542
func Fn9542(*base.Module, int32, int32, int32) int32
//go:linkname Fn9552 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9552
func Fn9552(*base.Module, int32, int32) int32
//go:linkname Fn9572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn9572
func Fn9572(*base.Module, int32, int32, int32) int32
//go:linkname Fn9577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn9577
func Fn9577(*base.Module, int32) int32
//go:linkname Fn9580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9580
func Fn9580(*base.Module, int32)
//go:linkname Fn9581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9581
func Fn9581(*base.Module, int32)
//go:linkname Fn9583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn9583
func Fn9583(*base.Module, int32, int32) int32
