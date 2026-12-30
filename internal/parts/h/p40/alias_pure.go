//go:build !arm64 && !amd64

package p40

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
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn117 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn117
func Fn117(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn118 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn191 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn191
func Fn191(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn209 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn209
func Fn209(*base.Module, int32) int32
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn242 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn242
func Fn242(*base.Module, int32) int32
//go:linkname Fn243 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn243
func Fn243(*base.Module, int32)
//go:linkname Fn255 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn255
func Fn255(*base.Module, int32) int32
//go:linkname Fn257 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn257
func Fn257(*base.Module, int32)
//go:linkname Fn258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn258
func Fn258(*base.Module, int32) int32
//go:linkname Fn281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn281
func Fn281(*base.Module, int32)
//go:linkname Fn307 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn307
func Fn307(*base.Module, int32) int32
//go:linkname Fn372 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn372
func Fn372(*base.Module, int32) int32
//go:linkname Fn374 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn374
func Fn374(*base.Module, int32) int32
//go:linkname Fn395 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn395
func Fn395(*base.Module, int32) int32
//go:linkname Fn440 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn440
func Fn440(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn441 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn441
func Fn441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn485 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn485
func Fn485(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn508 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn508
func Fn508(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn512
func Fn512(*base.Module, int32, int32, int32) int32
//go:linkname Fn519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn519
func Fn519(*base.Module, int32)
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn533
func Fn533(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn540
func Fn540(*base.Module, int32, int32, int32) int32
//go:linkname Fn581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn581
func Fn581(*base.Module, int32) int32
//go:linkname Fn590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn590
func Fn590(*base.Module, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn790 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn790
func Fn790(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn888
func Fn888(*base.Module, int32) int32
//go:linkname Fn889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn889
func Fn889(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn899 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn899
func Fn899(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn900
func Fn900(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn901 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn901
func Fn901(*base.Module, int32, int32, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn909 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn909
func Fn909(*base.Module, int32, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn913 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn913
func Fn913(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1182 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1182
func Fn1182(*base.Module, int32, int32) int32
//go:linkname Fn1211 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1211
func Fn1211(*base.Module, int32, int32) int32
//go:linkname Fn1217 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1217
func Fn1217(*base.Module, int32, int32) int32
//go:linkname Fn1223 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn1223
func Fn1223(*base.Module, int32, int32) int32
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1387 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn1387
func Fn1387(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1510
func Fn1510(*base.Module, int32) int32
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
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1840 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1840
func Fn1840(*base.Module, int32, int32) float64
//go:linkname Fn1854 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1854
func Fn1854(*base.Module, int32, int32) int32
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
//go:linkname Fn1939 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1939
func Fn1939(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1942 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn1942
func Fn1942(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1946
func Fn1946(*base.Module, int32, int32, int32) int32
//go:linkname Fn1954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1954
func Fn1954(*base.Module, int32, int32, int32) int32
//go:linkname Fn1964 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1964
func Fn1964(*base.Module, int32, int32, int32) int32
//go:linkname Fn1967 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn1967
func Fn1967(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1983 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn1983
func Fn1983(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2029 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2029
func Fn2029(*base.Module, int32, int32) int32
//go:linkname Fn2030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2030
func Fn2030(*base.Module, int32, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2054
func Fn2054(*base.Module, int32, int32)
//go:linkname Fn2065 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2065
func Fn2065(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn2162
func Fn2162(*base.Module, int32, int32) int32
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2277
func Fn2277(*base.Module, int32) int32
//go:linkname Fn2281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2281
func Fn2281(*base.Module, int32) int32
//go:linkname Fn2318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2318
func Fn2318(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2328
func Fn2328(*base.Module, int32) int32
//go:linkname Fn2333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2333
func Fn2333(*base.Module, int32) int32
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
//go:linkname Fn2373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2373
func Fn2373(*base.Module, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2411 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2411
func Fn2411(*base.Module, int32, int32) int32
//go:linkname Fn2428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn2428
func Fn2428(*base.Module, int32)
//go:linkname Fn2459 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2459
func Fn2459(*base.Module) int32
//go:linkname Fn2466 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn2466
func Fn2466(*base.Module, int32, int32)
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
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2591
func Fn2591(*base.Module, int32, int32) int32
//go:linkname Fn2603 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn2603
func Fn2603(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn2636 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn2636
func Fn2636(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2682 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2682
func Fn2682(*base.Module, int32) int32
//go:linkname Fn2689 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2689
func Fn2689(*base.Module, int32, int32) int32
//go:linkname Fn2800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2800
func Fn2800(*base.Module, int32, int32) int32
//go:linkname Fn2836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2836
func Fn2836(*base.Module, int32) int32
//go:linkname Fn2857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2857
func Fn2857(*base.Module, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2882
func Fn2882(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2928
func Fn2928(*base.Module, int32) int32
//go:linkname Fn2962 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn2962
func Fn2962(*base.Module, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3244 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn3244
func Fn3244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn3296
func Fn3296(*base.Module, int32, int32) int32
//go:linkname Fn3308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3310
func Fn3310(*base.Module, int32) int32
//go:linkname Fn3312 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3312
func Fn3312(*base.Module, int32, int32, int32) int32
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3440 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn3440
func Fn3440(*base.Module, int32, int32) int32
//go:linkname Fn3447 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3447
func Fn3447(*base.Module, int32, int32) int32
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3794 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3794
func Fn3794(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3796 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3796
func Fn3796(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3888
func Fn3888(*base.Module, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4015 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p1.Fn4015
func Fn4015(*base.Module, int32, int32, int32) int32
//go:linkname Fn4131 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn4131
func Fn4131(*base.Module, int32) int32
//go:linkname Fn4341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4341
func Fn4341(*base.Module, int32)
//go:linkname Fn4372 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4372
func Fn4372(*base.Module, int32, int32, int32) int32
//go:linkname Fn4382 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4382
func Fn4382(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4383 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4383
func Fn4383(*base.Module, int32, int32) int32
//go:linkname Fn4384 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn4384
func Fn4384(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4385 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4385
func Fn4385(*base.Module, int32, int32, int32) int32
//go:linkname Fn4399 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn4399
func Fn4399(*base.Module, int32, int32) int32
//go:linkname Fn4411 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn4411
func Fn4411(*base.Module, int32) int32
//go:linkname Fn4415 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn4415
func Fn4415(*base.Module, int32, int32) int32
//go:linkname Fn4418 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn4418
func Fn4418(*base.Module, int32, int32) int32
//go:linkname Fn4421 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4421
func Fn4421(*base.Module, int32)
//go:linkname Fn4422 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4422
func Fn4422(*base.Module, int32)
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
//go:linkname Fn4465 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4465
func Fn4465(*base.Module, int32)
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
//go:linkname Fn4489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4489
func Fn4489(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4492
func Fn4492(*base.Module) int32
//go:linkname Fn4493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4493
func Fn4493(*base.Module) int32
//go:linkname Fn4495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4495
func Fn4495(*base.Module, int32, int32, int32) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4508 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4508
func Fn4508(*base.Module, int32, int32, int32) int32
//go:linkname Fn4518 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn4518
func Fn4518(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4521 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4521
func Fn4521(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn4590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4590
func Fn4590(*base.Module, int32, int32) int32
//go:linkname Fn4600 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn4600
func Fn4600(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4654
func Fn4654(*base.Module, int32, int32, int32)
//go:linkname Fn4660 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn4660
func Fn4660(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4669
func Fn4669(*base.Module, int32) int32
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn4723
func Fn4723(*base.Module, int32, int32, int32) int32
//go:linkname Fn4726 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4726
func Fn4726(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4730 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4730
func Fn4730(*base.Module, int32)
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4802 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn4802
func Fn4802(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5066 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5066
func Fn5066(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn5130 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5130
func Fn5130(*base.Module, int32, int32) int32
//go:linkname Fn5134 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5134
func Fn5134(*base.Module, int32, int32, int32) int32
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5277
func Fn5277(*base.Module, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5284 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5284
func Fn5284(*base.Module, int32)
//go:linkname Fn5290 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5290
func Fn5290(*base.Module, int32) int32
//go:linkname Fn5291 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5291
func Fn5291(*base.Module, int32) int32
//go:linkname Fn5298 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5298
func Fn5298(*base.Module, int32, int32) int32
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5303 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5303
func Fn5303(*base.Module) int32
//go:linkname Fn5304 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5304
func Fn5304(*base.Module, int64) int32
//go:linkname Fn5312 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5312
func Fn5312(*base.Module, int32)
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn5332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5332
func Fn5332(*base.Module, int32) int32
//go:linkname Fn5336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5336
func Fn5336(*base.Module) int32
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5362
func Fn5362(*base.Module) int32
//go:linkname Fn5457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5457
func Fn5457(*base.Module, int64, int32) int32
//go:linkname Fn5526 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn5526
func Fn5526(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5532 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5532
func Fn5532(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5698
func Fn5698(*base.Module) int32
//go:linkname Fn5711 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5711
func Fn5711(*base.Module) int32
//go:linkname Fn5712 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5712
func Fn5712(*base.Module, int32)
//go:linkname Fn5864 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn5864
func Fn5864(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn6239
func Fn6239(*base.Module, int64, int64, int32) int32
//go:linkname Fn6240 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn6240
func Fn6240(*base.Module, int32, int64, int32) int32
//go:linkname Fn6241 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn6241
func Fn6241(*base.Module, int32, int32) int32
//go:linkname Fn6926 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn6926
func Fn6926(*base.Module, int32, int32) int32
//go:linkname Fn6951 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn6951
func Fn6951(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7265 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn7265
func Fn7265(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn7308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn7308
func Fn7308(*base.Module, int32, int32, int32) int32
//go:linkname Fn7580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7580
func Fn7580(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7598 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn7598
func Fn7598(*base.Module, int32, int32, int32, int32)
//go:linkname Fn7606 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7606
func Fn7606(*base.Module, int32, int32) int32
//go:linkname Fn7609 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn7609
func Fn7609(*base.Module, int32) int32
//go:linkname Fn7610 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn7610
func Fn7610(*base.Module, int32, int32, int32) int32
//go:linkname Fn7614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn7614
func Fn7614(*base.Module, int32) int32
//go:linkname Fn7984 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn7984
func Fn7984(*base.Module, int32, int32) int32
//go:linkname Fn7988 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn7988
func Fn7988(*base.Module, int32, int32) int32
//go:linkname Fn8033 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn8033
func Fn8033(*base.Module, int32) int64
//go:linkname Fn8929 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn8929
func Fn8929(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9177
func Fn9177(*base.Module, int32, int32) int32
//go:linkname Fn9202 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9202
func Fn9202(*base.Module, int32, int64) int32
//go:linkname Fn9210 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9210
func Fn9210(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn9212 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9212
func Fn9212(*base.Module, int32, int32) int32
//go:linkname Fn9337 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9337
func Fn9337(*base.Module, int32, int32) int32
//go:linkname Fn9398 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9398
func Fn9398(*base.Module, int32, int32) int32
//go:linkname Fn9404 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn9404
func Fn9404(*base.Module, int32, int32) int32
//go:linkname Fn9437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9437
func Fn9437(*base.Module, float64, int32) float64
//go:linkname Fn9450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9450
func Fn9450(*base.Module, float64, int32) float64
//go:linkname Fn9457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn9457
func Fn9457(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn9469
func Fn9469(*base.Module, int32) int32
//go:linkname Fn9470 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn9470
func Fn9470(*base.Module, int32)
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9495
func Fn9495(*base.Module, int32) int32
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
//go:linkname Fn9533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9533
func Fn9533(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn9578
func Fn9578(*base.Module, int32) int32
