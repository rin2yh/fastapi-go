//go:build !arm64 && !amd64

package p17

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn584 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn584
func Fn584(*base.Module, int32) int32
//go:linkname Fn586 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1786 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1786
func Fn1786(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2185 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2185
func Fn2185(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2470 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4225 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4225
func Fn4225(*base.Module, int32) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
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
//go:linkname Fn8564 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8564
func Fn8564(*base.Module, int32, int32, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8567 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8567
func Fn8567(*base.Module, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8596
func Fn8596(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8641 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8641
func Fn8641(*base.Module) int32
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8821 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn8821
func Fn8821(*base.Module, int32) int32
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn8984
func Fn8984(*base.Module, int32, int32, int32)
//go:linkname Fn8985 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8985
func Fn8985(*base.Module, int32)
//go:linkname Fn8986 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8986
func Fn8986(*base.Module, int32, int32, int32)
//go:linkname Fn8990 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8990
func Fn8990(*base.Module, int32, int32) int32
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9142
func Fn9142(*base.Module, int32, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9153
func Fn9153(*base.Module, int32, int32) int32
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
//go:linkname Fn10246 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10246
func Fn10246(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10257 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10257
func Fn10257(*base.Module, int32)
//go:linkname Fn10264 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10264
func Fn10264(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn10351 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10351
func Fn10351(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10373 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn10373
func Fn10373(*base.Module, int32, int32)
//go:linkname Fn10397 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10397
func Fn10397(*base.Module, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn10752 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10752
func Fn10752(*base.Module, int32, int32, int32)
//go:linkname Fn10754 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn10754
func Fn10754(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10755 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10755
func Fn10755(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10756 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn10756
func Fn10756(*base.Module, int32)
//go:linkname Fn10757 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10757
func Fn10757(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10775 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn10775
func Fn10775(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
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
//go:linkname Fn12728 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
