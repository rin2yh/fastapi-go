//go:build !arm64 && !amd64

package p53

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
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn224 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn224
func Fn224(*base.Module, int32) int32
//go:linkname Fn225 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn225
func Fn225(*base.Module, int32) int32
//go:linkname Fn307 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn307
func Fn307(*base.Module, int32) int32
//go:linkname Fn440 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn440
func Fn440(*base.Module, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn540
func Fn540(*base.Module, int32, int32, int32) int32
//go:linkname Fn575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn575
func Fn575(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn614
func Fn614(*base.Module, int32, int32, int32) int32
//go:linkname Fn629 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn629
func Fn629(*base.Module, int32) int32
//go:linkname Fn770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn770
func Fn770(*base.Module, int32, int32) int32
//go:linkname Fn774 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn774
func Fn774(*base.Module, int32, int32) int32
//go:linkname Fn776 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn776
func Fn776(*base.Module, int32, int32) int32
//go:linkname Fn777 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn777
func Fn777(*base.Module, int32) int32
//go:linkname Fn788 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn788
func Fn788(*base.Module, int32) int32
//go:linkname Fn816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn816
func Fn816(*base.Module, int32, int32) int32
//go:linkname Fn823 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn823
func Fn823(*base.Module, int32) int32
//go:linkname Fn888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn888
func Fn888(*base.Module, int32) int32
//go:linkname Fn889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn889
func Fn889(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn890 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn890
func Fn890(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn898 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn898
func Fn898(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn899 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn899
func Fn899(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn901 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn901
func Fn901(*base.Module, int32, int32, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn922 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn922
func Fn922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn927
func Fn927(*base.Module, int32, int32) int32
//go:linkname Fn928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn928
func Fn928(*base.Module, int32, int32) int32
//go:linkname Fn1056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1056
func Fn1056(*base.Module, int32) int32
//go:linkname Fn1086 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn1086
func Fn1086(*base.Module, int32, int32, int32) int32
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1590
func Fn1590(*base.Module, int32, int32) int32
//go:linkname Fn1679 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1679
func Fn1679(*base.Module, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1700
func Fn1700(*base.Module, int32, int32) int32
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
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1792
func Fn1792(*base.Module, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1812 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1812
func Fn1812(*base.Module, int32) int32
//go:linkname Fn1813 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1813
func Fn1813(*base.Module, int32) int64
//go:linkname Fn1829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1829
func Fn1829(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1937 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn1937
func Fn1937(*base.Module, int32) int32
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
//go:linkname Fn1961 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1961
func Fn1961(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1962 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1962
func Fn1962(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1964 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1964
func Fn1964(*base.Module, int32, int32, int32) int32
//go:linkname Fn1972 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1972
func Fn1972(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1976 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1976
func Fn1976(*base.Module, int32)
//go:linkname Fn1978 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1978
func Fn1978(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1983 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn1983
func Fn1983(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1997 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn1997
func Fn1997(*base.Module, int32, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2068 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2068
func Fn2068(*base.Module, int32)
//go:linkname Fn2125 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2125
func Fn2125(*base.Module, int32, int32, int32) int32
//go:linkname Fn2176 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2176
func Fn2176(*base.Module, int32, int32, int32) int32
//go:linkname Fn2262 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2262
func Fn2262(*base.Module, int32) int32
//go:linkname Fn2264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2264
func Fn2264(*base.Module, int32)
//go:linkname Fn2265 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2265
func Fn2265(*base.Module, int32) int32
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
//go:linkname Fn2334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2334
func Fn2334(*base.Module, int32) int32
//go:linkname Fn2339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn2339
func Fn2339(*base.Module, int32) int32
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
//go:linkname Fn2369 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2369
func Fn2369(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn2428
func Fn2428(*base.Module, int32)
//go:linkname Fn2429 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2429
func Fn2429(*base.Module, int32, int32, int32)
//go:linkname Fn2574 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2574
func Fn2574(*base.Module, int32, int32)
//go:linkname Fn2575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2575
func Fn2575(*base.Module, int32) int32
//go:linkname Fn2576 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2576
func Fn2576(*base.Module, int32, int32) int32
//go:linkname Fn2578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2578
func Fn2578(*base.Module, int32)
//go:linkname Fn2579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2579
func Fn2579(*base.Module, int32) int32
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
//go:linkname Fn2681 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2681
func Fn2681(*base.Module, int32) int32
//go:linkname Fn2689 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2689
func Fn2689(*base.Module, int32, int32) int32
//go:linkname Fn2691 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2691
func Fn2691(*base.Module, int32, int32) int32
//go:linkname Fn2697 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn2697
func Fn2697(*base.Module, int32, int32) int32
//go:linkname Fn2703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn2703
func Fn2703(*base.Module, int32, int32) int32
//go:linkname Fn2711 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn2711
func Fn2711(*base.Module, int32, int32) int32
//go:linkname Fn2745 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn2745
func Fn2745(*base.Module, int32, int32, int32) int32
//go:linkname Fn2752 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn2752
func Fn2752(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2764 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2764
func Fn2764(*base.Module, int32, int32) int32
//go:linkname Fn2798 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2798
func Fn2798(*base.Module, int32, int32) int32
//go:linkname Fn2799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2799
func Fn2799(*base.Module, int32, int32) int32
//go:linkname Fn2800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2800
func Fn2800(*base.Module, int32, int32) int32
//go:linkname Fn2851 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2851
func Fn2851(*base.Module, int32, int32) int32
//go:linkname Fn2854 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2854
func Fn2854(*base.Module, int32)
//go:linkname Fn2863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2863
func Fn2863(*base.Module, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2871
func Fn2871(*base.Module, int32, int32, int32) int32
//go:linkname Fn2907 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn2907
func Fn2907(*base.Module, int32, int32) int32
//go:linkname Fn2909 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2909
func Fn2909(*base.Module, int32, int32) int32
//go:linkname Fn2930 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn2930
func Fn2930(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2953 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2953
func Fn2953(*base.Module, int32, int32) int32
//go:linkname Fn2967 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2967
func Fn2967(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2995 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3247 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn3247
func Fn3247(*base.Module, int32, int32, int32) int32
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3254 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3254
func Fn3254(*base.Module, int32, int32) int32
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3297
func Fn3297(*base.Module, int32, int32) int32
//go:linkname Fn3299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3299
func Fn3299(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn3333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn3333
func Fn3333(*base.Module, int32, int32, int32) int32
//go:linkname Fn3334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3334
func Fn3334(*base.Module, int32, int32) int32
//go:linkname Fn3342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn3342
func Fn3342(*base.Module, int32, int32, int32) int32
//go:linkname Fn3367 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3367
func Fn3367(*base.Module, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3381
func Fn3381(*base.Module, int32) int32
//go:linkname Fn3394 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn3394
func Fn3394(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3396 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn3396
func Fn3396(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3425 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn3425
func Fn3425(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3431 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3431
func Fn3431(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn3433
func Fn3433(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3456 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn3456
func Fn3456(*base.Module, int32, int32, int32) int32
//go:linkname Fn3540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn3540
func Fn3540(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3647 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn3647
func Fn3647(*base.Module, int32, int32) int32
//go:linkname Fn3649 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3649
func Fn3649(*base.Module, int32)
//go:linkname Fn3703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn3703
func Fn3703(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3796 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3796
func Fn3796(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3802
func Fn3802(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4010 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4010
func Fn4010(*base.Module, int32, int32) int32
//go:linkname Fn4084 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4084
func Fn4084(*base.Module) int32
//go:linkname Fn4086 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4086
func Fn4086(*base.Module, int32) int32
//go:linkname Fn4095 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4095
func Fn4095(*base.Module, int32, int32) int32
//go:linkname Fn4148 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4148
func Fn4148(*base.Module, int32, int32) int32
//go:linkname Fn4341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4341
func Fn4341(*base.Module, int32)
//go:linkname Fn4342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4342
func Fn4342(*base.Module, int32)
//go:linkname Fn4368 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4368
func Fn4368(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4370 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn4370
func Fn4370(*base.Module, int32, int32, int32) int32
//go:linkname Fn4373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4373
func Fn4373(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4382 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4382
func Fn4382(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4385 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4385
func Fn4385(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4492
func Fn4492(*base.Module) int32
//go:linkname Fn4493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4493
func Fn4493(*base.Module) int32
//go:linkname Fn4495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4495
func Fn4495(*base.Module, int32, int32, int32) int32
//go:linkname Fn4497 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4497
func Fn4497(*base.Module, int32) int32
//go:linkname Fn4501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4501
func Fn4501(*base.Module, int32, int32, int32) int32
//go:linkname Fn4502 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4502
func Fn4502(*base.Module, int32) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4522
func Fn4522(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4552 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4552
func Fn4552(*base.Module, int32) int32
//go:linkname Fn4554 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn4554
func Fn4554(*base.Module, int32)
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
//go:linkname Fn4594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4594
func Fn4594(*base.Module, int32) int32
//go:linkname Fn4600 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn4600
func Fn4600(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4602 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4602
func Fn4602(*base.Module, int32, int32, int32) int32
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4653 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4653
func Fn4653(*base.Module, int32)
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4654
func Fn4654(*base.Module, int32, int32, int32)
//go:linkname Fn4657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4657
func Fn4657(*base.Module) int32
//go:linkname Fn4658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4658
func Fn4658(*base.Module, int32)
//go:linkname Fn4682 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn4682
func Fn4682(*base.Module, int32, int32) int32
//go:linkname Fn4722 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn4722
func Fn4722(*base.Module, int32, int32) int32
//go:linkname Fn4725 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4725
func Fn4725(*base.Module, int32, int32, int32) int32
//go:linkname Fn4726 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4726
func Fn4726(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4730 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4730
func Fn4730(*base.Module, int32)
//go:linkname Fn4733 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4733
func Fn4733(*base.Module, int32) int32
//go:linkname Fn4736 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4736
func Fn4736(*base.Module, int32, int32) int32
//go:linkname Fn4798 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4798
func Fn4798(*base.Module, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4861 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4861
func Fn4861(*base.Module, int32)
//go:linkname Fn4886 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4886
func Fn4886(*base.Module, int32, int32, int32) int32
//go:linkname Fn4941 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn4941
func Fn4941(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4952 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn4952
func Fn4952(*base.Module, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5060 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5060
func Fn5060(*base.Module, int32)
//go:linkname Fn5061 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5061
func Fn5061(*base.Module, int32)
//go:linkname Fn5083 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5083
func Fn5083(*base.Module, int32)
//go:linkname Fn5089 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p11.Fn5089
func Fn5089(*base.Module, int32, int32)
//go:linkname Fn5094 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5094
func Fn5094(*base.Module, int32, int32) int32
//go:linkname Fn5102 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p11.Fn5102
func Fn5102(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn5135 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5135
func Fn5135(*base.Module, int32, int32, int32) int32
//go:linkname Fn5156 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn5156
func Fn5156(*base.Module, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn5287 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5287
func Fn5287(*base.Module, int32) int32
//go:linkname Fn5288 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5288
func Fn5288(*base.Module, int32) int32
//go:linkname Fn5292 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5292
func Fn5292(*base.Module, int32) int32
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5303 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5303
func Fn5303(*base.Module) int32
//go:linkname Fn5305 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn5305
func Fn5305(*base.Module, int32) int32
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
//go:linkname Fn5356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5356
func Fn5356(*base.Module) int32
//go:linkname Fn5378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn5378
func Fn5378(*base.Module, int32, int32)
//go:linkname Fn5433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5433
func Fn5433(*base.Module, int64) int64
//go:linkname Fn5560 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5560
func Fn5560(*base.Module, int32, int32, int32) int32
//go:linkname Fn5577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5577
func Fn5577(*base.Module, int32, int32, int32) int32
//go:linkname Fn5581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5581
func Fn5581(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5601 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn5601
func Fn5601(*base.Module, int32, int32) int32
//go:linkname Fn5711 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5711
func Fn5711(*base.Module) int32
//go:linkname Fn5792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn5792
func Fn5792(*base.Module, int32, int32) float64
//go:linkname Fn5800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p8.Fn5800
func Fn5800(*base.Module, int32, int32) float64
//go:linkname Fn5818 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5818
func Fn5818(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5820 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5820
func Fn5820(*base.Module) int32
//go:linkname Fn5822 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn5822
func Fn5822(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5827 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5827
func Fn5827(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5844 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5844
func Fn5844(*base.Module, int32, int32, int32) int32
//go:linkname Fn5862 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5862
func Fn5862(*base.Module, int32) int32
//go:linkname Fn6056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn6056
func Fn6056(*base.Module, int32, int32) int32
//go:linkname Fn6141 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn6141
func Fn6141(*base.Module, int32, int32) int32
//go:linkname Fn6158 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn6158
func Fn6158(*base.Module, int32, int32, int32) int32
//go:linkname Fn6167 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn6167
func Fn6167(*base.Module, int32, int32, int32) int32
//go:linkname Fn6180 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn6180
func Fn6180(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6400 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn6400
func Fn6400(*base.Module, int32, int32, int32) int32
//go:linkname Fn6545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn6545
func Fn6545(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn6614
func Fn6614(*base.Module, int32, int32) int32
//go:linkname Fn6635 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn6635
func Fn6635(*base.Module, int32, float64, float64)
//go:linkname Fn7265 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn7265
func Fn7265(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn7313 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7313
func Fn7313(*base.Module, int32, int32) int32
//go:linkname Fn7319 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn7319
func Fn7319(*base.Module, int32, int32, int32) int32
//go:linkname Fn7330 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn7330
func Fn7330(*base.Module, int32) int32
//go:linkname Fn7545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn7545
func Fn7545(*base.Module) int32
//go:linkname Fn7609 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn7609
func Fn7609(*base.Module, int32) int32
//go:linkname Fn7614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn7614
func Fn7614(*base.Module, int32) int32
//go:linkname Fn7643 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn7643
func Fn7643(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7813 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn7813
func Fn7813(*base.Module, int32) int32
//go:linkname Fn7819 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn7819
func Fn7819(*base.Module, int32, int32) int32
//go:linkname Fn7823 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn7823
func Fn7823(*base.Module, int32) int32
//go:linkname Fn7886 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn7886
func Fn7886(*base.Module, int32, int32) int64
//go:linkname Fn8414 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn8414
func Fn8414(*base.Module, int32, int32) int32
//go:linkname Fn8695 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn8695
func Fn8695(*base.Module) int32
//go:linkname Fn8724 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn8724
func Fn8724(*base.Module, int32) int32
//go:linkname Fn8830 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn8830
func Fn8830(*base.Module, int32, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8859 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn8859
func Fn8859(*base.Module, int32, int32, int32) int32
//go:linkname Fn9169 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9169
func Fn9169(*base.Module, int32)
//go:linkname Fn9186 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9186
func Fn9186(*base.Module, int32, int32, int32) int32
//go:linkname Fn9191 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9191
func Fn9191(*base.Module, int32) int32
//go:linkname Fn9195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9195
func Fn9195(*base.Module, int32, int64, int32) int32
//go:linkname Fn9199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9199
func Fn9199(*base.Module, int32, int32) int32
//go:linkname Fn9210 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9210
func Fn9210(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn9217 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9217
func Fn9217(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9218 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9218
func Fn9218(*base.Module, int32, int32, int32, int32, int64, int64, int32, int32) int32
//go:linkname Fn9221 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9221
func Fn9221(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9233 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9233
func Fn9233(*base.Module)
//go:linkname Fn9244 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9244
func Fn9244(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn9258
func Fn9258(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9264
func Fn9264(*base.Module, int32, int32) int32
//go:linkname Fn9273 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9273
func Fn9273(*base.Module, int32, int32, int32) int32
//go:linkname Fn9274 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9274
func Fn9274(*base.Module, int32, int32) int32
//go:linkname Fn9289 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9289
func Fn9289(*base.Module, int32, int32, int32) int32
//go:linkname Fn9290 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9290
func Fn9290(*base.Module, int32, int32, int32) int32
//go:linkname Fn9296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn9296
func Fn9296(*base.Module, int32, int32, int32) int32
//go:linkname Fn9313 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9313
func Fn9313(*base.Module)
//go:linkname Fn9316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn9316
func Fn9316(*base.Module, int32, int32) int32
//go:linkname Fn9331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9331
func Fn9331(*base.Module, int32) int32
//go:linkname Fn9332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9332
func Fn9332(*base.Module, int32, int32) int32
//go:linkname Fn9334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9334
func Fn9334(*base.Module, int32) int32
//go:linkname Fn9335 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9335
func Fn9335(*base.Module, int32) int32
//go:linkname Fn9342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9342
func Fn9342(*base.Module) int32
//go:linkname Fn9345 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9345
func Fn9345(*base.Module, int32, int32, int32)
//go:linkname Fn9346 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9346
func Fn9346(*base.Module, int32, int32, int32)
//go:linkname Fn9348 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9348
func Fn9348(*base.Module, int32, int32) int32
//go:linkname Fn9349 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9349
func Fn9349(*base.Module, int32) int32
//go:linkname Fn9358 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9358
func Fn9358(*base.Module, int32) int32
//go:linkname Fn9362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9362
func Fn9362(*base.Module, int32) int32
//go:linkname Fn9377 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9377
func Fn9377(*base.Module, int32, int32) int32
//go:linkname Fn9402 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9402
func Fn9402(*base.Module, int32, int32) int32
//go:linkname Fn9435 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9435
func Fn9435(*base.Module, float64, int32) float64
//go:linkname Fn9444 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9444
func Fn9444(*base.Module, float64, int32) float64
//go:linkname Fn9449 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9449
func Fn9449(*base.Module, float64) float64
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
//go:linkname Fn9478 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9478
func Fn9478(*base.Module, int32) int32
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9482 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9482
func Fn9482(*base.Module, int32) int32
//go:linkname Fn9489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9489
func Fn9489(*base.Module, int32, int32, int32) int32
//go:linkname Fn9492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9492
func Fn9492(*base.Module, int32, int32) int32
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9501
func Fn9501(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9529 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9529
func Fn9529(*base.Module, int32, int32, int32) int32
//go:linkname Fn9531 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9531
func Fn9531(*base.Module, int32, int32, int32) int32
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9534
func Fn9534(*base.Module, int32, int32) int32
//go:linkname Fn9536 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9536
func Fn9536(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
//go:linkname Fn9555 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9555
func Fn9555(*base.Module, int32) int32
//go:linkname Fn9557 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9557
func Fn9557(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn9582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9582
func Fn9582(*base.Module, int32, int32) int32
//go:linkname Fn9583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn9583
func Fn9583(*base.Module, int32, int32) int32
