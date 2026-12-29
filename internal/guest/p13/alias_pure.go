//go:build !arm64 && !amd64

package p13

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn509 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn509
func Fn509(*base.Module, int32, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn585 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn585
func Fn585(*base.Module, int32, int32, int32) int32
//go:linkname Fn643 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn643
func Fn643(*base.Module, int32, int32) int32
//go:linkname Fn739 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn739
func Fn739(*base.Module, int32, int32) int32
//go:linkname Fn755 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn755
func Fn755(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn864 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn864
func Fn864(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn874
func Fn874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1650 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1650
func Fn1650(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1685 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn1685
func Fn1685(*base.Module, int32, int32, int32) int32
//go:linkname Fn1775 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1775
func Fn1775(*base.Module) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1800 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1800
func Fn1800(*base.Module, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn1821 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1821
func Fn1821(*base.Module, int32, int32, int32) int32
//go:linkname Fn2000 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn2000
func Fn2000(*base.Module, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2146 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2146
func Fn2146(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2170 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2178 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2178
func Fn2178(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2452 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn2452
func Fn2452(*base.Module, int32, int32) int32
//go:linkname Fn2460 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3052
func Fn3052(*base.Module, int32, int32, int32) int32
//go:linkname Fn3077 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn3077
func Fn3077(*base.Module, int32, int32) int32
//go:linkname Fn3078 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3078
func Fn3078(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3081 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3081
func Fn3081(*base.Module, int32, int32, int32) int32
//go:linkname Fn3134 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn3134
func Fn3134(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3414 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn3414
func Fn3414(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3545 github.com/rin2yh/fastapi-go/internal/guest/p6.Fn3545
func Fn3545(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3579 github.com/rin2yh/fastapi-go/internal/guest/p6.Fn3579
func Fn3579(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3580 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn3580
func Fn3580(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3581 github.com/rin2yh/fastapi-go/internal/guest/p6.Fn3581
func Fn3581(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3582 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn3582
func Fn3582(*base.Module, int32, int32, int32) int32
//go:linkname Fn3583 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn3583
func Fn3583(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3586 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn3586
func Fn3586(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3593 github.com/rin2yh/fastapi-go/internal/guest/p32.Fn3593
func Fn3593(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3722
func Fn3722(*base.Module, int32, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4107
func Fn4107(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4114 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4114
func Fn4114(*base.Module, int32, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4116
func Fn4116(*base.Module) int32
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4117
func Fn4117(*base.Module, int32, int32) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn5193 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn5193
func Fn5193(*base.Module, int32, int32) float64
//go:linkname Fn5201 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn5201
func Fn5201(*base.Module, int32, int32) float64
//go:linkname Fn5679 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn5679
func Fn5679(*base.Module, int32, int32, int32) int32
//go:linkname Fn5680 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn5680
func Fn5680(*base.Module, int32, int32, int32) int32
//go:linkname Fn5681 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn5681
func Fn5681(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5682 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn5682
func Fn5682(*base.Module, int32, int32, int32) int32
//go:linkname Fn5683 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn5683
func Fn5683(*base.Module, int32, int32, int32) int32
//go:linkname Fn5684 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn5684
func Fn5684(*base.Module, int32, int32, int32) int32
//go:linkname Fn5685 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5685
func Fn5685(*base.Module, int32, int32, int32) int32
//go:linkname Fn5686 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn5686
func Fn5686(*base.Module, int32, int32, int32) int32
//go:linkname Fn5690 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn5690
func Fn5690(*base.Module, int32, int32, int32) int32
//go:linkname Fn5692 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn5692
func Fn5692(*base.Module, int32, int32, int32) int32
//go:linkname Fn5695 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn5695
func Fn5695(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8566
func Fn8566(*base.Module, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8606 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8606
func Fn8606(*base.Module, int32, int32, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8831 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn8831
func Fn8831(*base.Module, int32, int32, int32)
//go:linkname Fn9137 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn9137
func Fn9137(*base.Module, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11118 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11118
func Fn11118(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11581 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11581
func Fn11581(*base.Module, int32)
//go:linkname Fn11582 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn11582
func Fn11582(*base.Module, int32)
//go:linkname Fn11583 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn11583
func Fn11583(*base.Module, int32)
//go:linkname Fn11586 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn11586
func Fn11586(*base.Module, int32, int32, int32)
//go:linkname Fn11598 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn11598
func Fn11598(*base.Module, int32)
//go:linkname Fn11641 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn11641
func Fn11641(*base.Module, int32, int32)
//go:linkname Fn11680 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn11680
func Fn11680(*base.Module, int32, int32)
//go:linkname Fn11921 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11921
func Fn11921(*base.Module, int32)
//go:linkname Fn12062 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12062
func Fn12062(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12072 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn12072
func Fn12072(*base.Module, int32, int32, int32)
//go:linkname Fn12073 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn12073
func Fn12073(*base.Module, int32, int32, int32)
//go:linkname Fn12074 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn12074
func Fn12074(*base.Module, int32, int32, int32)
//go:linkname Fn12080 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn12080
func Fn12080(*base.Module, int32)
//go:linkname Fn12081 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn12081
func Fn12081(*base.Module, int32)
//go:linkname Fn12083 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn12083
func Fn12083(*base.Module, int32, int32)
//go:linkname Fn12084 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn12084
func Fn12084(*base.Module, int32)
//go:linkname Fn12086 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn12086
func Fn12086(*base.Module, int32, int32)
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12664 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12664
func Fn12664(*base.Module, int32, int64)
//go:linkname Fn12666 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn12666
func Fn12666(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn12691 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12691
func Fn12691(*base.Module, int32, int32) int32
//go:linkname Fn12721 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12721
func Fn12721(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12724 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12724
func Fn12724(*base.Module, int32)
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12727 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
