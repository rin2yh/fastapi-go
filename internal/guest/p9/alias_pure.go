//go:build !arm64 && !amd64

package p9

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn584 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn584
func Fn584(*base.Module, int32) int32
//go:linkname Fn585 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn585
func Fn585(*base.Module, int32, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn882 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn882
func Fn882(*base.Module, int32, int32) int32
//go:linkname Fn973 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn973
func Fn973(*base.Module, int32) float64
//go:linkname Fn975 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn975
func Fn975(*base.Module, int32) float64
//go:linkname Fn1130 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn1130
func Fn1130(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2159 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn4107 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4821 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4821
func Fn4821(*base.Module, int32)
//go:linkname Fn8563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn8563
func Fn8563(*base.Module)
//go:linkname Fn8564 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8564
func Fn8564(*base.Module, int32)
//go:linkname Fn8565 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8565
func Fn8565(*base.Module, int32, int32)
//go:linkname Fn8566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8570
func Fn8570(*base.Module, int32)
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8571
func Fn8571(*base.Module, int32, int32)
//go:linkname Fn8573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn8573
func Fn8573(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8616 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8616
func Fn8616(*base.Module, int32)
//go:linkname Fn8631 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8634
func Fn8634(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8648
func Fn8648(*base.Module, int32, int32) int32
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn8694 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn8694
func Fn8694(*base.Module, int32, int32, int32) int32
//go:linkname Fn8695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn8695
func Fn8695(*base.Module, int32, int32) int32
//go:linkname Fn8696 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p15.Fn8696
func Fn8696(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8711 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8711
func Fn8711(*base.Module, int32)
//go:linkname Fn8714 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8714
func Fn8714(*base.Module, int32) int32
//go:linkname Fn8715 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8715
func Fn8715(*base.Module, int32) int32
//go:linkname Fn8716 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8716
func Fn8716(*base.Module, int32) int32
//go:linkname Fn8720 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p42.Fn8720
func Fn8720(*base.Module, int32, int32, int32) int32
//go:linkname Fn8722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8722
func Fn8722(*base.Module, int32, int32)
//go:linkname Fn8724 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8724
func Fn8724(*base.Module, int32)
//go:linkname Fn8727 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn8727
func Fn8727(*base.Module, int32, int32, int32)
//go:linkname Fn8734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn8734
func Fn8734(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8743
func Fn8743(*base.Module, int32)
//go:linkname Fn8761 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8761
func Fn8761(*base.Module, int32, int32)
//go:linkname Fn8768 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn8768
func Fn8768(*base.Module, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn8793
func Fn8793(*base.Module, int32, int32, int32)
//go:linkname Fn8798 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn8798
func Fn8798(*base.Module, int32)
//go:linkname Fn8799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8799
func Fn8799(*base.Module, int32, int32)
//go:linkname Fn8802 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8802
func Fn8802(*base.Module, int32, int32)
//go:linkname Fn8814 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8814
func Fn8814(*base.Module, int32, int32) int32
//go:linkname Fn8818 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn8818
func Fn8818(*base.Module) int32
//go:linkname Fn8826 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn8826
func Fn8826(*base.Module, int32)
//go:linkname Fn8827 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn8827
func Fn8827(*base.Module, int32, int32)
//go:linkname Fn8828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p2.Fn8828
func Fn8828(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8865 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8865
func Fn8865(*base.Module, int32)
//go:linkname Fn8896 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p34.Fn8896
func Fn8896(*base.Module, int32, int32, int32)
//go:linkname Fn8902 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn8902
func Fn8902(*base.Module, int32, int32)
//go:linkname Fn8905 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn8905
func Fn8905(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8906 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn8906
func Fn8906(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8907 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn8907
func Fn8907(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8910 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn8910
func Fn8910(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8911 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn8911
func Fn8911(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8914 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8914
func Fn8914(*base.Module, int32)
//go:linkname Fn8916 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8916
func Fn8916(*base.Module, int32, int32)
//go:linkname Fn8921 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn8921
func Fn8921(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8922 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn8922
func Fn8922(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn8924
func Fn8924(*base.Module, int32, int32)
//go:linkname Fn8926 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8926
func Fn8926(*base.Module, int32)
//go:linkname Fn8929 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn8929
func Fn8929(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8930 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn8930
func Fn8930(*base.Module, int32, int32) int32
//go:linkname Fn8931 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn8931
func Fn8931(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8932 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn8932
func Fn8932(*base.Module, int32) int32
//go:linkname Fn8934 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn8934
func Fn8934(*base.Module, int32)
//go:linkname Fn8935 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8935
func Fn8935(*base.Module, int32, int32, int32)
//go:linkname Fn8936 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn8936
func Fn8936(*base.Module, int32)
//go:linkname Fn8937 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn8937
func Fn8937(*base.Module, int32)
//go:linkname Fn8938 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn8938
func Fn8938(*base.Module, int32, int32, int32)
//go:linkname Fn8942 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn8942
func Fn8942(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8943 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8943
func Fn8943(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8944 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn8944
func Fn8944(*base.Module, int32, int32)
//go:linkname Fn8945 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn8945
func Fn8945(*base.Module, int32, int32)
//go:linkname Fn8946 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8946
func Fn8946(*base.Module, int32, int32) int32
//go:linkname Fn8947 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn8947
func Fn8947(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8949 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn8949
func Fn8949(*base.Module, int32, int32, int32) int32
//go:linkname Fn8950 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn8950
func Fn8950(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8954 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8954
func Fn8954(*base.Module, int32)
//go:linkname Fn8956 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn8956
func Fn8956(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8959 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn8959
func Fn8959(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8962 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn8962
func Fn8962(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8963 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8963
func Fn8963(*base.Module, int32, int32)
//go:linkname Fn8964 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn8964
func Fn8964(*base.Module, int32, int32)
//go:linkname Fn8965 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8965
func Fn8965(*base.Module, int32, int32, int32)
//go:linkname Fn8970 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8970
func Fn8970(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8971 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8971
func Fn8971(*base.Module, int32)
//go:linkname Fn8982 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn8982
func Fn8982(*base.Module, int32, int32, int32)
//go:linkname Fn8991 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8991
func Fn8991(*base.Module, int32) int32
//go:linkname Fn8999 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn8999
func Fn8999(*base.Module, int32, int32)
//go:linkname Fn9002 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn9002
func Fn9002(*base.Module, int32, int32)
//go:linkname Fn9009 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9009
func Fn9009(*base.Module, int32)
//go:linkname Fn9013 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9013
func Fn9013(*base.Module, int32)
//go:linkname Fn9035 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9035
func Fn9035(*base.Module, int32)
//go:linkname Fn9093 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn9093
func Fn9093(*base.Module, int32, int32, int64)
//go:linkname Fn9098 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn9098
func Fn9098(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9102 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9102
func Fn9102(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9104 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn9104
func Fn9104(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn9105
func Fn9105(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn9106
func Fn9106(*base.Module, int32, int32, int32)
//go:linkname Fn9107 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn9107
func Fn9107(*base.Module, int32, int32)
//go:linkname Fn9108 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn9108
func Fn9108(*base.Module, int32, int32, int32)
//go:linkname Fn9109 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn9109
func Fn9109(*base.Module, int32, int32)
//go:linkname Fn9111 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn9111
func Fn9111(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9112 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn9112
func Fn9112(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9115
func Fn9115(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn9116
func Fn9116(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9117
func Fn9117(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn9118
func Fn9118(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9120 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p40.Fn9120
func Fn9120(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9121
func Fn9121(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9123 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn9123
func Fn9123(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9135 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn9135
func Fn9135(*base.Module, int32, int32) int32
//go:linkname Fn9136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn9136
func Fn9136(*base.Module, int32, int32, int32)
//go:linkname Fn9137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9137
func Fn9137(*base.Module, int32, int32)
//go:linkname Fn9138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn9138
func Fn9138(*base.Module, int32, int32, float64)
//go:linkname Fn9144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn9144
func Fn9144(*base.Module, int32)
//go:linkname Fn9145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn9145
func Fn9145(*base.Module, int32, int32, int32)
//go:linkname Fn9149 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9149
func Fn9149(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9150 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn9150
func Fn9150(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9151 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9151
func Fn9151(*base.Module, int32, int32)
//go:linkname Fn9156 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9156
func Fn9156(*base.Module, int32, int32) int32
//go:linkname Fn9157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn9157
func Fn9157(*base.Module, int32, int32)
//go:linkname Fn9170 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn9170
func Fn9170(*base.Module, int32, int32)
//go:linkname Fn9171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9171
func Fn9171(*base.Module, int32, int32, int32)
//go:linkname Fn9172 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn9172
func Fn9172(*base.Module, int32, int32, int32)
//go:linkname Fn9173 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn9173
func Fn9173(*base.Module, int32, int32, int32)
//go:linkname Fn9174 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn9174
func Fn9174(*base.Module, int32, int32, int32)
//go:linkname Fn9175 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9175
func Fn9175(*base.Module, int32, int64)
//go:linkname Fn9178 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9178
func Fn9178(*base.Module, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn12722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12730 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
