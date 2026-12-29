//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn501 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn524 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn597 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1654 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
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
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2461 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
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
//go:linkname Fn8563 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8563
func Fn8563(*base.Module, int32, int32, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8567 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8567
func Fn8567(*base.Module, int32, int32)
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8589
func Fn8589(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8596
func Fn8596(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8612 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8612
func Fn8612(*base.Module, int32)
//go:linkname Fn8622 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8622
func Fn8622(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8638 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8638
func Fn8638(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8641 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8641
func Fn8641(*base.Module) int32
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8679 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8679
func Fn8679(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8687
func Fn8687(*base.Module, int32, int32)
//go:linkname Fn8798 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8798
func Fn8798(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8807 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn8807
func Fn8807(*base.Module, int32, int32)
//go:linkname Fn8812 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8812
func Fn8812(*base.Module, int32, int32, int32) int32
//go:linkname Fn8813 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8813
func Fn8813(*base.Module, int32)
//go:linkname Fn8815 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8815
func Fn8815(*base.Module) int32
//go:linkname Fn8978 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8978
func Fn8978(*base.Module, int32, int32)
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9142
func Fn9142(*base.Module, int32, int32, int32)
//go:linkname Fn9354 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9354
func Fn9354(*base.Module, int32)
//go:linkname Fn9355 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9355
func Fn9355(*base.Module, int32)
//go:linkname Fn9377 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9377
func Fn9377(*base.Module, int32, int32)
//go:linkname Fn9380 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9380
func Fn9380(*base.Module, int32, int32) int32
//go:linkname Fn9382 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn9382
func Fn9382(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9383 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9383
func Fn9383(*base.Module, int32, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9634
func Fn9634(*base.Module, int32)
//go:linkname Fn9642 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9642
func Fn9642(*base.Module, int32)
//go:linkname Fn9795 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9795
func Fn9795(*base.Module, int32)
//go:linkname Fn9796 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9796
func Fn9796(*base.Module, int32)
//go:linkname Fn10200 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10200
func Fn10200(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10208 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn10208
func Fn10208(*base.Module, int32, int32, int32) int32
//go:linkname Fn10210 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn10210
func Fn10210(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10220 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10220
func Fn10220(*base.Module, int32, int32, int32) int32
//go:linkname Fn10223 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10223
func Fn10223(*base.Module, int32)
//go:linkname Fn10224 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10224
func Fn10224(*base.Module, int32)
//go:linkname Fn10227 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10227
func Fn10227(*base.Module, int32)
//go:linkname Fn10231 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10231
func Fn10231(*base.Module, int32)
//go:linkname Fn10232 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10232
func Fn10232(*base.Module, int32)
//go:linkname Fn10233 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10233
func Fn10233(*base.Module, int32)
//go:linkname Fn10383 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn10383
func Fn10383(*base.Module, int32, int32)
//go:linkname Fn10386 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10386
func Fn10386(*base.Module, int32, int32, int32)
//go:linkname Fn10393 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn10393
func Fn10393(*base.Module, int32, int32)
//go:linkname Fn10396 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn10396
func Fn10396(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10397 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10397
func Fn10397(*base.Module, int32, int32)
//go:linkname Fn10399 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn10399
func Fn10399(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10438 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn10438
func Fn10438(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10439 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn10439
func Fn10439(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11279 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11279
func Fn11279(*base.Module, int32, int32, int32)
//go:linkname Fn11280 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11280
func Fn11280(*base.Module, int32, int32, int32)
//go:linkname Fn11281 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11281
func Fn11281(*base.Module, int32, int32, int32)
//go:linkname Fn11282 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11282
func Fn11282(*base.Module, int32, int32, int32)
//go:linkname Fn11283 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11283
func Fn11283(*base.Module, int32, int32, int32)
//go:linkname Fn11284 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11284
func Fn11284(*base.Module, int32, int32, int32)
//go:linkname Fn11285 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11285
func Fn11285(*base.Module, int32, int32, int32)
//go:linkname Fn11286 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11286
func Fn11286(*base.Module, int32, int32, int32)
//go:linkname Fn11287 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11287
func Fn11287(*base.Module, int32, int32, int32)
//go:linkname Fn11288 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn11288
func Fn11288(*base.Module, int32, int32, int32)
//go:linkname Fn11289 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn11289
func Fn11289(*base.Module, int32, int32, int32)
//go:linkname Fn11290 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11290
func Fn11290(*base.Module, int32, int32, int32)
//go:linkname Fn11291 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11291
func Fn11291(*base.Module, int32, int32, int32)
//go:linkname Fn11292 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11292
func Fn11292(*base.Module, int32, int32, int32)
//go:linkname Fn11293 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn11293
func Fn11293(*base.Module, int32, int32, int32)
//go:linkname Fn11294 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11294
func Fn11294(*base.Module, int32, int32, int32)
//go:linkname Fn11295 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11295
func Fn11295(*base.Module, int32, int32, int32)
//go:linkname Fn11296 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn11296
func Fn11296(*base.Module, int32, int32, int32)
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
