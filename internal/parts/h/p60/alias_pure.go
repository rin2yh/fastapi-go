//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn81 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn81
func Fn81(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn82 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn82
func Fn82(*base.Module, int32)
//go:linkname Fn83 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn83
func Fn83(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn461 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn461
func Fn461(*base.Module, int32)
//go:linkname Fn466 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn466
func Fn466(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn477 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn477
func Fn477(*base.Module, int32, int32, int32) int32
//go:linkname Fn482 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn482
func Fn482(*base.Module, int32, int32, int32) int32
//go:linkname Fn490 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn490
func Fn490(*base.Module, int32)
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn512
func Fn512(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn515
func Fn515(*base.Module, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn537 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn537
func Fn537(*base.Module, int32, int32) int32
//go:linkname Fn540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn540
func Fn540(*base.Module, int32, int32, int32) int32
//go:linkname Fn545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn545
func Fn545(*base.Module, int32, int32) int32
//go:linkname Fn547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn547
func Fn547(*base.Module, int32, int32) int32
//go:linkname Fn552 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn552
func Fn552(*base.Module, int32, int32) int32
//go:linkname Fn581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn581
func Fn581(*base.Module, int32) int32
//go:linkname Fn590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn590
func Fn590(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn595 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn595
func Fn595(*base.Module, int32, int32, int32) int32
//go:linkname Fn600 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn600
func Fn600(*base.Module, int32) int32
//go:linkname Fn616 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn616
func Fn616(*base.Module, int32, int32) int32
//go:linkname Fn772 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn772
func Fn772(*base.Module, int32) int32
//go:linkname Fn796 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn796
func Fn796(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn803 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn803
func Fn803(*base.Module, int32, int32) int32
//go:linkname Fn817 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn817
func Fn817(*base.Module, int32, int32) int32
//go:linkname Fn888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn888
func Fn888(*base.Module, int32) int32
//go:linkname Fn889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn889
func Fn889(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn890 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn890
func Fn890(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn895 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn895
func Fn895(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn899 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn899
func Fn899(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn901 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn901
func Fn901(*base.Module, int32, int32, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn909 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn909
func Fn909(*base.Module, int32, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn928
func Fn928(*base.Module, int32, int32) int32
//go:linkname Fn989 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn989
func Fn989(*base.Module, int32, int32) int32
//go:linkname Fn1056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1056
func Fn1056(*base.Module, int32) int32
//go:linkname Fn1185 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1185
func Fn1185(*base.Module, int32, int32)
//go:linkname Fn1187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1187
func Fn1187(*base.Module, int32, int32)
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1434 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1434
func Fn1434(*base.Module, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1457
func Fn1457(*base.Module, int32, int32) int32
//go:linkname Fn1532 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn1532
func Fn1532(*base.Module, int32, int32) int32
//go:linkname Fn1534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1534
func Fn1534(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn1581
func Fn1581(*base.Module, int32) int32
//go:linkname Fn1673 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn1673
func Fn1673(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1675 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1675
func Fn1675(*base.Module, int32, int32, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1701
func Fn1701(*base.Module, int32, int32) int32
//go:linkname Fn1703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn1703
func Fn1703(*base.Module, int32, int32, int32) int32
//go:linkname Fn1708 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn1708
func Fn1708(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1709
func Fn1709(*base.Module, int32, int32) int32
//go:linkname Fn1720 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn1720
func Fn1720(*base.Module, int32, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1781
func Fn1781(*base.Module, int32) int32
//go:linkname Fn1783 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1783
func Fn1783(*base.Module, int32) int32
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
//go:linkname Fn1803 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn1803
func Fn1803(*base.Module, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1811 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1811
func Fn1811(*base.Module, int64) int32
//go:linkname Fn1812 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1812
func Fn1812(*base.Module, int32) int32
//go:linkname Fn1827 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn1827
func Fn1827(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1828 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn1828
func Fn1828(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1851 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn1851
func Fn1851(*base.Module, int32, int32, int32) int32
//go:linkname Fn1927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1927
func Fn1927(*base.Module) int32
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1946
func Fn1946(*base.Module, int32, int32, int32) int32
//go:linkname Fn1954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1954
func Fn1954(*base.Module, int32, int32, int32) int32
//go:linkname Fn1964 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1964
func Fn1964(*base.Module, int32, int32, int32) int32
//go:linkname Fn1973 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1973
func Fn1973(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1978 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1978
func Fn1978(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1989 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1989
func Fn1989(*base.Module, int32, int32) int32
//go:linkname Fn1997 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn1997
func Fn1997(*base.Module, int32, int32, int32) int32
//go:linkname Fn2030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2030
func Fn2030(*base.Module, int32, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2262 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2262
func Fn2262(*base.Module, int32) int32
//go:linkname Fn2275 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2275
func Fn2275(*base.Module, int32) int32
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2277
func Fn2277(*base.Module, int32) int32
//go:linkname Fn2281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2281
func Fn2281(*base.Module, int32) int32
//go:linkname Fn2318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2318
func Fn2318(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2331
func Fn2331(*base.Module, int32) int32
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
//go:linkname Fn2349 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2349
func Fn2349(*base.Module, int32, int32) int32
//go:linkname Fn2352 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn2352
func Fn2352(*base.Module, int32, int32, int32) int32
//go:linkname Fn2355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2355
func Fn2355(*base.Module, int32, int32, int32) int32
//go:linkname Fn2357 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2357
func Fn2357(*base.Module, int32) int32
//go:linkname Fn2359 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2359
func Fn2359(*base.Module, int32, int32) int32
//go:linkname Fn2373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2373
func Fn2373(*base.Module, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2427
func Fn2427(*base.Module, int32, int32, int32)
//go:linkname Fn2438 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn2438
func Fn2438(*base.Module, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2592
func Fn2592(*base.Module, int32)
//go:linkname Fn2663 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2663
func Fn2663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2679 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2679
func Fn2679(*base.Module, int32, int32) int32
//go:linkname Fn2800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2800
func Fn2800(*base.Module, int32, int32) int32
//go:linkname Fn2815 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2815
func Fn2815(*base.Module, int32, int32) int32
//go:linkname Fn2836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2836
func Fn2836(*base.Module, int32) int32
//go:linkname Fn2857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2857
func Fn2857(*base.Module, int32) int32
//go:linkname Fn2865 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2865
func Fn2865(*base.Module, int32, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2873 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2873
func Fn2873(*base.Module, int32, int32, int32) int32
//go:linkname Fn2882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2882
func Fn2882(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2928
func Fn2928(*base.Module, int32) int32
//go:linkname Fn2952 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2952
func Fn2952(*base.Module, int32) int32
//go:linkname Fn2967 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2967
func Fn2967(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2982 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn2982
func Fn2982(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2997 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn2997
func Fn2997(*base.Module, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3246 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn3246
func Fn3246(*base.Module, int32) int32
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3255 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3255
func Fn3255(*base.Module, int32, int32) int32
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3265 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3265
func Fn3265(*base.Module, int32) int32
//go:linkname Fn3290 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3290
func Fn3290(*base.Module) int32
//go:linkname Fn3295 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn3295
func Fn3295(*base.Module, int32) int32
//go:linkname Fn3296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn3296
func Fn3296(*base.Module, int32, int32) int32
//go:linkname Fn3297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3297
func Fn3297(*base.Module, int32, int32) int32
//go:linkname Fn3304 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn3304
func Fn3304(*base.Module, int32, int32) int32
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
//go:linkname Fn3317 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3317
func Fn3317(*base.Module, int32, int32) int32
//go:linkname Fn3318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn3318
func Fn3318(*base.Module, int32, int32) int32
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3334
func Fn3334(*base.Module, int32, int32) int32
//go:linkname Fn3339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3339
func Fn3339(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3348 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn3348
func Fn3348(*base.Module, int32, int32, int32) int32
//go:linkname Fn3356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn3356
func Fn3356(*base.Module, int32, int32, int32) int32
//go:linkname Fn3357 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn3357
func Fn3357(*base.Module, int32, int32, int32) int32
//go:linkname Fn3358 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3358
func Fn3358(*base.Module, int32) int32
//go:linkname Fn3363 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn3363
func Fn3363(*base.Module, int32, int32, int32) int32
//go:linkname Fn3371 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn3371
func Fn3371(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3381
func Fn3381(*base.Module, int32) int32
//go:linkname Fn3396 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn3396
func Fn3396(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3421 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn3421
func Fn3421(*base.Module, int32, int32, int32) int32
//go:linkname Fn3435 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn3435
func Fn3435(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3444 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn3444
func Fn3444(*base.Module, int32, int32) int32
//go:linkname Fn3446 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn3446
func Fn3446(*base.Module, int32, int32, int32) int32
//go:linkname Fn3457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3457
func Fn3457(*base.Module, int32) int32
//go:linkname Fn3633 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3633
func Fn3633(*base.Module, int32, int32, int32) int32
//go:linkname Fn3649 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3649
func Fn3649(*base.Module, int32)
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3912 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3912
func Fn3912(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4084 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4084
func Fn4084(*base.Module) int32
//go:linkname Fn4086 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4086
func Fn4086(*base.Module, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4105
func Fn4105(*base.Module, int32) int32
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4117
func Fn4117(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4119
func Fn4119(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4126
func Fn4126(*base.Module, int32) int32
//go:linkname Fn4148 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4148
func Fn4148(*base.Module, int32, int32) int32
//go:linkname Fn4149 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4149
func Fn4149(*base.Module, int32, int32) int32
//go:linkname Fn4176 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4176
func Fn4176(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4182 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4182
func Fn4182(*base.Module, int32, int32) int32
//go:linkname Fn4234 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4234
func Fn4234(*base.Module, int32, int32) int32
//go:linkname Fn4236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4236
func Fn4236(*base.Module, int32, int32, int32) int32
//go:linkname Fn4239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn4239
func Fn4239(*base.Module, int32)
//go:linkname Fn4274 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn4274
func Fn4274(*base.Module, int32, int32) int32
//go:linkname Fn4279 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4279
func Fn4279(*base.Module, int32)
//go:linkname Fn4287 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4287
func Fn4287(*base.Module) int32
//go:linkname Fn4300 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4300
func Fn4300(*base.Module, int32, int32) int32
//go:linkname Fn4302 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4302
func Fn4302(*base.Module, int32) int32
//go:linkname Fn4341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4341
func Fn4341(*base.Module, int32)
//go:linkname Fn4364 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4364
func Fn4364(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4451
func Fn4451(*base.Module, int32, int32)
//go:linkname Fn4454 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4454
func Fn4454(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn4486 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4486
func Fn4486(*base.Module, int32, int32)
//go:linkname Fn4489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4489
func Fn4489(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn4518 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn4518
func Fn4518(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4559 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn4559
func Fn4559(*base.Module, int32, int32, int32) int32
//go:linkname Fn4583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4583
func Fn4583(*base.Module, int32)
//go:linkname Fn4585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4585
func Fn4585(*base.Module, int32) int32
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
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4654
func Fn4654(*base.Module, int32, int32, int32)
//go:linkname Fn4664 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn4664
func Fn4664(*base.Module, int32, int32) int32
//go:linkname Fn4671 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn4671
func Fn4671(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4682 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn4682
func Fn4682(*base.Module, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn4723
func Fn4723(*base.Module, int32, int32, int32) int32
//go:linkname Fn4747 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4747
func Fn4747(*base.Module, int32, int32) int32
//go:linkname Fn4786 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4786
func Fn4786(*base.Module, int32) int32
//go:linkname Fn4787 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4787
func Fn4787(*base.Module, int32, int32) int32
//go:linkname Fn4798 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4798
func Fn4798(*base.Module, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4818 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn4818
func Fn4818(*base.Module, int32)
//go:linkname Fn4869 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4869
func Fn4869(*base.Module, int32)
//go:linkname Fn4870 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4870
func Fn4870(*base.Module, int32, int32) int32
//go:linkname Fn5008 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5008
func Fn5008(*base.Module, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5066 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5066
func Fn5066(*base.Module, int32, int32, int32) int32
//go:linkname Fn5082 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5082
func Fn5082(*base.Module, int32)
//go:linkname Fn5094 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5094
func Fn5094(*base.Module, int32, int32) int32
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
//go:linkname Fn5156 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn5156
func Fn5156(*base.Module, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5158 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn5158
func Fn5158(*base.Module, int32)
//go:linkname Fn5188 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5188
func Fn5188(*base.Module, int32, int32)
//go:linkname Fn5195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn5195
func Fn5195(*base.Module) int32
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5198
func Fn5198(*base.Module, int32, int32) int32
//go:linkname Fn5201 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5201
func Fn5201(*base.Module, int32) int32
//go:linkname Fn5202 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5202
func Fn5202(*base.Module, int32, int32) int32
//go:linkname Fn5217 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn5217
func Fn5217(*base.Module, int32, int32, int32)
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5229 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5229
func Fn5229(*base.Module, int32)
//go:linkname Fn5240 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn5240
func Fn5240(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p2.Fn5249
func Fn5249(*base.Module, int32, int32, int32)
//go:linkname Fn5269 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5269
func Fn5269(*base.Module, int32, int32)
//go:linkname Fn5272 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn5272
func Fn5272(*base.Module, int32, int32, int32)
//go:linkname Fn5277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5277
func Fn5277(*base.Module, int32)
//go:linkname Fn5280 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn5280
func Fn5280(*base.Module, int32, int32, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5294 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5294
func Fn5294(*base.Module, int32) int64
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5310
func Fn5310(*base.Module, int32) int32
//go:linkname Fn5336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5336
func Fn5336(*base.Module) int32
//go:linkname Fn5356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5356
func Fn5356(*base.Module) int32
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5362
func Fn5362(*base.Module) int32
//go:linkname Fn5376 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn5376
func Fn5376(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5377 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn5377
func Fn5377(*base.Module, int32, int32, int32) int32
//go:linkname Fn5378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn5378
func Fn5378(*base.Module, int32, int32)
//go:linkname Fn5381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn5381
func Fn5381(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5431 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5431
func Fn5431(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn5524
func Fn5524(*base.Module, int32, int32, int32) int32
//go:linkname Fn5525 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5525
func Fn5525(*base.Module, int32)
//go:linkname Fn5572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn5572
func Fn5572(*base.Module, int32, int32) int32
//go:linkname Fn5579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5579
func Fn5579(*base.Module, int32, int32)
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5620 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn5620
func Fn5620(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn5692
func Fn5692(*base.Module, int32, int32, int32) int32
//go:linkname Fn5696 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5696
func Fn5696(*base.Module, int32) int32
//go:linkname Fn5698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5698
func Fn5698(*base.Module) int32
//go:linkname Fn5758 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5758
func Fn5758(*base.Module, int32) int32
//go:linkname Fn5818 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5818
func Fn5818(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5820 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5820
func Fn5820(*base.Module) int32
//go:linkname Fn5823 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5823
func Fn5823(*base.Module, int32, int32) int32
//go:linkname Fn5826 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5826
func Fn5826(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5827 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5827
func Fn5827(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5862 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5862
func Fn5862(*base.Module, int32) int32
//go:linkname Fn6006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn6006
func Fn6006(*base.Module, int32, int32, int32) int32
//go:linkname Fn6267 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn6267
func Fn6267(*base.Module, int32, int32, int32) int32
//go:linkname Fn6284 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn6284
func Fn6284(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6295 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn6295
func Fn6295(*base.Module, int32, int32, int32) int32
//go:linkname Fn6943 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn6943
func Fn6943(*base.Module, int32, int32, int32) int32
//go:linkname Fn6957 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn6957
func Fn6957(*base.Module, int32)
//go:linkname Fn7330 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn7330
func Fn7330(*base.Module, int32) int32
//go:linkname Fn7427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn7427
func Fn7427(*base.Module, int32) int32
//go:linkname Fn7545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn7545
func Fn7545(*base.Module) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn7704 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7704
func Fn7704(*base.Module, int32, int32, int64, int32, int32) int32
//go:linkname Fn8504 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn8504
func Fn8504(*base.Module, int32) int32
//go:linkname Fn8688 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn8688
func Fn8688(*base.Module, int32) int32
//go:linkname Fn8830 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn8830
func Fn8830(*base.Module, int32, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8887 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn8887
func Fn8887(*base.Module, int32, int32) int32
//go:linkname Fn8888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn8888
func Fn8888(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8953 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p8.Fn8953
func Fn8953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn9165
func Fn9165(*base.Module, int32, int32, int32) int32
//go:linkname Fn9169 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9169
func Fn9169(*base.Module, int32)
//go:linkname Fn9170 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn9170
func Fn9170(*base.Module, int32, int32, int32) int32
//go:linkname Fn9177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9177
func Fn9177(*base.Module, int32, int32) int32
//go:linkname Fn9178 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn9178
func Fn9178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9195
func Fn9195(*base.Module, int32, int64, int32) int32
//go:linkname Fn9197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9197
func Fn9197(*base.Module, int32) int32
//go:linkname Fn9199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9199
func Fn9199(*base.Module, int32, int32) int32
//go:linkname Fn9200 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9200
func Fn9200(*base.Module, int32, int32) int32
//go:linkname Fn9208 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9208
func Fn9208(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9210 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9210
func Fn9210(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn9213 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9213
func Fn9213(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9226 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9226
func Fn9226(*base.Module) int32
//go:linkname Fn9231 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9231
func Fn9231(*base.Module, int32, int32) int32
//go:linkname Fn9234 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9234
func Fn9234(*base.Module, int32, int32, int32) int32
//go:linkname Fn9241 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9241
func Fn9241(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9242 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn9242
func Fn9242(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn9258
func Fn9258(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9261
func Fn9261(*base.Module)
//go:linkname Fn9287 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9287
func Fn9287(*base.Module, int32, int32, int32) int32
//go:linkname Fn9291 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9291
func Fn9291(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9293 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9293
func Fn9293(*base.Module)
//go:linkname Fn9306 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9306
func Fn9306(*base.Module, int32) int32
//go:linkname Fn9313 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9313
func Fn9313(*base.Module)
//go:linkname Fn9315 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9315
func Fn9315(*base.Module, int32)
//go:linkname Fn9326 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9326
func Fn9326(*base.Module, int32) int32
//go:linkname Fn9327 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9327
func Fn9327(*base.Module, int32, int32) int32
//go:linkname Fn9328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9328
func Fn9328(*base.Module, int32, int32, int32) int32
//go:linkname Fn9331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9331
func Fn9331(*base.Module, int32) int32
//go:linkname Fn9332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9332
func Fn9332(*base.Module, int32, int32) int32
//go:linkname Fn9333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9333
func Fn9333(*base.Module, int32, int32) int32
//go:linkname Fn9334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9334
func Fn9334(*base.Module, int32) int32
//go:linkname Fn9336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9336
func Fn9336(*base.Module)
//go:linkname Fn9342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9342
func Fn9342(*base.Module) int32
//go:linkname Fn9369 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9369
func Fn9369(*base.Module, int32) int32
//go:linkname Fn9370 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9370
func Fn9370(*base.Module)
//go:linkname Fn9371 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9371
func Fn9371(*base.Module)
//go:linkname Fn9373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9373
func Fn9373(*base.Module, int64, int32) int32
//go:linkname Fn9375 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9375
func Fn9375(*base.Module, int64, int32, int32, int32, int32, int32)
//go:linkname Fn9396 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9396
func Fn9396(*base.Module, int32, int32) int32
//go:linkname Fn9398 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9398
func Fn9398(*base.Module, int32, int32) int32
//go:linkname Fn9404 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn9404
func Fn9404(*base.Module, int32, int32) int32
//go:linkname Fn9411 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn9411
func Fn9411(*base.Module, float64) float64
//go:linkname Fn9476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9476
func Fn9476(*base.Module)
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9489
func Fn9489(*base.Module, int32, int32, int32) int32
//go:linkname Fn9492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9492
func Fn9492(*base.Module, int32, int32) int32
//go:linkname Fn9493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9493
func Fn9493(*base.Module, int32, int32) int32
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9501
func Fn9501(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9506
func Fn9506(*base.Module, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9520 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9520
func Fn9520(*base.Module, int32, int64)
//go:linkname Fn9522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9522
func Fn9522(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn9529 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9529
func Fn9529(*base.Module, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
//go:linkname Fn9531 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9531
func Fn9531(*base.Module, int32, int32, int32) int32
//go:linkname Fn9532 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9532
func Fn9532(*base.Module, int32, int32) int32
//go:linkname Fn9533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9533
func Fn9533(*base.Module, int32, int32) int32
//go:linkname Fn9535 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9535
func Fn9535(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9542 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9542
func Fn9542(*base.Module, int32, int32, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
//go:linkname Fn9552 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9552
func Fn9552(*base.Module, int32, int32) int32
//go:linkname Fn9553 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9553
func Fn9553(*base.Module, int32, int32) int32
//go:linkname Fn9555 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9555
func Fn9555(*base.Module, int32) int32
//go:linkname Fn9567 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9567
func Fn9567(*base.Module, int32, int32, int32) int32
//go:linkname Fn9569 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9569
func Fn9569(*base.Module, int32) int32
//go:linkname Fn9572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn9572
func Fn9572(*base.Module, int32, int32, int32) int32
//go:linkname Fn9577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn9577
func Fn9577(*base.Module, int32) int32
//go:linkname Fn9578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn9578
func Fn9578(*base.Module, int32) int32
//go:linkname Fn9580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9580
func Fn9580(*base.Module, int32)
//go:linkname Fn9584 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9584
func Fn9584(*base.Module, int32, int32)
