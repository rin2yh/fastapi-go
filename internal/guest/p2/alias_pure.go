//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn501 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn583 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn583
func Fn583(*base.Module, int32, int32) int32
//go:linkname Fn585 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn585
func Fn585(*base.Module, int32, int32) int32
//go:linkname Fn597 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn973 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn973
func Fn973(*base.Module, int32) float64
//go:linkname Fn975 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn975
func Fn975(*base.Module, int32) float64
//go:linkname Fn1130 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1130
func Fn1130(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1336 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn1336
func Fn1336(*base.Module, float64) int32
//go:linkname Fn1341 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1669 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1837 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn1837
func Fn1837(*base.Module, int32) int32
//go:linkname Fn1913 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn1913
func Fn1913(*base.Module, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2360 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2360
func Fn2360(*base.Module, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2366 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2366
func Fn2366(*base.Module, int32) int32
//go:linkname Fn2367 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2367
func Fn2367(*base.Module, int32) int32
//go:linkname Fn2460 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2461 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2470 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4225 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4225
func Fn4225(*base.Module, int32) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4686 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4686
func Fn4686(*base.Module, int32, int32) int32
//go:linkname Fn4687 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4687
func Fn4687(*base.Module, int32, int32) int32
//go:linkname Fn4690 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4690
func Fn4690(*base.Module, int32, int32)
//go:linkname Fn4717 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn4717
func Fn4717(*base.Module, int32, int32, int32)
//go:linkname Fn4718 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4718
func Fn4718(*base.Module, int32, int32, int32)
//go:linkname Fn4754 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4754
func Fn4754(*base.Module, int32, int32)
//go:linkname Fn4821 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4821
func Fn4821(*base.Module, int32)
//go:linkname Fn5220 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5220
func Fn5220(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5222 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5222
func Fn5222(*base.Module) int32
//go:linkname Fn5224 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn5224
func Fn5224(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8036 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn8036
func Fn8036(*base.Module, int32, int32, int32)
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
//go:linkname Fn8569 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8569
func Fn8569(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8587 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8587
func Fn8587(*base.Module, int32, int32, int32)
//go:linkname Fn8590 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8590
func Fn8590(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8595
func Fn8595(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8596
func Fn8596(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8612 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8612
func Fn8612(*base.Module, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8687
func Fn8687(*base.Module, int32, int32)
//go:linkname Fn8691 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn8691
func Fn8691(*base.Module, int32, int32, int32) int32
//go:linkname Fn8692 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn8692
func Fn8692(*base.Module, int32, int32) int32
//go:linkname Fn8693 github.com/rin2yh/fastapi-go/internal/guest/p15.Fn8693
func Fn8693(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8711 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8711
func Fn8711(*base.Module, int32) int32
//go:linkname Fn8712 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8712
func Fn8712(*base.Module, int32) int32
//go:linkname Fn8713 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8713
func Fn8713(*base.Module, int32) int32
//go:linkname Fn8717 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn8717
func Fn8717(*base.Module, int32, int32, int32) int32
//go:linkname Fn8719 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8719
func Fn8719(*base.Module, int32, int32)
//go:linkname Fn8731 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8731
func Fn8731(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8740 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8740
func Fn8740(*base.Module, int32)
//go:linkname Fn8741 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8741
func Fn8741(*base.Module, int32, int32, int32)
//go:linkname Fn8753 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn8753
func Fn8753(*base.Module, int32, int32, int32)
//go:linkname Fn8755 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8755
func Fn8755(*base.Module, int32, int32, int32)
//go:linkname Fn8757 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8757
func Fn8757(*base.Module, int32, int32, int32)
//go:linkname Fn8758 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8758
func Fn8758(*base.Module, int32, int32)
//go:linkname Fn8759 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn8759
func Fn8759(*base.Module, int32, int32, int32)
//go:linkname Fn8765 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8765
func Fn8765(*base.Module, int32, int32)
//go:linkname Fn8786 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8786
func Fn8786(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8790 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8790
func Fn8790(*base.Module, int32, int32, int32)
//go:linkname Fn8795 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn8795
func Fn8795(*base.Module, int32)
//go:linkname Fn8796 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8796
func Fn8796(*base.Module, int32, int32)
//go:linkname Fn8811 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8811
func Fn8811(*base.Module, int32, int32) int32
//go:linkname Fn8815 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8815
func Fn8815(*base.Module) int32
//go:linkname Fn8823 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8823
func Fn8823(*base.Module, int32)
//go:linkname Fn8824 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn8824
func Fn8824(*base.Module, int32, int32)
//go:linkname Fn8832 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn8832
func Fn8832(*base.Module, int32, int32)
//go:linkname Fn8837 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn8837
func Fn8837(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8856 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8856
func Fn8856(*base.Module, int32)
//go:linkname Fn8858 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn8858
func Fn8858(*base.Module, int32, int32)
//go:linkname Fn8862 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8862
func Fn8862(*base.Module, int32)
//go:linkname Fn8863 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8863
func Fn8863(*base.Module, int32)
//go:linkname Fn8864 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8864
func Fn8864(*base.Module, int32, int32)
//go:linkname Fn8893 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn8893
func Fn8893(*base.Module, int32, int32, int32)
//go:linkname Fn8899 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8899
func Fn8899(*base.Module, int32, int32)
//go:linkname Fn8902 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8902
func Fn8902(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8903 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8903
func Fn8903(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8904 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn8904
func Fn8904(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8905 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8905
func Fn8905(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8908 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn8908
func Fn8908(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8911 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8911
func Fn8911(*base.Module, int32)
//go:linkname Fn8913 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8913
func Fn8913(*base.Module, int32, int32)
//go:linkname Fn8918 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn8918
func Fn8918(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8921 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8921
func Fn8921(*base.Module, int32, int32)
//go:linkname Fn8923 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8923
func Fn8923(*base.Module, int32)
//go:linkname Fn8926 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn8926
func Fn8926(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8927 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8927
func Fn8927(*base.Module, int32, int32) int32
//go:linkname Fn8928 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8928
func Fn8928(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8929 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8929
func Fn8929(*base.Module, int32) int32
//go:linkname Fn8931 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8931
func Fn8931(*base.Module, int32)
//go:linkname Fn8932 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8932
func Fn8932(*base.Module, int32, int32, int32)
//go:linkname Fn8933 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn8933
func Fn8933(*base.Module, int32)
//go:linkname Fn8934 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8934
func Fn8934(*base.Module, int32)
//go:linkname Fn8935 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn8935
func Fn8935(*base.Module, int32, int32, int32)
//go:linkname Fn8939 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn8939
func Fn8939(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8940 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8940
func Fn8940(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8941 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn8941
func Fn8941(*base.Module, int32, int32)
//go:linkname Fn8944 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8944
func Fn8944(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8946 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8946
func Fn8946(*base.Module, int32, int32, int32) int32
//go:linkname Fn8947 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn8947
func Fn8947(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8950 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8950
func Fn8950(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8951 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8951
func Fn8951(*base.Module, int32)
//go:linkname Fn8953 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn8953
func Fn8953(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8955 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn8955
func Fn8955(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8956 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn8956
func Fn8956(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8959 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn8959
func Fn8959(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8960 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8960
func Fn8960(*base.Module, int32, int32)
//go:linkname Fn8961 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn8961
func Fn8961(*base.Module, int32, int32)
//go:linkname Fn8967 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn8967
func Fn8967(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8968 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8968
func Fn8968(*base.Module, int32)
//go:linkname Fn8979 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8979
func Fn8979(*base.Module, int32, int32, int32)
//go:linkname Fn8988 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8988
func Fn8988(*base.Module, int32) int32
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9142
func Fn9142(*base.Module, int32, int32, int32)
//go:linkname Fn9145 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn9145
func Fn9145(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9146 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9146
func Fn9146(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9148 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn9148
func Fn9148(*base.Module, int32, int32)
//go:linkname Fn9154 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn9154
func Fn9154(*base.Module, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11412 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12408 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn12408
func Fn12408(*base.Module)
//go:linkname Fn12453 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12453
func Fn12453(*base.Module, int32) int32
//go:linkname Fn12545 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12545
func Fn12545(*base.Module, int32) int32
//go:linkname Fn12550 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn12550
func Fn12550(*base.Module, int32, int32) int32
//go:linkname Fn12665 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12665
func Fn12665(*base.Module, int32, int64)
//go:linkname Fn12667 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn12667
func Fn12667(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn12669 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12669
func Fn12669(*base.Module, int32, int32, int32) int32
//go:linkname Fn12670 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12670
func Fn12670(*base.Module, int32) int32
//go:linkname Fn12678 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12687 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12687
func Fn12687(*base.Module, int32, int32, int32) int32
//go:linkname Fn12697 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12697
func Fn12697(*base.Module, int32, int32) int32
//go:linkname Fn12698 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12698
func Fn12698(*base.Module, int32, int32) int32
//go:linkname Fn12700 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12700
func Fn12700(*base.Module, int32) int32
//go:linkname Fn12701 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12701
func Fn12701(*base.Module, int32, int32, int32) int32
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
