//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn583 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn583
func Fn583(*base.Module, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn640 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn640
func Fn640(*base.Module, int32) int32
//go:linkname Fn641 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn641
func Fn641(*base.Module, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn972 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn972
func Fn972(*base.Module, int32) float64
//go:linkname Fn974 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn974
func Fn974(*base.Module, int32) float64
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn1824 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1824
func Fn1824(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2566 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2566
func Fn2566(*base.Module, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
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
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8639 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8639
func Fn8639(*base.Module) int32
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8640
func Fn8640(*base.Module) int32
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
//go:linkname Fn8706 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8706
func Fn8706(*base.Module, int32) int32
//go:linkname Fn8707 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8707
func Fn8707(*base.Module, int32) int32
//go:linkname Fn8708 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8708
func Fn8708(*base.Module, int32) int32
//go:linkname Fn8714 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8714
func Fn8714(*base.Module, int32, int32)
//go:linkname Fn8717 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8717
func Fn8717(*base.Module, int32, int32)
//go:linkname Fn8735 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8735
func Fn8735(*base.Module, int32)
//go:linkname Fn8753 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8753
func Fn8753(*base.Module, int32, int32)
//go:linkname Fn8760 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8760
func Fn8760(*base.Module, int32, int32)
//go:linkname Fn8765 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8765
func Fn8765(*base.Module, int32, int32)
//go:linkname Fn8782 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn8782
func Fn8782(*base.Module, int32, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8794 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8794
func Fn8794(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8795 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8795
func Fn8795(*base.Module, int32, int32)
//go:linkname Fn8817 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn8817
func Fn8817(*base.Module, int32) int32
//go:linkname Fn8819 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8819
func Fn8819(*base.Module, int32)
//go:linkname Fn8820 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn8820
func Fn8820(*base.Module, int32, int32)
//go:linkname Fn8822 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8822
func Fn8822(*base.Module, int32, int32, int32)
//go:linkname Fn8823 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8823
func Fn8823(*base.Module, int32, int32, int32)
//go:linkname Fn8833 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn8833
func Fn8833(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8852 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8852
func Fn8852(*base.Module, int32)
//go:linkname Fn8986 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8986
func Fn8986(*base.Module, int32, int32) int32
//go:linkname Fn8989 github.com/rin2yh/fastapi-go/internal/guest/p8.Fn8989
func Fn8989(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8990 github.com/rin2yh/fastapi-go/internal/guest/p10.Fn8990
func Fn8990(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8991 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn8991
func Fn8991(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8992 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8992
func Fn8992(*base.Module, int32, int32)
//go:linkname Fn8995 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8995
func Fn8995(*base.Module, int32, int32)
//go:linkname Fn9026 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn9026
func Fn9026(*base.Module, int32, int32, int64)
//go:linkname Fn9040 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9040
func Fn9040(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9042 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9042
func Fn9042(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9045 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9045
func Fn9045(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9047 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9047
func Fn9047(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9048 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9048
func Fn9048(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9049 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9049
func Fn9049(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9050 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9050
func Fn9050(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9067 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9067
func Fn9067(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9069 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9069
func Fn9069(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9070 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9070
func Fn9070(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9072 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9072
func Fn9072(*base.Module, int32, int32)
//go:linkname Fn9079 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9079
func Fn9079(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9080 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9080
func Fn9080(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9081 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9081
func Fn9081(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9082 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9082
func Fn9082(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9086 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn9086
func Fn9086(*base.Module, int32, int32, int64)
//go:linkname Fn9087 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9087
func Fn9087(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9095 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9095
func Fn9095(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9097 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9097
func Fn9097(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9098 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9098
func Fn9098(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9100 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9100
func Fn9100(*base.Module, int32, int32)
//go:linkname Fn9107 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9107
func Fn9107(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9108 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9108
func Fn9108(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9109 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9109
func Fn9109(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9110 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9110
func Fn9110(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9114 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9125 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn9125
func Fn9125(*base.Module, int32, int32) int32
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
//go:linkname Fn9141 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn9141
func Fn9141(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9143 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9143
func Fn9143(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9149 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9149
func Fn9149(*base.Module, int32, int32) int32
//go:linkname Fn9200 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn9200
func Fn9200(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9202 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9202
func Fn9202(*base.Module, int32, int32, int32)
//go:linkname Fn9203 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn9203
func Fn9203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9204 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn9204
func Fn9204(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9350 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9350
func Fn9350(*base.Module, int32)
//go:linkname Fn9351 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9351
func Fn9351(*base.Module, int32)
//go:linkname Fn9590 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9590
func Fn9590(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9591 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn9591
func Fn9591(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9593 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn9593
func Fn9593(*base.Module, int32, int32, int32)
//go:linkname Fn9594 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn9594
func Fn9594(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9595 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn9595
func Fn9595(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9598 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn9598
func Fn9598(*base.Module, int32, int32, float64)
//go:linkname Fn9600 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn9600
func Fn9600(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9603 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn9603
func Fn9603(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9604 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn9604
func Fn9604(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9634
func Fn9634(*base.Module, int32, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9638
func Fn9638(*base.Module, int32)
//go:linkname Fn9683 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn9683
func Fn9683(*base.Module, int32, int32)
//go:linkname Fn10242 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10242
func Fn10242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10244 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10244
func Fn10244(*base.Module, int32, int32)
//go:linkname Fn10245 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10245
func Fn10245(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10253 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10253
func Fn10253(*base.Module, int32)
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10329 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10329
func Fn10329(*base.Module, int32, int32, int32)
//go:linkname Fn10332 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn10332
func Fn10332(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10334 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10334
func Fn10334(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10335 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10335
func Fn10335(*base.Module, int32, int32)
//go:linkname Fn10336 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10336
func Fn10336(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10337 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10337
func Fn10337(*base.Module, int32, int32, int32) int32
//go:linkname Fn10410 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10410
func Fn10410(*base.Module, int32, int32, int32)
//go:linkname Fn10552 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10552
func Fn10552(*base.Module, int32, int32)
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn10562 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn10562
func Fn10562(*base.Module, int32, int32) int32
//go:linkname Fn10891 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10891
func Fn10891(*base.Module, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11411
func Fn11411(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12343 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn12343
func Fn12343(*base.Module, int32) int32
//go:linkname Fn12439 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn12439
func Fn12439(*base.Module)
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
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
