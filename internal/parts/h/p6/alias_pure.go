//go:build !arm64 && !amd64

package p6

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn68 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn72 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn72
func Fn72(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn88 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn96 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn96
func Fn96(*base.Module, int32, int32) int32
//go:linkname Fn98 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn98
func Fn98(*base.Module, int32, int32, int32) int32
//go:linkname Fn100 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn100
func Fn100(*base.Module, int32, int32) int32
//go:linkname Fn134 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn134
func Fn134(*base.Module, int32, int32) int32
//go:linkname Fn142 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn145 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn145
func Fn145(*base.Module, int32, int32) int32
//go:linkname Fn162 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26.Fn162
func Fn162(*base.Module, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn166 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28.Fn166
func Fn166(*base.Module, int32) int32
//go:linkname Fn168 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32.Fn168
func Fn168(*base.Module, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn185 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn185
func Fn185(*base.Module, int32) int32
//go:linkname Fn186 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn186
func Fn186(*base.Module, int32) int32
//go:linkname Fn187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34.Fn187
func Fn187(*base.Module, int32) int32
//go:linkname Fn190 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn190
func Fn190(*base.Module, int32) int32
//go:linkname Fn191 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p30.Fn191
func Fn191(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p25.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn197
func Fn197(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn205 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn205
func Fn205(*base.Module, int32) int32
//go:linkname Fn206 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20.Fn206
func Fn206(*base.Module, int32) int32
//go:linkname Fn208 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p42.Fn208
func Fn208(*base.Module, int32) int32
//go:linkname Fn238 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p43.Fn238
func Fn238(*base.Module, int32) int32
//go:linkname Fn255 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p49.Fn255
func Fn255(*base.Module, int32) int32
//go:linkname Fn256 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31.Fn256
func Fn256(*base.Module, int32) int32
//go:linkname Fn407 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p7.Fn407
func Fn407(*base.Module, int32) int32
//go:linkname Fn408 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p7.Fn408
func Fn408(*base.Module, int32) int32
//go:linkname Fn614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p41.Fn614
func Fn614(*base.Module, int32, int32, int32) int32
//go:linkname Fn793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn793
func Fn793(*base.Module, int32) int32
//go:linkname Fn1228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52.Fn1228
func Fn1228(*base.Module, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51.Fn1789
func Fn1789(*base.Module, int32, int32) int32
//go:linkname Fn1791 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn1791
func Fn1791(*base.Module, int32) int32
//go:linkname Fn2323 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36.Fn2323
func Fn2323(*base.Module, int32)
//go:linkname Fn2340 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p45.Fn2340
func Fn2340(*base.Module, int32, int32, int32) int32
//go:linkname Fn2386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2386
func Fn2386(*base.Module, int32)
//go:linkname Fn2579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2579
func Fn2579(*base.Module, int32) int32
//go:linkname Fn2581 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2581
func Fn2581(*base.Module, int32, int32) int32
//go:linkname Fn2582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn2582
func Fn2582(*base.Module, int32)
//go:linkname Fn3727 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3727
func Fn3727(*base.Module, int32, int32) int32
//go:linkname Fn3730 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3730
func Fn3730(*base.Module, int32, int32) int32
//go:linkname Fn3742 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3742
func Fn3742(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3743 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn3743
func Fn3743(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3744 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3744
func Fn3744(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58.Fn3795
func Fn3795(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3797 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn3797
func Fn3797(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3801 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3801
func Fn3801(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3809 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn3809
func Fn3809(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3831 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p5.Fn3831
func Fn3831(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3865 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p5.Fn3865
func Fn3865(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17.Fn3866
func Fn3866(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3867 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p5.Fn3867
func Fn3867(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3868 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn3868
func Fn3868(*base.Module, int32, int32, int32) int32
//go:linkname Fn3869 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39.Fn3869
func Fn3869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3872 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p24.Fn3872
func Fn3872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3879 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p11.Fn3879
func Fn3879(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3888 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59.Fn3888
func Fn3888(*base.Module, int32, int32) int32
//go:linkname Fn4006 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn4006
func Fn4006(*base.Module, int32, int32) int32
//go:linkname Fn4007 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4007
func Fn4007(*base.Module, int32)
//go:linkname Fn4010 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn4010
func Fn4010(*base.Module, int32, int32) int32
//go:linkname Fn4454 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4454
func Fn4454(*base.Module, int32, int32, int32) int32
//go:linkname Fn4459 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn4459
func Fn4459(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4467 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn4467
func Fn4467(*base.Module, int32, int32)
//go:linkname Fn4469 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4469
func Fn4469(*base.Module) int32
//go:linkname Fn4493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn4493
func Fn4493(*base.Module) int32
//go:linkname Fn4588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56.Fn4588
func Fn4588(*base.Module, int32) int32
//go:linkname Fn5197 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55.Fn5197
func Fn5197(*base.Module, int32, int32) int32
//go:linkname Fn5198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn5198
func Fn5198(*base.Module, int32, int32) int32
//go:linkname Fn5245 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn5245
func Fn5245(*base.Module, int32, int32)
//go:linkname Fn5331 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p57.Fn5331
func Fn5331(*base.Module) int32
//go:linkname Fn9478 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p61.Fn9478
func Fn9478(*base.Module, int32) int32
//go:linkname Fn9512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9512
func Fn9512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60.Fn9534
func Fn9534(*base.Module, int32, int32) int32
//go:linkname Fn9547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62.Fn9547
func Fn9547(*base.Module, int32, int32) int32
