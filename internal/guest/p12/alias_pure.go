//go:build !arm64 && !amd64

package p12

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn501 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn524 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2159 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4396 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4710 github.com/rin2yh/fastapi-go/internal/guest/p2.Fn4710
func Fn4710(*base.Module) int32
//go:linkname Fn4712 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4712
func Fn4712(*base.Module) int32
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4738 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4760 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4760
func Fn4760(*base.Module, int32)
//go:linkname Fn4763 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4763
func Fn4763(*base.Module, int32, int32, int32)
//go:linkname Fn4821 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4821
func Fn4821(*base.Module, int32)
//go:linkname Fn8540 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8540
func Fn8540(*base.Module, int32)
//go:linkname Fn8559 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8559
func Fn8559(*base.Module)
//go:linkname Fn8560 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8560
func Fn8560(*base.Module, int32)
//go:linkname Fn8561 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8561
func Fn8561(*base.Module, int32, int32)
//go:linkname Fn8562 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8562
func Fn8562(*base.Module, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8567 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8567
func Fn8567(*base.Module, int32, int32)
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8596
func Fn8596(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8612 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8612
func Fn8612(*base.Module, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8645 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8645
func Fn8645(*base.Module, int32, int32) int32
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8687
func Fn8687(*base.Module, int32, int32)
//go:linkname Fn8779 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8779
func Fn8779(*base.Module)
//go:linkname Fn8798 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8798
func Fn8798(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8807 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn8807
func Fn8807(*base.Module, int32, int32)
//go:linkname Fn8815 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8815
func Fn8815(*base.Module) int32
//go:linkname Fn8862 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8862
func Fn8862(*base.Module, int32)
//go:linkname Fn8865 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8865
func Fn8865(*base.Module, int32)
//go:linkname Fn8978 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8978
func Fn8978(*base.Module, int32, int32)
//go:linkname Fn9032 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9032
func Fn9032(*base.Module, int32)
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9142
func Fn9142(*base.Module, int32, int32, int32)
//go:linkname Fn9182 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9182
func Fn9182(*base.Module, int32, float64, int32, int32) int32
//go:linkname Fn9223 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9223
func Fn9223(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9225 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9225
func Fn9225(*base.Module, int32, int32)
//go:linkname Fn9226 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn9226
func Fn9226(*base.Module, int32, int32)
//go:linkname Fn9227 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9227
func Fn9227(*base.Module, int32, int32)
//go:linkname Fn9335 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9335
func Fn9335(*base.Module, int32, int32, int32)
//go:linkname Fn9341 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9341
func Fn9341(*base.Module, int32, int32, int32)
//go:linkname Fn9342 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9342
func Fn9342(*base.Module, int32, int32, int32)
//go:linkname Fn9422 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9422
func Fn9422(*base.Module, int32, int32, int32)
//go:linkname Fn9425 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn9425
func Fn9425(*base.Module, int32, int32, int32)
//go:linkname Fn9428 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn9428
func Fn9428(*base.Module, int32, int32)
//go:linkname Fn9430 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9430
func Fn9430(*base.Module, int32, int32, int32)
//go:linkname Fn9431 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9431
func Fn9431(*base.Module, int32, int32)
//go:linkname Fn9433 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn9433
func Fn9433(*base.Module, int32, int32)
//go:linkname Fn9440 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn9440
func Fn9440(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9441 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn9441
func Fn9441(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9442 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9442
func Fn9442(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9443 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9443
func Fn9443(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9444 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn9444
func Fn9444(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9445 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9445
func Fn9445(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9446 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9446
func Fn9446(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9447 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn9447
func Fn9447(*base.Module, int32, int32, int32)
//go:linkname Fn9448 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn9448
func Fn9448(*base.Module, int32, int32, int32)
//go:linkname Fn9452 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9452
func Fn9452(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9453 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9453
func Fn9453(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9454 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn9454
func Fn9454(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9455 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn9455
func Fn9455(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9456 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn9456
func Fn9456(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9457 github.com/rin2yh/fastapi-go/internal/guest/p27.Fn9457
func Fn9457(*base.Module, int32, int32)
//go:linkname Fn9459 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn9459
func Fn9459(*base.Module, int32, int32, int32)
//go:linkname Fn9460 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn9460
func Fn9460(*base.Module, int32, int32, int32)
//go:linkname Fn9461 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn9461
func Fn9461(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9463 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn9463
func Fn9463(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9465 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9465
func Fn9465(*base.Module, int32, int32, int32)
//go:linkname Fn9467 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9467
func Fn9467(*base.Module, int32, int32, int32)
//go:linkname Fn9468 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn9468
func Fn9468(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9472 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn9472
func Fn9472(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9473 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn9473
func Fn9473(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9476 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn9476
func Fn9476(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9477 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn9477
func Fn9477(*base.Module, int32, int32)
//go:linkname Fn9532 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn9532
func Fn9532(*base.Module, int32, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9634
func Fn9634(*base.Module, int32)
//go:linkname Fn10200 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10200
func Fn10200(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10383 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn10383
func Fn10383(*base.Module, int32, int32)
//go:linkname Fn10386 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10386
func Fn10386(*base.Module, int32, int32, int32)
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10581 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn10581
func Fn10581(*base.Module, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11390 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn11390
func Fn11390(*base.Module, int32) int32
//go:linkname Fn11391 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11391
func Fn11391(*base.Module, int32)
//go:linkname Fn11401 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11401
func Fn11401(*base.Module, int32)
//go:linkname Fn11402 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn11402
func Fn11402(*base.Module, int32)
//go:linkname Fn11403 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn11403
func Fn11403(*base.Module) int32
//go:linkname Fn11404 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn11404
func Fn11404(*base.Module, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn11405
func Fn11405(*base.Module, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
