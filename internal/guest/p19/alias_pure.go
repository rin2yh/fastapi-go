//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn69 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn69
func Fn69(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn73 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn73
func Fn73(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn79 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn79
func Fn79(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn98 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn98
func Fn98(*base.Module, int32, int32, int32) int32
//go:linkname Fn110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn114
func Fn114(*base.Module, int32, int32, int32) int32
//go:linkname Fn142 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn249 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn249
func Fn249(*base.Module, int32) int32
//go:linkname Fn412 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn412
func Fn412(*base.Module, int32) int32
//go:linkname Fn426 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn434 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn434
func Fn434(*base.Module, int32) int32
//go:linkname Fn435 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn435
func Fn435(*base.Module, int32) int32
//go:linkname Fn454 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn454
func Fn454(*base.Module, int32) int32
//go:linkname Fn455 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn455
func Fn455(*base.Module, int32) int32
//go:linkname Fn456 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn456
func Fn456(*base.Module, int32, int32, int32) int32
//go:linkname Fn457 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn457
func Fn457(*base.Module, int32) int32
//go:linkname Fn458 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn458
func Fn458(*base.Module, int32, int32) int32
//go:linkname Fn485 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn485
func Fn485(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn3017 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3017
func Fn3017(*base.Module, int32) int32
//go:linkname Fn3018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3018
func Fn3018(*base.Module, int32) int32
//go:linkname Fn3027 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3027
func Fn3027(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3056 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3092 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn3092
func Fn3092(*base.Module, int32, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3442
func Fn3442(*base.Module, int32, int32) int32
//go:linkname Fn3450 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3450
func Fn3450(*base.Module, int32, int32) int32
//go:linkname Fn3487 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn3487
func Fn3487(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3488 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3488
func Fn3488(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3522 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3522
func Fn3522(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3528 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3528
func Fn3528(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3603 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3603
func Fn3603(*base.Module, int32, int32) int32
//go:linkname Fn3604 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3604
func Fn3604(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4219
func Fn4219(*base.Module, int32)
//go:linkname Fn4282 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4282
func Fn4282(*base.Module, int32) int32
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn6924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn7682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn7682
func Fn7682(*base.Module, int32, int32) int32
//go:linkname Fn12380 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p28.Fn12380
func Fn12380(*base.Module)
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
