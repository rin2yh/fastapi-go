//go:build !arm64 && !amd64

package p3

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "unsafe"
)
//go:linkname Fn512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn512
func Fn512(*base.Module, int32, int32, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn515
func Fn515(*base.Module, int32, int32) int32
//go:linkname Fn519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn519
func Fn519(*base.Module, int32)
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn590
func Fn590(*base.Module, int32) int32
//go:linkname Fn592 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn592
func Fn592(*base.Module, int32) int32
//go:linkname Fn593 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn593
func Fn593(*base.Module, int32) int32
//go:linkname Fn674 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn674
func Fn674(*base.Module, int32, int32) int32
//go:linkname Fn770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn770
func Fn770(*base.Module, int32, int32) int32
//go:linkname Fn790 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn790
func Fn790(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn900
func Fn900(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn903
func Fn903(*base.Module, int32, int32) int32
//go:linkname Fn907 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn907
func Fn907(*base.Module, int32, int32) int32
//go:linkname Fn910 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn910
func Fn910(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn920
func Fn920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn922 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn922
func Fn922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn928
func Fn928(*base.Module, int32, int32) int32
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn1692
func Fn1692(*base.Module, int32) int32
//go:linkname Fn1701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn1701
func Fn1701(*base.Module, int32, int32) int32
//go:linkname Fn1719 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn1719
func Fn1719(*base.Module, int32) int32
//go:linkname Fn1784 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1784
func Fn1784(*base.Module, int32) int32
//go:linkname Fn1787 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn1787
func Fn1787(*base.Module, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1790 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1790
func Fn1790(*base.Module, int32) int32
//go:linkname Fn1793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p53.Fn1793
func Fn1793(*base.Module, int32) int32
//go:linkname Fn1809 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn1809
func Fn1809(*base.Module, int32) int32
//go:linkname Fn1812 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn1812
func Fn1812(*base.Module, int32) int32
//go:linkname Fn1831 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn1831
func Fn1831(*base.Module, int32, int32, int32) int32
//go:linkname Fn1927 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn1927
func Fn1927(*base.Module) int32
//go:linkname Fn1928 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1928
func Fn1928(*base.Module, int32)
//go:linkname Fn1938 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1938
func Fn1938(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1946 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn1946
func Fn1946(*base.Module, int32, int32, int32) int32
//go:linkname Fn1954 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1954
func Fn1954(*base.Module, int32, int32, int32) int32
//go:linkname Fn1956 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn1956
func Fn1956(*base.Module, int32, int32) int32
//go:linkname Fn1964 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn1964
func Fn1964(*base.Module, int32, int32, int32) int32
//go:linkname Fn1979 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn1979
func Fn1979(*base.Module, int32, int32, int32) int32
//go:linkname Fn2030 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2030
func Fn2030(*base.Module, int32, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2328 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn2328
func Fn2328(*base.Module, int32) int32
//go:linkname Fn2340 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2340
func Fn2340(*base.Module, int32, int32, int32) int32
//go:linkname Fn2349 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn2349
func Fn2349(*base.Module, int32, int32) int32
//go:linkname Fn2355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn2355
func Fn2355(*base.Module, int32, int32, int32) int32
//go:linkname Fn2368 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn2368
func Fn2368(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn2580
func Fn2580(*base.Module, int32, int32) int32
//go:linkname Fn2581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2581
func Fn2581(*base.Module, int32, int32) int32
//go:linkname Fn2582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2582
func Fn2582(*base.Module, int32)
//go:linkname Fn2589 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2589
func Fn2589(*base.Module, int32) int32
//go:linkname Fn2674 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn2674
func Fn2674(*base.Module, int32, int32) int32
//go:linkname Fn2682 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn2682
func Fn2682(*base.Module, int32) int32
//go:linkname Fn2863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn2863
func Fn2863(*base.Module, int32, int32) int32
//go:linkname Fn2866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn2866
func Fn2866(*base.Module, int32, int32) int32
//go:linkname Fn3245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3245
func Fn3245(*base.Module, int32)
//go:linkname Fn3249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn3249
func Fn3249(*base.Module, int32)
//go:linkname Fn3264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3264
func Fn3264(*base.Module, int32) int32
//go:linkname Fn3297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn3297
func Fn3297(*base.Module, int32, int32) int32
//go:linkname Fn3308 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3312 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35.Fn3312
func Fn3312(*base.Module, int32, int32, int32) int32
//go:linkname Fn3316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn3316
func Fn3316(*base.Module, int32, int32, int32) int32
//go:linkname Fn3324 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3324
func Fn3324(*base.Module, int32, int32) int32
//go:linkname Fn3325 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13.Fn3325
func Fn3325(*base.Module, int32, int32, int32) int32
//go:linkname Fn3338 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50.Fn3338
func Fn3338(*base.Module, int32, int32) int32
//go:linkname Fn3339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn3339
func Fn3339(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3342 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn3342
func Fn3342(*base.Module, int32, int32, int32) int32
//go:linkname Fn3378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn3378
func Fn3378(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3406 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18.Fn3406
func Fn3406(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3457 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn3457
func Fn3457(*base.Module, int32) int32
//go:linkname Fn3699 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn3699
func Fn3699(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3926 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3926
func Fn3926(*base.Module, int32) int32
//go:linkname Fn4148 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4148
func Fn4148(*base.Module, int32, int32) int32
//go:linkname Fn4150 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p4.Fn4150
func Fn4150(*base.Module, int32, int32) int32
//go:linkname Fn4161 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn4161
func Fn4161(*base.Module, int32, int32, int32) int32
//go:linkname Fn4173 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33.Fn4173
func Fn4173(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4180 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn4180
func Fn4180(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4181 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p38.Fn4181
func Fn4181(*base.Module, int32, int32) int32
//go:linkname Fn4187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22.Fn4187
func Fn4187(*base.Module, int32, int32) int32
//go:linkname Fn4189 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p4.Fn4189
func Fn4189(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4190 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn4190
func Fn4190(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4194 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4194
func Fn4194(*base.Module, int32, int32) int32
//go:linkname Fn4196 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn4196
func Fn4196(*base.Module, int32, int32) int32
//go:linkname Fn4197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p4.Fn4197
func Fn4197(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p9.Fn4198
func Fn4198(*base.Module, int32, int32, int32) int32
//go:linkname Fn4225 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4225
func Fn4225(*base.Module, int32, int32) int32
//go:linkname Fn4233 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn4233
func Fn4233(*base.Module, int32) int32
//go:linkname Fn4234 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54.Fn4234
func Fn4234(*base.Module, int32, int32) int32
//go:linkname Fn4235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4235
func Fn4235(*base.Module, int32, int32) int32
//go:linkname Fn4236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn4236
func Fn4236(*base.Module, int32, int32, int32) int32
//go:linkname Fn4237 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn4237
func Fn4237(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn4239
func Fn4239(*base.Module, int32)
//go:linkname Fn4241 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn4241
func Fn4241(*base.Module, int32)
//go:linkname Fn4242 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4242
func Fn4242(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4243 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn4243
func Fn4243(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4244
func Fn4244(*base.Module, int32, int32, int32)
//go:linkname Fn4245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4245
func Fn4245(*base.Module, int32) int32
//go:linkname Fn4260 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4260
func Fn4260(*base.Module, int32, int32) int32
//go:linkname Fn4261 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4261
func Fn4261(*base.Module, int32) int32
//go:linkname Fn4264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4264
func Fn4264(*base.Module, int32) int32
//go:linkname Fn4266 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4266
func Fn4266(*base.Module, int32) int32
//go:linkname Fn4274 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn4274
func Fn4274(*base.Module, int32, int32) int32
//go:linkname Fn4281 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn4281
func Fn4281(*base.Module, int32) int32
//go:linkname Fn4454 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4454
func Fn4454(*base.Module, int32, int32, int32) int32
//go:linkname Fn4456 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4456
func Fn4456(*base.Module, int32)
//go:linkname Fn4466 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4466
func Fn4466(*base.Module, int32, int32, int32)
//go:linkname Fn4467 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4467
func Fn4467(*base.Module, int32, int32)
//go:linkname Fn4469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4469
func Fn4469(*base.Module) int32
//go:linkname Fn4470 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46.Fn4470
func Fn4470(*base.Module, int32, int32) int32
//go:linkname Fn4471 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4471
func Fn4471(*base.Module, int32, int32)
//go:linkname Fn4477 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4477
func Fn4477(*base.Module) int32
//go:linkname Fn4493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4493
func Fn4493(*base.Module) int32
//go:linkname Fn4503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4503
func Fn4503(*base.Module, int32, int32)
//go:linkname Fn4522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn4522
func Fn4522(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4524
func Fn4524(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4588
func Fn4588(*base.Module, int32) int32
//go:linkname Fn4590 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn4590
func Fn4590(*base.Module, int32, int32) int32
//go:linkname Fn5001 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5001
func Fn5001(*base.Module, int32) int32
//go:linkname Fn5002 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn5002
func Fn5002(*base.Module, int32, int32) int32
//go:linkname Fn5004 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn5004
func Fn5004(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5005 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47.Fn5005
func Fn5005(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5006
func Fn5006(*base.Module, int32, int32, int32)
//go:linkname Fn5007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5007
func Fn5007(*base.Module, int32, int32) int32
//go:linkname Fn5008 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5008
func Fn5008(*base.Module, int32, int32) int32
//go:linkname Fn5010 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5010
func Fn5010(*base.Module) int32
//go:linkname Fn5560 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5560
func Fn5560(*base.Module, int32, int32, int32) int32
//go:linkname Fn5561 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn5561
func Fn5561(*base.Module, int32, int32) int32
//go:linkname Fn5579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5579
func Fn5579(*base.Module, int32, int32)
//go:linkname Fn5580 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn5580
func Fn5580(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5620 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p44.Fn5620
func Fn5620(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48.Fn5792
func Fn5792(*base.Module, int32, int32) float64
//go:linkname Fn5800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p8.Fn5800
func Fn5800(*base.Module, int32, int32) float64
//go:linkname Fn6298 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn6298
func Fn6298(*base.Module, int32, int32, int32) int32
//go:linkname Fn6299 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p37.Fn6299
func Fn6299(*base.Module, int32, int32, int32) int32
//go:linkname Fn6300 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn6300
func Fn6300(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6301 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn6301
func Fn6301(*base.Module, int32, int32, int32) int32
//go:linkname Fn6302 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn6302
func Fn6302(*base.Module, int32, int32, int32) int32
//go:linkname Fn6303 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn6303
func Fn6303(*base.Module, int32, int32, int32) int32
//go:linkname Fn6304 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27.Fn6304
func Fn6304(*base.Module, int32, int32, int32) int32
//go:linkname Fn6305 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn6305
func Fn6305(*base.Module, int32, int32, int32) int32
//go:linkname Fn6309 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29.Fn6309
func Fn6309(*base.Module, int32, int32, int32) int32
//go:linkname Fn6311 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn6311
func Fn6311(*base.Module, int32, int32, int32) int32
//go:linkname Fn6314 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn6314
func Fn6314(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9520 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9520
func Fn9520(*base.Module, int32, int64)
//go:linkname Fn9522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23.Fn9522
func Fn9522(*base.Module, int32, int32, int32, int64) int64
