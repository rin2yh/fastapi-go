//go:build !arm64 && !amd64

package p15

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn501 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn501
func Fn501(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn584 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn584
func Fn584(*base.Module, int32) int32
//go:linkname Fn595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn595
func Fn595(*base.Module, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn641
func Fn641(*base.Module, int32) int32
//go:linkname Fn642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn642
func Fn642(*base.Module, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn973 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn973
func Fn973(*base.Module, int32) float64
//go:linkname Fn975 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn975
func Fn975(*base.Module, int32) float64
//go:linkname Fn1336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn1336
func Fn1336(*base.Module, float64) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1669
func Fn1669(*base.Module, int64) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn1825
func Fn1825(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1848 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn1848
func Fn1848(*base.Module, int32) int32
//go:linkname Fn1913 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn1913
func Fn1913(*base.Module, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2461 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2469 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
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
//go:linkname Fn8602 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8602
func Fn8602(*base.Module, int32, int32, int32)
//go:linkname Fn8616 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8616
func Fn8616(*base.Module, int32)
//go:linkname Fn8632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8632
func Fn8632(*base.Module)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8643 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8643
func Fn8643(*base.Module) int32
//go:linkname Fn8644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8644
func Fn8644(*base.Module) int32
//go:linkname Fn8648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8648
func Fn8648(*base.Module, int32, int32) int32
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8694 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn8694
func Fn8694(*base.Module, int32, int32, int32) int32
//go:linkname Fn8695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn8695
func Fn8695(*base.Module, int32, int32) int32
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
//go:linkname Fn8725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8725
func Fn8725(*base.Module, int32, int32)
//go:linkname Fn8734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn8734
func Fn8734(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8742 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8742
func Fn8742(*base.Module, int32, int32, int32)
//go:linkname Fn8743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8743
func Fn8743(*base.Module, int32)
//go:linkname Fn8744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn8744
func Fn8744(*base.Module, int32, int32, int32)
//go:linkname Fn8747 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8747
func Fn8747(*base.Module, int32, int32, int32)
//go:linkname Fn8750 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn8750
func Fn8750(*base.Module, int32, int32, int32)
//go:linkname Fn8753 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn8753
func Fn8753(*base.Module, int32, int32, int32)
//go:linkname Fn8754 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p6.Fn8754
func Fn8754(*base.Module, int32, int32, int32)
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
//go:linkname Fn8764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn8764
func Fn8764(*base.Module, int32, int32, int32)
//go:linkname Fn8767 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8767
func Fn8767(*base.Module, int32, int32)
//go:linkname Fn8768 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn8768
func Fn8768(*base.Module, int32, int32)
//go:linkname Fn8772 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn8772
func Fn8772(*base.Module, int32, int32)
//go:linkname Fn8773 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8773
func Fn8773(*base.Module, int32, int32)
//go:linkname Fn8789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn8789
func Fn8789(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8790 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p44.Fn8790
func Fn8790(*base.Module, int32, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn8793
func Fn8793(*base.Module, int32, int32, int32)
//go:linkname Fn8801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8801
func Fn8801(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8802 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8802
func Fn8802(*base.Module, int32, int32)
//go:linkname Fn8824 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn8824
func Fn8824(*base.Module, int32) int32
//go:linkname Fn8825 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8825
func Fn8825(*base.Module, int32, int32, int32)
//go:linkname Fn8826 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn8826
func Fn8826(*base.Module, int32)
//go:linkname Fn8827 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn8827
func Fn8827(*base.Module, int32, int32)
//go:linkname Fn8828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p2.Fn8828
func Fn8828(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn8835
func Fn8835(*base.Module, int32, int32)
//go:linkname Fn8840 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn8840
func Fn8840(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8859
func Fn8859(*base.Module, int32)
//go:linkname Fn8860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn8860
func Fn8860(*base.Module, int32, int32)
//go:linkname Fn8861 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn8861
func Fn8861(*base.Module, int32, int32)
//go:linkname Fn8862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8862
func Fn8862(*base.Module, int32)
//go:linkname Fn8863 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn8863
func Fn8863(*base.Module, int32)
//go:linkname Fn8993 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8993
func Fn8993(*base.Module, int32, int32) int32
//go:linkname Fn9357 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn9357
func Fn9357(*base.Module, int32)
//go:linkname Fn9358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9358
func Fn9358(*base.Module, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9641
func Fn9641(*base.Module, int32, int32)
//go:linkname Fn9645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9645
func Fn9645(*base.Module, int32)
//go:linkname Fn9690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn9690
func Fn9690(*base.Module, int32, int32)
//go:linkname Fn10249 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10249
func Fn10249(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10251 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10251
func Fn10251(*base.Module, int32, int32)
//go:linkname Fn10252 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn10252
func Fn10252(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10260 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn10260
func Fn10260(*base.Module, int32)
//go:linkname Fn10267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10267
func Fn10267(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn10336
func Fn10336(*base.Module, int32, int32, int32)
//go:linkname Fn10339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn10339
func Fn10339(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10340 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn10340
func Fn10340(*base.Module, int32)
//go:linkname Fn10341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn10341
func Fn10341(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn10342
func Fn10342(*base.Module, int32, int32)
//go:linkname Fn10343 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn10343
func Fn10343(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10344 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10344
func Fn10344(*base.Module, int32, int32, int32) int32
//go:linkname Fn10345 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn10345
func Fn10345(*base.Module, int32, int32, int32) int32
//go:linkname Fn10559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn10559
func Fn10559(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn10563
func Fn10563(*base.Module, int32, int32)
//go:linkname Fn10896 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10896
func Fn10896(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10898 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn10898
func Fn10898(*base.Module, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11297 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn11297
func Fn11297(*base.Module, int32)
//go:linkname Fn11346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn11346
func Fn11346(*base.Module, int32)
//go:linkname Fn11347 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn11347
func Fn11347(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11412 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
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
