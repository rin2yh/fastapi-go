//go:build !arm64 && !amd64

package p9

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn583 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn583
func Fn583(*base.Module, int32) int32
//go:linkname Fn584 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn584
func Fn584(*base.Module, int32, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn881 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn881
func Fn881(*base.Module, int32, int32) int32
//go:linkname Fn972 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn972
func Fn972(*base.Module, int32) float64
//go:linkname Fn974 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn974
func Fn974(*base.Module, int32) float64
//go:linkname Fn1129 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1129
func Fn1129(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn4106 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4106
func Fn4106(*base.Module, int32, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4117
func Fn4117(*base.Module, int32, int32) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4118
func Fn4118(*base.Module, int32, int32)
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4154 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4154
func Fn4154(*base.Module, int32)
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4820 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4820
func Fn4820(*base.Module, int32)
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
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8611 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8611
func Fn8611(*base.Module, int32)
//go:linkname Fn8627 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8627
func Fn8627(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8630
func Fn8630(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8644 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8644
func Fn8644(*base.Module, int32, int32) int32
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
//go:linkname Fn8703 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8703
func Fn8703(*base.Module, int32)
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
//go:linkname Fn8716 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8716
func Fn8716(*base.Module, int32)
//go:linkname Fn8719 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8719
func Fn8719(*base.Module, int32, int32, int32)
//go:linkname Fn8726 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8726
func Fn8726(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8735 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8735
func Fn8735(*base.Module, int32)
//go:linkname Fn8753 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8753
func Fn8753(*base.Module, int32, int32)
//go:linkname Fn8760 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8760
func Fn8760(*base.Module, int32, int32)
//go:linkname Fn8785 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8785
func Fn8785(*base.Module, int32, int32, int32)
//go:linkname Fn8790 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8790
func Fn8790(*base.Module, int32)
//go:linkname Fn8791 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8791
func Fn8791(*base.Module, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8795 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8795
func Fn8795(*base.Module, int32, int32)
//go:linkname Fn8807 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8807
func Fn8807(*base.Module, int32, int32) int32
//go:linkname Fn8811 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8811
func Fn8811(*base.Module) int32
//go:linkname Fn8819 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8819
func Fn8819(*base.Module, int32)
//go:linkname Fn8820 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn8820
func Fn8820(*base.Module, int32, int32)
//go:linkname Fn8821 github.com/rin2yh/fastapi-go/internal/guest/p2.Fn8821
func Fn8821(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8858 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8858
func Fn8858(*base.Module, int32)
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
//go:linkname Fn8903 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8903
func Fn8903(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8904 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn8904
func Fn8904(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8907 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8907
func Fn8907(*base.Module, int32)
//go:linkname Fn8909 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8909
func Fn8909(*base.Module, int32, int32)
//go:linkname Fn8914 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn8914
func Fn8914(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8915 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8915
func Fn8915(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn8938 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8938
func Fn8938(*base.Module, int32, int32)
//go:linkname Fn8939 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8939
func Fn8939(*base.Module, int32, int32) int32
//go:linkname Fn8940 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8940
func Fn8940(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8942 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8942
func Fn8942(*base.Module, int32, int32, int32) int32
//go:linkname Fn8943 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn8943
func Fn8943(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8947 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8947
func Fn8947(*base.Module, int32)
//go:linkname Fn8949 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn8949
func Fn8949(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8952 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8952
func Fn8952(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8955 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn8955
func Fn8955(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8956 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8956
func Fn8956(*base.Module, int32, int32)
//go:linkname Fn8957 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn8957
func Fn8957(*base.Module, int32, int32)
//go:linkname Fn8958 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8958
func Fn8958(*base.Module, int32, int32, int32)
//go:linkname Fn8963 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8963
func Fn8963(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8964 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8964
func Fn8964(*base.Module, int32)
//go:linkname Fn8975 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8975
func Fn8975(*base.Module, int32, int32, int32)
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8984
func Fn8984(*base.Module, int32) int32
//go:linkname Fn8992 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8992
func Fn8992(*base.Module, int32, int32)
//go:linkname Fn8995 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8995
func Fn8995(*base.Module, int32, int32)
//go:linkname Fn9002 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9002
func Fn9002(*base.Module, int32)
//go:linkname Fn9006 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9006
func Fn9006(*base.Module, int32)
//go:linkname Fn9028 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn9028
func Fn9028(*base.Module, int32)
//go:linkname Fn9086 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn9086
func Fn9086(*base.Module, int32, int32, int64)
//go:linkname Fn9091 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9091
func Fn9091(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9095 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9095
func Fn9095(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9097 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9097
func Fn9097(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9098 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9098
func Fn9098(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9099 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9099
func Fn9099(*base.Module, int32, int32, int32)
//go:linkname Fn9100 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9100
func Fn9100(*base.Module, int32, int32)
//go:linkname Fn9101 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9101
func Fn9101(*base.Module, int32, int32, int32)
//go:linkname Fn9102 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9102
func Fn9102(*base.Module, int32, int32)
//go:linkname Fn9104 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn9104
func Fn9104(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9105 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9105
func Fn9105(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9107 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9107
func Fn9107(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9108 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9108
func Fn9108(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9109 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9109
func Fn9109(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9110 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9110
func Fn9110(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9111 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn9111
func Fn9111(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9113 github.com/rin2yh/fastapi-go/internal/guest/p40.Fn9113
func Fn9113(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9114 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9116 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn9116
func Fn9116(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9128 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn9128
func Fn9128(*base.Module, int32, int32) int32
//go:linkname Fn9129 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn9129
func Fn9129(*base.Module, int32, int32, int32)
//go:linkname Fn9130 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9130
func Fn9130(*base.Module, int32, int32)
//go:linkname Fn9131 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn9131
func Fn9131(*base.Module, int32, int32, float64)
//go:linkname Fn9137 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn9137
func Fn9137(*base.Module, int32)
//go:linkname Fn9138 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9138
func Fn9138(*base.Module, int32, int32, int32)
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9142
func Fn9142(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9143 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9143
func Fn9143(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9144 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9144
func Fn9144(*base.Module, int32, int32)
//go:linkname Fn9149 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9149
func Fn9149(*base.Module, int32, int32) int32
//go:linkname Fn9150 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9150
func Fn9150(*base.Module, int32, int32)
//go:linkname Fn9163 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn9163
func Fn9163(*base.Module, int32, int32)
//go:linkname Fn9164 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9164
func Fn9164(*base.Module, int32, int32, int32)
//go:linkname Fn9165 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9165
func Fn9165(*base.Module, int32, int32, int32)
//go:linkname Fn9166 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn9166
func Fn9166(*base.Module, int32, int32, int32)
//go:linkname Fn9167 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9167
func Fn9167(*base.Module, int32, int32, int32)
//go:linkname Fn9168 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9168
func Fn9168(*base.Module, int32, int64)
//go:linkname Fn9171 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9171
func Fn9171(*base.Module, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11407 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11407
func Fn11407(*base.Module, int32)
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
