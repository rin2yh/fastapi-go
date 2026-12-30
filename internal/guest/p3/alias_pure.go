//go:build !arm64 && !amd64

package p3

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn853 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn853
func Fn853(*base.Module, int32) int32
//go:linkname Fn861 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn861
func Fn861(*base.Module, int32, int32, int32) int32
//go:linkname Fn1227 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn1227
func Fn1227(*base.Module, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2170 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2572
func Fn2572(*base.Module, int32, int32) int32
//go:linkname Fn2625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn2625
func Fn2625(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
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
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8643 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8643
func Fn8643(*base.Module) int32
//go:linkname Fn8644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8644
func Fn8644(*base.Module) int32
//go:linkname Fn8792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn8792
func Fn8792(*base.Module, int32, int32, int32)
//go:linkname Fn9357 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn9357
func Fn9357(*base.Module, int32)
//go:linkname Fn9358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9358
func Fn9358(*base.Module, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9645
func Fn9645(*base.Module, int32)
//go:linkname Fn10249 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10249
func Fn10249(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn10344 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10344
func Fn10344(*base.Module, int32, int32, int32) int32
//go:linkname Fn10559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn10559
func Fn10559(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45.Fn10570
func Fn10570(*base.Module, int32, int32, int32)
//go:linkname Fn10750 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn10750
func Fn10750(*base.Module, int32, int32)
//go:linkname Fn10751 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn10751
func Fn10751(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn10752
func Fn10752(*base.Module, int32, int32, int32)
//go:linkname Fn10753 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn10753
func Fn10753(*base.Module, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11412 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12717 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn12717
func Fn12717(*base.Module, int32, int32, int32) int32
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
