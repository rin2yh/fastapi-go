//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn69 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn69
func Fn69(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn84 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn84
func Fn84(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn110 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn111 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn111
func Fn111(*base.Module, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn485 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn485
func Fn485(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn548 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn548
func Fn548(*base.Module, int32, int32) int32
//go:linkname Fn575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn575
func Fn575(*base.Module, int32) int32
//go:linkname Fn580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn580
func Fn580(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn614
func Fn614(*base.Module, int32, int32, int32) int32
//go:linkname Fn652 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn652
func Fn652(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn653 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn653
func Fn653(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn660 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn660
func Fn660(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn692
func Fn692(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn770
func Fn770(*base.Module, int32, int32) int32
//go:linkname Fn774 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn774
func Fn774(*base.Module, int32, int32) int32
//go:linkname Fn775 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn775
func Fn775(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn776 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn776
func Fn776(*base.Module, int32, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn794 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn794
func Fn794(*base.Module, int32, int32, int32) int32
//go:linkname Fn816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn816
func Fn816(*base.Module, int32, int32) int32
//go:linkname Fn888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn888
func Fn888(*base.Module, int32) int32
//go:linkname Fn889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn889
func Fn889(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn892 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn892
func Fn892(*base.Module, int32) int32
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
//go:linkname Fn922 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn922
func Fn922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1056
func Fn1056(*base.Module, int32) int32
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1229 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1229
func Fn1229(*base.Module, int32, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1701
func Fn1701(*base.Module, int32, int32) int32
//go:linkname Fn1703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn1703
func Fn1703(*base.Module, int32, int32, int32) int32
//go:linkname Fn1707 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1707
func Fn1707(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1708 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn1708
func Fn1708(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1709
func Fn1709(*base.Module, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn1785
func Fn1785(*base.Module, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1790 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1790
func Fn1790(*base.Module, int32) int32
//go:linkname Fn1791 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1791
func Fn1791(*base.Module, int32) int32
//go:linkname Fn1793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn1793
func Fn1793(*base.Module, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1809 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1809
func Fn1809(*base.Module, int32) int32
//go:linkname Fn1812 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1812
func Fn1812(*base.Module, int32) int32
//go:linkname Fn1829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1829
func Fn1829(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1831 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn1831
func Fn1831(*base.Module, int32, int32, int32) int32
//go:linkname Fn1840 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1840
func Fn1840(*base.Module, int32, int32) float64
//go:linkname Fn1909 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn1909
func Fn1909(*base.Module, int32, int32) int32
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1942 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn1942
func Fn1942(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn1972 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1972
func Fn1972(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1979 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1979
func Fn1979(*base.Module, int32, int32, int32) int32
//go:linkname Fn1983 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn1983
func Fn1983(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1997 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn1997
func Fn1997(*base.Module, int32, int32, int32) int32
//go:linkname Fn1998 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1998
func Fn1998(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2003 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2003
func Fn2003(*base.Module, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2164 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2236
func Fn2236(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2264
func Fn2264(*base.Module, int32)
//go:linkname Fn2318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2318
func Fn2318(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2328
func Fn2328(*base.Module, int32) int32
//go:linkname Fn2330 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2330
func Fn2330(*base.Module, int32)
//go:linkname Fn2331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2331
func Fn2331(*base.Module, int32) int32
//go:linkname Fn2333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2333
func Fn2333(*base.Module, int32) int32
//go:linkname Fn2334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2334
func Fn2334(*base.Module, int32) int32
//go:linkname Fn2340 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2340
func Fn2340(*base.Module, int32, int32, int32) int32
//go:linkname Fn2341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2341
func Fn2341(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn2360 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2360
func Fn2360(*base.Module, int32, int32) int32
//go:linkname Fn2368 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn2368
func Fn2368(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2427
func Fn2427(*base.Module, int32, int32, int32)
//go:linkname Fn2444 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn2444
func Fn2444(*base.Module, int32, int32, int32)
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
//go:linkname Fn2552 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2552
func Fn2552(*base.Module, int32, int32) int32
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
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2592
func Fn2592(*base.Module, int32)
//go:linkname Fn2657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2657
func Fn2657(*base.Module, int32, int32, int32) int32
//go:linkname Fn2689 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2689
func Fn2689(*base.Module, int32, int32) int32
//go:linkname Fn2697 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn2697
func Fn2697(*base.Module, int32, int32) int32
//go:linkname Fn2698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2698
func Fn2698(*base.Module, int32, int32) int32
//go:linkname Fn2699 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2699
func Fn2699(*base.Module, int32, int32) int32
//go:linkname Fn2703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn2703
func Fn2703(*base.Module, int32, int32) int32
//go:linkname Fn2705 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn2705
func Fn2705(*base.Module, int32, int32) int32
//go:linkname Fn2711 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn2711
func Fn2711(*base.Module, int32, int32) int32
//go:linkname Fn2713 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn2713
func Fn2713(*base.Module, int32, int32)
//go:linkname Fn2798 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2798
func Fn2798(*base.Module, int32, int32) int32
//go:linkname Fn2800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2800
func Fn2800(*base.Module, int32, int32) int32
//go:linkname Fn2836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2836
func Fn2836(*base.Module, int32) int32
//go:linkname Fn2851 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2851
func Fn2851(*base.Module, int32, int32) int32
//go:linkname Fn2857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2857
func Fn2857(*base.Module, int32) int32
//go:linkname Fn2863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2863
func Fn2863(*base.Module, int32, int32) int32
//go:linkname Fn2864 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2864
func Fn2864(*base.Module, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2867 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn2867
func Fn2867(*base.Module, int32, int32) int32
//go:linkname Fn2871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2871
func Fn2871(*base.Module, int32, int32, int32) int32
//go:linkname Fn2873 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2873
func Fn2873(*base.Module, int32, int32, int32) int32
//go:linkname Fn2874 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2874
func Fn2874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2882
func Fn2882(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2892 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2892
func Fn2892(*base.Module, int32, int32, int32) int32
//go:linkname Fn2894 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2894
func Fn2894(*base.Module, int32) int32
//go:linkname Fn2909 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2909
func Fn2909(*base.Module, int32, int32) int32
//go:linkname Fn2917 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn2917
func Fn2917(*base.Module, int32, int32, int32) int32
//go:linkname Fn2928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2928
func Fn2928(*base.Module, int32) int32
//go:linkname Fn2946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn2946
func Fn2946(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2967 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2967
func Fn2967(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2970 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2970
func Fn2970(*base.Module, int32, int32, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3246 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn3246
func Fn3246(*base.Module, int32) int32
//go:linkname Fn3247 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn3247
func Fn3247(*base.Module, int32, int32, int32) int32
//go:linkname Fn3248 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3248
func Fn3248(*base.Module, int32)
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3254 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3254
func Fn3254(*base.Module, int32, int32) int32
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3265 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3265
func Fn3265(*base.Module, int32) int32
//go:linkname Fn3298 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn3298
func Fn3298(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3299
func Fn3299(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn3308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3310
func Fn3310(*base.Module, int32) int32
//go:linkname Fn3312 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3312
func Fn3312(*base.Module, int32, int32, int32) int32
//go:linkname Fn3319 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn3319
func Fn3319(*base.Module, int32, int32, int32) int32
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3329 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn3329
func Fn3329(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3334
func Fn3334(*base.Module, int32, int32) int32
//go:linkname Fn3339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3339
func Fn3339(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn3342
func Fn3342(*base.Module, int32, int32, int32) int32
//go:linkname Fn3346 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn3346
func Fn3346(*base.Module, int32, int32, int32) int32
//go:linkname Fn3358 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3358
func Fn3358(*base.Module, int32) int32
//go:linkname Fn3371 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn3371
func Fn3371(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3375 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn3375
func Fn3375(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3381
func Fn3381(*base.Module, int32) int32
//go:linkname Fn3394 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn3394
func Fn3394(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3444 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn3444
func Fn3444(*base.Module, int32, int32) int32
//go:linkname Fn3447 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3447
func Fn3447(*base.Module, int32, int32) int32
//go:linkname Fn3460 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn3460
func Fn3460(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3643 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3643
func Fn3643(*base.Module, int32, int32) int32
//go:linkname Fn3649 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3649
func Fn3649(*base.Module, int32)
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3895 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn3895
func Fn3895(*base.Module, int32) int32
//go:linkname Fn3896 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn3896
func Fn3896(*base.Module, int32, int32) int32
//go:linkname Fn3927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn3927
func Fn3927(*base.Module, int32, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4148 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4148
func Fn4148(*base.Module, int32, int32) int32
//go:linkname Fn4236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4236
func Fn4236(*base.Module, int32, int32, int32) int32
//go:linkname Fn4292 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn4292
func Fn4292(*base.Module, int32, int32) int32
//go:linkname Fn4294 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4294
func Fn4294(*base.Module, int32, int32) int32
//go:linkname Fn4358 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn4358
func Fn4358(*base.Module, int32, int32, int32) int32
//go:linkname Fn4454 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4454
func Fn4454(*base.Module, int32, int32, int32) int32
//go:linkname Fn4456 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4456
func Fn4456(*base.Module, int32)
//go:linkname Fn4458 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn4458
func Fn4458(*base.Module, int32, int32, int32)
//go:linkname Fn4459 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4459
func Fn4459(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn4502 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4502
func Fn4502(*base.Module, int32) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4551 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4551
func Fn4551(*base.Module, int32, int32, int32) int32
//go:linkname Fn4562 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4562
func Fn4562(*base.Module, int32, int32, int32) int32
//go:linkname Fn4583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4583
func Fn4583(*base.Module, int32)
//go:linkname Fn4586 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4586
func Fn4586(*base.Module, int32)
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
//go:linkname Fn4624 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4624
func Fn4624(*base.Module, int32) int32
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4627 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn4627
func Fn4627(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4650
func Fn4650(*base.Module, int32)
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4669
func Fn4669(*base.Module, int32) int32
//go:linkname Fn4674 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn4674
func Fn4674(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4679 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4679
func Fn4679(*base.Module) int32
//go:linkname Fn4729 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn4729
func Fn4729(*base.Module, int32)
//go:linkname Fn4747 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4747
func Fn4747(*base.Module, int32, int32) int32
//go:linkname Fn4762 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4762
func Fn4762(*base.Module, int32, int32)
//go:linkname Fn4772 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4772
func Fn4772(*base.Module, int32, int32, int32) int32
//go:linkname Fn4773 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn4773
func Fn4773(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4787 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4787
func Fn4787(*base.Module, int32, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4854 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4854
func Fn4854(*base.Module, int32, int32) int32
//go:linkname Fn4872 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn4872
func Fn4872(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4886 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4886
func Fn4886(*base.Module, int32, int32, int32) int32
//go:linkname Fn4952 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn4952
func Fn4952(*base.Module, int32, int32) int32
//go:linkname Fn4956 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4956
func Fn4956(*base.Module, int32, int32, int32) int32
//go:linkname Fn5056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn5056
func Fn5056(*base.Module, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5083 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5083
func Fn5083(*base.Module, int32)
//go:linkname Fn5100 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn5100
func Fn5100(*base.Module, int32) int32
//go:linkname Fn5126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5126
func Fn5126(*base.Module, int32, int32) int32
//go:linkname Fn5127 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn5127
func Fn5127(*base.Module, int32, int32) int32
//go:linkname Fn5128 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5128
func Fn5128(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5134 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5134
func Fn5134(*base.Module, int32, int32, int32) int32
//go:linkname Fn5140 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5140
func Fn5140(*base.Module, int32, int32) int32
//go:linkname Fn5156 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn5156
func Fn5156(*base.Module, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5206 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn5206
func Fn5206(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5217 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn5217
func Fn5217(*base.Module, int32, int32, int32)
//go:linkname Fn5222 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5222
func Fn5222(*base.Module, int32, int32)
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5310
func Fn5310(*base.Module, int32) int32
//go:linkname Fn5319 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5319
func Fn5319(*base.Module) int32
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
//go:linkname Fn5378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn5378
func Fn5378(*base.Module, int32, int32)
//go:linkname Fn5381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn5381
func Fn5381(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5436 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5436
func Fn5436(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5583
func Fn5583(*base.Module, int32, int32, int32) int32
//go:linkname Fn5741 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn5741
func Fn5741(*base.Module, int32, int32, int32)
//go:linkname Fn5742 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn5742
func Fn5742(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn5795
func Fn5795(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn5844 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5844
func Fn5844(*base.Module, int32, int32, int32) int32
//go:linkname Fn6209 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn6209
func Fn6209(*base.Module, int32, int32, int32) int32
//go:linkname Fn6232 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn6232
func Fn6232(*base.Module, int32) int64
//go:linkname Fn6235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn6235
func Fn6235(*base.Module, int32, int32) int32
//go:linkname Fn6261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p3.Fn6261
func Fn6261(*base.Module, int32, int32) int32
//go:linkname Fn6403 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn6403
func Fn6403(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn6516
func Fn6516(*base.Module, int32, int32) int32
//go:linkname Fn6522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn6522
func Fn6522(*base.Module, int32, int32, int32) int32
//go:linkname Fn6621 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn6621
func Fn6621(*base.Module, int32, float64, float64)
//go:linkname Fn6641 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn6641
func Fn6641(*base.Module, int32, float64, float64)
//go:linkname Fn6645 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn6645
func Fn6645(*base.Module, int32, float64, float64)
//go:linkname Fn7015 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn7015
func Fn7015(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7402 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn7402
func Fn7402(*base.Module, int32) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn7579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn7579
func Fn7579(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7580
func Fn7580(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7595 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn7595
func Fn7595(*base.Module, int32, int32, int32) int32
//go:linkname Fn7984 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn7984
func Fn7984(*base.Module, int32, int32) int32
//go:linkname Fn7988 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn7988
func Fn7988(*base.Module, int32, int32) int32
//go:linkname Fn8082 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn8082
func Fn8082(*base.Module, int32) int32
//go:linkname Fn8086 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn8086
func Fn8086(*base.Module, int32, int32) int32
//go:linkname Fn8962 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn8962
func Fn8962(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9169 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9169
func Fn9169(*base.Module, int32)
//go:linkname Fn9177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9177
func Fn9177(*base.Module, int32, int32) int32
//go:linkname Fn9178 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn9178
func Fn9178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9189 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9189
func Fn9189(*base.Module, int32, int32, int32) int32
//go:linkname Fn9195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9195
func Fn9195(*base.Module, int32, int64, int32) int32
//go:linkname Fn9197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9197
func Fn9197(*base.Module, int32) int32
//go:linkname Fn9208 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9208
func Fn9208(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9212 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9212
func Fn9212(*base.Module, int32, int32) int32
//go:linkname Fn9226 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9226
func Fn9226(*base.Module) int32
//go:linkname Fn9293 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9293
func Fn9293(*base.Module)
//go:linkname Fn9313 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9313
func Fn9313(*base.Module)
//go:linkname Fn9326 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9326
func Fn9326(*base.Module, int32) int32
//go:linkname Fn9327 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9327
func Fn9327(*base.Module, int32, int32) int32
//go:linkname Fn9328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9328
func Fn9328(*base.Module, int32, int32, int32) int32
//go:linkname Fn9329 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9329
func Fn9329(*base.Module, int32) int32
//go:linkname Fn9330 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9330
func Fn9330(*base.Module, int32, int32) int32
//go:linkname Fn9333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9333
func Fn9333(*base.Module, int32, int32) int32
//go:linkname Fn9342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9342
func Fn9342(*base.Module) int32
//go:linkname Fn9343 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9343
func Fn9343(*base.Module, int32, int32) int32
//go:linkname Fn9378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn9378
func Fn9378(*base.Module, int64, int32) int64
//go:linkname Fn9379 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9379
func Fn9379(*base.Module, int32, int32) int32
//go:linkname Fn9417 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn9417
func Fn9417(*base.Module, float64, int32) int32
//go:linkname Fn9428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9428
func Fn9428(*base.Module, float64) float64
//go:linkname Fn9433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn9433
func Fn9433(*base.Module, float64, float64, float64) float64
//go:linkname Fn9437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9437
func Fn9437(*base.Module, float64, int32) float64
//go:linkname Fn9440 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn9440
func Fn9440(*base.Module, float64) float64
//go:linkname Fn9442 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9442
func Fn9442(*base.Module, float64) float64
//go:linkname Fn9450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9450
func Fn9450(*base.Module, float64, int32) float64
//go:linkname Fn9451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9451
func Fn9451(*base.Module, float64) float64
//go:linkname Fn9472 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9472
func Fn9472(*base.Module, int32) int32
//go:linkname Fn9476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9476
func Fn9476(*base.Module)
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9501
func Fn9501(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9534
func Fn9534(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9542 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9542
func Fn9542(*base.Module, int32, int32, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
//go:linkname Fn9553 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9553
func Fn9553(*base.Module, int32, int32) int32
//go:linkname Fn9566 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9566
func Fn9566(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9570 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9570
func Fn9570(*base.Module, int32, int32) int32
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
//go:linkname Fn9595 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9595
func Fn9595(*base.Module, int32) float64
//go:linkname Fn9596 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9596
func Fn9596(*base.Module, int32) float64
//go:linkname Fn9599 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9599
func Fn9599(*base.Module, int32, int32, int32)
