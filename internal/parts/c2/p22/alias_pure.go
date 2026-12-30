//go:build !arm64 && !amd64

package p22

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn754 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn754
func Fn754(*base.Module, int32, int32, int32) int32
//go:linkname Fn761 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p126.Fn761
func Fn761(*base.Module, int32, int32, int32)
//go:linkname Fn764 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn764
func Fn764(*base.Module, int32) int32
//go:linkname Fn786 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn786
func Fn786(*base.Module, int32, int32, int32, int32)
//go:linkname Fn848 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn848
func Fn848(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn867 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn867
func Fn867(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5630 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn5630
func Fn5630(*base.Module, int32)
//go:linkname Fn5661 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn5661
func Fn5661(*base.Module, int32) int32
//go:linkname Fn5664 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p178.Fn5664
func Fn5664(*base.Module, int32, int32) int32
//go:linkname Fn5667 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn5667
func Fn5667(*base.Module, int32, int32, int32) int32
//go:linkname Fn5680 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn5680
func Fn5680(*base.Module, int32, int32, int32)
//go:linkname Fn5683 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn5683
func Fn5683(*base.Module, int32) int32
//go:linkname Fn5705 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn5705
func Fn5705(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5715 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148.Fn5715
func Fn5715(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5716 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn5716
func Fn5716(*base.Module, int32, int32) int32
//go:linkname Fn5891 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn5891
func Fn5891(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5894 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p170.Fn5894
func Fn5894(*base.Module, int32, int32) int32
//go:linkname Fn5896 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p168.Fn5896
func Fn5896(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5897 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p152.Fn5897
func Fn5897(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5898 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn5898
func Fn5898(*base.Module) int32
//go:linkname Fn5901 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn5901
func Fn5901(*base.Module, int32, int32) int32
//go:linkname Fn5990 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn5990
func Fn5990(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5991 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn5991
func Fn5991(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5992 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn5992
func Fn5992(*base.Module, int32, int32) int32
//go:linkname Fn5993 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p171.Fn5993
func Fn5993(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5994 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn5994
func Fn5994(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6000 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn6000
func Fn6000(*base.Module, int32, int32) int32
//go:linkname Fn6003 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn6003
func Fn6003(*base.Module, int32, int32) int32
//go:linkname Fn6009 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn6009
func Fn6009(*base.Module, int32, int32) int32
//go:linkname Fn6014 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn6014
func Fn6014(*base.Module, int32, int32) int32
//go:linkname Fn6045 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn6045
func Fn6045(*base.Module, int32) int32
//go:linkname Fn6049 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn6049
func Fn6049(*base.Module, int32) int32
//go:linkname Fn6500 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn6500
func Fn6500(*base.Module, int32)
//go:linkname Fn6514 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn6514
func Fn6514(*base.Module, int32) int32
//go:linkname Fn6515 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn6515
func Fn6515(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn6524
func Fn6524(*base.Module, int32, int32, int32)
//go:linkname Fn6527 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn6527
func Fn6527(*base.Module, int32) int32
//go:linkname Fn6546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn6546
func Fn6546(*base.Module, int32, int32) int32
//go:linkname Fn6547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn6547
func Fn6547(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6557 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148.Fn6557
func Fn6557(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn6626
func Fn6626(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6635 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn6635
func Fn6635(*base.Module, int32, int32) int32
//go:linkname Fn6641 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p168.Fn6641
func Fn6641(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn6642 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p151.Fn6642
func Fn6642(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6645 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn6645
func Fn6645(*base.Module) int32
//go:linkname Fn6656 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn6656
func Fn6656(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6691 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p170.Fn6691
func Fn6691(*base.Module, int32, int32) int32
//go:linkname Fn6692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn6692
func Fn6692(*base.Module, int32, int32, int32, int32)
