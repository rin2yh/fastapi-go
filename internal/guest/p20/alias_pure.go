//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn575 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn575
func Fn575(*base.Module, int32, int32, int32) int32
//go:linkname Fn577 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn577
func Fn577(*base.Module, int32, int32) int32
//go:linkname Fn584 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn584
func Fn584(*base.Module, int32) int32
//go:linkname Fn861 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn861
func Fn861(*base.Module, int32, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1569 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1569
func Fn1569(*base.Module, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn1574
func Fn1574(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2185
func Fn2185(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2470 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3027 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3027
func Fn3027(*base.Module, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3830 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p11.Fn3830
func Fn3830(*base.Module, int32, int32) int32
//go:linkname Fn3914 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn3914
func Fn3914(*base.Module, int32, int32) int32
//go:linkname Fn3915 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3915
func Fn3915(*base.Module, int32, int32) int32
//go:linkname Fn3916 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn3916
func Fn3916(*base.Module, int32, int32, int32) int32
//go:linkname Fn3923 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3923
func Fn3923(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3941 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3941
func Fn3941(*base.Module, int32) int32
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn4161
func Fn4161(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4219
func Fn4219(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4225 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4225
func Fn4225(*base.Module, int32) int32
//go:linkname Fn4282 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4282
func Fn4282(*base.Module, int32) int32
//go:linkname Fn4539 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4539
func Fn4539(*base.Module, int32) int32
//go:linkname Fn4540 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn4540
func Fn4540(*base.Module, int32, int32) int32
//go:linkname Fn4542 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4542
func Fn4542(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn6924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn7682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn7682
func Fn7682(*base.Module, int32, int32) int32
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
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8611
func Fn8611(*base.Module, int32, int32, int32)
//go:linkname Fn8618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8618
func Fn8618(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8643 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8643
func Fn8643(*base.Module) int32
//go:linkname Fn8644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8644
func Fn8644(*base.Module) int32
//go:linkname Fn8678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8678
func Fn8678(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn8792
func Fn8792(*base.Module, int32, int32, int32)
//go:linkname Fn8987 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn8987
func Fn8987(*base.Module, int32, int32, int32)
//go:linkname Fn8988 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn8988
func Fn8988(*base.Module, int32)
//go:linkname Fn8989 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn8989
func Fn8989(*base.Module, int32, int32, int32)
//go:linkname Fn8993 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8993
func Fn8993(*base.Module, int32, int32) int32
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9216
func Fn9216(*base.Module, int32, int32, int32) int32
//go:linkname Fn9238 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn9238
func Fn9238(*base.Module, int32, int32) int32
//go:linkname Fn9239 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn9239
func Fn9239(*base.Module, int32, int32) int32
//go:linkname Fn9241 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn9241
func Fn9241(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9242 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9242
func Fn9242(*base.Module, int32, int32) int32
//go:linkname Fn9243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9243
func Fn9243(*base.Module, int32, int32) int32
//go:linkname Fn9244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9244
func Fn9244(*base.Module, int32, int32) int32
//go:linkname Fn9245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9245
func Fn9245(*base.Module, int32, int32) int32
//go:linkname Fn9246 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9246
func Fn9246(*base.Module, int32, int32) int32
//go:linkname Fn9247 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9247
func Fn9247(*base.Module, int32, int32) int32
//go:linkname Fn9248 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9248
func Fn9248(*base.Module, int32, int32) int32
//go:linkname Fn9249 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9249
func Fn9249(*base.Module, int32, int32) int32
//go:linkname Fn9250 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9250
func Fn9250(*base.Module, int32, int32) int32
//go:linkname Fn9251 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9251
func Fn9251(*base.Module, int32, int32) int32
//go:linkname Fn9252 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn9252
func Fn9252(*base.Module, int32, int32) int32
//go:linkname Fn9259 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn9259
func Fn9259(*base.Module, int32, int32) int32
//go:linkname Fn9260 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn9260
func Fn9260(*base.Module, int32, int32) int32
//go:linkname Fn9262 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9262
func Fn9262(*base.Module, int32, int32) int32
//go:linkname Fn9263 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn9263
func Fn9263(*base.Module, int32, int32) int32
//go:linkname Fn9267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn9267
func Fn9267(*base.Module, int32, int32) int32
//go:linkname Fn9268 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9268
func Fn9268(*base.Module, int32, int32) int32
//go:linkname Fn9276 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn9276
func Fn9276(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9314 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn9314
func Fn9314(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9323 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9323
func Fn9323(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9357 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn9357
func Fn9357(*base.Module, int32)
//go:linkname Fn9358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9358
func Fn9358(*base.Module, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9641
func Fn9641(*base.Module, int32, int32)
//go:linkname Fn9645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9645
func Fn9645(*base.Module, int32)
//go:linkname Fn9690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn9690
func Fn9690(*base.Module, int32, int32)
//go:linkname Fn10267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10267
func Fn10267(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10331 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn10331
func Fn10331(*base.Module, int32, int32)
//go:linkname Fn10333 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn10333
func Fn10333(*base.Module, int32, int32, int32)
//go:linkname Fn10334 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn10334
func Fn10334(*base.Module, int32, int32, int32)
//go:linkname Fn10336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn10336
func Fn10336(*base.Module, int32, int32, int32)
//go:linkname Fn10339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn10339
func Fn10339(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10340 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn10340
func Fn10340(*base.Module, int32)
//go:linkname Fn10341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn10341
func Fn10341(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn10342
func Fn10342(*base.Module, int32, int32)
//go:linkname Fn10343 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn10343
func Fn10343(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10344 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10344
func Fn10344(*base.Module, int32, int32, int32) int32
//go:linkname Fn10351 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn10351
func Fn10351(*base.Module, int32, int32)
//go:linkname Fn10359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn10359
func Fn10359(*base.Module, int32, int32) int32
//go:linkname Fn10372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn10372
func Fn10372(*base.Module, int32, int32, int32)
//go:linkname Fn10373 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23.Fn10373
func Fn10373(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10376 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn10376
func Fn10376(*base.Module, int32, int32)
//go:linkname Fn10396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn10396
func Fn10396(*base.Module, int32, int32)
//go:linkname Fn10400 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10400
func Fn10400(*base.Module, int32, int32)
//go:linkname Fn10417 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn10417
func Fn10417(*base.Module, int32, int32, int32)
//go:linkname Fn10743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn10743
func Fn10743(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11412 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11525 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11525
func Fn11525(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11550 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn11550
func Fn11550(*base.Module, int32, int32, int32, int32)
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
