//go:build !arm64 && !amd64

package p55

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
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn91 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn91
func Fn91(*base.Module, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn96 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn96
func Fn96(*base.Module, int32, int32) int32
//go:linkname Fn110 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn119 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn119
func Fn119(*base.Module, int32, int32, int32) int32
//go:linkname Fn138 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn138
func Fn138(*base.Module, int32, int32, int32) int32
//go:linkname Fn162 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn162
func Fn162(*base.Module, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn238 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn238
func Fn238(*base.Module, int32) int32
//go:linkname Fn261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn261
func Fn261(*base.Module, int32) int32
//go:linkname Fn318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn318
func Fn318(*base.Module, int32) int32
//go:linkname Fn334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn334
func Fn334(*base.Module, int32) int32
//go:linkname Fn344 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn344
func Fn344(*base.Module, int32) int32
//go:linkname Fn352 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn352
func Fn352(*base.Module, int32) int32
//go:linkname Fn382 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn382
func Fn382(*base.Module, int32) int32
//go:linkname Fn390 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn390
func Fn390(*base.Module, int32) int32
//go:linkname Fn442 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn442
func Fn442(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn508 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn508
func Fn508(*base.Module, int32, int32) int32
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
//go:linkname Fn540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn540
func Fn540(*base.Module, int32, int32, int32) int32
//go:linkname Fn545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn545
func Fn545(*base.Module, int32, int32) int32
//go:linkname Fn547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn547
func Fn547(*base.Module, int32, int32) int32
//go:linkname Fn552 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn552
func Fn552(*base.Module, int32, int32) int32
//go:linkname Fn575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn575
func Fn575(*base.Module, int32) int32
//go:linkname Fn577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn577
func Fn577(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn594
func Fn594(*base.Module, int32, int32) int32
//go:linkname Fn595 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn595
func Fn595(*base.Module, int32, int32, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn629 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn629
func Fn629(*base.Module, int32) int32
//go:linkname Fn653 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn653
func Fn653(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn799
func Fn799(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn888
func Fn888(*base.Module, int32) int32
//go:linkname Fn898 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn898
func Fn898(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn909 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn909
func Fn909(*base.Module, int32, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn1425 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1425
func Fn1425(*base.Module, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1684 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn1684
func Fn1684(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1700
func Fn1700(*base.Module, int32, int32) int32
//go:linkname Fn1701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1701
func Fn1701(*base.Module, int32, int32) int32
//go:linkname Fn1703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn1703
func Fn1703(*base.Module, int32, int32, int32) int32
//go:linkname Fn1708 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn1708
func Fn1708(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1720 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn1720
func Fn1720(*base.Module, int32, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1781
func Fn1781(*base.Module, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1786 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1786
func Fn1786(*base.Module, int64) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1791
func Fn1791(*base.Module, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1792
func Fn1792(*base.Module, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1813
func Fn1813(*base.Module, int32) int64
//go:linkname Fn1816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1816
func Fn1816(*base.Module, int32, int32) int64
//go:linkname Fn1829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1829
func Fn1829(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1864 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1864
func Fn1864(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn1893
func Fn1893(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn1964 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1964
func Fn1964(*base.Module, int32, int32, int32) int32
//go:linkname Fn1976 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1976
func Fn1976(*base.Module, int32)
//go:linkname Fn1978 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1978
func Fn1978(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1979 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1979
func Fn1979(*base.Module, int32, int32, int32) int32
//go:linkname Fn1989 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1989
func Fn1989(*base.Module, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2058 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2058
func Fn2058(*base.Module, int32, int32, int32) int32
//go:linkname Fn2060 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn2060
func Fn2060(*base.Module, int32, int32) int32
//go:linkname Fn2061 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn2061
func Fn2061(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2135 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn2135
func Fn2135(*base.Module, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn2162
func Fn2162(*base.Module, int32, int32) int32
//go:linkname Fn2236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2236
func Fn2236(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2262 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2262
func Fn2262(*base.Module, int32) int32
//go:linkname Fn2268 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2268
func Fn2268(*base.Module, int32) int32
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
//go:linkname Fn2354 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2354
func Fn2354(*base.Module, int32, int32, int32) int32
//go:linkname Fn2355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2355
func Fn2355(*base.Module, int32, int32, int32) int32
//go:linkname Fn2373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2373
func Fn2373(*base.Module, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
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
//go:linkname Fn2590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2590
func Fn2590(*base.Module, int32, int32) int32
//go:linkname Fn2592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2592
func Fn2592(*base.Module, int32)
//go:linkname Fn2663 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2663
func Fn2663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2687 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2687
func Fn2687(*base.Module, int32, int32) int32
//go:linkname Fn2691 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2691
func Fn2691(*base.Module, int32, int32) int32
//go:linkname Fn2697 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn2697
func Fn2697(*base.Module, int32, int32) int32
//go:linkname Fn2705 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn2705
func Fn2705(*base.Module, int32, int32) int32
//go:linkname Fn2713 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn2713
func Fn2713(*base.Module, int32, int32)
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
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2868 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn2868
func Fn2868(*base.Module, int32, int32, int32) int32
//go:linkname Fn2871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2871
func Fn2871(*base.Module, int32, int32, int32) int32
//go:linkname Fn2876 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn2876
func Fn2876(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2882
func Fn2882(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2928
func Fn2928(*base.Module, int32) int32
//go:linkname Fn2953 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2953
func Fn2953(*base.Module, int32, int32) int32
//go:linkname Fn2970 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2970
func Fn2970(*base.Module, int32, int32, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3247 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn3247
func Fn3247(*base.Module, int32, int32, int32) int32
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3254 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3254
func Fn3254(*base.Module, int32, int32) int32
//go:linkname Fn3255 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3255
func Fn3255(*base.Module, int32, int32) int32
//go:linkname Fn3257 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn3257
func Fn3257(*base.Module, int32, int32, int32) int32
//go:linkname Fn3261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3261
func Fn3261(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn3330 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3330
func Fn3330(*base.Module, int32, int32) int32
//go:linkname Fn3339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3339
func Fn3339(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn3427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3427
func Fn3427(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3428
func Fn3428(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3429 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3429
func Fn3429(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3432 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn3432
func Fn3432(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn3437
func Fn3437(*base.Module, int32, int32, int32) int32
//go:linkname Fn3439 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn3439
func Fn3439(*base.Module, int32, int32) int32
//go:linkname Fn3443 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3443
func Fn3443(*base.Module, int32, int32) int32
//go:linkname Fn3444 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn3444
func Fn3444(*base.Module, int32, int32) int32
//go:linkname Fn3446 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn3446
func Fn3446(*base.Module, int32, int32, int32) int32
//go:linkname Fn3457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3457
func Fn3457(*base.Module, int32) int32
//go:linkname Fn3459 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn3459
func Fn3459(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn3591
func Fn3591(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3649 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3649
func Fn3649(*base.Module, int32)
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3888
func Fn3888(*base.Module, int32, int32) int32
//go:linkname Fn3933 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn3933
func Fn3933(*base.Module, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4105
func Fn4105(*base.Module, int32) int32
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4117
func Fn4117(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4234 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4234
func Fn4234(*base.Module, int32, int32) int32
//go:linkname Fn4260 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4260
func Fn4260(*base.Module, int32, int32) int32
//go:linkname Fn4261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4261
func Fn4261(*base.Module, int32) int32
//go:linkname Fn4341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4341
func Fn4341(*base.Module, int32)
//go:linkname Fn4364 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4364
func Fn4364(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4368 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4368
func Fn4368(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn4518 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn4518
func Fn4518(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4522
func Fn4522(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4551 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4551
func Fn4551(*base.Module, int32, int32, int32) int32
//go:linkname Fn4585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4585
func Fn4585(*base.Module, int32) int32
//go:linkname Fn4587 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4587
func Fn4587(*base.Module, int32)
//go:linkname Fn4588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4588
func Fn4588(*base.Module, int32) int32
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
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4654
func Fn4654(*base.Module, int32, int32, int32)
//go:linkname Fn4657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4657
func Fn4657(*base.Module) int32
//go:linkname Fn4658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4658
func Fn4658(*base.Module, int32)
//go:linkname Fn4664 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn4664
func Fn4664(*base.Module, int32, int32) int32
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4669
func Fn4669(*base.Module, int32) int32
//go:linkname Fn4724 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4724
func Fn4724(*base.Module, int32, int32) int32
//go:linkname Fn4733 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4733
func Fn4733(*base.Module, int32) int32
//go:linkname Fn4741 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4741
func Fn4741(*base.Module, int32) int32
//go:linkname Fn4798 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4798
func Fn4798(*base.Module, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4941 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn4941
func Fn4941(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4953 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn4953
func Fn4953(*base.Module, int32, int32, int32) int32
//go:linkname Fn4954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4954
func Fn4954(*base.Module, int32, int32, int32) int32
//go:linkname Fn4956 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4956
func Fn4956(*base.Module, int32, int32, int32) int32
//go:linkname Fn5004 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn5004
func Fn5004(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5243 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn5243
func Fn5243(*base.Module, int32)
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5269 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5269
func Fn5269(*base.Module, int32, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5287 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5287
func Fn5287(*base.Module, int32) int32
//go:linkname Fn5288 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5288
func Fn5288(*base.Module, int32) int32
//go:linkname Fn5298 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5298
func Fn5298(*base.Module, int32, int32) int32
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5303 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5303
func Fn5303(*base.Module) int32
//go:linkname Fn5305 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn5305
func Fn5305(*base.Module, int32) int32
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
//go:linkname Fn5378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn5378
func Fn5378(*base.Module, int32, int32)
//go:linkname Fn5436 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5436
func Fn5436(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5520 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn5520
func Fn5520(*base.Module, int32, int32, int32) int32
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5587 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn5587
func Fn5587(*base.Module, int32) int32
//go:linkname Fn5698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5698
func Fn5698(*base.Module) int32
//go:linkname Fn5714 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5714
func Fn5714(*base.Module, int32)
//go:linkname Fn5715 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5715
func Fn5715(*base.Module, int32, int32) int32
//go:linkname Fn5767 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn5767
func Fn5767(*base.Module) int32
//go:linkname Fn5795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn5795
func Fn5795(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn5801 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn5801
func Fn5801(*base.Module, int32, int32, int32) int32
//go:linkname Fn5803 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5803
func Fn5803(*base.Module, int32, int32) int32
//go:linkname Fn5822 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn5822
func Fn5822(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5977 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5977
func Fn5977(*base.Module, int32, int32, int64) int32
//go:linkname Fn6056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn6056
func Fn6056(*base.Module, int32, int32) int32
//go:linkname Fn6058 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn6058
func Fn6058(*base.Module, int32, int32) int32
//go:linkname Fn6177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn6177
func Fn6177(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6365 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn6365
func Fn6365(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6618 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn6618
func Fn6618(*base.Module, int32, float64, float64)
//go:linkname Fn6621 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn6621
func Fn6621(*base.Module, int32, float64, float64)
//go:linkname Fn6624 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn6624
func Fn6624(*base.Module, int32, int32)
//go:linkname Fn6627 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn6627
func Fn6627(*base.Module, int32, float64, float64)
//go:linkname Fn6641 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn6641
func Fn6641(*base.Module, int32, float64, float64)
//go:linkname Fn6645 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn6645
func Fn6645(*base.Module, int32, float64, float64)
//go:linkname Fn6824 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn6824
func Fn6824(*base.Module, int32, int32, int32) int32
//go:linkname Fn7166 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn7166
func Fn7166(*base.Module, int32, int32, int32) int32
//go:linkname Fn7545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn7545
func Fn7545(*base.Module) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn7579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn7579
func Fn7579(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7580
func Fn7580(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7655 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn7655
func Fn7655(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7657
func Fn7657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7886 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn7886
func Fn7886(*base.Module, int32, int32) int64
//go:linkname Fn8141 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn8141
func Fn8141(*base.Module, int32, int32) int32
//go:linkname Fn8357 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn8357
func Fn8357(*base.Module, int32) int32
//go:linkname Fn8689 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8689
func Fn8689(*base.Module, int32, int32) int32
//go:linkname Fn8720 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn8720
func Fn8720(*base.Module, int32, int32) int32
//go:linkname Fn8761 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p6.Fn8761
func Fn8761(*base.Module, int32, int32)
//go:linkname Fn8878 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn8878
func Fn8878(*base.Module, int32) int32
//go:linkname Fn8881 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn8881
func Fn8881(*base.Module, int32, int32) int32
//go:linkname Fn8887 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn8887
func Fn8887(*base.Module, int32, int32) int32
//go:linkname Fn8927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn8927
func Fn8927(*base.Module, int32, int32) int32
//go:linkname Fn8928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn8928
func Fn8928(*base.Module, int32, int32, int32) int32
//go:linkname Fn8936 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8936
func Fn8936(*base.Module, int32) int64
//go:linkname Fn8938 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8938
func Fn8938(*base.Module, int32) int64
//go:linkname Fn8942 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn8942
func Fn8942(*base.Module, int32) int32
//go:linkname Fn8953 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p8.Fn8953
func Fn8953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9175 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9175
func Fn9175(*base.Module, int32, int32) int32
//go:linkname Fn9177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9177
func Fn9177(*base.Module, int32, int32) int32
//go:linkname Fn9189 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9189
func Fn9189(*base.Module, int32, int32, int32) int32
//go:linkname Fn9195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9195
func Fn9195(*base.Module, int32, int64, int32) int32
//go:linkname Fn9198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9198
func Fn9198(*base.Module, int32) int32
//go:linkname Fn9199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9199
func Fn9199(*base.Module, int32, int32) int32
//go:linkname Fn9205 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9205
func Fn9205(*base.Module, int32, int32) int32
//go:linkname Fn9206 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9206
func Fn9206(*base.Module, int32, int32, int32) int32
//go:linkname Fn9211 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9211
func Fn9211(*base.Module, int32) int32
//go:linkname Fn9215 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9215
func Fn9215(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9225 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn9225
func Fn9225(*base.Module, int32)
//go:linkname Fn9261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9261
func Fn9261(*base.Module)
//go:linkname Fn9306 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9306
func Fn9306(*base.Module, int32) int32
//go:linkname Fn9308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9308
func Fn9308(*base.Module, int32, int32)
//go:linkname Fn9320 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9320
func Fn9320(*base.Module, int32, int32) int32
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
//go:linkname Fn9344 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9344
func Fn9344(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9345 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9345
func Fn9345(*base.Module, int32, int32, int32)
//go:linkname Fn9377 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9377
func Fn9377(*base.Module, int32, int32) int32
//go:linkname Fn9415 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9415
func Fn9415(*base.Module, float64, float64) float64
//go:linkname Fn9417 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn9417
func Fn9417(*base.Module, float64, int32) int32
//go:linkname Fn9418 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9418
func Fn9418(*base.Module, float64, float64, int32) float64
//go:linkname Fn9442 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9442
func Fn9442(*base.Module, float64) float64
//go:linkname Fn9444 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9444
func Fn9444(*base.Module, float64, int32) float64
//go:linkname Fn9449 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9449
func Fn9449(*base.Module, float64) float64
//go:linkname Fn9469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn9469
func Fn9469(*base.Module, int32) int32
//go:linkname Fn9470 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn9470
func Fn9470(*base.Module, int32)
//go:linkname Fn9477 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9477
func Fn9477(*base.Module, int32) int32
//go:linkname Fn9478 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9478
func Fn9478(*base.Module, int32) int32
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9489
func Fn9489(*base.Module, int32, int32, int32) int32
//go:linkname Fn9496 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9496
func Fn9496(*base.Module, int32)
//go:linkname Fn9497 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9497
func Fn9497(*base.Module, int32, int32)
//go:linkname Fn9504 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9504
func Fn9504(*base.Module) int32
//go:linkname Fn9505 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn9505
func Fn9505(*base.Module)
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9523 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9523
func Fn9523(*base.Module, int32, int32, int32) int32
//go:linkname Fn9533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9533
func Fn9533(*base.Module, int32, int32) int32
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9534
func Fn9534(*base.Module, int32, int32) int32
//go:linkname Fn9535 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9535
func Fn9535(*base.Module, int32, int32) int32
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
//go:linkname Fn9555 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9555
func Fn9555(*base.Module, int32) int32
//go:linkname Fn9577 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn9577
func Fn9577(*base.Module, int32) int32
//go:linkname Fn9578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn9578
func Fn9578(*base.Module, int32) int32
//go:linkname Fn9581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9581
func Fn9581(*base.Module, int32)
//go:linkname Fn9582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9582
func Fn9582(*base.Module, int32, int32) int32
