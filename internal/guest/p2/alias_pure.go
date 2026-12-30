//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn583
func Fn583(*base.Module, int32, int32) int32
//go:linkname Fn585 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn585
func Fn585(*base.Module, int32, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn973 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn973
func Fn973(*base.Module, int32) float64
//go:linkname Fn975 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn975
func Fn975(*base.Module, int32) float64
//go:linkname Fn1130 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn1130
func Fn1130(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn1336
func Fn1336(*base.Module, float64) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1837 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn1837
func Fn1837(*base.Module, int32) int32
//go:linkname Fn1913 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn1913
func Fn1913(*base.Module, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2360 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2360
func Fn2360(*base.Module, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2366 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2366
func Fn2366(*base.Module, int32) int32
//go:linkname Fn2367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2367
func Fn2367(*base.Module, int32) int32
//go:linkname Fn2460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2461 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2470 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn4107 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4225 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4225
func Fn4225(*base.Module, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4686 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4686
func Fn4686(*base.Module, int32, int32) int32
//go:linkname Fn4687 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4687
func Fn4687(*base.Module, int32, int32) int32
//go:linkname Fn4690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4690
func Fn4690(*base.Module, int32, int32)
//go:linkname Fn4717 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn4717
func Fn4717(*base.Module, int32, int32, int32)
//go:linkname Fn4718 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4718
func Fn4718(*base.Module, int32, int32, int32)
//go:linkname Fn4754 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4754
func Fn4754(*base.Module, int32, int32)
//go:linkname Fn4821 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4821
func Fn4821(*base.Module, int32)
//go:linkname Fn5220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5220
func Fn5220(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5222
func Fn5222(*base.Module) int32
//go:linkname Fn5224 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn5224
func Fn5224(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8036 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn8036
func Fn8036(*base.Module, int32, int32, int32)
//go:linkname Fn8544 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8544
func Fn8544(*base.Module, int32)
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
//go:linkname Fn8599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8599
func Fn8599(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8616 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8616
func Fn8616(*base.Module, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8634
func Fn8634(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn8694 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn8694
func Fn8694(*base.Module, int32, int32, int32) int32
//go:linkname Fn8695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn8695
func Fn8695(*base.Module, int32, int32) int32
//go:linkname Fn8696 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p15.Fn8696
func Fn8696(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn8734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn8734
func Fn8734(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8743
func Fn8743(*base.Module, int32)
//go:linkname Fn8744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn8744
func Fn8744(*base.Module, int32, int32, int32)
//go:linkname Fn8756 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn8756
func Fn8756(*base.Module, int32, int32, int32)
//go:linkname Fn8758 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn8758
func Fn8758(*base.Module, int32, int32, int32)
//go:linkname Fn8760 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8760
func Fn8760(*base.Module, int32, int32, int32)
//go:linkname Fn8761 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8761
func Fn8761(*base.Module, int32, int32)
//go:linkname Fn8762 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn8762
func Fn8762(*base.Module, int32, int32, int32)
//go:linkname Fn8768 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn8768
func Fn8768(*base.Module, int32, int32)
//go:linkname Fn8789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn8789
func Fn8789(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn8793
func Fn8793(*base.Module, int32, int32, int32)
//go:linkname Fn8798 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn8798
func Fn8798(*base.Module, int32)
//go:linkname Fn8799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8799
func Fn8799(*base.Module, int32, int32)
//go:linkname Fn8814 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8814
func Fn8814(*base.Module, int32, int32) int32
//go:linkname Fn8818 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn8818
func Fn8818(*base.Module) int32
//go:linkname Fn8826 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn8826
func Fn8826(*base.Module, int32)
//go:linkname Fn8827 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn8827
func Fn8827(*base.Module, int32, int32)
//go:linkname Fn8835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn8835
func Fn8835(*base.Module, int32, int32)
//go:linkname Fn8840 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn8840
func Fn8840(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8859
func Fn8859(*base.Module, int32)
//go:linkname Fn8861 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn8861
func Fn8861(*base.Module, int32, int32)
//go:linkname Fn8865 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8865
func Fn8865(*base.Module, int32)
//go:linkname Fn8866 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8866
func Fn8866(*base.Module, int32)
//go:linkname Fn8867 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8867
func Fn8867(*base.Module, int32, int32)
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
//go:linkname Fn8908 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8908
func Fn8908(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8911 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn8911
func Fn8911(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8914 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8914
func Fn8914(*base.Module, int32)
//go:linkname Fn8916 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8916
func Fn8916(*base.Module, int32, int32)
//go:linkname Fn8921 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn8921
func Fn8921(*base.Module, int32, int32, int32, int32, int32)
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
//go:linkname Fn8947 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn8947
func Fn8947(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8949 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn8949
func Fn8949(*base.Module, int32, int32, int32) int32
//go:linkname Fn8950 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn8950
func Fn8950(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8953 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8953
func Fn8953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8954 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8954
func Fn8954(*base.Module, int32)
//go:linkname Fn8956 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn8956
func Fn8956(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8958 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn8958
func Fn8958(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8959 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn8959
func Fn8959(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8962 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn8962
func Fn8962(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8963 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8963
func Fn8963(*base.Module, int32, int32)
//go:linkname Fn8964 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn8964
func Fn8964(*base.Module, int32, int32)
//go:linkname Fn8970 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn8970
func Fn8970(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8971 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8971
func Fn8971(*base.Module, int32)
//go:linkname Fn8982 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn8982
func Fn8982(*base.Module, int32, int32, int32)
//go:linkname Fn8991 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8991
func Fn8991(*base.Module, int32) int32
//go:linkname Fn9145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn9145
func Fn9145(*base.Module, int32, int32, int32)
//go:linkname Fn9148 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn9148
func Fn9148(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9149 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9149
func Fn9149(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9151 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn9151
func Fn9151(*base.Module, int32, int32)
//go:linkname Fn9157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn9157
func Fn9157(*base.Module, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11412 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p11.Fn12408
func Fn12408(*base.Module)
//go:linkname Fn12453 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12453
func Fn12453(*base.Module, int32) int32
//go:linkname Fn12545 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12545
func Fn12545(*base.Module, int32) int32
//go:linkname Fn12550 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn12550
func Fn12550(*base.Module, int32, int32) int32
//go:linkname Fn12665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12665
func Fn12665(*base.Module, int32, int64)
//go:linkname Fn12667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn12667
func Fn12667(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn12669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12669
func Fn12669(*base.Module, int32, int32, int32) int32
//go:linkname Fn12670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12670
func Fn12670(*base.Module, int32) int32
//go:linkname Fn12678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12687 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12687
func Fn12687(*base.Module, int32, int32, int32) int32
//go:linkname Fn12697 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12697
func Fn12697(*base.Module, int32, int32) int32
//go:linkname Fn12698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12698
func Fn12698(*base.Module, int32, int32) int32
//go:linkname Fn12700 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12700
func Fn12700(*base.Module, int32) int32
//go:linkname Fn12701 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12701
func Fn12701(*base.Module, int32, int32, int32) int32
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
