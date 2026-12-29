//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn582 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn582
func Fn582(*base.Module, int32, int32) int32
//go:linkname Fn584 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn584
func Fn584(*base.Module, int32, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn972 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn972
func Fn972(*base.Module, int32) float64
//go:linkname Fn974 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn974
func Fn974(*base.Module, int32) float64
//go:linkname Fn1129 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1129
func Fn1129(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1335 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn1335
func Fn1335(*base.Module, float64) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1668 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1668
func Fn1668(*base.Module, int64) int32
//go:linkname Fn1775 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1775
func Fn1775(*base.Module) int32
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn1836 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn1836
func Fn1836(*base.Module, int32) int32
//go:linkname Fn1912 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn1912
func Fn1912(*base.Module, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2359 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2359
func Fn2359(*base.Module, int32, int32) int32
//go:linkname Fn2360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2360
func Fn2360(*base.Module, int32)
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2365
func Fn2365(*base.Module, int32) int32
//go:linkname Fn2366 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2366
func Fn2366(*base.Module, int32) int32
//go:linkname Fn2459 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2459
func Fn2459(*base.Module, int32) int32
//go:linkname Fn2460 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2469 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2566 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2566
func Fn2566(*base.Module, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn3048 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3048
func Fn3048(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn4106 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4106
func Fn4106(*base.Module, int32, int32, int32)
//go:linkname Fn4114 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4114
func Fn4114(*base.Module, int32, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4117
func Fn4117(*base.Module, int32, int32) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4118
func Fn4118(*base.Module, int32, int32)
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4224 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4224
func Fn4224(*base.Module, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4685 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4685
func Fn4685(*base.Module, int32, int32) int32
//go:linkname Fn4686 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4686
func Fn4686(*base.Module, int32, int32) int32
//go:linkname Fn4689 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4689
func Fn4689(*base.Module, int32, int32)
//go:linkname Fn4716 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn4716
func Fn4716(*base.Module, int32, int32, int32)
//go:linkname Fn4717 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4717
func Fn4717(*base.Module, int32, int32, int32)
//go:linkname Fn4753 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4753
func Fn4753(*base.Module, int32, int32)
//go:linkname Fn4820 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4820
func Fn4820(*base.Module, int32)
//go:linkname Fn5219 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5219
func Fn5219(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5221 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5221
func Fn5221(*base.Module) int32
//go:linkname Fn5223 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn5223
func Fn5223(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8035 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn8035
func Fn8035(*base.Module, int32, int32, int32)
//go:linkname Fn8539 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8539
func Fn8539(*base.Module, int32)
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
//go:linkname Fn8568 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8568
func Fn8568(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8586 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8586
func Fn8586(*base.Module, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8611 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8611
func Fn8611(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8630
func Fn8630(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn8686 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn8686
func Fn8686(*base.Module, int32, int32, int32) int32
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn8687
func Fn8687(*base.Module, int32, int32) int32
//go:linkname Fn8688 github.com/rin2yh/fastapi-go/internal/guest/p15.Fn8688
func Fn8688(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8706 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8706
func Fn8706(*base.Module, int32) int32
//go:linkname Fn8707 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8707
func Fn8707(*base.Module, int32) int32
//go:linkname Fn8708 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8708
func Fn8708(*base.Module, int32) int32
//go:linkname Fn8712 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn8712
func Fn8712(*base.Module, int32, int32, int32) int32
//go:linkname Fn8714 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8714
func Fn8714(*base.Module, int32, int32)
//go:linkname Fn8726 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8726
func Fn8726(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8735 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8735
func Fn8735(*base.Module, int32)
//go:linkname Fn8736 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8736
func Fn8736(*base.Module, int32, int32, int32)
//go:linkname Fn8748 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn8748
func Fn8748(*base.Module, int32, int32, int32)
//go:linkname Fn8750 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8750
func Fn8750(*base.Module, int32, int32, int32)
//go:linkname Fn8752 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8752
func Fn8752(*base.Module, int32, int32, int32)
//go:linkname Fn8753 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8753
func Fn8753(*base.Module, int32, int32)
//go:linkname Fn8754 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn8754
func Fn8754(*base.Module, int32, int32, int32)
//go:linkname Fn8760 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8760
func Fn8760(*base.Module, int32, int32)
//go:linkname Fn8781 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8781
func Fn8781(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8785 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8785
func Fn8785(*base.Module, int32, int32, int32)
//go:linkname Fn8790 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8790
func Fn8790(*base.Module, int32)
//go:linkname Fn8791 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8791
func Fn8791(*base.Module, int32, int32)
//go:linkname Fn8807 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8807
func Fn8807(*base.Module, int32, int32) int32
//go:linkname Fn8811 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8811
func Fn8811(*base.Module) int32
//go:linkname Fn8819 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8819
func Fn8819(*base.Module, int32)
//go:linkname Fn8820 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn8820
func Fn8820(*base.Module, int32, int32)
//go:linkname Fn8828 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn8828
func Fn8828(*base.Module, int32, int32)
//go:linkname Fn8833 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn8833
func Fn8833(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8852 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8852
func Fn8852(*base.Module, int32)
//go:linkname Fn8854 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn8854
func Fn8854(*base.Module, int32, int32)
//go:linkname Fn8858 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8858
func Fn8858(*base.Module, int32)
//go:linkname Fn8859 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8859
func Fn8859(*base.Module, int32)
//go:linkname Fn8860 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8860
func Fn8860(*base.Module, int32, int32)
//go:linkname Fn8889 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn8889
func Fn8889(*base.Module, int32, int32, int32)
//go:linkname Fn8895 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8895
func Fn8895(*base.Module, int32, int32)
//go:linkname Fn8898 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8898
func Fn8898(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8899 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8899
func Fn8899(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8900 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn8900
func Fn8900(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8901 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8901
func Fn8901(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8904 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn8904
func Fn8904(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8907 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8907
func Fn8907(*base.Module, int32)
//go:linkname Fn8909 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8909
func Fn8909(*base.Module, int32, int32)
//go:linkname Fn8914 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn8914
func Fn8914(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8917 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8917
func Fn8917(*base.Module, int32, int32)
//go:linkname Fn8919 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8919
func Fn8919(*base.Module, int32)
//go:linkname Fn8922 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn8922
func Fn8922(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8923 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8923
func Fn8923(*base.Module, int32, int32) int32
//go:linkname Fn8924 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8924
func Fn8924(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8925 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8925
func Fn8925(*base.Module, int32) int32
//go:linkname Fn8927 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8927
func Fn8927(*base.Module, int32)
//go:linkname Fn8928 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8928
func Fn8928(*base.Module, int32, int32, int32)
//go:linkname Fn8929 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn8929
func Fn8929(*base.Module, int32)
//go:linkname Fn8930 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8930
func Fn8930(*base.Module, int32)
//go:linkname Fn8931 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8931
func Fn8931(*base.Module, int32, int32, int32)
//go:linkname Fn8935 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn8935
func Fn8935(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8936 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8936
func Fn8936(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8937 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn8937
func Fn8937(*base.Module, int32, int32)
//go:linkname Fn8940 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8940
func Fn8940(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8942 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8942
func Fn8942(*base.Module, int32, int32, int32) int32
//go:linkname Fn8943 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn8943
func Fn8943(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8946 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8946
func Fn8946(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8947 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8947
func Fn8947(*base.Module, int32)
//go:linkname Fn8949 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn8949
func Fn8949(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8951 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn8951
func Fn8951(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8952 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8952
func Fn8952(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8955 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn8955
func Fn8955(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8956 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8956
func Fn8956(*base.Module, int32, int32)
//go:linkname Fn8957 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn8957
func Fn8957(*base.Module, int32, int32)
//go:linkname Fn8963 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8963
func Fn8963(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8964 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8964
func Fn8964(*base.Module, int32)
//go:linkname Fn8975 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8975
func Fn8975(*base.Module, int32, int32, int32)
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8984
func Fn8984(*base.Module, int32) int32
//go:linkname Fn9138 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9138
func Fn9138(*base.Module, int32, int32, int32)
//go:linkname Fn9141 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn9141
func Fn9141(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9142
func Fn9142(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9144 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9144
func Fn9144(*base.Module, int32, int32)
//go:linkname Fn9150 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9150
func Fn9150(*base.Module, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11407 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11407
func Fn11407(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11411
func Fn11411(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12407 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn12407
func Fn12407(*base.Module)
//go:linkname Fn12452 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12452
func Fn12452(*base.Module, int32) int32
//go:linkname Fn12544 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12544
func Fn12544(*base.Module, int32) int32
//go:linkname Fn12549 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn12549
func Fn12549(*base.Module, int32, int32) int32
//go:linkname Fn12664 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12664
func Fn12664(*base.Module, int32, int64)
//go:linkname Fn12666 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn12666
func Fn12666(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn12668 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12668
func Fn12668(*base.Module, int32, int32, int32) int32
//go:linkname Fn12669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12669
func Fn12669(*base.Module, int32) int32
//go:linkname Fn12677 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12677
func Fn12677(*base.Module, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12686 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12686
func Fn12686(*base.Module, int32, int32, int32) int32
//go:linkname Fn12696 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12696
func Fn12696(*base.Module, int32, int32) int32
//go:linkname Fn12697 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12697
func Fn12697(*base.Module, int32, int32) int32
//go:linkname Fn12699 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12699
func Fn12699(*base.Module, int32) int32
//go:linkname Fn12700 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12700
func Fn12700(*base.Module, int32, int32, int32) int32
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
