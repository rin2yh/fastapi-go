//go:build !arm64 && !amd64

package p20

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
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn88 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn97 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn97
func Fn97(*base.Module, int32, int32) int32
//go:linkname Fn111 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn111
func Fn111(*base.Module, int32, int32, int32) int32
//go:linkname Fn118 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn119 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn119
func Fn119(*base.Module, int32, int32, int32) int32
//go:linkname Fn122 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn122
func Fn122(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn242 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn242
func Fn242(*base.Module, int32) int32
//go:linkname Fn243 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn243
func Fn243(*base.Module, int32)
//go:linkname Fn289 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn289
func Fn289(*base.Module, int32) int32
//go:linkname Fn307 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn307
func Fn307(*base.Module, int32) int32
//go:linkname Fn308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn308
func Fn308(*base.Module, int32)
//go:linkname Fn309 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn309
func Fn309(*base.Module, int32)
//go:linkname Fn332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn332
func Fn332(*base.Module, int32) int32
//go:linkname Fn333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn333
func Fn333(*base.Module, int32) int32
//go:linkname Fn334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn334
func Fn334(*base.Module, int32) int32
//go:linkname Fn336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn336
func Fn336(*base.Module, int32) int32
//go:linkname Fn337 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn337
func Fn337(*base.Module, int32) int32
//go:linkname Fn339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn339
func Fn339(*base.Module, int32) int32
//go:linkname Fn340 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn340
func Fn340(*base.Module, int32) int32
//go:linkname Fn341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn341
func Fn341(*base.Module, int32) int32
//go:linkname Fn342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn342
func Fn342(*base.Module, int32) int32
//go:linkname Fn343 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn343
func Fn343(*base.Module, int32) int32
//go:linkname Fn344 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn344
func Fn344(*base.Module, int32) int32
//go:linkname Fn372 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn372
func Fn372(*base.Module, int32) int32
//go:linkname Fn380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn380
func Fn380(*base.Module, int32) int32
//go:linkname Fn381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn381
func Fn381(*base.Module, int32) int32
//go:linkname Fn382 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn382
func Fn382(*base.Module, int32) int32
//go:linkname Fn384 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn384
func Fn384(*base.Module, int32) int32
//go:linkname Fn385 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn385
func Fn385(*base.Module, int32) int32
//go:linkname Fn387 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn387
func Fn387(*base.Module, int32) int32
//go:linkname Fn388 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn388
func Fn388(*base.Module, int32) int32
//go:linkname Fn389 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn389
func Fn389(*base.Module, int32) int32
//go:linkname Fn390 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn390
func Fn390(*base.Module, int32) int32
//go:linkname Fn391 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn391
func Fn391(*base.Module, int32) int32
//go:linkname Fn395 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn395
func Fn395(*base.Module, int32) int32
//go:linkname Fn451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn451
func Fn451(*base.Module, int32, int32) int32
//go:linkname Fn485 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn485
func Fn485(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn490 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn490
func Fn490(*base.Module, int32)
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn508 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn508
func Fn508(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn519
func Fn519(*base.Module, int32)
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn537 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn537
func Fn537(*base.Module, int32, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn610 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn610
func Fn610(*base.Module, int32, int32) int32
//go:linkname Fn670 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn670
func Fn670(*base.Module, int32, int32) int32
//go:linkname Fn673 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn673
func Fn673(*base.Module, int32, int32) int32
//go:linkname Fn770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn770
func Fn770(*base.Module, int32, int32) int32
//go:linkname Fn778 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn778
func Fn778(*base.Module, int32, int32) int32
//go:linkname Fn816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn816
func Fn816(*base.Module, int32, int32) int32
//go:linkname Fn888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn888
func Fn888(*base.Module, int32) int32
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
//go:linkname Fn1056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1056
func Fn1056(*base.Module, int32) int32
//go:linkname Fn1211 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1211
func Fn1211(*base.Module, int32, int32) int32
//go:linkname Fn1217 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1217
func Fn1217(*base.Module, int32, int32) int32
//go:linkname Fn1223 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn1223
func Fn1223(*base.Module, int32, int32) int32
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1423 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1423
func Fn1423(*base.Module, int32, int32, int32) int32
//go:linkname Fn1424 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1424
func Fn1424(*base.Module, int32, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1554 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn1554
func Fn1554(*base.Module, int32, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1700
func Fn1700(*base.Module, int32, int32) int32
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
//go:linkname Fn1809 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1809
func Fn1809(*base.Module, int32) int32
//go:linkname Fn1811 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1811
func Fn1811(*base.Module, int64) int32
//go:linkname Fn1927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1927
func Fn1927(*base.Module) int32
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
//go:linkname Fn1961 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1961
func Fn1961(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1962 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1962
func Fn1962(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1964 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1964
func Fn1964(*base.Module, int32, int32, int32) int32
//go:linkname Fn1988 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn1988
func Fn1988(*base.Module, int32, int32, int32) int32
//go:linkname Fn1993 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn1993
func Fn1993(*base.Module, int32) int32
//go:linkname Fn2060 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn2060
func Fn2060(*base.Module, int32, int32) int32
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2328
func Fn2328(*base.Module, int32) int32
//go:linkname Fn2333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2333
func Fn2333(*base.Module, int32) int32
//go:linkname Fn2334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2334
func Fn2334(*base.Module, int32) int32
//go:linkname Fn2336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn2336
func Fn2336(*base.Module, int32) int32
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
//go:linkname Fn2363 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2363
func Fn2363(*base.Module, int32) int32
//go:linkname Fn2373 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2373
func Fn2373(*base.Module, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2414 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2414
func Fn2414(*base.Module, int32) int32
//go:linkname Fn2427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2427
func Fn2427(*base.Module, int32, int32, int32)
//go:linkname Fn2428 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn2428
func Fn2428(*base.Module, int32)
//go:linkname Fn2436 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2436
func Fn2436(*base.Module, int32, int32)
//go:linkname Fn2449 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn2449
func Fn2449(*base.Module, int32) int32
//go:linkname Fn2486 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2486
func Fn2486(*base.Module, int32, int32) int32
//go:linkname Fn2487 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn2487
func Fn2487(*base.Module, int32, int32)
//go:linkname Fn2489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn2489
func Fn2489(*base.Module, int32, int32)
//go:linkname Fn2512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn2512
func Fn2512(*base.Module, int32)
//go:linkname Fn2518 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn2518
func Fn2518(*base.Module, int32, int32) int32
//go:linkname Fn2520 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn2520
func Fn2520(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2526 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn2526
func Fn2526(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2527 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn2527
func Fn2527(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn2585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2585
func Fn2585(*base.Module, int32) int32
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2663 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2663
func Fn2663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2687 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2687
func Fn2687(*base.Module, int32, int32) int32
//go:linkname Fn2691 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2691
func Fn2691(*base.Module, int32, int32) int32
//go:linkname Fn2800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2800
func Fn2800(*base.Module, int32, int32) int32
//go:linkname Fn2836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2836
func Fn2836(*base.Module, int32) int32
//go:linkname Fn2854 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2854
func Fn2854(*base.Module, int32)
//go:linkname Fn2863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2863
func Fn2863(*base.Module, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2884 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2884
func Fn2884(*base.Module, int32) int32
//go:linkname Fn2931 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn2931
func Fn2931(*base.Module, int32, int32)
//go:linkname Fn2995 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn3009 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3009
func Fn3009(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3010 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn3010
func Fn3010(*base.Module, int32, int32) int32
//go:linkname Fn3231 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn3231
func Fn3231(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn3236
func Fn3236(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3237 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3237
func Fn3237(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn3290 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3290
func Fn3290(*base.Module) int32
//go:linkname Fn3295 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn3295
func Fn3295(*base.Module, int32) int32
//go:linkname Fn3296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn3296
func Fn3296(*base.Module, int32, int32) int32
//go:linkname Fn3297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3297
func Fn3297(*base.Module, int32, int32) int32
//go:linkname Fn3299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3299
func Fn3299(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn3305 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn3305
func Fn3305(*base.Module, int32, int32) int32
//go:linkname Fn3308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3310
func Fn3310(*base.Module, int32) int32
//go:linkname Fn3316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn3316
func Fn3316(*base.Module, int32, int32, int32) int32
//go:linkname Fn3319 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn3319
func Fn3319(*base.Module, int32, int32, int32) int32
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3335 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn3335
func Fn3335(*base.Module, int32) int32
//go:linkname Fn3342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn3342
func Fn3342(*base.Module, int32, int32, int32) int32
//go:linkname Fn3365 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn3365
func Fn3365(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3366 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn3366
func Fn3366(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn3367 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3367
func Fn3367(*base.Module, int32, int32) int32
//go:linkname Fn3378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3378
func Fn3378(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3380
func Fn3380(*base.Module, int32, int32) int32
//go:linkname Fn3381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3381
func Fn3381(*base.Module, int32) int32
//go:linkname Fn3391 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3391
func Fn3391(*base.Module, int32, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3438 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3438
func Fn3438(*base.Module, int32, int32, int32, int32)
//go:linkname Fn3457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3457
func Fn3457(*base.Module, int32) int32
//go:linkname Fn3589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn3589
func Fn3589(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn3590
func Fn3590(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn3591
func Fn3591(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3643 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3643
func Fn3643(*base.Module, int32, int32) int32
//go:linkname Fn3700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn3700
func Fn3700(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3727 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3727
func Fn3727(*base.Module, int32, int32) int32
//go:linkname Fn3777 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3777
func Fn3777(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3794 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3794
func Fn3794(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4010 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4010
func Fn4010(*base.Module, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4105
func Fn4105(*base.Module, int32) int32
//go:linkname Fn4126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4126
func Fn4126(*base.Module, int32) int32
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
//go:linkname Fn4473 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4473
func Fn4473(*base.Module, int32, int32) int32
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
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4518 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn4518
func Fn4518(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4657
func Fn4657(*base.Module) int32
//go:linkname Fn4658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4658
func Fn4658(*base.Module, int32)
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4669
func Fn4669(*base.Module, int32) int32
//go:linkname Fn4741 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4741
func Fn4741(*base.Module, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4869 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4869
func Fn4869(*base.Module, int32)
//go:linkname Fn4870 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4870
func Fn4870(*base.Module, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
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
//go:linkname Fn5181 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn5181
func Fn5181(*base.Module, int32, int32, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5246 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5246
func Fn5246(*base.Module, int32) int32
//go:linkname Fn5249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p2.Fn5249
func Fn5249(*base.Module, int32, int32, int32)
//go:linkname Fn5269 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5269
func Fn5269(*base.Module, int32, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn5336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5336
func Fn5336(*base.Module) int32
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5362
func Fn5362(*base.Module) int32
//go:linkname Fn5433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5433
func Fn5433(*base.Module, int64) int64
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5698
func Fn5698(*base.Module) int32
//go:linkname Fn5713 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5713
func Fn5713(*base.Module, int32, int64, int32) int32
//go:linkname Fn5715 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5715
func Fn5715(*base.Module, int32, int32) int32
//go:linkname Fn5735 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p4.Fn5735
func Fn5735(*base.Module, int32, int32, int32) int32
//go:linkname Fn5795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn5795
func Fn5795(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn5818 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5818
func Fn5818(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5821 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5821
func Fn5821(*base.Module)
//go:linkname Fn5823 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5823
func Fn5823(*base.Module, int32, int32) int32
//go:linkname Fn5858 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn5858
func Fn5858(*base.Module, int32, int32, int32) int32
//go:linkname Fn7545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn7545
func Fn7545(*base.Module) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn7886 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn7886
func Fn7886(*base.Module, int32, int32) int64
//go:linkname Fn8014 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn8014
func Fn8014(*base.Module, int32, int64, int32) int64
//go:linkname Fn8015 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn8015
func Fn8015(*base.Module, int32, int32, int32) int32
//go:linkname Fn8089 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn8089
func Fn8089(*base.Module, int32, int32, int32) int32
//go:linkname Fn8090 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn8090
func Fn8090(*base.Module, int32, int32, int32) int32
//go:linkname Fn8092 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn8092
func Fn8092(*base.Module, int32) int32
//go:linkname Fn8797 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn8797
func Fn8797(*base.Module, int32, int32)
//go:linkname Fn8972 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn8972
func Fn8972(*base.Module, int32, int32)
//go:linkname Fn8973 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn8973
func Fn8973(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9071 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9071
func Fn9071(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9073 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn9073
func Fn9073(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9074 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn9074
func Fn9074(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9075 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn9075
func Fn9075(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9077 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn9077
func Fn9077(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9110 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn9110
func Fn9110(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9132 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9132
func Fn9132(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9138 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn9138
func Fn9138(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9168 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9168
func Fn9168(*base.Module) int32
//go:linkname Fn9169 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9169
func Fn9169(*base.Module, int32)
//go:linkname Fn9187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9187
func Fn9187(*base.Module, int32) int32
//go:linkname Fn9261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9261
func Fn9261(*base.Module)
//go:linkname Fn9306 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9306
func Fn9306(*base.Module, int32) int32
//go:linkname Fn9309 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn9309
func Fn9309(*base.Module, int32, int32, int32) int32
//go:linkname Fn9313 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9313
func Fn9313(*base.Module)
//go:linkname Fn9315 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9315
func Fn9315(*base.Module, int32)
//go:linkname Fn9331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9331
func Fn9331(*base.Module, int32) int32
//go:linkname Fn9332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9332
func Fn9332(*base.Module, int32, int32) int32
//go:linkname Fn9342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9342
func Fn9342(*base.Module) int32
//go:linkname Fn9399 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9399
func Fn9399(*base.Module, int32) int32
//go:linkname Fn9400 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9400
func Fn9400(*base.Module) int32
//go:linkname Fn9404 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn9404
func Fn9404(*base.Module, int32, int32) int32
//go:linkname Fn9475 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn9475
func Fn9475(*base.Module, int32) int32
//go:linkname Fn9476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn9476
func Fn9476(*base.Module)
//go:linkname Fn9489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9489
func Fn9489(*base.Module, int32, int32, int32) int32
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9501
func Fn9501(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9518 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9518
func Fn9518(*base.Module, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
//go:linkname Fn9533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9533
func Fn9533(*base.Module, int32, int32) int32
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9534
func Fn9534(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9542 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9542
func Fn9542(*base.Module, int32, int32, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
//go:linkname Fn9572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn9572
func Fn9572(*base.Module, int32, int32, int32) int32
