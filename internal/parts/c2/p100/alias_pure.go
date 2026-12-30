//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn639 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p138.Fn639
func Fn639(*base.Module, int32, int32, int32) int32
//go:linkname Fn644 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn644
func Fn644(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn646 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn646
func Fn646(*base.Module, int32, int32, int32)
//go:linkname Fn648 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn648
func Fn648(*base.Module, int32) int32
//go:linkname Fn692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn692
func Fn692(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn742 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p137.Fn742
func Fn742(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn747 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn747
func Fn747(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn750 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn750
func Fn750(*base.Module, int32, int32, int32)
//go:linkname Fn752 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn752
func Fn752(*base.Module, int32) int32
//go:linkname Fn799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn799
func Fn799(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn864 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p137.Fn864
func Fn864(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn874
func Fn874(*base.Module, int32, int32, int32)
//go:linkname Fn877 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn877
func Fn877(*base.Module, int32) int32
//go:linkname Fn959 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn959
func Fn959(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1352 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p152.Fn1352
func Fn1352(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn3355
func Fn3355(*base.Module, int32)
//go:linkname Fn3367 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p171.Fn3367
func Fn3367(*base.Module, int32) int32
//go:linkname Fn3370 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn3370
func Fn3370(*base.Module, int32, int32, int32)
//go:linkname Fn3371 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn3371
func Fn3371(*base.Module, int32, int32, int32, int32)
//go:linkname Fn3379 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn3379
func Fn3379(*base.Module, int32, int32, int32) int32
//go:linkname Fn3383 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn3383
func Fn3383(*base.Module, int32) int32
//go:linkname Fn3384 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p166.Fn3384
func Fn3384(*base.Module, int32, int32) int32
//go:linkname Fn3418 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p145.Fn3418
func Fn3418(*base.Module, int32, int32, int32, int32)
//go:linkname Fn3462 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn3462
func Fn3462(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3472 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn3472
func Fn3472(*base.Module, int32) int32
//go:linkname Fn3481 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p132.Fn3481
func Fn3481(*base.Module, int32, int32, int32) int32
//go:linkname Fn3487 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn3487
func Fn3487(*base.Module, int32, int32) int32
//go:linkname Fn3494 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p146.Fn3494
func Fn3494(*base.Module, int32, int32) int32
//go:linkname Fn3495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn3495
func Fn3495(*base.Module, int32, int32) int32
//go:linkname Fn3496 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p136.Fn3496
func Fn3496(*base.Module, int32, int32) int32
//go:linkname Fn3511 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn3511
func Fn3511(*base.Module) int32
//go:linkname Fn3516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p165.Fn3516
func Fn3516(*base.Module, int32, int32) int32
//go:linkname Fn4931 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn4931
func Fn4931(*base.Module, int32, int32, int32) int32
//go:linkname Fn4932 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn4932
func Fn4932(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4944 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn4944
func Fn4944(*base.Module, int32, int32, int32)
//go:linkname Fn4947 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn4947
func Fn4947(*base.Module, int32) int32
//go:linkname Fn5146 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn5146
func Fn5146(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn5509
func Fn5509(*base.Module, int32, int32, int32) int32
//go:linkname Fn5516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p144.Fn5516
func Fn5516(*base.Module, int32, int32) int32
//go:linkname Fn6709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn6709
func Fn6709(*base.Module, int32)
//go:linkname Fn6722 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn6722
func Fn6722(*base.Module, int32) int32
//go:linkname Fn6723 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn6723
func Fn6723(*base.Module, int32, int32, int32) int32
//go:linkname Fn6726 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn6726
func Fn6726(*base.Module, int32, int32, int32)
//go:linkname Fn6759 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p145.Fn6759
func Fn6759(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6817 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn6817
func Fn6817(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6824 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn6824
func Fn6824(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6826 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p171.Fn6826
func Fn6826(*base.Module, int32, int32) int32
//go:linkname Fn6828 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn6828
func Fn6828(*base.Module, int32, int32, int32, int32)
//go:linkname Fn7125 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn7125
func Fn7125(*base.Module, int32)
//go:linkname Fn7146 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn7146
func Fn7146(*base.Module, int32) int32
//go:linkname Fn7152 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn7152
func Fn7152(*base.Module, int32, int32, int32) int32
//go:linkname Fn7159 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn7159
func Fn7159(*base.Module, int32, int32, int32)
//go:linkname Fn7197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p145.Fn7197
func Fn7197(*base.Module, int32, int32, int32, int32)
//go:linkname Fn7198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p171.Fn7198
func Fn7198(*base.Module, int32, int32) int32
//go:linkname Fn7287 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn7287
func Fn7287(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p171.Fn7297
func Fn7297(*base.Module, int32, int32) int32
//go:linkname Fn7298 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn7298
func Fn7298(*base.Module, int32, int32, int32, int32)
//go:linkname Fn7299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn7299
func Fn7299(*base.Module, int32, int32, int32, int32)
//go:linkname Fn7336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn7336
func Fn7336(*base.Module, int32) float64
//go:linkname Fn7337 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn7337
func Fn7337(*base.Module, int32) int32
//go:linkname Fn7338 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p163.Fn7338
func Fn7338(*base.Module, int32, int32) int32
//go:linkname Fn7544 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn7544
func Fn7544(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7562 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn7562
func Fn7562(*base.Module, int32, int32, int32)
//go:linkname Fn7687 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn7687
func Fn7687(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7778 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p77.Fn7778
func Fn7778(*base.Module, int32, int32) int32
//go:linkname Fn8367 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn8367
func Fn8367(*base.Module, int32)
//go:linkname Fn8378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn8378
func Fn8378(*base.Module, int32) int32
//go:linkname Fn8382 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn8382
func Fn8382(*base.Module, int32, int32, int32) int32
//go:linkname Fn8389 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn8389
func Fn8389(*base.Module, int32, int32, int32)
//go:linkname Fn8392 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn8392
func Fn8392(*base.Module, int32) int32
//go:linkname Fn8446 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn8446
func Fn8446(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p159.Fn8457
func Fn8457(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8458 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn8458
func Fn8458(*base.Module, int32, int32)
//go:linkname Fn8862 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn8862
func Fn8862(*base.Module, int32)
//go:linkname Fn8890 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn8890
func Fn8890(*base.Module, int32, int32, int32)
//go:linkname Fn8893 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn8893
func Fn8893(*base.Module, int32) int32
//go:linkname Fn8994 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn8994
func Fn8994(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9015 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p159.Fn9015
func Fn9015(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9016 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p166.Fn9016
func Fn9016(*base.Module, int32, int32) int32
//go:linkname Fn10619 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p146.Fn10619
func Fn10619(*base.Module, int32, int32, int32, int32, int32, int32) int32
