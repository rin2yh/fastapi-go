//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn89 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn575 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn575
func Fn575(*base.Module, int32, int32, int32) int32
//go:linkname Fn577 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn577
func Fn577(*base.Module, int32, int32) int32
//go:linkname Fn584 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn584
func Fn584(*base.Module, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn861
func Fn861(*base.Module, int32, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1567 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1569 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1569
func Fn1569(*base.Module, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn1574
func Fn1574(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2185 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2185
func Fn2185(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2442 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2470 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3027 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3027
func Fn3027(*base.Module, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3828 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3830 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn3830
func Fn3830(*base.Module, int32, int32) int32
//go:linkname Fn3914 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3914
func Fn3914(*base.Module, int32, int32) int32
//go:linkname Fn3915 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3915
func Fn3915(*base.Module, int32, int32) int32
//go:linkname Fn3916 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3916
func Fn3916(*base.Module, int32, int32, int32) int32
//go:linkname Fn3923 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3923
func Fn3923(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3941 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3941
func Fn3941(*base.Module, int32) int32
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4161 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn4161
func Fn4161(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4219
func Fn4219(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4222 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4225 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4225
func Fn4225(*base.Module, int32) int32
//go:linkname Fn4282 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4282
func Fn4282(*base.Module, int32) int32
//go:linkname Fn4539 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4539
func Fn4539(*base.Module, int32) int32
//go:linkname Fn4540 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn4540
func Fn4540(*base.Module, int32, int32) int32
//go:linkname Fn4542 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4542
func Fn4542(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4809 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn6924 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn7682 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7682
func Fn7682(*base.Module, int32, int32) int32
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
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8607 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8607
func Fn8607(*base.Module, int32, int32, int32)
//go:linkname Fn8614 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8614
func Fn8614(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8641 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8641
func Fn8641(*base.Module) int32
//go:linkname Fn8675 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8675
func Fn8675(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8789 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8789
func Fn8789(*base.Module, int32, int32, int32)
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn8984
func Fn8984(*base.Module, int32, int32, int32)
//go:linkname Fn8985 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8985
func Fn8985(*base.Module, int32)
//go:linkname Fn8986 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8986
func Fn8986(*base.Module, int32, int32, int32)
//go:linkname Fn8990 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8990
func Fn8990(*base.Module, int32, int32) int32
//go:linkname Fn9157 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9157
func Fn9157(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9213 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9213
func Fn9213(*base.Module, int32, int32, int32) int32
//go:linkname Fn9235 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn9235
func Fn9235(*base.Module, int32, int32) int32
//go:linkname Fn9236 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9236
func Fn9236(*base.Module, int32, int32) int32
//go:linkname Fn9238 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9238
func Fn9238(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9239 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9239
func Fn9239(*base.Module, int32, int32) int32
//go:linkname Fn9240 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9240
func Fn9240(*base.Module, int32, int32) int32
//go:linkname Fn9241 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9241
func Fn9241(*base.Module, int32, int32) int32
//go:linkname Fn9242 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9242
func Fn9242(*base.Module, int32, int32) int32
//go:linkname Fn9243 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9243
func Fn9243(*base.Module, int32, int32) int32
//go:linkname Fn9244 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9244
func Fn9244(*base.Module, int32, int32) int32
//go:linkname Fn9245 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9245
func Fn9245(*base.Module, int32, int32) int32
//go:linkname Fn9246 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9246
func Fn9246(*base.Module, int32, int32) int32
//go:linkname Fn9247 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9247
func Fn9247(*base.Module, int32, int32) int32
//go:linkname Fn9248 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9248
func Fn9248(*base.Module, int32, int32) int32
//go:linkname Fn9249 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9249
func Fn9249(*base.Module, int32, int32) int32
//go:linkname Fn9256 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9256
func Fn9256(*base.Module, int32, int32) int32
//go:linkname Fn9257 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn9257
func Fn9257(*base.Module, int32, int32) int32
//go:linkname Fn9259 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9259
func Fn9259(*base.Module, int32, int32) int32
//go:linkname Fn9260 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn9260
func Fn9260(*base.Module, int32, int32) int32
//go:linkname Fn9264 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9264
func Fn9264(*base.Module, int32, int32) int32
//go:linkname Fn9265 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9265
func Fn9265(*base.Module, int32, int32) int32
//go:linkname Fn9273 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9273
func Fn9273(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9311 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn9311
func Fn9311(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9320 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9320
func Fn9320(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9354 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9354
func Fn9354(*base.Module, int32)
//go:linkname Fn9355 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9355
func Fn9355(*base.Module, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9634
func Fn9634(*base.Module, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9638
func Fn9638(*base.Module, int32, int32)
//go:linkname Fn9642 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9642
func Fn9642(*base.Module, int32)
//go:linkname Fn9687 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn9687
func Fn9687(*base.Module, int32, int32)
//go:linkname Fn10264 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10264
func Fn10264(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10328 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn10328
func Fn10328(*base.Module, int32, int32)
//go:linkname Fn10330 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn10330
func Fn10330(*base.Module, int32, int32, int32)
//go:linkname Fn10331 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn10331
func Fn10331(*base.Module, int32, int32, int32)
//go:linkname Fn10333 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10333
func Fn10333(*base.Module, int32, int32, int32)
//go:linkname Fn10336 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn10336
func Fn10336(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10337 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn10337
func Fn10337(*base.Module, int32)
//go:linkname Fn10338 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10338
func Fn10338(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10339 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10339
func Fn10339(*base.Module, int32, int32)
//go:linkname Fn10340 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10340
func Fn10340(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10341 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10341
func Fn10341(*base.Module, int32, int32, int32) int32
//go:linkname Fn10348 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10348
func Fn10348(*base.Module, int32, int32)
//go:linkname Fn10356 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn10356
func Fn10356(*base.Module, int32, int32) int32
//go:linkname Fn10369 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn10369
func Fn10369(*base.Module, int32, int32, int32)
//go:linkname Fn10370 github.com/rin2yh/fastapi-go/internal/guest/p23.Fn10370
func Fn10370(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10373 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn10373
func Fn10373(*base.Module, int32, int32)
//go:linkname Fn10393 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn10393
func Fn10393(*base.Module, int32, int32)
//go:linkname Fn10397 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10397
func Fn10397(*base.Module, int32, int32)
//go:linkname Fn10414 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10414
func Fn10414(*base.Module, int32, int32, int32)
//go:linkname Fn10740 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn10740
func Fn10740(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11412 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11525 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11525
func Fn11525(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11550 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn11550
func Fn11550(*base.Module, int32, int32, int32, int32)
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
