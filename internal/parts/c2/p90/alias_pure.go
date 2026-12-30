//go:build !arm64 && !amd64

package p90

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
//go:linkname Fn796 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn796
func Fn796(*base.Module, int32, int32, int32)
//go:linkname Fn848 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn848
func Fn848(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p155.Fn874
func Fn874(*base.Module, int32, int32) int32
//go:linkname Fn3445 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn3445
func Fn3445(*base.Module, int32, int32, int32)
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
//go:linkname Fn3595 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn3595
func Fn3595(*base.Module, int32, int32) int32
//go:linkname Fn3654 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p178.Fn3654
func Fn3654(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3655 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn3655
func Fn3655(*base.Module, int32, int32) int32
//go:linkname Fn3921 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn3921
func Fn3921(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3922 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn3922
func Fn3922(*base.Module, int32, int32, int32)
//go:linkname Fn3929 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn3929
func Fn3929(*base.Module, int32) int32
//go:linkname Fn3945 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn3945
func Fn3945(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4005 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn4005
func Fn4005(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn4030
func Fn4030(*base.Module, int32, int32, int32, int32)
//go:linkname Fn7143 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn7143
func Fn7143(*base.Module, int32)
//go:linkname Fn7149 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p151.Fn7149
func Fn7149(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7150 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p168.Fn7150
func Fn7150(*base.Module, int32, int32) int32
//go:linkname Fn7151 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn7151
func Fn7151(*base.Module, int32) int32
//go:linkname Fn7155 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn7155
func Fn7155(*base.Module, int32, int32, int32) int32
//go:linkname Fn7156 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn7156
func Fn7156(*base.Module, int32, int32, int32)
//go:linkname Fn7158 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn7158
func Fn7158(*base.Module, int32) int32
//go:linkname Fn7196 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn7196
func Fn7196(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7209 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p155.Fn7209
func Fn7209(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7445 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn7445
func Fn7445(*base.Module, int32)
//go:linkname Fn7459 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn7459
func Fn7459(*base.Module, int32, int32, int32) int32
//go:linkname Fn7462 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn7462
func Fn7462(*base.Module, int32, int32, int32)
//go:linkname Fn7469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn7469
func Fn7469(*base.Module, int32) int32
//go:linkname Fn7495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148.Fn7495
func Fn7495(*base.Module, int32, int32, int32, int32)
//go:linkname Fn7553 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn7553
func Fn7553(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7559 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p170.Fn7559
func Fn7559(*base.Module, int32, int32) int32
//go:linkname Fn7560 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn7560
func Fn7560(*base.Module, int32, int32, int32, int32)
//go:linkname Fn7594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p168.Fn7594
func Fn7594(*base.Module, int32, int32) int32
//go:linkname Fn7595 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p168.Fn7595
func Fn7595(*base.Module, int32, int32) int32
//go:linkname Fn7596 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn7596
func Fn7596(*base.Module, int32, int32) int32
//go:linkname Fn7597 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn7597
func Fn7597(*base.Module, int32, int32) int32
//go:linkname Fn7598 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn7598
func Fn7598(*base.Module, int32, int32) int32
//go:linkname Fn7861 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn7861
func Fn7861(*base.Module, int32)
//go:linkname Fn7888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn7888
func Fn7888(*base.Module, int32, int32, int32) int32
//go:linkname Fn7895 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn7895
func Fn7895(*base.Module, int32, int32, int32)
//go:linkname Fn7898 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p168.Fn7898
func Fn7898(*base.Module, int32, int32) int32
//go:linkname Fn7899 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn7899
func Fn7899(*base.Module, int32, int32) int32
//go:linkname Fn7900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn7900
func Fn7900(*base.Module, int32) int32
//go:linkname Fn7923 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn7923
func Fn7923(*base.Module, int32, int32, int32, int32)
//go:linkname Fn7933 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148.Fn7933
func Fn7933(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8023 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn8023
func Fn8023(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8033 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn8033
func Fn8033(*base.Module, int32, int32) int32
//go:linkname Fn8034 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn8034
func Fn8034(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8035 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn8035
func Fn8035(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8036 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p171.Fn8036
func Fn8036(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8298 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn8298
func Fn8298(*base.Module, int32, int32, int32)
//go:linkname Fn8425 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p161.Fn8425
func Fn8425(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn8427
func Fn8427(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8729 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn8729
func Fn8729(*base.Module, int32, int32, int32) int32
//go:linkname Fn8736 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn8736
func Fn8736(*base.Module, int32, int32, int32)
//go:linkname Fn8739 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn8739
func Fn8739(*base.Module, int32) int32
//go:linkname Fn8740 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p168.Fn8740
func Fn8740(*base.Module, int32, int32) int32
//go:linkname Fn8741 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn8741
func Fn8741(*base.Module, int32, int32) int32
//go:linkname Fn8873 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn8873
func Fn8873(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9118 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn9118
func Fn9118(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn9667 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn9667
func Fn9667(*base.Module, int32, int32, int32)
//go:linkname Fn9730 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p163.Fn9730
func Fn9730(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9742 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn9742
func Fn9742(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9824 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p170.Fn9824
func Fn9824(*base.Module, int32, int32) int32
//go:linkname Fn10027 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn10027
func Fn10027(*base.Module, int32, int32, int32)
//go:linkname Fn10030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn10030
func Fn10030(*base.Module, int32) int32
//go:linkname Fn10051 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn10051
func Fn10051(*base.Module, int32, int32) int32
//go:linkname Fn10147 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p163.Fn10147
func Fn10147(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn10179 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p153.Fn10179
func Fn10179(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn10180 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn10180
func Fn10180(*base.Module, int32) int32
//go:linkname Fn10181 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn10181
func Fn10181(*base.Module) int32
//go:linkname Fn11003 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn11003
func Fn11003(*base.Module, int32, int32, int32) int32
//go:linkname Fn11015 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn11015
func Fn11015(*base.Module, int32, int32, int32)
//go:linkname Fn11018 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn11018
func Fn11018(*base.Module, int32) int32
//go:linkname Fn11120 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn11120
func Fn11120(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11159 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn11159
func Fn11159(*base.Module, int32) int32
//go:linkname Fn11160 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn11160
func Fn11160(*base.Module, int32) int32
//go:linkname Fn11476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn11476
func Fn11476(*base.Module, int32)
//go:linkname Fn11494 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn11494
func Fn11494(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11507 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn11507
func Fn11507(*base.Module, int32, int32, int32)
//go:linkname Fn11510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn11510
func Fn11510(*base.Module, int32) int32
//go:linkname Fn11542 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148.Fn11542
func Fn11542(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn11625
func Fn11625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11653 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn11653
func Fn11653(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11660 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn11660
func Fn11660(*base.Module, int32, int32) int32
//go:linkname Fn11661 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn11661
func Fn11661(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11662 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn11662
func Fn11662(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11672 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn11672
func Fn11672(*base.Module, int32, int32) int32
//go:linkname Fn11692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p136.Fn11692
func Fn11692(*base.Module, int32, int32) int32
