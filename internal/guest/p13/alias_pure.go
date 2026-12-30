//go:build !arm64 && !amd64

package p13

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn644
func Fn644(*base.Module, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn756 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn756
func Fn756(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn865 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn865
func Fn865(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1651 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1651
func Fn1651(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1686 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn1686
func Fn1686(*base.Module, int32, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn1801
func Fn1801(*base.Module, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1822 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1822
func Fn1822(*base.Module, int32, int32, int32) int32
//go:linkname Fn2001 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn2001
func Fn2001(*base.Module, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2147
func Fn2147(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2179 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn2179
func Fn2179(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2453 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn2453
func Fn2453(*base.Module, int32, int32) int32
//go:linkname Fn2461 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3053 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3053
func Fn3053(*base.Module, int32, int32, int32) int32
//go:linkname Fn3078 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn3078
func Fn3078(*base.Module, int32, int32) int32
//go:linkname Fn3079 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn3079
func Fn3079(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3082 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn3082
func Fn3082(*base.Module, int32, int32, int32) int32
//go:linkname Fn3135 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn3135
func Fn3135(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3415 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3546 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p6.Fn3546
func Fn3546(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3580 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p6.Fn3580
func Fn3580(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3581 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn3581
func Fn3581(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3582 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p6.Fn3582
func Fn3582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn3583
func Fn3583(*base.Module, int32, int32, int32) int32
//go:linkname Fn3584 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn3584
func Fn3584(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3587 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn3587
func Fn3587(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p32.Fn3594
func Fn3594(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3723
func Fn3723(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4108 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4699 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4699
func Fn4699(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn5194 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn5194
func Fn5194(*base.Module, int32, int32) float64
//go:linkname Fn5202 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p31.Fn5202
func Fn5202(*base.Module, int32, int32) float64
//go:linkname Fn5680 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn5680
func Fn5680(*base.Module, int32, int32, int32) int32
//go:linkname Fn5681 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn5681
func Fn5681(*base.Module, int32, int32, int32) int32
//go:linkname Fn5682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn5682
func Fn5682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5683 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn5683
func Fn5683(*base.Module, int32, int32, int32) int32
//go:linkname Fn5684 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn5684
func Fn5684(*base.Module, int32, int32, int32) int32
//go:linkname Fn5685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn5685
func Fn5685(*base.Module, int32, int32, int32) int32
//go:linkname Fn5686 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5686
func Fn5686(*base.Module, int32, int32, int32) int32
//go:linkname Fn5687 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn5687
func Fn5687(*base.Module, int32, int32, int32) int32
//go:linkname Fn5691 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn5691
func Fn5691(*base.Module, int32, int32, int32) int32
//go:linkname Fn5693 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn5693
func Fn5693(*base.Module, int32, int32, int32) int32
//go:linkname Fn5696 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn5696
func Fn5696(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8571
func Fn8571(*base.Module, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8611
func Fn8611(*base.Module, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8838 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn8838
func Fn8838(*base.Module, int32, int32, int32)
//go:linkname Fn9144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn9144
func Fn9144(*base.Module, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11123 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11123
func Fn11123(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11582 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11582
func Fn11582(*base.Module, int32)
//go:linkname Fn11583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn11583
func Fn11583(*base.Module, int32)
//go:linkname Fn11584 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn11584
func Fn11584(*base.Module, int32)
//go:linkname Fn11587 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn11587
func Fn11587(*base.Module, int32, int32, int32)
//go:linkname Fn11599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn11599
func Fn11599(*base.Module, int32)
//go:linkname Fn11642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn11642
func Fn11642(*base.Module, int32, int32)
//go:linkname Fn11681 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p34.Fn11681
func Fn11681(*base.Module, int32, int32)
//go:linkname Fn11922 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11922
func Fn11922(*base.Module, int32)
//go:linkname Fn12063 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12073 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn12073
func Fn12073(*base.Module, int32, int32, int32)
//go:linkname Fn12074 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn12074
func Fn12074(*base.Module, int32, int32, int32)
//go:linkname Fn12075 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn12075
func Fn12075(*base.Module, int32, int32, int32)
//go:linkname Fn12081 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn12081
func Fn12081(*base.Module, int32)
//go:linkname Fn12082 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn12082
func Fn12082(*base.Module, int32)
//go:linkname Fn12084 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn12084
func Fn12084(*base.Module, int32, int32)
//go:linkname Fn12085 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn12085
func Fn12085(*base.Module, int32)
//go:linkname Fn12087 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn12087
func Fn12087(*base.Module, int32, int32)
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12665
func Fn12665(*base.Module, int32, int64)
//go:linkname Fn12667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn12667
func Fn12667(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
