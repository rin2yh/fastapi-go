//go:build !arm64 && !amd64

package p121

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn256 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn256
func Fn256(*base.Module, int32, int32, int32)
//go:linkname Fn354 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn354
func Fn354(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn355
func Fn355(*base.Module, int32, int32) int32
//go:linkname Fn356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p67.Fn356
func Fn356(*base.Module, int32) int32
//go:linkname Fn409 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p138.Fn409
func Fn409(*base.Module, int32, int32, int32) int32
//go:linkname Fn412 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn412
func Fn412(*base.Module, int32, int32, int32)
//go:linkname Fn414 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn414
func Fn414(*base.Module, int32) int32
//go:linkname Fn458 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn458
func Fn458(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn864 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p137.Fn864
func Fn864(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn874
func Fn874(*base.Module, int32, int32, int32)
//go:linkname Fn877 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn877
func Fn877(*base.Module, int32) int32
//go:linkname Fn959 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn959
func Fn959(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn2427
func Fn2427(*base.Module, int32)
//go:linkname Fn2452 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn2452
func Fn2452(*base.Module, int32, int32, int32)
//go:linkname Fn2479 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p137.Fn2479
func Fn2479(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2487 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p151.Fn2487
func Fn2487(*base.Module, int32, int32, int32)
//go:linkname Fn2566 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn2566
func Fn2566(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2603 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p115.Fn2603
func Fn2603(*base.Module, int32, int32, int32) int32
//go:linkname Fn2709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn2709
func Fn2709(*base.Module, int32, int32, int32)
//go:linkname Fn2720 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p137.Fn2720
func Fn2720(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2728 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn2728
func Fn2728(*base.Module, int32) int32
//go:linkname Fn2835 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn2835
func Fn2835(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3041 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn3041
func Fn3041(*base.Module, int32, int32, int32)
//go:linkname Fn3053 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn3053
func Fn3053(*base.Module, int32) int32
//go:linkname Fn3071 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn3071
func Fn3071(*base.Module, int32, int32, int32) int32
//go:linkname Fn3122 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn3122
func Fn3122(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3370 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn3370
func Fn3370(*base.Module, int32, int32, int32)
//go:linkname Fn3379 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn3379
func Fn3379(*base.Module, int32, int32, int32) int32
//go:linkname Fn3380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p151.Fn3380
func Fn3380(*base.Module, int32, int32, int32) int32
//go:linkname Fn3383 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn3383
func Fn3383(*base.Module, int32) int32
//go:linkname Fn3462 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn3462
func Fn3462(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3608 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p138.Fn3608
func Fn3608(*base.Module, int32, int32, int32) float64
//go:linkname Fn3609 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p118.Fn3609
func Fn3609(*base.Module, int32) float64
//go:linkname Fn3610 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p150.Fn3610
func Fn3610(*base.Module, int32) int32
//go:linkname Fn3766 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn3766
func Fn3766(*base.Module, int32, int32, int32)
//go:linkname Fn3777 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p153.Fn3777
func Fn3777(*base.Module, int32)
//go:linkname Fn3871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p151.Fn3871
func Fn3871(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3878 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p159.Fn3878
func Fn3878(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3879 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p159.Fn3879
func Fn3879(*base.Module)
//go:linkname Fn4944 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn4944
func Fn4944(*base.Module, int32, int32, int32)
//go:linkname Fn4968 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn4968
func Fn4968(*base.Module, int32, int32) int32
//go:linkname Fn5146 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn5146
func Fn5146(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5468 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn5468
func Fn5468(*base.Module, int32)
//go:linkname Fn5479 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn5479
func Fn5479(*base.Module, int32) int32
//go:linkname Fn5481 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p137.Fn5481
func Fn5481(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5488 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn5488
func Fn5488(*base.Module, int32, int32, int32)
//go:linkname Fn5525 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p151.Fn5525
func Fn5525(*base.Module, int32, int32, int32)
//go:linkname Fn5583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn5583
func Fn5583(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5606 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p159.Fn5606
func Fn5606(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5779 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p137.Fn5779
func Fn5779(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5788 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn5788
func Fn5788(*base.Module, int32, int32, int32)
//go:linkname Fn5821 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p145.Fn5821
func Fn5821(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn5889
func Fn5889(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5924 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p138.Fn5924
func Fn5924(*base.Module, int32, int32) int32
//go:linkname Fn5925 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn5925
func Fn5925(*base.Module, int32, int32) int32
//go:linkname Fn6592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn6592
func Fn6592(*base.Module, int32, int32, int32)
//go:linkname Fn6643 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn6643
func Fn6643(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn6709
func Fn6709(*base.Module, int32)
//go:linkname Fn6722 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn6722
func Fn6722(*base.Module, int32) int32
//go:linkname Fn6723 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn6723
func Fn6723(*base.Module, int32, int32, int32) int32
//go:linkname Fn6726 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn6726
func Fn6726(*base.Module, int32, int32, int32)
//go:linkname Fn6733 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn6733
func Fn6733(*base.Module, int32) int32
//go:linkname Fn6759 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p145.Fn6759
func Fn6759(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6817 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn6817
func Fn6817(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7159 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn7159
func Fn7159(*base.Module, int32, int32, int32)
//go:linkname Fn7287 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn7287
func Fn7287(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7562 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn7562
func Fn7562(*base.Module, int32, int32, int32)
//go:linkname Fn7565 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn7565
func Fn7565(*base.Module, int32) int32
//go:linkname Fn7687 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn7687
func Fn7687(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7720 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p138.Fn7720
func Fn7720(*base.Module, int32, int32) int32
//go:linkname Fn7721 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn7721
func Fn7721(*base.Module, int32, int32) int32
//go:linkname Fn7809 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn7809
func Fn7809(*base.Module, int32, int32, int32)
//go:linkname Fn7913 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn7913
func Fn7913(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7993 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn7993
func Fn7993(*base.Module, int32, int32, int32) int32
//go:linkname Fn8000 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn8000
func Fn8000(*base.Module, int32, int32, int32)
//go:linkname Fn8003 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn8003
func Fn8003(*base.Module, int32) int32
//go:linkname Fn8013 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p153.Fn8013
func Fn8013(*base.Module, int32)
//go:linkname Fn8137 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn8137
func Fn8137(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8151 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p159.Fn8151
func Fn8151(*base.Module)
//go:linkname Fn8157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p149.Fn8157
func Fn8157(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8389 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn8389
func Fn8389(*base.Module, int32, int32, int32)
//go:linkname Fn8446 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn8446
func Fn8446(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8712 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn8712
func Fn8712(*base.Module, int32)
//go:linkname Fn8732 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn8732
func Fn8732(*base.Module, int32, int32, int32)
//go:linkname Fn8836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn8836
func Fn8836(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8890 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn8890
func Fn8890(*base.Module, int32, int32, int32)
//go:linkname Fn8994 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn8994
func Fn8994(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9801 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn9801
func Fn9801(*base.Module, int32)
//go:linkname Fn9830 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn9830
func Fn9830(*base.Module, int32, int32, int32)
//go:linkname Fn9948 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn9948
func Fn9948(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn10130 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p137.Fn10130
func Fn10130(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10133 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p126.Fn10133
func Fn10133(*base.Module, int32, int32, int32)
//go:linkname Fn10199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn10199
func Fn10199(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn10618 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p126.Fn10618
func Fn10618(*base.Module, int32, int32, int32)
//go:linkname Fn10701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn10701
func Fn10701(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
