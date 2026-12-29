//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn746 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn746
func Fn746(*base.Module, int32, int32) int32
//go:linkname Fn859 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn867
func Fn867(*base.Module, int32, int32, int32) int32
//go:linkname Fn1120 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1120
func Fn1120(*base.Module, int32, int32) int32
//go:linkname Fn1124 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1124
func Fn1124(*base.Module, int32, int32) int32
//go:linkname Fn1127 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn1127
func Fn1127(*base.Module, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1777 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2159 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2996 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn3027 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3027
func Fn3027(*base.Module, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3087 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3087
func Fn3087(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3101 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3101
func Fn3101(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4111 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4111
func Fn4111(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4710 github.com/rin2yh/fastapi-go/internal/guest/p2.Fn4710
func Fn4710(*base.Module) int32
//go:linkname Fn4712 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4712
func Fn4712(*base.Module) int32
//go:linkname Fn4734 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4738 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4738
func Fn4738(*base.Module, int32, int32, int32)
//go:linkname Fn4760 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4760
func Fn4760(*base.Module, int32)
//go:linkname Fn4763 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4763
func Fn4763(*base.Module, int32, int32, int32)
//go:linkname Fn4821 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn4821
func Fn4821(*base.Module, int32)
//go:linkname Fn7663 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn7663
func Fn7663(*base.Module, int32, int32, int32) int32
//go:linkname Fn7664 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn7664
func Fn7664(*base.Module, int32, int32, int32) int32
//go:linkname Fn7665 github.com/rin2yh/fastapi-go/internal/guest/p20.Fn7665
func Fn7665(*base.Module, int32, int32, int32) int32
//go:linkname Fn7682 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7682
func Fn7682(*base.Module, int32, int32) int32
//go:linkname Fn8452 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8452
func Fn8452(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn8563 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8563
func Fn8563(*base.Module, int32, int32, int32)
//go:linkname Fn8564 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8564
func Fn8564(*base.Module, int32, int32, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8567 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8567
func Fn8567(*base.Module, int32, int32)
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
//go:linkname Fn8622 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8622
func Fn8622(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8632
func Fn8632(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8638 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8638
func Fn8638(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8641 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8641
func Fn8641(*base.Module) int32
//go:linkname Fn8645 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8645
func Fn8645(*base.Module, int32, int32) int32
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8667
func Fn8667(*base.Module, int32, int32)
//go:linkname Fn8670 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8687 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8687
func Fn8687(*base.Module, int32, int32)
//go:linkname Fn8798 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8798
func Fn8798(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8812 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8812
func Fn8812(*base.Module, int32, int32, int32) int32
//go:linkname Fn8815 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8815
func Fn8815(*base.Module) int32
//go:linkname Fn8823 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8823
func Fn8823(*base.Module, int32)
//go:linkname Fn8845 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn8845
func Fn8845(*base.Module, int32, int32)
//go:linkname Fn8846 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8846
func Fn8846(*base.Module, int32, int32) int32
//go:linkname Fn8849 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8849
func Fn8849(*base.Module, int32, int32)
//go:linkname Fn8978 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn8978
func Fn8978(*base.Module, int32, int32)
//go:linkname Fn8985 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8985
func Fn8985(*base.Module, int32)
//go:linkname Fn9142 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9142
func Fn9142(*base.Module, int32, int32, int32)
//go:linkname Fn9157 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9157
func Fn9157(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9183 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9183
func Fn9183(*base.Module, int32, int32, int32)
//go:linkname Fn9348 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9348
func Fn9348(*base.Module, int32, int32, int32)
//go:linkname Fn9354 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9354
func Fn9354(*base.Module, int32)
//go:linkname Fn9355 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9355
func Fn9355(*base.Module, int32)
//go:linkname Fn9621 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn9621
func Fn9621(*base.Module, int32, int32, int32) int32
//go:linkname Fn9633 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn9633
func Fn9633(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9634
func Fn9634(*base.Module, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9638
func Fn9638(*base.Module, int32, int32)
//go:linkname Fn9642 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9642
func Fn9642(*base.Module, int32)
//go:linkname Fn9655 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn9655
func Fn9655(*base.Module, int32)
//go:linkname Fn9670 github.com/rin2yh/fastapi-go/internal/guest/p33.Fn9670
func Fn9670(*base.Module, int32, int32)
//go:linkname Fn9703 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9703
func Fn9703(*base.Module, int32, int32)
//go:linkname Fn10070 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn10070
func Fn10070(*base.Module, int32, int32, int32)
//go:linkname Fn10157 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn10157
func Fn10157(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10179 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn10179
func Fn10179(*base.Module, int32, int32, int32)
//go:linkname Fn10200 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10200
func Fn10200(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10246 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10246
func Fn10246(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10340 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10340
func Fn10340(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10356 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn10356
func Fn10356(*base.Module, int32, int32) int32
//go:linkname Fn10427 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn10427
func Fn10427(*base.Module, int32, int32, int32)
//go:linkname Fn10428 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn10428
func Fn10428(*base.Module, int32, int32)
//go:linkname Fn10430 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn10430
func Fn10430(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10471 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10471
func Fn10471(*base.Module, int32, int32, int32)
//go:linkname Fn10472 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn10472
func Fn10472(*base.Module, int32, int32) int32
//go:linkname Fn10473 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10473
func Fn10473(*base.Module, int32, int32, int32)
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10557 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10557
func Fn10557(*base.Module, int32, int32)
//go:linkname Fn10589 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10589
func Fn10589(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10593 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn10593
func Fn10593(*base.Module, int32, int32)
//go:linkname Fn10594 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10594
func Fn10594(*base.Module, int32, int32, int32) int32
//go:linkname Fn10727 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn10727
func Fn10727(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10765 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn10765
func Fn10765(*base.Module, int32, int32)
//go:linkname Fn10771 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn10771
func Fn10771(*base.Module, int32, int32, int32)
//go:linkname Fn10901 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn10901
func Fn10901(*base.Module, int32, int32, int32)
//go:linkname Fn10902 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn10902
func Fn10902(*base.Module, int32, int32, int32)
//go:linkname Fn11120 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11120
func Fn11120(*base.Module, int32, int32)
//go:linkname Fn11144 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11144
func Fn11144(*base.Module, int32)
//go:linkname Fn11154 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn11154
func Fn11154(*base.Module, int32, int32)
//go:linkname Fn11155 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn11155
func Fn11155(*base.Module, int32, int32)
//go:linkname Fn11401 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11401
func Fn11401(*base.Module, int32)
//go:linkname Fn11402 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn11402
func Fn11402(*base.Module, int32)
//go:linkname Fn11403 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn11403
func Fn11403(*base.Module) int32
//go:linkname Fn11406 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12692 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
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
//go:linkname Fn12736 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12736
func Fn12736(*base.Module, int32, int64, int64, int64, int64)
