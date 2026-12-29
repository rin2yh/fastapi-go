//go:build !arm64 && !amd64

package p25

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn1666 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1666
func Fn1666(*base.Module, int32) int32
//go:linkname Fn1775 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1775
func Fn1775(*base.Module) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn1830 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1830
func Fn1830(*base.Module, int32, int32) int32
//go:linkname Fn1838 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1838
func Fn1838(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1839 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1839
func Fn1839(*base.Module, int32, int32) int32
//go:linkname Fn1843 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1843
func Fn1843(*base.Module, int32, int32) int32
//go:linkname Fn1891 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1891
func Fn1891(*base.Module, int32) int32
//go:linkname Fn2067 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2067
func Fn2067(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2180 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2180
func Fn2180(*base.Module, int32, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2200 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2200
func Fn2200(*base.Module, int32)
//go:linkname Fn2468 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2468
func Fn2468(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2710 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn2710
func Fn2710(*base.Module, int32, int32) int32
//go:linkname Fn2711 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2711
func Fn2711(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3210 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3210
func Fn3210(*base.Module, int32) int32
//go:linkname Fn3362 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3362
func Fn3362(*base.Module, int32, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4216 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4216
func Fn4216(*base.Module, int32) int32
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn8558 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8558
func Fn8558(*base.Module)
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
//go:linkname Fn8586 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8586
func Fn8586(*base.Module, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8628 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8628
func Fn8628(*base.Module)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8639 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8639
func Fn8639(*base.Module) int32
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8644 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8644
func Fn8644(*base.Module, int32, int32) int32
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8669
func Fn8669(*base.Module, int32, int32)
//go:linkname Fn8712 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn8712
func Fn8712(*base.Module, int32, int32, int32) int32
//go:linkname Fn8785 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8785
func Fn8785(*base.Module, int32, int32, int32)
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn8949 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn8949
func Fn8949(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9149 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9149
func Fn9149(*base.Module, int32, int32) int32
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9350 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9350
func Fn9350(*base.Module, int32)
//go:linkname Fn9351 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9351
func Fn9351(*base.Module, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9638
func Fn9638(*base.Module, int32)
//go:linkname Fn9743 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9743
func Fn9743(*base.Module, int32)
//go:linkname Fn9791 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9791
func Fn9791(*base.Module, int32)
//go:linkname Fn9792 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9792
func Fn9792(*base.Module, int32)
//go:linkname Fn9798 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn9798
func Fn9798(*base.Module, int32, int32)
//go:linkname Fn10055 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn10055
func Fn10055(*base.Module, int32, int32)
//go:linkname Fn10056 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn10056
func Fn10056(*base.Module, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn10203
func Fn10203(*base.Module, int32, int32, int32)
//go:linkname Fn10204 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn10204
func Fn10204(*base.Module, int32, int32, int32) int32
//go:linkname Fn10205 github.com/rin2yh/fastapi-go/internal/guest/p29.Fn10205
func Fn10205(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10206 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn10206
func Fn10206(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10209 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn10209
func Fn10209(*base.Module, int32, int32, int32)
//go:linkname Fn10210 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn10210
func Fn10210(*base.Module, int32, int32, int32) int32
//go:linkname Fn10219 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10219
func Fn10219(*base.Module, int32)
//go:linkname Fn10220 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn10220
func Fn10220(*base.Module, int32)
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10393 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10393
func Fn10393(*base.Module, int32, int32)
//go:linkname Fn10409 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10409
func Fn10409(*base.Module, int32, int32, int32)
//go:linkname Fn10410 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10410
func Fn10410(*base.Module, int32, int32, int32)
//go:linkname Fn10762 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn10762
func Fn10762(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10777 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn10777
func Fn10777(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10778 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn10778
func Fn10778(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10794 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10794
func Fn10794(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10811 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10811
func Fn10811(*base.Module, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11134 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11134
func Fn11134(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11264 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11264
func Fn11264(*base.Module, int32)
//go:linkname Fn11267 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn11267
func Fn11267(*base.Module, int32, int32)
//go:linkname Fn11363 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn11363
func Fn11363(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11364 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11364
func Fn11364(*base.Module, int32, int32, int32)
//go:linkname Fn11367 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn11367
func Fn11367(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11369 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn11369
func Fn11369(*base.Module, int32, int32, int32)
//go:linkname Fn11370 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn11370
func Fn11370(*base.Module, int32, int32, int32)
//go:linkname Fn11371 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn11371
func Fn11371(*base.Module, int32, int32, int32)
//go:linkname Fn11373 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn11373
func Fn11373(*base.Module, int32, int32, int32)
//go:linkname Fn11374 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn11374
func Fn11374(*base.Module, int32, int32, int32)
//go:linkname Fn11375 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn11375
func Fn11375(*base.Module, int32, int32, int32)
//go:linkname Fn11376 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11376
func Fn11376(*base.Module, int32, int32)
//go:linkname Fn11377 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn11377
func Fn11377(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11378 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn11378
func Fn11378(*base.Module, int32, int32, int32)
//go:linkname Fn11379 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn11379
func Fn11379(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11380 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn11380
func Fn11380(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11411
func Fn11411(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12721 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12721
func Fn12721(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12724 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12724
func Fn12724(*base.Module, int32)
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12726
func Fn12726(*base.Module, int32, int32) int32
//go:linkname Fn12727 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
