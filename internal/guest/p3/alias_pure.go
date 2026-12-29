//go:build !arm64 && !amd64

package p3

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn852 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn852
func Fn852(*base.Module, int32) int32
//go:linkname Fn860 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn860
func Fn860(*base.Module, int32, int32, int32) int32
//go:linkname Fn1226 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn1226
func Fn1226(*base.Module, int32, int32) int32
//go:linkname Fn1775 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1775
func Fn1775(*base.Module) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2169 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn2169
func Fn2169(*base.Module, int32, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2571 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2571
func Fn2571(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3053
func Fn3053(*base.Module, int32, int32)
//go:linkname Fn3323 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn3323
func Fn3323(*base.Module, int32, int32) int32
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn8559 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8559
func Fn8559(*base.Module, int32)
//go:linkname Fn8560 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8560
func Fn8560(*base.Module, int32, int32)
//go:linkname Fn8561 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8561
func Fn8561(*base.Module, int32)
//go:linkname Fn8565 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8565
func Fn8565(*base.Module, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8566
func Fn8566(*base.Module, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8639 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8639
func Fn8639(*base.Module) int32
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8784 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8784
func Fn8784(*base.Module, int32, int32, int32)
//go:linkname Fn9350 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9350
func Fn9350(*base.Module, int32)
//go:linkname Fn9351 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9351
func Fn9351(*base.Module, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9638
func Fn9638(*base.Module, int32)
//go:linkname Fn10242 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10242
func Fn10242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10329 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10329
func Fn10329(*base.Module, int32, int32, int32)
//go:linkname Fn10332 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn10332
func Fn10332(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10333 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn10333
func Fn10333(*base.Module, int32)
//go:linkname Fn10334 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10334
func Fn10334(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10335 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10335
func Fn10335(*base.Module, int32, int32)
//go:linkname Fn10337 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10337
func Fn10337(*base.Module, int32, int32, int32) int32
//go:linkname Fn10552 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10552
func Fn10552(*base.Module, int32, int32)
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn10563 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10563
func Fn10563(*base.Module, int32, int32, int32)
//go:linkname Fn10743 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10743
func Fn10743(*base.Module, int32, int32)
//go:linkname Fn10744 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10744
func Fn10744(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10745 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn10745
func Fn10745(*base.Module, int32, int32, int32)
//go:linkname Fn10746 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10746
func Fn10746(*base.Module, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11411
func Fn11411(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12716 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12716
func Fn12716(*base.Module, int32, int32, int32) int32
//go:linkname Fn12721 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12721
func Fn12721(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12724 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12724
func Fn12724(*base.Module, int32)
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
