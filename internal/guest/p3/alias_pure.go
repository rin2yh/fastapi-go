//go:build !arm64 && !amd64

package p3

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn853 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn853
func Fn853(*base.Module, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn861
func Fn861(*base.Module, int32, int32, int32) int32
//go:linkname Fn1227 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn1227
func Fn1227(*base.Module, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1792 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2170 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2572 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2572
func Fn2572(*base.Module, int32, int32) int32
//go:linkname Fn2625 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn2625
func Fn2625(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3054 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3324 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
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
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8641 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8641
func Fn8641(*base.Module) int32
//go:linkname Fn8789 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8789
func Fn8789(*base.Module, int32, int32, int32)
//go:linkname Fn9354 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9354
func Fn9354(*base.Module, int32)
//go:linkname Fn9355 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9355
func Fn9355(*base.Module, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9634
func Fn9634(*base.Module, int32)
//go:linkname Fn9642 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9642
func Fn9642(*base.Module, int32)
//go:linkname Fn10246 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10246
func Fn10246(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn10341 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10341
func Fn10341(*base.Module, int32, int32, int32) int32
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn10567 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10567
func Fn10567(*base.Module, int32, int32, int32)
//go:linkname Fn10747 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10747
func Fn10747(*base.Module, int32, int32)
//go:linkname Fn10748 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10748
func Fn10748(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10749 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn10749
func Fn10749(*base.Module, int32, int32, int32)
//go:linkname Fn10750 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10750
func Fn10750(*base.Module, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11412 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12717 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12717
func Fn12717(*base.Module, int32, int32, int32) int32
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
