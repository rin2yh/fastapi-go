//go:build !arm64 && !amd64

package p7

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
//go:linkname Fn73 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn73
func Fn73(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn79 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn79
func Fn79(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn98 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn98
func Fn98(*base.Module, int32, int32, int32) int32
//go:linkname Fn110 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn114 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn114
func Fn114(*base.Module, int32, int32, int32) int32
//go:linkname Fn142 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn249
func Fn249(*base.Module, int32) int32
//go:linkname Fn412 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn412
func Fn412(*base.Module, int32) int32
//go:linkname Fn426 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn434 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn434
func Fn434(*base.Module, int32) int32
//go:linkname Fn435 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn435
func Fn435(*base.Module, int32) int32
//go:linkname Fn454 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn454
func Fn454(*base.Module, int32) int32
//go:linkname Fn455 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn455
func Fn455(*base.Module, int32) int32
//go:linkname Fn456 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn456
func Fn456(*base.Module, int32, int32, int32) int32
//go:linkname Fn457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn457
func Fn457(*base.Module, int32) int32
//go:linkname Fn458 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn458
func Fn458(*base.Module, int32, int32) int32
//go:linkname Fn485 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn485
func Fn485(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn540
func Fn540(*base.Module, int32, int32, int32) int32
//go:linkname Fn547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn547
func Fn547(*base.Module, int32, int32) int32
//go:linkname Fn548 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn548
func Fn548(*base.Module, int32, int32) int32
//go:linkname Fn554 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn554
func Fn554(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn573 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn573
func Fn573(*base.Module, int32) int32
//go:linkname Fn629 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn629
func Fn629(*base.Module, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn922 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn922
func Fn922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1423 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1423
func Fn1423(*base.Module, int32, int32, int32) int32
//go:linkname Fn1703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn1703
func Fn1703(*base.Module, int32, int32, int32) int32
//go:linkname Fn1708 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn1708
func Fn1708(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1954
func Fn1954(*base.Module, int32, int32, int32) int32
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2333
func Fn2333(*base.Module, int32) int32
//go:linkname Fn2340 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2340
func Fn2340(*base.Module, int32, int32, int32) int32
//go:linkname Fn2345 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2345
func Fn2345(*base.Module, int32) int32
//go:linkname Fn2349 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2349
func Fn2349(*base.Module, int32, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2579
func Fn2579(*base.Module, int32) int32
//go:linkname Fn2580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2580
func Fn2580(*base.Module, int32, int32) int32
//go:linkname Fn2581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2581
func Fn2581(*base.Module, int32, int32) int32
//go:linkname Fn2582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2582
func Fn2582(*base.Module, int32)
//go:linkname Fn2682 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2682
func Fn2682(*base.Module, int32) int32
//go:linkname Fn3271 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3271
func Fn3271(*base.Module, int32) int32
//go:linkname Fn3272 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3272
func Fn3272(*base.Module, int32) int32
//go:linkname Fn3297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3297
func Fn3297(*base.Module, int32, int32) int32
//go:linkname Fn3308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3310
func Fn3310(*base.Module, int32) int32
//go:linkname Fn3316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn3316
func Fn3316(*base.Module, int32, int32, int32) int32
//go:linkname Fn3356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn3356
func Fn3356(*base.Module, int32, int32, int32) int32
//go:linkname Fn3457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3457
func Fn3457(*base.Module, int32) int32
//go:linkname Fn3727 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3727
func Fn3727(*base.Module, int32, int32) int32
//go:linkname Fn3735 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3735
func Fn3735(*base.Module, int32, int32) int32
//go:linkname Fn3772 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn3772
func Fn3772(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3773 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3773
func Fn3773(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3807 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3807
func Fn3807(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3813 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3813
func Fn3813(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3888
func Fn3888(*base.Module, int32, int32) int32
//go:linkname Fn3889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3889
func Fn3889(*base.Module, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4454 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4454
func Fn4454(*base.Module, int32, int32, int32) int32
//go:linkname Fn4467 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4467
func Fn4467(*base.Module, int32, int32)
//go:linkname Fn4469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4469
func Fn4469(*base.Module) int32
//go:linkname Fn4470 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4470
func Fn4470(*base.Module, int32, int32) int32
//go:linkname Fn4474 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4474
func Fn4474(*base.Module, int32) int32
//go:linkname Fn4479 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4479
func Fn4479(*base.Module)
//go:linkname Fn4493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4493
func Fn4493(*base.Module) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn4530
func Fn4530(*base.Module, int32) int32
//go:linkname Fn4531 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4531
func Fn4531(*base.Module, int32) int32
//go:linkname Fn4532 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn4532
func Fn4532(*base.Module, int32) int32
//go:linkname Fn4533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4533
func Fn4533(*base.Module, int32, int32, int32) int32
//go:linkname Fn4534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn4534
func Fn4534(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4535 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4535
func Fn4535(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4536 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4536
func Fn4536(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4538 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4538
func Fn4538(*base.Module, int32, int32) int32
//go:linkname Fn4541 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn4541
func Fn4541(*base.Module, int32) int32
//go:linkname Fn4590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4590
func Fn4590(*base.Module, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn4723
func Fn4723(*base.Module, int32, int32, int32) int32
//go:linkname Fn4730 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4730
func Fn4730(*base.Module, int32)
//go:linkname Fn4732 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4732
func Fn4732(*base.Module, int32) int32
//go:linkname Fn4741 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4741
func Fn4741(*base.Module, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn5228
func Fn5228(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5246 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5246
func Fn5246(*base.Module, int32) int32
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn5734 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn5734
func Fn5734(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9501
func Fn9501(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9516
func Fn9516(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9534
func Fn9534(*base.Module, int32, int32) int32
