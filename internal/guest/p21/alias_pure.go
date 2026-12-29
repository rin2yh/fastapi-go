//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn501 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn584 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn584
func Fn584(*base.Module, int32) int32
//go:linkname Fn597 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn641 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn641
func Fn641(*base.Module, int32) int32
//go:linkname Fn642 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn642
func Fn642(*base.Module, int32) int32
//go:linkname Fn860 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn973 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn973
func Fn973(*base.Module, int32) float64
//go:linkname Fn975 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn975
func Fn975(*base.Module, int32) float64
//go:linkname Fn1341 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1646 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2567 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn8540 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8540
func Fn8540(*base.Module, int32)
//go:linkname Fn8559 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8559
func Fn8559(*base.Module)
//go:linkname Fn8560 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8560
func Fn8560(*base.Module, int32)
//go:linkname Fn8561 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8561
func Fn8561(*base.Module, int32, int32)
//go:linkname Fn8562 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8562
func Fn8562(*base.Module, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8567 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8567
func Fn8567(*base.Module, int32, int32)
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8596
func Fn8596(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8612 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8612
func Fn8612(*base.Module, int32)
//go:linkname Fn8628 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8628
func Fn8628(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8641 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8641
func Fn8641(*base.Module) int32
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8679 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8679
func Fn8679(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8687
func Fn8687(*base.Module, int32, int32)
//go:linkname Fn8691 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn8691
func Fn8691(*base.Module, int32, int32, int32) int32
//go:linkname Fn8692 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn8692
func Fn8692(*base.Module, int32, int32) int32
//go:linkname Fn8711 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8711
func Fn8711(*base.Module, int32) int32
//go:linkname Fn8712 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8712
func Fn8712(*base.Module, int32) int32
//go:linkname Fn8713 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8713
func Fn8713(*base.Module, int32) int32
//go:linkname Fn8719 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8719
func Fn8719(*base.Module, int32, int32)
//go:linkname Fn8722 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8722
func Fn8722(*base.Module, int32, int32)
//go:linkname Fn8740 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8740
func Fn8740(*base.Module, int32)
//go:linkname Fn8758 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8758
func Fn8758(*base.Module, int32, int32)
//go:linkname Fn8765 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8765
func Fn8765(*base.Module, int32, int32)
//go:linkname Fn8770 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8770
func Fn8770(*base.Module, int32, int32)
//go:linkname Fn8787 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn8787
func Fn8787(*base.Module, int32, int32, int32)
//go:linkname Fn8798 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8798
func Fn8798(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8799 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8799
func Fn8799(*base.Module, int32, int32)
//go:linkname Fn8821 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn8821
func Fn8821(*base.Module, int32) int32
//go:linkname Fn8823 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8823
func Fn8823(*base.Module, int32)
//go:linkname Fn8824 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn8824
func Fn8824(*base.Module, int32, int32)
//go:linkname Fn8826 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8826
func Fn8826(*base.Module, int32, int32, int32)
//go:linkname Fn8827 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8827
func Fn8827(*base.Module, int32, int32, int32)
//go:linkname Fn8837 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn8837
func Fn8837(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8856 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8856
func Fn8856(*base.Module, int32)
//go:linkname Fn8990 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8990
func Fn8990(*base.Module, int32, int32) int32
//go:linkname Fn8993 github.com/rin2yh/fastapi-go/internal/guest/p8.Fn8993
func Fn8993(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8994 github.com/rin2yh/fastapi-go/internal/guest/p10.Fn8994
func Fn8994(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8995 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn8995
func Fn8995(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8996 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8996
func Fn8996(*base.Module, int32, int32)
//go:linkname Fn8999 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8999
func Fn8999(*base.Module, int32, int32)
//go:linkname Fn9030 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn9030
func Fn9030(*base.Module, int32, int32, int64)
//go:linkname Fn9044 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9044
func Fn9044(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9046 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9046
func Fn9046(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9049 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9049
func Fn9049(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9051 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9051
func Fn9051(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9052 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9052
func Fn9052(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9053 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9053
func Fn9053(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9054 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9054
func Fn9054(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9071 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9071
func Fn9071(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9073 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9073
func Fn9073(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9074 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9074
func Fn9074(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9076 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9076
func Fn9076(*base.Module, int32, int32)
//go:linkname Fn9083 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9083
func Fn9083(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9084 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9084
func Fn9084(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9085 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9085
func Fn9085(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9086 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9086
func Fn9086(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9090 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn9090
func Fn9090(*base.Module, int32, int32, int64)
//go:linkname Fn9091 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9091
func Fn9091(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9099 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9099
func Fn9099(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9101 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9101
func Fn9101(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9102 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9102
func Fn9102(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9104 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9104
func Fn9104(*base.Module, int32, int32)
//go:linkname Fn9111 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9111
func Fn9111(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9112 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9112
func Fn9112(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9113 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn9113
func Fn9113(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9114 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9118 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9118
func Fn9118(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9129 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn9129
func Fn9129(*base.Module, int32, int32) int32
//go:linkname Fn9132 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn9132
func Fn9132(*base.Module, int32, int32) int32
//go:linkname Fn9133 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn9133
func Fn9133(*base.Module, int32, int32, int32)
//go:linkname Fn9134 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9134
func Fn9134(*base.Module, int32, int32)
//go:linkname Fn9135 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn9135
func Fn9135(*base.Module, int32, int32, float64)
//go:linkname Fn9141 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn9141
func Fn9141(*base.Module, int32)
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9142
func Fn9142(*base.Module, int32, int32, int32)
//go:linkname Fn9145 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn9145
func Fn9145(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9147 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9147
func Fn9147(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9153
func Fn9153(*base.Module, int32, int32) int32
//go:linkname Fn9204 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn9204
func Fn9204(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9206 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9206
func Fn9206(*base.Module, int32, int32, int32)
//go:linkname Fn9207 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn9207
func Fn9207(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9208 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn9208
func Fn9208(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9354 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9354
func Fn9354(*base.Module, int32)
//go:linkname Fn9355 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9355
func Fn9355(*base.Module, int32)
//go:linkname Fn9594 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9594
func Fn9594(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9595 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn9595
func Fn9595(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9597 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn9597
func Fn9597(*base.Module, int32, int32, int32)
//go:linkname Fn9598 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn9598
func Fn9598(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9599 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn9599
func Fn9599(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9602 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn9602
func Fn9602(*base.Module, int32, int32, float64)
//go:linkname Fn9604 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn9604
func Fn9604(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9607 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn9607
func Fn9607(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9608 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn9608
func Fn9608(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9634
func Fn9634(*base.Module, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9638
func Fn9638(*base.Module, int32, int32)
//go:linkname Fn9642 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9642
func Fn9642(*base.Module, int32)
//go:linkname Fn9687 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn9687
func Fn9687(*base.Module, int32, int32)
//go:linkname Fn10246 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10246
func Fn10246(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10248 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10248
func Fn10248(*base.Module, int32, int32)
//go:linkname Fn10249 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10249
func Fn10249(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10257 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10257
func Fn10257(*base.Module, int32)
//go:linkname Fn10264 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10264
func Fn10264(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10333 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10333
func Fn10333(*base.Module, int32, int32, int32)
//go:linkname Fn10336 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn10336
func Fn10336(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10338 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10338
func Fn10338(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10339 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10339
func Fn10339(*base.Module, int32, int32)
//go:linkname Fn10340 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10340
func Fn10340(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10341 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10341
func Fn10341(*base.Module, int32, int32, int32) int32
//go:linkname Fn10414 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10414
func Fn10414(*base.Module, int32, int32, int32)
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn10566 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn10566
func Fn10566(*base.Module, int32, int32) int32
//go:linkname Fn10895 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10895
func Fn10895(*base.Module, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11412 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12344 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn12344
func Fn12344(*base.Module, int32) int32
//go:linkname Fn12440 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn12440
func Fn12440(*base.Module)
//go:linkname Fn12675 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
