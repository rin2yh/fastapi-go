//go:build !arm64 && !amd64

package p12

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2159 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4710 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p2.Fn4710
func Fn4710(*base.Module) int32
//go:linkname Fn4712 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4712
func Fn4712(*base.Module) int32
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4738 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4760 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4760
func Fn4760(*base.Module, int32)
//go:linkname Fn4763 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4763
func Fn4763(*base.Module, int32, int32, int32)
//go:linkname Fn4821 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4821
func Fn4821(*base.Module, int32)
//go:linkname Fn8544 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8544
func Fn8544(*base.Module, int32)
//go:linkname Fn8563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn8563
func Fn8563(*base.Module)
//go:linkname Fn8564 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8564
func Fn8564(*base.Module, int32)
//go:linkname Fn8565 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8565
func Fn8565(*base.Module, int32, int32)
//go:linkname Fn8566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8570
func Fn8570(*base.Module, int32)
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8571
func Fn8571(*base.Module, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8616 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8616
func Fn8616(*base.Module, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8648
func Fn8648(*base.Module, int32, int32) int32
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn8782 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8782
func Fn8782(*base.Module)
//go:linkname Fn8801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8801
func Fn8801(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8810 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn8810
func Fn8810(*base.Module, int32, int32)
//go:linkname Fn8818 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn8818
func Fn8818(*base.Module) int32
//go:linkname Fn8865 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8865
func Fn8865(*base.Module, int32)
//go:linkname Fn8868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8868
func Fn8868(*base.Module, int32)
//go:linkname Fn8981 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn8981
func Fn8981(*base.Module, int32, int32)
//go:linkname Fn9035 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9035
func Fn9035(*base.Module, int32)
//go:linkname Fn9145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn9145
func Fn9145(*base.Module, int32, int32, int32)
//go:linkname Fn9185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9185
func Fn9185(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9226 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn9226
func Fn9226(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9228 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9228
func Fn9228(*base.Module, int32, int32)
//go:linkname Fn9229 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn9229
func Fn9229(*base.Module, int32, int32)
//go:linkname Fn9230 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9230
func Fn9230(*base.Module, int32, int32)
//go:linkname Fn9338 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn9338
func Fn9338(*base.Module, int32, int32, int32)
//go:linkname Fn9344 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9344
func Fn9344(*base.Module, int32, int32, int32)
//go:linkname Fn9345 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9345
func Fn9345(*base.Module, int32, int32, int32)
//go:linkname Fn9425 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9425
func Fn9425(*base.Module, int32, int32, int32)
//go:linkname Fn9428 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn9428
func Fn9428(*base.Module, int32, int32, int32)
//go:linkname Fn9431 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn9431
func Fn9431(*base.Module, int32, int32)
//go:linkname Fn9433 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn9433
func Fn9433(*base.Module, int32, int32, int32)
//go:linkname Fn9434 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9434
func Fn9434(*base.Module, int32, int32)
//go:linkname Fn9436 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn9436
func Fn9436(*base.Module, int32, int32)
//go:linkname Fn9443 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn9443
func Fn9443(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9444 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn9444
func Fn9444(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9445 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn9445
func Fn9445(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9446 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn9446
func Fn9446(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9447 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn9447
func Fn9447(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9448 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn9448
func Fn9448(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9449 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn9449
func Fn9449(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9450 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn9450
func Fn9450(*base.Module, int32, int32, int32)
//go:linkname Fn9451 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn9451
func Fn9451(*base.Module, int32, int32, int32)
//go:linkname Fn9455 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn9455
func Fn9455(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9456 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn9456
func Fn9456(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9457 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn9457
func Fn9457(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9458 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn9458
func Fn9458(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9459 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn9459
func Fn9459(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p27.Fn9460
func Fn9460(*base.Module, int32, int32)
//go:linkname Fn9462 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn9462
func Fn9462(*base.Module, int32, int32, int32)
//go:linkname Fn9463 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn9463
func Fn9463(*base.Module, int32, int32, int32)
//go:linkname Fn9464 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn9464
func Fn9464(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9466 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn9466
func Fn9466(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9468 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9468
func Fn9468(*base.Module, int32, int32, int32)
//go:linkname Fn9470 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn9470
func Fn9470(*base.Module, int32, int32, int32)
//go:linkname Fn9471 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn9471
func Fn9471(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9475 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn9475
func Fn9475(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9476 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn9476
func Fn9476(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9479 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn9479
func Fn9479(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn9480
func Fn9480(*base.Module, int32, int32)
//go:linkname Fn9535 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn9535
func Fn9535(*base.Module, int32, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10386 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn10386
func Fn10386(*base.Module, int32, int32)
//go:linkname Fn10389 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn10389
func Fn10389(*base.Module, int32, int32, int32)
//go:linkname Fn10559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn10559
func Fn10559(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn10563
func Fn10563(*base.Module, int32, int32)
//go:linkname Fn10584 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn10584
func Fn10584(*base.Module, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11390 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn11390
func Fn11390(*base.Module, int32) int32
//go:linkname Fn11391 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11391
func Fn11391(*base.Module, int32)
//go:linkname Fn11401 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn11401
func Fn11401(*base.Module, int32)
//go:linkname Fn11402 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn11402
func Fn11402(*base.Module, int32)
//go:linkname Fn11403 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn11403
func Fn11403(*base.Module) int32
//go:linkname Fn11404 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn11404
func Fn11404(*base.Module, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn11405
func Fn11405(*base.Module, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn12722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12730 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
