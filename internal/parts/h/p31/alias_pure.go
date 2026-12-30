//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn121 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn121
func Fn121(*base.Module, int32, int32, int32) int32
//go:linkname Fn144 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn144
func Fn144(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn157
func Fn157(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn255 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn255
func Fn255(*base.Module, int32) int32
//go:linkname Fn257 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn257
func Fn257(*base.Module, int32)
//go:linkname Fn261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn261
func Fn261(*base.Module, int32) int32
//go:linkname Fn271 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn271
func Fn271(*base.Module, int32) int32
//go:linkname Fn277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn277
func Fn277(*base.Module, int32) int32
//go:linkname Fn278 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn278
func Fn278(*base.Module, int32) int32
//go:linkname Fn345 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn345
func Fn345(*base.Module, int32) int32
//go:linkname Fn360 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn360
func Fn360(*base.Module, int32) int32
//go:linkname Fn361 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn361
func Fn361(*base.Module, int32) int32
//go:linkname Fn362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn362
func Fn362(*base.Module, int32) int32
//go:linkname Fn369 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn369
func Fn369(*base.Module, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn507
func Fn507(*base.Module, int32, int32) int32
//go:linkname Fn509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn509
func Fn509(*base.Module, int32) int32
//go:linkname Fn510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn510
func Fn510(*base.Module, int32, int32, int32) int32
//go:linkname Fn512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn512
func Fn512(*base.Module, int32, int32, int32) int32
//go:linkname Fn519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn519
func Fn519(*base.Module, int32)
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn590
func Fn590(*base.Module, int32) int32
//go:linkname Fn591 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn591
func Fn591(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn594
func Fn594(*base.Module, int32, int32) int32
//go:linkname Fn614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn614
func Fn614(*base.Module, int32, int32, int32) int32
//go:linkname Fn617 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn617
func Fn617(*base.Module, int32, int32, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn900
func Fn900(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn901 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn901
func Fn901(*base.Module, int32, int32, int32) int32
//go:linkname Fn909 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn909
func Fn909(*base.Module, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn921 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn921
func Fn921(*base.Module, int32, int32, int32) int32
//go:linkname Fn988 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn988
func Fn988(*base.Module, int32, int32, int32) int32
//go:linkname Fn1187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1187
func Fn1187(*base.Module, int32, int32)
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1229 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1229
func Fn1229(*base.Module, int32, int32) int32
//go:linkname Fn1241 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn1241
func Fn1241(*base.Module, int32, int32) int32
//go:linkname Fn1242 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn1242
func Fn1242(*base.Module, int32, int32) int32
//go:linkname Fn1450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1450
func Fn1450(*base.Module, int32) float64
//go:linkname Fn1511 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn1511
func Fn1511(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1678 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p15.Fn1678
func Fn1678(*base.Module, int32, int32, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1700
func Fn1700(*base.Module, int32, int32) int32
//go:linkname Fn1701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1701
func Fn1701(*base.Module, int32, int32) int32
//go:linkname Fn1703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn1703
func Fn1703(*base.Module, int32, int32, int32) int32
//go:linkname Fn1707 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1707
func Fn1707(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1708 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn1708
func Fn1708(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1709
func Fn1709(*base.Module, int32, int32) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1781
func Fn1781(*base.Module, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1792
func Fn1792(*base.Module, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1811 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1811
func Fn1811(*base.Module, int64) int32
//go:linkname Fn1835 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1835
func Fn1835(*base.Module, int64) int32
//go:linkname Fn1854 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1854
func Fn1854(*base.Module, int32, int32) int32
//go:linkname Fn1857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn1857
func Fn1857(*base.Module, int32, int32) int32
//go:linkname Fn1858 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn1858
func Fn1858(*base.Module, int32, int32) int32
//go:linkname Fn1894 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn1894
func Fn1894(*base.Module, int32, int32, int32) int32
//go:linkname Fn1927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1927
func Fn1927(*base.Module) int32
//go:linkname Fn1934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn1934
func Fn1934(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1938 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1938
func Fn1938(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1942 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn1942
func Fn1942(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1946
func Fn1946(*base.Module, int32, int32, int32) int32
//go:linkname Fn1954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1954
func Fn1954(*base.Module, int32, int32, int32) int32
//go:linkname Fn1956 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1956
func Fn1956(*base.Module, int32, int32) int32
//go:linkname Fn1960 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1960
func Fn1960(*base.Module, int32, int32, int32) int32
//go:linkname Fn1961 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn1961
func Fn1961(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1962 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn1962
func Fn1962(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1964 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1964
func Fn1964(*base.Module, int32, int32, int32) int32
//go:linkname Fn1998 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn1998
func Fn1998(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2031 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2031
func Fn2031(*base.Module, int32, int32, int32) int32
//go:linkname Fn2055 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn2055
func Fn2055(*base.Module, int32) int32
//go:linkname Fn2063 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn2063
func Fn2063(*base.Module, int32, int32, int32) int32
//go:linkname Fn2201 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn2201
func Fn2201(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2202 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn2202
func Fn2202(*base.Module, int32, int32, int32) int32
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2334
func Fn2334(*base.Module, int32) int32
//go:linkname Fn2336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn2336
func Fn2336(*base.Module, int32) int32
//go:linkname Fn2340 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2340
func Fn2340(*base.Module, int32, int32, int32) int32
//go:linkname Fn2344 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2344
func Fn2344(*base.Module, int32, int32, int32) int32
//go:linkname Fn2345 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn2345
func Fn2345(*base.Module, int32) int32
//go:linkname Fn2347 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn2347
func Fn2347(*base.Module, int32) int32
//go:linkname Fn2348 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2348
func Fn2348(*base.Module, int32, int32) int32
//go:linkname Fn2349 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2349
func Fn2349(*base.Module, int32, int32) int32
//go:linkname Fn2355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2355
func Fn2355(*base.Module, int32, int32, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2388 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2388
func Fn2388(*base.Module, int32)
//go:linkname Fn2427 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn2427
func Fn2427(*base.Module, int32, int32, int32)
//go:linkname Fn2471 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2471
func Fn2471(*base.Module, int32, int32, int32)
//go:linkname Fn2472 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn2472
func Fn2472(*base.Module, int32, int32)
//go:linkname Fn2575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2575
func Fn2575(*base.Module, int32) int32
//go:linkname Fn2578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2578
func Fn2578(*base.Module, int32)
//go:linkname Fn2579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2579
func Fn2579(*base.Module, int32) int32
//go:linkname Fn2580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2580
func Fn2580(*base.Module, int32, int32) int32
//go:linkname Fn2581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2581
func Fn2581(*base.Module, int32, int32) int32
//go:linkname Fn2582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2582
func Fn2582(*base.Module, int32)
//go:linkname Fn2583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2583
func Fn2583(*base.Module, int32) int32
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2663 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2663
func Fn2663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2691 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2691
func Fn2691(*base.Module, int32, int32) int32
//go:linkname Fn2749 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn2749
func Fn2749(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2750 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn2750
func Fn2750(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2836
func Fn2836(*base.Module, int32) int32
//go:linkname Fn2851 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn2851
func Fn2851(*base.Module, int32, int32) int32
//go:linkname Fn2857 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2857
func Fn2857(*base.Module, int32) int32
//go:linkname Fn2859 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2859
func Fn2859(*base.Module, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn2871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn2871
func Fn2871(*base.Module, int32, int32, int32) int32
//go:linkname Fn2882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14.Fn2882
func Fn2882(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2917 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn2917
func Fn2917(*base.Module, int32, int32, int32) int32
//go:linkname Fn2928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2928
func Fn2928(*base.Module, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3297
func Fn3297(*base.Module, int32, int32) int32
//go:linkname Fn3305 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn3305
func Fn3305(*base.Module, int32, int32) int32
//go:linkname Fn3308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3310
func Fn3310(*base.Module, int32) int32
//go:linkname Fn3316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn3316
func Fn3316(*base.Module, int32, int32, int32) int32
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3334 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3334
func Fn3334(*base.Module, int32, int32) int32
//go:linkname Fn3378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3378
func Fn3378(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3381
func Fn3381(*base.Module, int32) int32
//go:linkname Fn3391 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3391
func Fn3391(*base.Module, int32, int32, int32) int32
//go:linkname Fn3393 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn3393
func Fn3393(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3435 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn3435
func Fn3435(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3437 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn3437
func Fn3437(*base.Module, int32, int32, int32) int32
//go:linkname Fn3457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3457
func Fn3457(*base.Module, int32) int32
//go:linkname Fn3649 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3649
func Fn3649(*base.Module, int32)
//go:linkname Fn3702 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3702
func Fn3702(*base.Module, int32, int32, int32) int32
//go:linkname Fn3727 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3727
func Fn3727(*base.Module, int32, int32) int32
//go:linkname Fn3731 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3731
func Fn3731(*base.Module, int32, int32) int32
//go:linkname Fn3794 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3794
func Fn3794(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3888
func Fn3888(*base.Module, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4095 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4095
func Fn4095(*base.Module, int32, int32) int32
//go:linkname Fn4451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4451
func Fn4451(*base.Module, int32, int32)
//go:linkname Fn4454 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4454
func Fn4454(*base.Module, int32, int32, int32) int32
//go:linkname Fn4456 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4456
func Fn4456(*base.Module, int32)
//go:linkname Fn4458 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn4458
func Fn4458(*base.Module, int32, int32, int32)
//go:linkname Fn4459 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4459
func Fn4459(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4460 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4460
func Fn4460(*base.Module, int32)
//go:linkname Fn4461 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p5.Fn4461
func Fn4461(*base.Module, int32) int32
//go:linkname Fn4462 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4462
func Fn4462(*base.Module, int32, int32)
//go:linkname Fn4466 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4466
func Fn4466(*base.Module, int32, int32, int32)
//go:linkname Fn4467 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4467
func Fn4467(*base.Module, int32, int32)
//go:linkname Fn4469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4469
func Fn4469(*base.Module) int32
//go:linkname Fn4470 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4470
func Fn4470(*base.Module, int32, int32) int32
//go:linkname Fn4473 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4473
func Fn4473(*base.Module, int32, int32) int32
//go:linkname Fn4474 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4474
func Fn4474(*base.Module, int32) int32
//go:linkname Fn4477 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4477
func Fn4477(*base.Module) int32
//go:linkname Fn4479 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4479
func Fn4479(*base.Module)
//go:linkname Fn4487 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4487
func Fn4487(*base.Module, int32)
//go:linkname Fn4493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4493
func Fn4493(*base.Module) int32
//go:linkname Fn4495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn4495
func Fn4495(*base.Module, int32, int32, int32) int32
//go:linkname Fn4497 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4497
func Fn4497(*base.Module, int32) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4518 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn4518
func Fn4518(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4587 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4587
func Fn4587(*base.Module, int32)
//go:linkname Fn4588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4588
func Fn4588(*base.Module, int32) int32
//go:linkname Fn4589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4589
func Fn4589(*base.Module, int32, int32) int32
//go:linkname Fn4590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4590
func Fn4590(*base.Module, int32, int32) int32
//go:linkname Fn4594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4594
func Fn4594(*base.Module, int32) int32
//go:linkname Fn4600 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn4600
func Fn4600(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn4625
func Fn4625(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4657
func Fn4657(*base.Module) int32
//go:linkname Fn4658 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4658
func Fn4658(*base.Module, int32)
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4669
func Fn4669(*base.Module, int32) int32
//go:linkname Fn4799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4799
func Fn4799(*base.Module, int32) int32
//go:linkname Fn4868 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4868
func Fn4868(*base.Module, int32)
//go:linkname Fn4871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn4871
func Fn4871(*base.Module, int32, int32, int32) int32
//go:linkname Fn4892 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn4892
func Fn4892(*base.Module, int32, int32, int32)
//go:linkname Fn4896 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn4896
func Fn4896(*base.Module, int32, int32, int32)
//go:linkname Fn4951 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10.Fn4951
func Fn4951(*base.Module, int32, int32) int32
//go:linkname Fn4952 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn4952
func Fn4952(*base.Module, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5057
func Fn5057(*base.Module, int32, int64, int32) int32
//go:linkname Fn5066 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5066
func Fn5066(*base.Module, int32, int32, int32) int32
//go:linkname Fn5083 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn5083
func Fn5083(*base.Module, int32)
//go:linkname Fn5125 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5126
func Fn5126(*base.Module, int32, int32) int32
//go:linkname Fn5127 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn5127
func Fn5127(*base.Module, int32, int32) int32
//go:linkname Fn5128 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5128
func Fn5128(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5130 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5130
func Fn5130(*base.Module, int32, int32) int32
//go:linkname Fn5134 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5134
func Fn5134(*base.Module, int32, int32, int32) int32
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5157
func Fn5157(*base.Module, int32, int32, int32)
//go:linkname Fn5163 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5163
func Fn5163(*base.Module, int32, int32)
//go:linkname Fn5185 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5185
func Fn5185(*base.Module, int32)
//go:linkname Fn5187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5187
func Fn5187(*base.Module, int32, int32, int32)
//go:linkname Fn5193 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn5193
func Fn5193(*base.Module, int32, int32, int32)
//go:linkname Fn5194 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn5194
func Fn5194(*base.Module, int32, int32)
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5221 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn5221
func Fn5221(*base.Module, int32, int32, int32)
//go:linkname Fn5223 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn5223
func Fn5223(*base.Module, int32, int32, int32)
//go:linkname Fn5225 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21.Fn5225
func Fn5225(*base.Module, int32, int32)
//go:linkname Fn5235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn5235
func Fn5235(*base.Module) int32
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5246 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5246
func Fn5246(*base.Module, int32) int32
//go:linkname Fn5247 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn5247
func Fn5247(*base.Module, int32, int32)
//go:linkname Fn5249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p2.Fn5249
func Fn5249(*base.Module, int32, int32, int32)
//go:linkname Fn5269 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn5269
func Fn5269(*base.Module, int32, int32)
//go:linkname Fn5281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5281
func Fn5281(*base.Module, int32)
//go:linkname Fn5299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn5299
func Fn5299(*base.Module, int32)
//go:linkname Fn5319 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5319
func Fn5319(*base.Module) int32
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn5336 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5336
func Fn5336(*base.Module) int32
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5362
func Fn5362(*base.Module) int32
//go:linkname Fn5394 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn5394
func Fn5394(*base.Module, int32, int32, int32)
//go:linkname Fn5433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5433
func Fn5433(*base.Module, int64) int64
//go:linkname Fn5450 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5450
func Fn5450(*base.Module, int32, int32)
//go:linkname Fn5529 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12.Fn5529
func Fn5529(*base.Module, int32, int32) int32
//go:linkname Fn5531 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn5531
func Fn5531(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5561 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn5561
func Fn5561(*base.Module, int32, int32) int32
//go:linkname Fn5567 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn5567
func Fn5567(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5583
func Fn5583(*base.Module, int32, int32, int32) int32
//go:linkname Fn5603 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn5603
func Fn5603(*base.Module, int32) int32
//go:linkname Fn5698 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn5698
func Fn5698(*base.Module) int32
//go:linkname Fn5712 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5712
func Fn5712(*base.Module, int32)
//go:linkname Fn5713 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5713
func Fn5713(*base.Module, int32, int64, int32) int32
//go:linkname Fn5714 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5714
func Fn5714(*base.Module, int32)
//go:linkname Fn5715 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5715
func Fn5715(*base.Module, int32, int32) int32
//go:linkname Fn5731 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn5731
func Fn5731(*base.Module, int32) int32
//go:linkname Fn5742 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn5742
func Fn5742(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5825 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn5825
func Fn5825(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5837 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5837
func Fn5837(*base.Module, int32, int32, int32) int32
//go:linkname Fn5844 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5844
func Fn5844(*base.Module, int32, int32, int32) int32
//go:linkname Fn5862 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn5862
func Fn5862(*base.Module, int32) int32
//go:linkname Fn6251 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn6251
func Fn6251(*base.Module, int32)
//go:linkname Fn6824 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn6824
func Fn6824(*base.Module, int32, int32, int32) int32
//go:linkname Fn7399 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn7399
func Fn7399(*base.Module)
//go:linkname Fn7400 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn7400
func Fn7400(*base.Module)
//go:linkname Fn7402 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn7402
func Fn7402(*base.Module, int32) int32
//go:linkname Fn7433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19.Fn7433
func Fn7433(*base.Module, int32, int32) int32
//go:linkname Fn7545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn7545
func Fn7545(*base.Module) int32
//go:linkname Fn7546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40.Fn7546
func Fn7546(*base.Module, int32) int32
//go:linkname Fn7580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn7580
func Fn7580(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7813 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn7813
func Fn7813(*base.Module, int32) int32
//go:linkname Fn7819 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn7819
func Fn7819(*base.Module, int32, int32) int32
//go:linkname Fn7886 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn7886
func Fn7886(*base.Module, int32, int32) int64
//go:linkname Fn8012 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn8012
func Fn8012(*base.Module, int32, int32, int32) int32
//go:linkname Fn8014 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn8014
func Fn8014(*base.Module, int32, int64, int32) int64
//go:linkname Fn8015 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn8015
func Fn8015(*base.Module, int32, int32, int32) int32
//go:linkname Fn8689 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn8689
func Fn8689(*base.Module, int32, int32) int32
//go:linkname Fn8770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p9.Fn8770
func Fn8770(*base.Module, int32, int32)
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn9165
func Fn9165(*base.Module, int32, int32, int32) int32
//go:linkname Fn9173 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn9173
func Fn9173(*base.Module, int32, int32) int32
//go:linkname Fn9186 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9186
func Fn9186(*base.Module, int32, int32, int32) int32
//go:linkname Fn9189 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9189
func Fn9189(*base.Module, int32, int32, int32) int32
//go:linkname Fn9197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9197
func Fn9197(*base.Module, int32) int32
//go:linkname Fn9199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9199
func Fn9199(*base.Module, int32, int32) int32
//go:linkname Fn9200 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9200
func Fn9200(*base.Module, int32, int32) int32
//go:linkname Fn9208 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9208
func Fn9208(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9224 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9224
func Fn9224(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9227 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9227
func Fn9227(*base.Module, int32, int32) int32
//go:linkname Fn9233 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9233
func Fn9233(*base.Module)
//go:linkname Fn9235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9235
func Fn9235(*base.Module, int32, int32, int32) int32
//go:linkname Fn9258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn9258
func Fn9258(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9283 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9283
func Fn9283(*base.Module, int32, int32) int32
//go:linkname Fn9293 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn9293
func Fn9293(*base.Module)
//go:linkname Fn9315 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9315
func Fn9315(*base.Module, int32)
//go:linkname Fn9331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9331
func Fn9331(*base.Module, int32) int32
//go:linkname Fn9332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9332
func Fn9332(*base.Module, int32, int32) int32
//go:linkname Fn9342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9342
func Fn9342(*base.Module) int32
//go:linkname Fn9415 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn9415
func Fn9415(*base.Module, float64, float64) float64
//go:linkname Fn9417 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn9417
func Fn9417(*base.Module, float64, int32) int32
//go:linkname Fn9418 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn9418
func Fn9418(*base.Module, float64, float64, int32) float64
//go:linkname Fn9461 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9461
func Fn9461(*base.Module, int32, int32, int32) int32
//go:linkname Fn9472 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9472
func Fn9472(*base.Module, int32) int32
//go:linkname Fn9480 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9480
func Fn9480(*base.Module, int32) int32
//go:linkname Fn9483 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9483
func Fn9483(*base.Module, int32, int32) int32
//go:linkname Fn9494 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9494
func Fn9494(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9530 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn9530
func Fn9530(*base.Module, int32, int32, int32) int32
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9534
func Fn9534(*base.Module, int32, int32) int32
//go:linkname Fn9540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn9540
func Fn9540(*base.Module, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
