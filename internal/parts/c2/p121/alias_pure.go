//go:build !arm64 && !amd64

package p121

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn754 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn754
func Fn754(*base.Module, int32, int32, int32) int32
//go:linkname Fn761 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p126.Fn761
func Fn761(*base.Module, int32, int32, int32)
//go:linkname Fn764 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn764
func Fn764(*base.Module, int32) int32
//go:linkname Fn774 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p157.Fn774
func Fn774(*base.Module, int32)
//go:linkname Fn785 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn785
func Fn785(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn867
func Fn867(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1610 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p126.Fn1610
func Fn1610(*base.Module, int32, int32, int32)
//go:linkname Fn1695 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn1695
func Fn1695(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1992 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn1992
func Fn1992(*base.Module, int32, int32, int32)
//go:linkname Fn1994 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn1994
func Fn1994(*base.Module, int32) int32
//go:linkname Fn2043 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn2043
func Fn2043(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2087 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn2087
func Fn2087(*base.Module, int32, int32, int32)
//go:linkname Fn2189 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn2189
func Fn2189(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2242 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn2242
func Fn2242(*base.Module, int32, int32, int32)
//go:linkname Fn2244 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn2244
func Fn2244(*base.Module, int32) int32
//go:linkname Fn2282 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn2282
func Fn2282(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2432 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn2432
func Fn2432(*base.Module, int32, int32, int32) int32
//go:linkname Fn2443 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn2443
func Fn2443(*base.Module, int32, int32, int32)
//go:linkname Fn2446 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn2446
func Fn2446(*base.Module, int32) int32
//go:linkname Fn2528 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn2528
func Fn2528(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3426 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn3426
func Fn3426(*base.Module, int32)
//go:linkname Fn3444 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn3444
func Fn3444(*base.Module, int32, int32) int32
//go:linkname Fn3445 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn3445
func Fn3445(*base.Module, int32, int32, int32)
//go:linkname Fn3446 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn3446
func Fn3446(*base.Module, int32, int32, int32, int32)
//go:linkname Fn3447 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn3447
func Fn3447(*base.Module, int32, int32, int32, int32)
//go:linkname Fn3456 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn3456
func Fn3456(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3464 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn3464
func Fn3464(*base.Module, int32) int32
//go:linkname Fn3493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148.Fn3493
func Fn3493(*base.Module, int32, int32, int32, int32)
//go:linkname Fn3571 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn3571
func Fn3571(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn3579
func Fn3579(*base.Module, int32) int32
//go:linkname Fn3635 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p137.Fn3635
func Fn3635(*base.Module, int32, int32) int32
//go:linkname Fn3655 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn3655
func Fn3655(*base.Module, int32, int32) int32
//go:linkname Fn5667 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn5667
func Fn5667(*base.Module, int32, int32, int32) int32
//go:linkname Fn5680 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn5680
func Fn5680(*base.Module, int32, int32, int32)
//go:linkname Fn5683 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn5683
func Fn5683(*base.Module, int32) int32
//go:linkname Fn5715 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148.Fn5715
func Fn5715(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn5882
func Fn5882(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5891 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn5891
func Fn5891(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6003 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn6003
func Fn6003(*base.Module, int32, int32) int32
//go:linkname Fn6524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn6524
func Fn6524(*base.Module, int32, int32, int32)
//go:linkname Fn6527 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn6527
func Fn6527(*base.Module, int32) int32
//go:linkname Fn6625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn6625
func Fn6625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6840 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn6840
func Fn6840(*base.Module, int32)
//go:linkname Fn6861 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn6861
func Fn6861(*base.Module, int32, int32, int32)
//go:linkname Fn6867 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn6867
func Fn6867(*base.Module, int32, int32, int32) int32
//go:linkname Fn6966 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn6966
func Fn6966(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6980 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn6980
func Fn6980(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7079 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn7079
func Fn7079(*base.Module, int32, int32, int32)
//go:linkname Fn7130 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn7130
func Fn7130(*base.Module, int32, int32)
//go:linkname Fn8194 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn8194
func Fn8194(*base.Module, int32, int32, int32)
//go:linkname Fn8239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn8239
func Fn8239(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8736 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn8736
func Fn8736(*base.Module, int32, int32, int32)
//go:linkname Fn8873 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn8873
func Fn8873(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9103 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn9103
func Fn9103(*base.Module, int32)
//go:linkname Fn9125 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn9125
func Fn9125(*base.Module, int32, int32, int32)
//go:linkname Fn9128 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn9128
func Fn9128(*base.Module, int32) int32
//go:linkname Fn9182 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p163.Fn9182
func Fn9182(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9612 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn9612
func Fn9612(*base.Module, int32, int32, int32) int32
//go:linkname Fn9626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn9626
func Fn9626(*base.Module, int32, int32, int32)
//go:linkname Fn9629 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn9629
func Fn9629(*base.Module, int32) int32
//go:linkname Fn9634 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p168.Fn9634
func Fn9634(*base.Module, int32, int32) int32
//go:linkname Fn9635 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn9635
func Fn9635(*base.Module, int32, int32) int32
//go:linkname Fn9730 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p163.Fn9730
func Fn9730(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn10026 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn10026
func Fn10026(*base.Module, int32, int32, int32) int32
//go:linkname Fn10027 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn10027
func Fn10027(*base.Module, int32, int32, int32)
//go:linkname Fn10030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn10030
func Fn10030(*base.Module, int32) int32
//go:linkname Fn10051 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn10051
func Fn10051(*base.Module, int32, int32) int32
//go:linkname Fn10147 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p163.Fn10147
func Fn10147(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn10563 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn10563
func Fn10563(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10566 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn10566
func Fn10566(*base.Module, int32, int32, int32)
//go:linkname Fn10572 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn10572
func Fn10572(*base.Module, int32) int32
//go:linkname Fn10684 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn10684
func Fn10684(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn11476
func Fn11476(*base.Module, int32)
//go:linkname Fn11507 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn11507
func Fn11507(*base.Module, int32, int32, int32)
//go:linkname Fn11625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn11625
func Fn11625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
