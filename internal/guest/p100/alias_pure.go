//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn63 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn63
func Fn63(*base.Module, int32) int32
//go:linkname Fn65 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn65
func Fn65(*base.Module, int32, int32, int32) int32
//go:linkname Fn67 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn67
func Fn67(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn69 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn69
func Fn69(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn74
func Fn74(*base.Module, int32, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn94 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn94
func Fn94(*base.Module, int32)
//go:linkname Fn117 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn117
func Fn117(*base.Module, int32, int32, int32) int32
//go:linkname Fn164 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn197 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn197
func Fn197(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn218 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn218
func Fn218(*base.Module, int32) int32
//go:linkname Fn394 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn394
func Fn394(*base.Module, int32) int32
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn504 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn512 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn512
func Fn512(*base.Module, int32, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn523 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn523
func Fn523(*base.Module, int32, int32, int32) int32
//go:linkname Fn528 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn528
func Fn528(*base.Module, int32, int32) int32
//go:linkname Fn530 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn530
func Fn530(*base.Module, int32, int32) int32
//go:linkname Fn534 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn534
func Fn534(*base.Module, int32, int32) int32
//go:linkname Fn554 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn554
func Fn554(*base.Module, int32) int32
//go:linkname Fn555 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn555
func Fn555(*base.Module, int32) int32
//go:linkname Fn556 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn556
func Fn556(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn571 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn576 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn576
func Fn576(*base.Module, int32, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn643 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn643
func Fn643(*base.Module, int32, int32) int32
//go:linkname Fn741 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn741
func Fn741(*base.Module, int32) int32
//go:linkname Fn742 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn742
func Fn742(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn758 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn758
func Fn758(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn866 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn866
func Fn866(*base.Module, int32, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn874 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn874
func Fn874(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn879 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn879
func Fn879(*base.Module, int32, int32) int32
//go:linkname Fn881 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn881
func Fn881(*base.Module, int32, int32) int32
//go:linkname Fn1099 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1099
func Fn1099(*base.Module, int32, int32) int32
//go:linkname Fn1103 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1103
func Fn1103(*base.Module, int32, int32)
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1145 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn1145
func Fn1145(*base.Module, int32, int32) int32
//go:linkname Fn1192 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn1192
func Fn1192(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1568 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1568
func Fn1568(*base.Module, int32, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1574
func Fn1574(*base.Module, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1663 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1664 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1788 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn1788
func Fn1788(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn1807
func Fn1807(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1813 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1813
func Fn1813(*base.Module, int32, int32, int32) int32
//go:linkname Fn1820 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1820
func Fn1820(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1843 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1843
func Fn1843(*base.Module, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn1898 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn1898
func Fn1898(*base.Module, int32, int32) int32
//go:linkname Fn1959 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1959
func Fn1959(*base.Module, int32, int32, int32) int32
//go:linkname Fn2140 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn2140
func Fn2140(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2158 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2161 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2161
func Fn2161(*base.Module, int32, int32, int32) int32
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2165
func Fn2165(*base.Module, int32, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2169 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn2169
func Fn2169(*base.Module, int32, int32, int32) int32
//go:linkname Fn2170 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2170
func Fn2170(*base.Module, int32, int32, int32) int32
//go:linkname Fn2182 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2182
func Fn2182(*base.Module, int32) int32
//go:linkname Fn2183 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2183
func Fn2183(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2214 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2214
func Fn2214(*base.Module, int32, int32, int32)
//go:linkname Fn2273 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn2273
func Fn2273(*base.Module, int32, int32) int32
//go:linkname Fn2283 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn2283
func Fn2283(*base.Module, int32)
//go:linkname Fn2294 github.com/rin2yh/fastapi-go/internal/guest/p25.Fn2294
func Fn2294(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2296 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn2296
func Fn2296(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2357 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2357
func Fn2357(*base.Module, int32) int32
//go:linkname Fn2360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2360
func Fn2360(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2362 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2475 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn2475
func Fn2475(*base.Module, int32, int32) int32
//go:linkname Fn2476 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn2476
func Fn2476(*base.Module, int32, int32) int32
//go:linkname Fn2477 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2477
func Fn2477(*base.Module, int32, int32) int32
//go:linkname Fn2566 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2566
func Fn2566(*base.Module, int32) int32
//go:linkname Fn2573 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2573
func Fn2573(*base.Module, int32, int32) int32
//go:linkname Fn2616 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2616
func Fn2616(*base.Module, int32, int32) int32
//go:linkname Fn2617 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2617
func Fn2617(*base.Module, int32)
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
//go:linkname Fn2625 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2625
func Fn2625(*base.Module, int32, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2631 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn2631
func Fn2631(*base.Module, int32, int32, int32) int32
//go:linkname Fn2662 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn2662
func Fn2662(*base.Module, int32, int32) int32
//go:linkname Fn2679 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn2679
func Fn2679(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2729 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2729
func Fn2729(*base.Module, int32, int32) int32
//go:linkname Fn2993 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2993
func Fn2993(*base.Module, int32)
//go:linkname Fn2994 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn2994
func Fn2994(*base.Module, int32) int32
//go:linkname Fn2995 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn2997 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2997
func Fn2997(*base.Module, int32)
//go:linkname Fn3003 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3003
func Fn3003(*base.Module, int32, int32) int32
//go:linkname Fn3010 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3010
func Fn3010(*base.Module, int32) int32
//go:linkname Fn3011 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3028 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn3028
func Fn3028(*base.Module, int32, int32) int32
//go:linkname Fn3032 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3032
func Fn3032(*base.Module, int32) int32
//go:linkname Fn3033 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3033
func Fn3033(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3052
func Fn3052(*base.Module, int32, int32, int32) int32
//go:linkname Fn3056 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3056
func Fn3056(*base.Module, int32, int32) int32
//go:linkname Fn3057 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3057
func Fn3057(*base.Module, int32, int32) int32
//go:linkname Fn3060 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3060
func Fn3060(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3061 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn3061
func Fn3061(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3064
func Fn3064(*base.Module, int32, int32, int32) int32
//go:linkname Fn3073 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn3073
func Fn3073(*base.Module, int32, int32) int32
//go:linkname Fn3078 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn3078
func Fn3078(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3091 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn3091
func Fn3091(*base.Module, int32, int32, int32) int32
//go:linkname Fn3092 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn3092
func Fn3092(*base.Module, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3093
func Fn3093(*base.Module, int32) int32
//go:linkname Fn3104 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn3104
func Fn3104(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3167 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3167
func Fn3167(*base.Module, int32, int32) int32
//go:linkname Fn3171 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3171
func Fn3171(*base.Module, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3181
func Fn3181(*base.Module, int32) int32
//go:linkname Fn3365 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3365
func Fn3365(*base.Module, int32, int32) int32
//go:linkname Fn3415 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3419 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn3419
func Fn3419(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3441 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3441
func Fn3441(*base.Module, int32, int32) int32
//go:linkname Fn3444 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3444
func Fn3444(*base.Module, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3515 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3515
func Fn3515(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3627 github.com/rin2yh/fastapi-go/internal/guest/p37.Fn3627
func Fn3627(*base.Module, int32, int32, int32) int32
//go:linkname Fn3628 github.com/rin2yh/fastapi-go/internal/guest/p37.Fn3628
func Fn3628(*base.Module, int32, int32, int32) int32
//go:linkname Fn3629 github.com/rin2yh/fastapi-go/internal/guest/p44.Fn3629
func Fn3629(*base.Module, int32, int32, int32) int32
//go:linkname Fn3637 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3637
func Fn3637(*base.Module, int32, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3805 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3805
func Fn3805(*base.Module, int32) int32
//go:linkname Fn3825 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3825
func Fn3825(*base.Module, int32, int32, int32) int32
//go:linkname Fn3826 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3826
func Fn3826(*base.Module, int32)
//go:linkname Fn3827 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3827
func Fn3827(*base.Module, int32, int32) int32
//go:linkname Fn3912 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn3912
func Fn3912(*base.Module, int32) int32
//go:linkname Fn3916 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn3916
func Fn3916(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3918 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn3918
func Fn3918(*base.Module, int32)
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4106 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn4106
func Fn4106(*base.Module, int32, int32, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4107
func Fn4107(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4108 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4108
func Fn4108(*base.Module, int32)
//go:linkname Fn4110 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32, int32)
//go:linkname Fn4114 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4114
func Fn4114(*base.Module, int32, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4116
func Fn4116(*base.Module) int32
//go:linkname Fn4117 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4117
func Fn4117(*base.Module, int32, int32) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4118
func Fn4118(*base.Module, int32, int32)
//go:linkname Fn4119 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn4119
func Fn4119(*base.Module, int32, int32, int32)
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
//go:linkname Fn4130 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4130
func Fn4130(*base.Module, int32)
//go:linkname Fn4135 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4135
func Fn4135(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4138 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn4138
func Fn4138(*base.Module, int32, int32, int32) int32
//go:linkname Fn4140 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4140
func Fn4140(*base.Module, int32) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4170 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4170
func Fn4170(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4186 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4186
func Fn4186(*base.Module, int32) int32
//go:linkname Fn4190 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn4190
func Fn4190(*base.Module, int32, int32, int32) int32
//go:linkname Fn4216 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4216
func Fn4216(*base.Module, int32) int32
//go:linkname Fn4217 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn4217
func Fn4217(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4220 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4220
func Fn4220(*base.Module, int32, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4229 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn4229
func Fn4229(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4243 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4243
func Fn4243(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4352 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn4352
func Fn4352(*base.Module, int32) int32
//go:linkname Fn4394 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4394
func Fn4394(*base.Module, int32) int32
//go:linkname Fn4395 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn4395
func Fn4395(*base.Module, int32) int32
//go:linkname Fn4414 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4414
func Fn4414(*base.Module, int32, int32) int32
//go:linkname Fn4461 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn4461
func Fn4461(*base.Module, int32, int32, int32) int32
//go:linkname Fn4511 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4511
func Fn4511(*base.Module, int32, int32, int32) int32
//go:linkname Fn4545 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4545
func Fn4545(*base.Module, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4622 github.com/rin2yh/fastapi-go/internal/guest/p37.Fn4622
func Fn4622(*base.Module, int32) int32
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4673 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4673
func Fn4673(*base.Module, int32, int32, int32)
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4722 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4722
func Fn4722(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4774 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4774
func Fn4774(*base.Module, int32) int32
//go:linkname Fn4783 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4783
func Fn4783(*base.Module) int32
//go:linkname Fn4788 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4788
func Fn4788(*base.Module, int32) int32
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4960 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn4960
func Fn4960(*base.Module, int32, int32, int32) int32
//go:linkname Fn4961 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4961
func Fn4961(*base.Module, int32)
//go:linkname Fn4993 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4993
func Fn4993(*base.Module, int32, int32) int32
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5018 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn5018
func Fn5018(*base.Module, int32, int32, int32) int32
//go:linkname Fn5113 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5113
func Fn5113(*base.Module) int64
//go:linkname Fn5223 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn5223
func Fn5223(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5226 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5226
func Fn5226(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5665 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn5665
func Fn5665(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5666 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn5666
func Fn5666(*base.Module, int32, int32) int32
//go:linkname Fn5773 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn5773
func Fn5773(*base.Module, int32, int32, int32) int32
//go:linkname Fn5784 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5784
func Fn5784(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6398 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn6398
func Fn6398(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn6518 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn6518
func Fn6518(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6581 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn6581
func Fn6581(*base.Module, int32, int32, int32) int32
//go:linkname Fn6805 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn6805
func Fn6805(*base.Module, int32) int32
//go:linkname Fn6922 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn6922
func Fn6922(*base.Module) int32
//go:linkname Fn6964 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6964
func Fn6964(*base.Module, int32, int32, int32) int32
//go:linkname Fn6977 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn6977
func Fn6977(*base.Module, int32, int32) int32
//go:linkname Fn6982 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn6982
func Fn6982(*base.Module, int32) int32
//go:linkname Fn7069 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn7069
func Fn7069(*base.Module, int32, int32) int32
//go:linkname Fn7102 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn7102
func Fn7102(*base.Module, int64) int64
//go:linkname Fn7186 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn7186
func Fn7186(*base.Module, int32) int32
//go:linkname Fn7192 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn7192
func Fn7192(*base.Module, int32, int32) int32
//go:linkname Fn7206 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn7206
func Fn7206(*base.Module, int32) int32
//go:linkname Fn7211 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn7211
func Fn7211(*base.Module, int32, int32, int32) int32
//go:linkname Fn7220 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn7220
func Fn7220(*base.Module, int32, int32) int32
//go:linkname Fn7312 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn7312
func Fn7312(*base.Module, int32, int32) int32
//go:linkname Fn7380 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn7380
func Fn7380(*base.Module, int32, int32) int32
//go:linkname Fn7436 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn7436
func Fn7436(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn8563 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8563
func Fn8563(*base.Module, int32, int32, int32)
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
//go:linkname Fn8619 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8619
func Fn8619(*base.Module, int32)
//go:linkname Fn8627 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8627
func Fn8627(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8630
func Fn8630(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8667 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8667
func Fn8667(*base.Module, int32, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8808 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn8808
func Fn8808(*base.Module, int32, int32, int32) int32
//go:linkname Fn8845 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8845
func Fn8845(*base.Module, int32, int32)
//go:linkname Fn8990 github.com/rin2yh/fastapi-go/internal/guest/p10.Fn8990
func Fn8990(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8991 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn8991
func Fn8991(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9125 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn9125
func Fn9125(*base.Module, int32, int32) int32
//go:linkname Fn9128 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn9128
func Fn9128(*base.Module, int32, int32) int32
//go:linkname Fn9129 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn9129
func Fn9129(*base.Module, int32, int32, int32)
//go:linkname Fn9130 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9130
func Fn9130(*base.Module, int32, int32)
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9158 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn9158
func Fn9158(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9699 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9699
func Fn9699(*base.Module, int32, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10242 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn10242
func Fn10242(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10245 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn10245
func Fn10245(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10585 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10585
func Fn10585(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11206 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11206
func Fn11206(*base.Module, int32, int32) int32
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11528 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11528
func Fn11528(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11566 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn11566
func Fn11566(*base.Module, int32)
//go:linkname Fn11567 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11567
func Fn11567(*base.Module, int32) int32
//go:linkname Fn12179 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn12179
func Fn12179(*base.Module, int32, int32, int32)
//go:linkname Fn12180 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn12180
func Fn12180(*base.Module, int32, int32, int32)
//go:linkname Fn12213 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn12213
func Fn12213(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12221 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12221
func Fn12221(*base.Module)
//go:linkname Fn12239 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn12239
func Fn12239(*base.Module) int32
//go:linkname Fn12318 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12318
func Fn12318(*base.Module, int32, int32) int32
//go:linkname Fn12332 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12332
func Fn12332(*base.Module, int32, int32, int32) int32
//go:linkname Fn12387 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12387
func Fn12387(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12434 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12434
func Fn12434(*base.Module, int32, int32, int32) int32
//go:linkname Fn12442 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12442
func Fn12442(*base.Module, int32, int32, int32) int32
//go:linkname Fn12452 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12452
func Fn12452(*base.Module, int32) int32
//go:linkname Fn12479 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12479
func Fn12479(*base.Module, int32) int32
//go:linkname Fn12490 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12490
func Fn12490(*base.Module, int32, int32, int32)
//go:linkname Fn12491 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn12491
func Fn12491(*base.Module, int32, int32, int32)
//go:linkname Fn12613 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn12613
func Fn12613(*base.Module, int32) int32
//go:linkname Fn12614 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12614
func Fn12614(*base.Module, int32)
//go:linkname Fn12622 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12622
func Fn12622(*base.Module, int32) int32
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12635 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12635
func Fn12635(*base.Module, int32, int32) int32
//go:linkname Fn12638 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn12638
func Fn12638(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12645 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn12645
func Fn12645(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12660 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12660
func Fn12660(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12680 github.com/rin2yh/fastapi-go/internal/guest/p23.Fn12680
func Fn12680(*base.Module, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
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
//go:linkname Fn12727 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12730
func Fn12730(*base.Module, int32, int32) int32
//go:linkname Fn12737 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn12737
func Fn12737(*base.Module, int32, int64, int64, int64, int64, int32)
