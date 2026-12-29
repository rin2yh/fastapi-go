//go:build !arm64 && !amd64

package p111

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn63 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn63
func Fn63(*base.Module, int32) int32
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
//go:linkname Fn109 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn109
func Fn109(*base.Module, int32, int32, int32) int32
//go:linkname Fn118 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn164 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn317 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn317
func Fn317(*base.Module, int32) int32
//go:linkname Fn333 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn333
func Fn333(*base.Module, int32) int32
//go:linkname Fn343 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn343
func Fn343(*base.Module, int32) int32
//go:linkname Fn351 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn351
func Fn351(*base.Module, int32) int32
//go:linkname Fn381 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn381
func Fn381(*base.Module, int32) int32
//go:linkname Fn389 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn389
func Fn389(*base.Module, int32) int32
//go:linkname Fn500 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn500
func Fn500(*base.Module, int32) int32
//go:linkname Fn503 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn503
func Fn503(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn507
func Fn507(*base.Module, int32, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn509
func Fn509(*base.Module, int32, int32, int32) int32
//go:linkname Fn511 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn511
func Fn511(*base.Module, int32, int32) int32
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
//go:linkname Fn535 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn535
func Fn535(*base.Module, int32, int32) int32
//go:linkname Fn558 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn558
func Fn558(*base.Module, int32) int32
//go:linkname Fn560 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn560
func Fn560(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn574 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn574
func Fn574(*base.Module, int32, int32, int32) int32
//go:linkname Fn582 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn582
func Fn582(*base.Module, int32, int32) int32
//go:linkname Fn585 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn585
func Fn585(*base.Module, int32, int32, int32) int32
//go:linkname Fn848 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn848
func Fn848(*base.Module, int32) int32
//go:linkname Fn857 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn857
func Fn857(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn861
func Fn861(*base.Module, int32, int32) int32
//go:linkname Fn866 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn866
func Fn866(*base.Module, int32, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn867
func Fn867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn881 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn881
func Fn881(*base.Module, int32, int32) int32
//go:linkname Fn973 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn973
func Fn973(*base.Module, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1132 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1132
func Fn1132(*base.Module, int32, int32) int32
//go:linkname Fn1321 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1321
func Fn1321(*base.Module, int32) int32
//go:linkname Fn1340 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn1340
func Fn1340(*base.Module, int32) float64
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1568 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1568
func Fn1568(*base.Module, int32, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1585 github.com/rin2yh/fastapi-go/internal/guest/p39.Fn1585
func Fn1585(*base.Module, int32, int32, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1649 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1649
func Fn1649(*base.Module, int64) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1655 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1663 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1664 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1670 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1670
func Fn1670(*base.Module, int32) int64
//go:linkname Fn1672 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1672
func Fn1672(*base.Module, int32, int32) int64
//go:linkname Fn1683 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1683
func Fn1683(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1718 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn1718
func Fn1718(*base.Module, int32, int32, int32) int32
//go:linkname Fn1741 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn1741
func Fn1741(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1780 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn1780
func Fn1780(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1818 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn1818
func Fn1818(*base.Module, int32)
//go:linkname Fn1821 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1821
func Fn1821(*base.Module, int32, int32, int32) int32
//go:linkname Fn1830 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1830
func Fn1830(*base.Module, int32, int32) int32
//go:linkname Fn1836 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn1836
func Fn1836(*base.Module, int32) int32
//go:linkname Fn1843 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn1843
func Fn1843(*base.Module, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn1892 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1892
func Fn1892(*base.Module, int32, int32)
//go:linkname Fn1896 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn1896
func Fn1896(*base.Module, int32, int32, int32) int32
//go:linkname Fn1898 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn1898
func Fn1898(*base.Module, int32, int32) int32
//go:linkname Fn1899 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn1899
func Fn1899(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1912 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn1912
func Fn1912(*base.Module, int32) int32
//go:linkname Fn1968 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn1968
func Fn1968(*base.Module, int32, int32) int32
//go:linkname Fn1995 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn1995
func Fn1995(*base.Module, int32, int32) int32
//go:linkname Fn2000 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn2000
func Fn2000(*base.Module, int32, int32) int32
//go:linkname Fn2067 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2067
func Fn2067(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2090 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2090
func Fn2090(*base.Module, int32) int32
//go:linkname Fn2096 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2096
func Fn2096(*base.Module, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2146 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2146
func Fn2146(*base.Module, int32) int32
//go:linkname Fn2151 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2151
func Fn2151(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2161 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2161
func Fn2161(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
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
//go:linkname Fn2183 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2183
func Fn2183(*base.Module, int32) int32
//go:linkname Fn2184 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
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
//go:linkname Fn2374 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2374
func Fn2374(*base.Module, int32)
//go:linkname Fn2441 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2441
func Fn2441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2460 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2475 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn2475
func Fn2475(*base.Module, int32, int32) int32
//go:linkname Fn2483 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2483
func Fn2483(*base.Module, int32, int32) int32
//go:linkname Fn2491 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn2491
func Fn2491(*base.Module, int32, int32)
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2628 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2628
func Fn2628(*base.Module, int32, int32, int32) int32
//go:linkname Fn2641 github.com/rin2yh/fastapi-go/internal/guest/p41.Fn2641
func Fn2641(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2702 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn2702
func Fn2702(*base.Module, int32, int32) int32
//go:linkname Fn2719 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2719
func Fn2719(*base.Module, int32, int32, int32) int32
//go:linkname Fn2995 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn3002 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3002
func Fn3002(*base.Module, int32, int32) int32
//go:linkname Fn3003 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3003
func Fn3003(*base.Module, int32, int32) int32
//go:linkname Fn3005 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3005
func Fn3005(*base.Module, int32, int32, int32) int32
//go:linkname Fn3009 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3009
func Fn3009(*base.Module, int32, int32, int32) int32
//go:linkname Fn3010 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3010
func Fn3010(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3052 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3052
func Fn3052(*base.Module, int32, int32, int32) int32
//go:linkname Fn3053 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3053
func Fn3053(*base.Module, int32, int32)
//go:linkname Fn3055 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3055
func Fn3055(*base.Module, int32, int32, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3064
func Fn3064(*base.Module, int32, int32, int32) int32
//go:linkname Fn3069 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3069
func Fn3069(*base.Module, int32, int32) int32
//go:linkname Fn3108 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn3108
func Fn3108(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3114
func Fn3114(*base.Module, int32) int32
//go:linkname Fn3164 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn3164
func Fn3164(*base.Module, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3181
func Fn3181(*base.Module, int32) int32
//go:linkname Fn3183 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3183
func Fn3183(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3184 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn3184
func Fn3184(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3310 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3310
func Fn3310(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3415 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3602 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3602
func Fn3602(*base.Module, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3913 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3913
func Fn3913(*base.Module, int32, int32) int32
//go:linkname Fn3939 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3939
func Fn3939(*base.Module, int32, int32) int32
//go:linkname Fn3940 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3940
func Fn3940(*base.Module, int32) int32
//go:linkname Fn4008 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn4008
func Fn4008(*base.Module, int32)
//go:linkname Fn4099 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4099
func Fn4099(*base.Module, int32, int32)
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
//go:linkname Fn4109 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4109
func Fn4109(*base.Module, int32) int32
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
//go:linkname Fn4120 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn4120
func Fn4120(*base.Module, int32, int32) int32
//go:linkname Fn4121 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4126 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4126
func Fn4126(*base.Module)
//go:linkname Fn4130 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4130
func Fn4130(*base.Module, int32)
//go:linkname Fn4132 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4132
func Fn4132(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4135 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4135
func Fn4135(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4138 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn4138
func Fn4138(*base.Module, int32, int32, int32) int32
//go:linkname Fn4140 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4140
func Fn4140(*base.Module, int32) int32
//go:linkname Fn4144 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4144
func Fn4144(*base.Module, int32, int32, int32) int32
//go:linkname Fn4145 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn4145
func Fn4145(*base.Module, int32) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4160 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn4160
func Fn4160(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4185 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4185
func Fn4185(*base.Module, int32, int32, int32) int32
//go:linkname Fn4218 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4218
func Fn4218(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4229 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn4229
func Fn4229(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4234 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn4234
func Fn4234(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4243 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4243
func Fn4243(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4268 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4268
func Fn4268(*base.Module, int32, int32, int32)
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4281 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4281
func Fn4281(*base.Module, int32) int32
//go:linkname Fn4336 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4336
func Fn4336(*base.Module, int32, int32) int32
//go:linkname Fn4342 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4342
func Fn4342(*base.Module, int32)
//go:linkname Fn4345 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4345
func Fn4345(*base.Module, int32) int32
//go:linkname Fn4462 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4462
func Fn4462(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4472 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn4472
func Fn4472(*base.Module, int32, int32, int32) int32
//go:linkname Fn4499 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn4499
func Fn4499(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4541 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4541
func Fn4541(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn4594
func Fn4594(*base.Module, int32, int64, int32) int32
//go:linkname Fn4609 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4609
func Fn4609(*base.Module, int32)
//go:linkname Fn4610 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4647 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn4647
func Fn4647(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4649
func Fn4649(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4673 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn4673
func Fn4673(*base.Module, int32, int32, int32)
//go:linkname Fn4722 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4722
func Fn4722(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4732 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn4732
func Fn4732(*base.Module, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4763 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4763
func Fn4763(*base.Module, int32)
//go:linkname Fn4769 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4769
func Fn4769(*base.Module, int32) int32
//go:linkname Fn4770 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4770
func Fn4770(*base.Module, int32) int32
//go:linkname Fn4779 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn4779
func Fn4779(*base.Module, int32, int32) int32
//go:linkname Fn4780 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn4780
func Fn4780(*base.Module, int32)
//go:linkname Fn4783 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4783
func Fn4783(*base.Module) int32
//go:linkname Fn4785 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4785
func Fn4785(*base.Module, int32) int32
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4828 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4828
func Fn4828(*base.Module) int32
//go:linkname Fn4956 github.com/rin2yh/fastapi-go/internal/guest/p58.Fn4956
func Fn4956(*base.Module, int32, int32, int32) int32
//go:linkname Fn5020 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn5020
func Fn5020(*base.Module, int32) int32
//go:linkname Fn5114 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn5114
func Fn5114(*base.Module) int32
//go:linkname Fn5123 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5123
func Fn5123(*base.Module, int32)
//go:linkname Fn5124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn5124
func Fn5124(*base.Module, int32, int32) int32
//go:linkname Fn5171 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn5171
func Fn5171(*base.Module) int32
//go:linkname Fn5196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn5196
func Fn5196(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn5202 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn5202
func Fn5202(*base.Module, int32, int32, int32) int32
//go:linkname Fn5204 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn5204
func Fn5204(*base.Module, int32, int32) int32
//go:linkname Fn5358 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5358
func Fn5358(*base.Module, int32, int32, int64) int32
//go:linkname Fn5558 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn5558
func Fn5558(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5746 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn5746
func Fn5746(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5897 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn5897
func Fn5897(*base.Module, int32, int32) int32
//go:linkname Fn5903 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn5903
func Fn5903(*base.Module, int32, int32, int32) int32
//go:linkname Fn6005 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn6005
func Fn6005(*base.Module, int32, int32)
//go:linkname Fn6008 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn6008
func Fn6008(*base.Module, int32, float64, float64)
//go:linkname Fn6205 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn6205
func Fn6205(*base.Module, int32, int32, int32) int32
//go:linkname Fn6547 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn6547
func Fn6547(*base.Module, int32, int32, int32) int32
//go:linkname Fn6922 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn6922
func Fn6922(*base.Module) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6923
func Fn6923(*base.Module, int32) int32
//go:linkname Fn6952 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn6952
func Fn6952(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6953 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn6953
func Fn6953(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7028 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn7028
func Fn7028(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7030 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn7030
func Fn7030(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7259 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn7259
func Fn7259(*base.Module, int32, int32) int64
//go:linkname Fn7514 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn7514
func Fn7514(*base.Module, int32, int32) int32
//go:linkname Fn7730 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn7730
func Fn7730(*base.Module, int32) int32
//go:linkname Fn8061 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8061
func Fn8061(*base.Module, int32, int32) int32
//go:linkname Fn8092 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8092
func Fn8092(*base.Module, int32, int32) int32
//go:linkname Fn8250 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn8250
func Fn8250(*base.Module, int32) int32
//go:linkname Fn8253 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn8253
func Fn8253(*base.Module, int32, int32) int32
//go:linkname Fn8299 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8299
func Fn8299(*base.Module, int32, int32) int32
//go:linkname Fn8300 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn8300
func Fn8300(*base.Module, int32, int32, int32) int32
//go:linkname Fn8308 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8308
func Fn8308(*base.Module, int32) int64
//go:linkname Fn8310 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8310
func Fn8310(*base.Module, int32) int64
//go:linkname Fn8314 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8314
func Fn8314(*base.Module, int32) int32
//go:linkname Fn8334 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8334
func Fn8334(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8538 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn8538
func Fn8538(*base.Module, int32, int32, int32, int32)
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
//go:linkname Fn8568 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn8568
func Fn8568(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8586 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8586
func Fn8586(*base.Module, int32, int32, int32)
//go:linkname Fn8588 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8588
func Fn8588(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8602 github.com/rin2yh/fastapi-go/internal/guest/p28.Fn8602
func Fn8602(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8613 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8613
func Fn8613(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8627 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8627
func Fn8627(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8674 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8674
func Fn8674(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8793 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn8793
func Fn8793(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8794 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8794
func Fn8794(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8937 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn8937
func Fn8937(*base.Module, int32, int32)
//go:linkname Fn8990 github.com/rin2yh/fastapi-go/internal/guest/p10.Fn8990
func Fn8990(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8991 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn8991
func Fn8991(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9016 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9016
func Fn9016(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9045 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9045
func Fn9045(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9087 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9087
func Fn9087(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9114 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9143 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9143
func Fn9143(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9191 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn9191
func Fn9191(*base.Module, float64, int32) int32
//go:linkname Fn9316 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9316
func Fn9316(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9350 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9350
func Fn9350(*base.Module, int32)
//go:linkname Fn9590 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9590
func Fn9590(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9639 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9639
func Fn9639(*base.Module, int32)
//go:linkname Fn9640 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9640
func Fn9640(*base.Module, int32)
//go:linkname Fn9743 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9743
func Fn9743(*base.Module, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10553 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10553
func Fn10553(*base.Module, int32, int32)
//go:linkname Fn10556 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn10556
func Fn10556(*base.Module, int32, int32)
//go:linkname Fn10718 github.com/rin2yh/fastapi-go/internal/guest/p75.Fn10718
func Fn10718(*base.Module, int32, int32, int32)
//go:linkname Fn10898 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn10898
func Fn10898(*base.Module, int32, int32, int32)
//go:linkname Fn11003 github.com/rin2yh/fastapi-go/internal/guest/p42.Fn11003
func Fn11003(*base.Module, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11154 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn11154
func Fn11154(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11377 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn11377
func Fn11377(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn11504 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11504
func Fn11504(*base.Module, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11530 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn11530
func Fn11530(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11583 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn11583
func Fn11583(*base.Module, int32)
//go:linkname Fn11675 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11675
func Fn11675(*base.Module, int32)
//go:linkname Fn11846 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11846
func Fn11846(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12062 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn12062
func Fn12062(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12320 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12320
func Fn12320(*base.Module, int32, int32) int32
//go:linkname Fn12323 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12323
func Fn12323(*base.Module, int32, int32) int32
//go:linkname Fn12335 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12335
func Fn12335(*base.Module, int32, int32, int32) int32
//go:linkname Fn12341 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12341
func Fn12341(*base.Module, int32, int64, int32) int32
//go:linkname Fn12344 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12344
func Fn12344(*base.Module, int32) int32
//go:linkname Fn12351 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12351
func Fn12351(*base.Module, int32, int32) int32
//go:linkname Fn12352 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12352
func Fn12352(*base.Module, int32, int32, int32) int32
//go:linkname Fn12357 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12357
func Fn12357(*base.Module, int32) int32
//go:linkname Fn12371 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn12371
func Fn12371(*base.Module, int32)
//go:linkname Fn12452 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12452
func Fn12452(*base.Module, int32) int32
//go:linkname Fn12465 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn12465
func Fn12465(*base.Module, int32, int32) int32
//go:linkname Fn12479 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12479
func Fn12479(*base.Module, int32) int32
//go:linkname Fn12480 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12480
func Fn12480(*base.Module, int32) int32
//go:linkname Fn12522 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12522
func Fn12522(*base.Module, int32, int32) int32
//go:linkname Fn12560 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12560
func Fn12560(*base.Module, float64, float64) float64
//go:linkname Fn12562 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn12562
func Fn12562(*base.Module, float64, int32) int32
//go:linkname Fn12563 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12563
func Fn12563(*base.Module, float64, float64, int32) float64
//go:linkname Fn12585 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn12585
func Fn12585(*base.Module, float64) float64
//go:linkname Fn12587 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12587
func Fn12587(*base.Module, float64) float64
//go:linkname Fn12589 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12589
func Fn12589(*base.Module, float64, int32) float64
//go:linkname Fn12594 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn12594
func Fn12594(*base.Module, float64) float64
//go:linkname Fn12613 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn12613
func Fn12613(*base.Module, int32) int32
//go:linkname Fn12614 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12614
func Fn12614(*base.Module, int32)
//go:linkname Fn12621 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12621
func Fn12621(*base.Module, int32) int32
//go:linkname Fn12622 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12622
func Fn12622(*base.Module, int32) int32
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12633 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12633
func Fn12633(*base.Module, int32, int32, int32) int32
//go:linkname Fn12640 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12640
func Fn12640(*base.Module, int32)
//go:linkname Fn12641 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12641
func Fn12641(*base.Module, int32, int32)
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12660 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn12660
func Fn12660(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12667 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12667
func Fn12667(*base.Module, int32, int32, int32) int32
//go:linkname Fn12682 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12682
func Fn12682(*base.Module, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12691 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12691
func Fn12691(*base.Module, int32, int32) int32
//go:linkname Fn12721 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12721
func Fn12721(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12724 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12724
func Fn12724(*base.Module, int32)
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12726
func Fn12726(*base.Module, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12730
func Fn12730(*base.Module, int32, int32) int32
