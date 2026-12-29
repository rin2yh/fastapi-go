//go:build !arm64 && !amd64

package p15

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
//go:linkname Fn595 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn595
func Fn595(*base.Module, int32) int32
//go:linkname Fn597 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn641 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn641
func Fn641(*base.Module, int32) int32
//go:linkname Fn642 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn642
func Fn642(*base.Module, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn973 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn973
func Fn973(*base.Module, int32) float64
//go:linkname Fn975 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn975
func Fn975(*base.Module, int32) float64
//go:linkname Fn1336 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn1336
func Fn1336(*base.Module, float64) int32
//go:linkname Fn1341 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1558 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1646 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1669 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1848 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1848
func Fn1848(*base.Module, int32) int32
//go:linkname Fn1913 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn1913
func Fn1913(*base.Module, int32) int32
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
//go:linkname Fn2460 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2461 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2469 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8595
func Fn8595(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8596
func Fn8596(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8597 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8597
func Fn8597(*base.Module, int32)
//go:linkname Fn8598 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8598
func Fn8598(*base.Module, int32, int32, int32)
//go:linkname Fn8612 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8612
func Fn8612(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8641 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8641
func Fn8641(*base.Module) int32
//go:linkname Fn8645 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8645
func Fn8645(*base.Module, int32, int32) int32
//go:linkname Fn8669 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8669
func Fn8669(*base.Module, int32, int32, int32)
//go:linkname Fn8679 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8679
func Fn8679(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn8717 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn8717
func Fn8717(*base.Module, int32, int32, int32) int32
//go:linkname Fn8719 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8719
func Fn8719(*base.Module, int32, int32)
//go:linkname Fn8721 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8721
func Fn8721(*base.Module, int32)
//go:linkname Fn8722 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8722
func Fn8722(*base.Module, int32, int32)
//go:linkname Fn8731 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn8731
func Fn8731(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8739 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8739
func Fn8739(*base.Module, int32, int32, int32)
//go:linkname Fn8740 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8740
func Fn8740(*base.Module, int32)
//go:linkname Fn8741 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn8741
func Fn8741(*base.Module, int32, int32, int32)
//go:linkname Fn8744 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8744
func Fn8744(*base.Module, int32, int32, int32)
//go:linkname Fn8747 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn8747
func Fn8747(*base.Module, int32, int32, int32)
//go:linkname Fn8750 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn8750
func Fn8750(*base.Module, int32, int32, int32)
//go:linkname Fn8751 github.com/rin2yh/fastapi-go/internal/guest/p6.Fn8751
func Fn8751(*base.Module, int32, int32, int32)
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
//go:linkname Fn8761 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn8761
func Fn8761(*base.Module, int32, int32, int32)
//go:linkname Fn8764 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8764
func Fn8764(*base.Module, int32, int32)
//go:linkname Fn8765 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn8765
func Fn8765(*base.Module, int32, int32)
//go:linkname Fn8769 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8769
func Fn8769(*base.Module, int32, int32)
//go:linkname Fn8770 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8770
func Fn8770(*base.Module, int32, int32)
//go:linkname Fn8786 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8786
func Fn8786(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8787 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn8787
func Fn8787(*base.Module, int32, int32, int32)
//go:linkname Fn8790 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn8790
func Fn8790(*base.Module, int32, int32, int32)
//go:linkname Fn8798 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8798
func Fn8798(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8799 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8799
func Fn8799(*base.Module, int32, int32)
//go:linkname Fn8821 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn8821
func Fn8821(*base.Module, int32) int32
//go:linkname Fn8822 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8822
func Fn8822(*base.Module, int32, int32, int32)
//go:linkname Fn8823 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8823
func Fn8823(*base.Module, int32)
//go:linkname Fn8824 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn8824
func Fn8824(*base.Module, int32, int32)
//go:linkname Fn8825 github.com/rin2yh/fastapi-go/internal/guest/p2.Fn8825
func Fn8825(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8832 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn8832
func Fn8832(*base.Module, int32, int32)
//go:linkname Fn8837 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn8837
func Fn8837(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8856 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8856
func Fn8856(*base.Module, int32)
//go:linkname Fn8857 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn8857
func Fn8857(*base.Module, int32, int32)
//go:linkname Fn8858 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn8858
func Fn8858(*base.Module, int32, int32)
//go:linkname Fn8859 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8859
func Fn8859(*base.Module, int32)
//go:linkname Fn8860 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8860
func Fn8860(*base.Module, int32)
//go:linkname Fn8990 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8990
func Fn8990(*base.Module, int32, int32) int32
//go:linkname Fn9354 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9354
func Fn9354(*base.Module, int32)
//go:linkname Fn9355 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9355
func Fn9355(*base.Module, int32)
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
//go:linkname Fn10337 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn10337
func Fn10337(*base.Module, int32)
//go:linkname Fn10338 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10338
func Fn10338(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10339 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10339
func Fn10339(*base.Module, int32, int32)
//go:linkname Fn10340 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10340
func Fn10340(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10341 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10341
func Fn10341(*base.Module, int32, int32, int32) int32
//go:linkname Fn10342 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn10342
func Fn10342(*base.Module, int32, int32, int32) int32
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10893 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10893
func Fn10893(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10895 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn10895
func Fn10895(*base.Module, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11297 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn11297
func Fn11297(*base.Module, int32)
//go:linkname Fn11346 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11346
func Fn11346(*base.Module, int32)
//go:linkname Fn11347 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn11347
func Fn11347(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11412 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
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
