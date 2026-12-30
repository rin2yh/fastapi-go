package h

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	"sync"
	"sync/atomic"
	"unsafe"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p62"
	_ "embed"
)

func NewWithWASIReserve(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, host base.HostImports, reserveBytes int) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Host: host}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	__memcap := reserveBytes
	if __memcap < 41943040 {
		__memcap = 41943040
	}
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = 4294967296
	m.Memory = base.InitLinearMemory(m, uint64(41943040), uint64(__memcap))
	m.MemSize.Store(41943040)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 4613)
	m.G0 = int32(16777216)
	m.G1 = int32(0)
	m.G2 = int32(19619644)
	m.G3 = int32(19583324)
	m.G4 = int32(17038832)
	m.G5 = int32(19583232)
	m.G6 = int32(19583356)
	m.G7 = int32(19583208)
	m.G8 = int32(19583368)
	m.G9 = int32(19949944)
	m.G10 = int32(19583360)
	m.G11 = int32(19583236)
	m.G12 = int32(19583364)
	m.G13 = int32(19583620)
	m.G14 = int32(19583592)
	m.G15 = int32(19583636)
	m.G16 = int32(19665168)
	m.G17 = int32(19579228)
	m.G18 = int32(19646544)
	m.G19 = int32(19575216)
	m.G20 = int32(19571624)
	m.G21 = int32(19571608)
	m.G22 = int32(19635908)
	m.G23 = int32(19583628)
	m.G24 = int32(17276704)
	m.G25 = int32(19583872)
	m.G26 = int32(19583864)
	m.G27 = int32(19583600)
	m.G28 = int32(17277728)
	m.G29 = int32(19583252)
	m.G30 = int32(19583216)
	m.G31 = int32(19583580)
	m.G32 = int32(19926556)
	m.G33 = int32(19926560)
	m.G34 = int32(19583328)
	m.G35 = int32(19926564)
	m.G36 = int32(19620436)
	m.G37 = int32(19583584)
	m.G38 = int32(19638356)
	m.G39 = int32(19611248)
	m.G40 = int32(19614240)
	m.G41 = int32(19583588)
	m.G42 = int32(19583852)
	m.G43 = int32(19610276)
	m.G44 = int32(19573120)
	m.G45 = int32(19603868)
	m.G46 = int32(19637168)
	m.G47 = int32(19608672)
	m.G48 = int32(19648964)
	m.G49 = int32(19571784)
	m.G50 = int32(17277984)
	m.G51 = int32(19583892)
	m.G52 = int32(19573408)
	m.G53 = int32(19636064)
	m.G54 = int32(19609536)
	m.G55 = int32(19653796)
	m.G56 = int32(19575504)
	m.G57 = int32(19619052)
	m.G58 = int32(19576388)
	m.G59 = int32(19583240)
	m.G60 = int32(19583352)
	m.G61 = int32(19576648)
	m.G62 = int32(19577000)
	m.G63 = int32(19577304)
	m.G64 = int32(19578504)
	m.G65 = int32(17250480)
	m.G66 = int32(19634640)
	m.G67 = int32(19635216)
	m.G68 = int32(19583624)
	m.G69 = int32(19638760)
	m.G70 = int32(19579712)
	m.G71 = int32(19579924)
	m.G72 = int32(19580204)
	m.G73 = int32(19580476)
	m.G74 = int32(19580768)
	m.G75 = int32(19581728)
	m.G76 = int32(19614920)
	m.G77 = int32(19582204)
	m.G78 = int32(19582912)
	m.G79 = int32(19582624)
	m.G80 = int32(19851308)
	m.G81 = int32(19583228)
	m.G82 = int32(19583604)
	m.G83 = int32(19583256)
	m.G84 = int32(19583268)
	m.G85 = int32(19583264)
	m.G86 = int32(19583272)
	m.G87 = int32(19583276)
	m.G88 = int32(19583280)
	m.G89 = int32(19583284)
	m.G90 = int32(19583288)
	m.G91 = int32(19583292)
	m.G92 = int32(19583296)
	m.G93 = int32(19583300)
	m.G94 = int32(19583304)
	m.G95 = int32(19583308)
	m.G96 = int32(19583312)
	m.G97 = int32(19583204)
	m.G98 = int32(19583200)
	m.G99 = int32(19583212)
	m.G100 = int32(19583220)
	m.G101 = int32(19583224)
	m.G102 = int32(19583244)
	m.G103 = int32(19583248)
	m.G104 = int32(19583260)
	m.G105 = int32(19583316)
	m.G106 = int32(19583320)
	m.G107 = int32(19583332)
	m.G108 = int32(19583336)
	m.G109 = int32(19583340)
	m.G110 = int32(19583344)
	m.G111 = int32(19583348)
	m.G112 = int32(19583596)
	m.G113 = int32(19583608)
	m.G114 = int32(19583612)
	m.G115 = int32(19583616)
	m.G116 = int32(19583632)
	m.G117 = int32(19583856)
	m.G118 = int32(19583860)
	m.G119 = int32(19583868)
	m.G120 = int32(19583876)
	m.G121 = int32(19583880)
	m.G122 = int32(19583884)
	m.G123 = int32(19583888)
	m.G124 = int32(19583896)
	m.G125 = int32(19583900)
	m.G126 = int32(19600108)
	m.G127 = int32(19602000)
	m.G128 = int32(19601172)
	m.G129 = int32(19600612)
	m.G130 = int32(19602304)
	m.G131 = int32(19603216)
	m.G132 = int32(19604592)
	m.G133 = int32(19605132)
	m.G134 = int32(19605664)
	m.G135 = int32(19606084)
	m.G136 = int32(19606500)
	m.G137 = int32(19607328)
	m.G138 = int32(19607584)
	m.G139 = int32(19608144)
	m.G140 = int32(19613064)
	m.G141 = int32(19613664)
	m.G142 = int32(19613376)
	m.G143 = int32(19608960)
	m.G144 = int32(19609248)
	m.G145 = int32(19611520)
	m.G146 = int32(19612156)
	m.G147 = int32(19612580)
	m.G148 = int32(19611944)
	m.G149 = int32(19611732)
	m.G150 = int32(19612368)
	m.G151 = int32(19615168)
	m.G152 = int32(19615424)
	m.G153 = int32(19615936)
	m.G154 = int32(19615680)
	m.G155 = int32(19617476)
	m.G156 = int32(19618476)
	m.G157 = int32(19618264)
	m.G158 = int32(19618688)
	m.G159 = int32(17461120)
	m.G160 = int32(19619664)
	m.G161 = int32(19619832)
	m.G162 = int32(19620224)
	m.G163 = int32(19655884)
	m.G164 = int32(19655544)
	m.G165 = int32(19655200)
	m.G166 = int32(19635696)
	m.G167 = int32(19651392)
	m.G168 = int32(19633056)
	m.G169 = int32(19651664)
	m.G170 = int32(19631904)
	m.G171 = int32(19632768)
	m.G172 = int32(19632480)
	m.G173 = int32(19633548)
	m.G174 = int32(19633888)
	m.G175 = int32(19641952)
	m.G176 = int32(19637456)
	m.G177 = int32(19646832)
	m.G178 = int32(19651936)
	m.G179 = int32(19649924)
	m.G180 = int32(19649712)
	m.G181 = int32(19649256)
	m.G182 = int32(19635436)
	m.G183 = int32(17100120)
	m.G184 = int32(17218448)
	m.G185 = int32(17248336)
	m.G186 = int32(19659088)
	m.G187 = int32(17460824)
	m.G188 = int32(17248080)
	m.G189 = int32(17273136)
	m.G190 = int32(17273232)
	m.G191 = int32(17248192)
	m.G192 = int32(17248208)
	m.G193 = int32(17248256)
	m.G194 = int32(19653792)
	m.G195 = int32(19653968)
	m.G196 = int32(17250736)
	m.G197 = int32(19656320)
	m.G198 = int32(19656324)
	m.G199 = int32(17252816)
	m.G200 = int32(17253152)
	m.G201 = int32(19658480)
	m.G202 = int32(19926016)
	m.G203 = int32(19949648)
	m.G204 = int32(19926020)
	m.G205 = int32(19926024)
	m.G206 = int32(19948156)
	m.G207 = int32(19948176)
	m.G208 = int32(19948148)
	m.G209 = int32(19948136)
	m.G210 = int32(19948132)
	m.G211 = int32(19948140)
	m.G212 = int32(19948120)
	m.G213 = int32(19948124)
	m.G214 = int32(19948128)
	m.G215 = int32(19948152)
	m.G216 = int32(19948168)
	m.G217 = int32(19948144)
	m.G218 = int32(19948160)
	m.G219 = int32(19948164)
	m.G220 = int32(19948172)
	m.G221 = int32(19948280)
	m.G222 = int32(19948284)
	m.G223 = int32(19948288)
	m.G224 = int32(19948116)
	m.G225 = int32(19659080)
	m.G226 = int32(19948296)
	m.G227 = int32(19551288)
	m.G228 = int32(17479080)
	InitElemSeg_1_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_21_0(m)
	InitElemSeg_22_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_33_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_60_1(m)
	InitElemSeg_61_0(m)
	InitElemSeg_61_1(m)
	InitElemSeg_62_0(m)
	InitElemSeg_62_1(m)
	InitElemSeg_62_2(m)
	InitElemSeg_62_3(m)
	InitElemSeg_62_4(m)
	m.DataEnd = 19926444
	initData_0(m)
	return m
}
// NewWithWASI constructs a *Module with a custom
// wasi_snapshot_preview1 implementation and a default initial
// linear-memory reservation. Use NewWithWASIReserve to pre-size
// the reservation (e.g. to cover an interpreter's whole boot and
// avoid reallocating/copying linear memory on the first grow).
func NewWithWASI(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, host base.HostImports) *base.Module {
	return NewWithWASIReserve(wasi_snapshot_preview1, host, 52428800)
}
// New constructs a *Module using NewWASI(WASIConfig{}) for the
// wasi_snapshot_preview1 import, which gives the guest nothing it
// is not configured with. Use NewWithWASI to plug in another
// configuration (NewWASI(HostWASIConfig()), ...) or implementation.
func New(host base.HostImports) *base.Module {
	return NewWithWASI(base.NewWASI(base.WASIConfig{}), host)
}

const InitialMemoryBytes = 41943040

func NewWithMemory(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, host base.HostImports, memory []byte, memSize uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Host: host}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = uint64(len(memory))
	m.Memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 4613)
	m.G0 = int32(16777216)
	m.G1 = int32(0)
	m.G2 = int32(19619644)
	m.G3 = int32(19583324)
	m.G4 = int32(17038832)
	m.G5 = int32(19583232)
	m.G6 = int32(19583356)
	m.G7 = int32(19583208)
	m.G8 = int32(19583368)
	m.G9 = int32(19949944)
	m.G10 = int32(19583360)
	m.G11 = int32(19583236)
	m.G12 = int32(19583364)
	m.G13 = int32(19583620)
	m.G14 = int32(19583592)
	m.G15 = int32(19583636)
	m.G16 = int32(19665168)
	m.G17 = int32(19579228)
	m.G18 = int32(19646544)
	m.G19 = int32(19575216)
	m.G20 = int32(19571624)
	m.G21 = int32(19571608)
	m.G22 = int32(19635908)
	m.G23 = int32(19583628)
	m.G24 = int32(17276704)
	m.G25 = int32(19583872)
	m.G26 = int32(19583864)
	m.G27 = int32(19583600)
	m.G28 = int32(17277728)
	m.G29 = int32(19583252)
	m.G30 = int32(19583216)
	m.G31 = int32(19583580)
	m.G32 = int32(19926556)
	m.G33 = int32(19926560)
	m.G34 = int32(19583328)
	m.G35 = int32(19926564)
	m.G36 = int32(19620436)
	m.G37 = int32(19583584)
	m.G38 = int32(19638356)
	m.G39 = int32(19611248)
	m.G40 = int32(19614240)
	m.G41 = int32(19583588)
	m.G42 = int32(19583852)
	m.G43 = int32(19610276)
	m.G44 = int32(19573120)
	m.G45 = int32(19603868)
	m.G46 = int32(19637168)
	m.G47 = int32(19608672)
	m.G48 = int32(19648964)
	m.G49 = int32(19571784)
	m.G50 = int32(17277984)
	m.G51 = int32(19583892)
	m.G52 = int32(19573408)
	m.G53 = int32(19636064)
	m.G54 = int32(19609536)
	m.G55 = int32(19653796)
	m.G56 = int32(19575504)
	m.G57 = int32(19619052)
	m.G58 = int32(19576388)
	m.G59 = int32(19583240)
	m.G60 = int32(19583352)
	m.G61 = int32(19576648)
	m.G62 = int32(19577000)
	m.G63 = int32(19577304)
	m.G64 = int32(19578504)
	m.G65 = int32(17250480)
	m.G66 = int32(19634640)
	m.G67 = int32(19635216)
	m.G68 = int32(19583624)
	m.G69 = int32(19638760)
	m.G70 = int32(19579712)
	m.G71 = int32(19579924)
	m.G72 = int32(19580204)
	m.G73 = int32(19580476)
	m.G74 = int32(19580768)
	m.G75 = int32(19581728)
	m.G76 = int32(19614920)
	m.G77 = int32(19582204)
	m.G78 = int32(19582912)
	m.G79 = int32(19582624)
	m.G80 = int32(19851308)
	m.G81 = int32(19583228)
	m.G82 = int32(19583604)
	m.G83 = int32(19583256)
	m.G84 = int32(19583268)
	m.G85 = int32(19583264)
	m.G86 = int32(19583272)
	m.G87 = int32(19583276)
	m.G88 = int32(19583280)
	m.G89 = int32(19583284)
	m.G90 = int32(19583288)
	m.G91 = int32(19583292)
	m.G92 = int32(19583296)
	m.G93 = int32(19583300)
	m.G94 = int32(19583304)
	m.G95 = int32(19583308)
	m.G96 = int32(19583312)
	m.G97 = int32(19583204)
	m.G98 = int32(19583200)
	m.G99 = int32(19583212)
	m.G100 = int32(19583220)
	m.G101 = int32(19583224)
	m.G102 = int32(19583244)
	m.G103 = int32(19583248)
	m.G104 = int32(19583260)
	m.G105 = int32(19583316)
	m.G106 = int32(19583320)
	m.G107 = int32(19583332)
	m.G108 = int32(19583336)
	m.G109 = int32(19583340)
	m.G110 = int32(19583344)
	m.G111 = int32(19583348)
	m.G112 = int32(19583596)
	m.G113 = int32(19583608)
	m.G114 = int32(19583612)
	m.G115 = int32(19583616)
	m.G116 = int32(19583632)
	m.G117 = int32(19583856)
	m.G118 = int32(19583860)
	m.G119 = int32(19583868)
	m.G120 = int32(19583876)
	m.G121 = int32(19583880)
	m.G122 = int32(19583884)
	m.G123 = int32(19583888)
	m.G124 = int32(19583896)
	m.G125 = int32(19583900)
	m.G126 = int32(19600108)
	m.G127 = int32(19602000)
	m.G128 = int32(19601172)
	m.G129 = int32(19600612)
	m.G130 = int32(19602304)
	m.G131 = int32(19603216)
	m.G132 = int32(19604592)
	m.G133 = int32(19605132)
	m.G134 = int32(19605664)
	m.G135 = int32(19606084)
	m.G136 = int32(19606500)
	m.G137 = int32(19607328)
	m.G138 = int32(19607584)
	m.G139 = int32(19608144)
	m.G140 = int32(19613064)
	m.G141 = int32(19613664)
	m.G142 = int32(19613376)
	m.G143 = int32(19608960)
	m.G144 = int32(19609248)
	m.G145 = int32(19611520)
	m.G146 = int32(19612156)
	m.G147 = int32(19612580)
	m.G148 = int32(19611944)
	m.G149 = int32(19611732)
	m.G150 = int32(19612368)
	m.G151 = int32(19615168)
	m.G152 = int32(19615424)
	m.G153 = int32(19615936)
	m.G154 = int32(19615680)
	m.G155 = int32(19617476)
	m.G156 = int32(19618476)
	m.G157 = int32(19618264)
	m.G158 = int32(19618688)
	m.G159 = int32(17461120)
	m.G160 = int32(19619664)
	m.G161 = int32(19619832)
	m.G162 = int32(19620224)
	m.G163 = int32(19655884)
	m.G164 = int32(19655544)
	m.G165 = int32(19655200)
	m.G166 = int32(19635696)
	m.G167 = int32(19651392)
	m.G168 = int32(19633056)
	m.G169 = int32(19651664)
	m.G170 = int32(19631904)
	m.G171 = int32(19632768)
	m.G172 = int32(19632480)
	m.G173 = int32(19633548)
	m.G174 = int32(19633888)
	m.G175 = int32(19641952)
	m.G176 = int32(19637456)
	m.G177 = int32(19646832)
	m.G178 = int32(19651936)
	m.G179 = int32(19649924)
	m.G180 = int32(19649712)
	m.G181 = int32(19649256)
	m.G182 = int32(19635436)
	m.G183 = int32(17100120)
	m.G184 = int32(17218448)
	m.G185 = int32(17248336)
	m.G186 = int32(19659088)
	m.G187 = int32(17460824)
	m.G188 = int32(17248080)
	m.G189 = int32(17273136)
	m.G190 = int32(17273232)
	m.G191 = int32(17248192)
	m.G192 = int32(17248208)
	m.G193 = int32(17248256)
	m.G194 = int32(19653792)
	m.G195 = int32(19653968)
	m.G196 = int32(17250736)
	m.G197 = int32(19656320)
	m.G198 = int32(19656324)
	m.G199 = int32(17252816)
	m.G200 = int32(17253152)
	m.G201 = int32(19658480)
	m.G202 = int32(19926016)
	m.G203 = int32(19949648)
	m.G204 = int32(19926020)
	m.G205 = int32(19926024)
	m.G206 = int32(19948156)
	m.G207 = int32(19948176)
	m.G208 = int32(19948148)
	m.G209 = int32(19948136)
	m.G210 = int32(19948132)
	m.G211 = int32(19948140)
	m.G212 = int32(19948120)
	m.G213 = int32(19948124)
	m.G214 = int32(19948128)
	m.G215 = int32(19948152)
	m.G216 = int32(19948168)
	m.G217 = int32(19948144)
	m.G218 = int32(19948160)
	m.G219 = int32(19948164)
	m.G220 = int32(19948172)
	m.G221 = int32(19948280)
	m.G222 = int32(19948284)
	m.G223 = int32(19948288)
	m.G224 = int32(19948116)
	m.G225 = int32(19659080)
	m.G226 = int32(19948296)
	m.G227 = int32(19551288)
	m.G228 = int32(17479080)
	InitElemSeg_1_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_21_0(m)
	InitElemSeg_22_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_33_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_60_1(m)
	InitElemSeg_61_0(m)
	InitElemSeg_61_1(m)
	InitElemSeg_62_0(m)
	InitElemSeg_62_1(m)
	InitElemSeg_62_2(m)
	InitElemSeg_62_3(m)
	InitElemSeg_62_4(m)
	m.DataEnd = 19926444
	return m
}
func NewFromSnapshot(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, host base.HostImports, memory []byte, memSize uint64, globals []uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Host: host}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = uint64(len(memory))
	m.Memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 4613)
	m.G0 = int32(16777216)
	m.G1 = int32(0)
	m.G2 = int32(19619644)
	m.G3 = int32(19583324)
	m.G4 = int32(17038832)
	m.G5 = int32(19583232)
	m.G6 = int32(19583356)
	m.G7 = int32(19583208)
	m.G8 = int32(19583368)
	m.G9 = int32(19949944)
	m.G10 = int32(19583360)
	m.G11 = int32(19583236)
	m.G12 = int32(19583364)
	m.G13 = int32(19583620)
	m.G14 = int32(19583592)
	m.G15 = int32(19583636)
	m.G16 = int32(19665168)
	m.G17 = int32(19579228)
	m.G18 = int32(19646544)
	m.G19 = int32(19575216)
	m.G20 = int32(19571624)
	m.G21 = int32(19571608)
	m.G22 = int32(19635908)
	m.G23 = int32(19583628)
	m.G24 = int32(17276704)
	m.G25 = int32(19583872)
	m.G26 = int32(19583864)
	m.G27 = int32(19583600)
	m.G28 = int32(17277728)
	m.G29 = int32(19583252)
	m.G30 = int32(19583216)
	m.G31 = int32(19583580)
	m.G32 = int32(19926556)
	m.G33 = int32(19926560)
	m.G34 = int32(19583328)
	m.G35 = int32(19926564)
	m.G36 = int32(19620436)
	m.G37 = int32(19583584)
	m.G38 = int32(19638356)
	m.G39 = int32(19611248)
	m.G40 = int32(19614240)
	m.G41 = int32(19583588)
	m.G42 = int32(19583852)
	m.G43 = int32(19610276)
	m.G44 = int32(19573120)
	m.G45 = int32(19603868)
	m.G46 = int32(19637168)
	m.G47 = int32(19608672)
	m.G48 = int32(19648964)
	m.G49 = int32(19571784)
	m.G50 = int32(17277984)
	m.G51 = int32(19583892)
	m.G52 = int32(19573408)
	m.G53 = int32(19636064)
	m.G54 = int32(19609536)
	m.G55 = int32(19653796)
	m.G56 = int32(19575504)
	m.G57 = int32(19619052)
	m.G58 = int32(19576388)
	m.G59 = int32(19583240)
	m.G60 = int32(19583352)
	m.G61 = int32(19576648)
	m.G62 = int32(19577000)
	m.G63 = int32(19577304)
	m.G64 = int32(19578504)
	m.G65 = int32(17250480)
	m.G66 = int32(19634640)
	m.G67 = int32(19635216)
	m.G68 = int32(19583624)
	m.G69 = int32(19638760)
	m.G70 = int32(19579712)
	m.G71 = int32(19579924)
	m.G72 = int32(19580204)
	m.G73 = int32(19580476)
	m.G74 = int32(19580768)
	m.G75 = int32(19581728)
	m.G76 = int32(19614920)
	m.G77 = int32(19582204)
	m.G78 = int32(19582912)
	m.G79 = int32(19582624)
	m.G80 = int32(19851308)
	m.G81 = int32(19583228)
	m.G82 = int32(19583604)
	m.G83 = int32(19583256)
	m.G84 = int32(19583268)
	m.G85 = int32(19583264)
	m.G86 = int32(19583272)
	m.G87 = int32(19583276)
	m.G88 = int32(19583280)
	m.G89 = int32(19583284)
	m.G90 = int32(19583288)
	m.G91 = int32(19583292)
	m.G92 = int32(19583296)
	m.G93 = int32(19583300)
	m.G94 = int32(19583304)
	m.G95 = int32(19583308)
	m.G96 = int32(19583312)
	m.G97 = int32(19583204)
	m.G98 = int32(19583200)
	m.G99 = int32(19583212)
	m.G100 = int32(19583220)
	m.G101 = int32(19583224)
	m.G102 = int32(19583244)
	m.G103 = int32(19583248)
	m.G104 = int32(19583260)
	m.G105 = int32(19583316)
	m.G106 = int32(19583320)
	m.G107 = int32(19583332)
	m.G108 = int32(19583336)
	m.G109 = int32(19583340)
	m.G110 = int32(19583344)
	m.G111 = int32(19583348)
	m.G112 = int32(19583596)
	m.G113 = int32(19583608)
	m.G114 = int32(19583612)
	m.G115 = int32(19583616)
	m.G116 = int32(19583632)
	m.G117 = int32(19583856)
	m.G118 = int32(19583860)
	m.G119 = int32(19583868)
	m.G120 = int32(19583876)
	m.G121 = int32(19583880)
	m.G122 = int32(19583884)
	m.G123 = int32(19583888)
	m.G124 = int32(19583896)
	m.G125 = int32(19583900)
	m.G126 = int32(19600108)
	m.G127 = int32(19602000)
	m.G128 = int32(19601172)
	m.G129 = int32(19600612)
	m.G130 = int32(19602304)
	m.G131 = int32(19603216)
	m.G132 = int32(19604592)
	m.G133 = int32(19605132)
	m.G134 = int32(19605664)
	m.G135 = int32(19606084)
	m.G136 = int32(19606500)
	m.G137 = int32(19607328)
	m.G138 = int32(19607584)
	m.G139 = int32(19608144)
	m.G140 = int32(19613064)
	m.G141 = int32(19613664)
	m.G142 = int32(19613376)
	m.G143 = int32(19608960)
	m.G144 = int32(19609248)
	m.G145 = int32(19611520)
	m.G146 = int32(19612156)
	m.G147 = int32(19612580)
	m.G148 = int32(19611944)
	m.G149 = int32(19611732)
	m.G150 = int32(19612368)
	m.G151 = int32(19615168)
	m.G152 = int32(19615424)
	m.G153 = int32(19615936)
	m.G154 = int32(19615680)
	m.G155 = int32(19617476)
	m.G156 = int32(19618476)
	m.G157 = int32(19618264)
	m.G158 = int32(19618688)
	m.G159 = int32(17461120)
	m.G160 = int32(19619664)
	m.G161 = int32(19619832)
	m.G162 = int32(19620224)
	m.G163 = int32(19655884)
	m.G164 = int32(19655544)
	m.G165 = int32(19655200)
	m.G166 = int32(19635696)
	m.G167 = int32(19651392)
	m.G168 = int32(19633056)
	m.G169 = int32(19651664)
	m.G170 = int32(19631904)
	m.G171 = int32(19632768)
	m.G172 = int32(19632480)
	m.G173 = int32(19633548)
	m.G174 = int32(19633888)
	m.G175 = int32(19641952)
	m.G176 = int32(19637456)
	m.G177 = int32(19646832)
	m.G178 = int32(19651936)
	m.G179 = int32(19649924)
	m.G180 = int32(19649712)
	m.G181 = int32(19649256)
	m.G182 = int32(19635436)
	m.G183 = int32(17100120)
	m.G184 = int32(17218448)
	m.G185 = int32(17248336)
	m.G186 = int32(19659088)
	m.G187 = int32(17460824)
	m.G188 = int32(17248080)
	m.G189 = int32(17273136)
	m.G190 = int32(17273232)
	m.G191 = int32(17248192)
	m.G192 = int32(17248208)
	m.G193 = int32(17248256)
	m.G194 = int32(19653792)
	m.G195 = int32(19653968)
	m.G196 = int32(17250736)
	m.G197 = int32(19656320)
	m.G198 = int32(19656324)
	m.G199 = int32(17252816)
	m.G200 = int32(17253152)
	m.G201 = int32(19658480)
	m.G202 = int32(19926016)
	m.G203 = int32(19949648)
	m.G204 = int32(19926020)
	m.G205 = int32(19926024)
	m.G206 = int32(19948156)
	m.G207 = int32(19948176)
	m.G208 = int32(19948148)
	m.G209 = int32(19948136)
	m.G210 = int32(19948132)
	m.G211 = int32(19948140)
	m.G212 = int32(19948120)
	m.G213 = int32(19948124)
	m.G214 = int32(19948128)
	m.G215 = int32(19948152)
	m.G216 = int32(19948168)
	m.G217 = int32(19948144)
	m.G218 = int32(19948160)
	m.G219 = int32(19948164)
	m.G220 = int32(19948172)
	m.G221 = int32(19948280)
	m.G222 = int32(19948284)
	m.G223 = int32(19948288)
	m.G224 = int32(19948116)
	m.G225 = int32(19659080)
	m.G226 = int32(19948296)
	m.G227 = int32(19551288)
	m.G228 = int32(17479080)
	InitElemSeg_1_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_21_0(m)
	InitElemSeg_22_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_33_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_60_1(m)
	InitElemSeg_61_0(m)
	InitElemSeg_61_1(m)
	InitElemSeg_62_0(m)
	InitElemSeg_62_1(m)
	InitElemSeg_62_2(m)
	InitElemSeg_62_3(m)
	InitElemSeg_62_4(m)
	m.DataEnd = 19926444
	base.RestoreGlobals(m, globals)
	return m
}
func initData_0(m *base.Module) {
	copy(m.Memory[16777216:], wasm2goData_data_bin[0:3149228])
}
// InstallDataSegments copies the module's active data segments into
// memory, as New does into the memory it allocates. NewWithMemory takes
// its memory as it is: a fresh memory (all zeros, InitialMemoryBytes
// long or more) gets the segments from here first.
func InstallDataSegments(memory []byte) {
	m := &base.Module{}
	m.Memory = memory
	initData_0(m)
}
func X__initialize(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn44(m)
}
func X_fg_alloc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn45(m, l0)
}
func X_malloc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9577(m, l0)
}
func X_fg_init(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn46(m)
}
func X_PyImport_AppendInittab(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4775(m, l0, l1)
}
func X_PyConfig_InitIsolatedConfig(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4881(m, l0)
}
func X_PyWideStringList_Append(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4873(m, l0, l1, l2)
}
func X_PyConfig_SetString(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4882(m, l0, l1, l2, l3)
}
func X_Py_InitializeFromConfig(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5222(m, l0, l1)
}
func X_PyConfig_Clear(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4878(m, l0)
}
func X_PyStatus_Exception(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4867(m, l0)
}
func X_PyModuleDef_Init(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2259(m, l0)
}
func X_fg_exec(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn48(m, l0)
}
func X_PyRun_SimpleStringFlags(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5391(m, l0, l1)
}
func X_free(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn9580(m, l0)
}
func X_PyLong_AsLongLong(m *base.Module, l0 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1813(m, l0)
}
func X_PyErr_Occurred(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4469(m)
}
func X_PyErr_SetNone(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4465(m, l0)
}
func X_PyBytes_FromStringAndSize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn770(m, l0, l1)
}
func X_PyObject_GetBuffer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn524(m, l0, l1, l2)
}
func X_PyBuffer_Release(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn519(m, l0)
}
func X_Py_GetBuildInfo(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn51(m)
}
func X_PyOS_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5146(m, l0, l1, l2, l3)
}
func X__Py_GetBuiltWithAssert(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn54(m)
}
func X__PyToken_OneChar(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn55(m, l0)
}
func X__PyToken_TwoChars(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn56(m, l0, l1)
}
func X__PyToken_ThreeChars(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn57(m, l0, l1, l2)
}
func X_PyUnicode_AsUTF8(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3381(m, l0)
}
func X_PyErr_SetString(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4467(m, l0, l1)
}
func X_strlen(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9540(m, l0)
}
func X_PyUnicode_DecodeUTF8(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3391(m, l0, l1, l2)
}
func X__Py_Dealloc(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2323(m, l0)
}
func X__PyArena_Malloc(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5197(m, l0, l1)
}
func X_PyMem_Malloc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2579(m, l0)
}
func X_PyMem_Realloc(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2581(m, l0, l1)
}
func X_PyMem_Calloc(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2580(m, l0, l1)
}
func X__PyArena_AddPyObject(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5198(m, l0, l1)
}
func X_PyErr_NoMemory(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4493(m)
}
func X_PyBytes_AsString(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn793(m, l0)
}
func X_PyImport_ImportModuleAttrString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4821(m, l0, l1)
}
func X_PyUnicode_InternFromString(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3490(m, l0)
}
func X_PyObject_Vectorcall(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn899(m, l0, l1, l2, l3)
}
func X__PyType_Name(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2857(m, l0)
}
func X_PyErr_Format(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4454(m, l0, l1, l2)
}
func X__PyUnicode_EqualToASCIIString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3447(m, l0, l1)
}
func X__PyUnicode_InternImmortal(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3313(m, l0, l1)
}
func X_PyBytes_AsStringAndSize(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn794(m, l0, l1, l2)
}
func X_PyMem_Free(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2582(m, l0)
}
func X_PyErr_GetRaisedException(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4477(m)
}
func X_PyErr_Clear(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4479(m)
}
func X_PyErr_ExceptionMatches(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4474(m, l0)
}
func X_PyType_IsSubtype(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2866(m, l0, l1)
}
func X_PyUnicode_FromString(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3310(m, l0)
}
func X_PyUnicode_Decode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3339(m, l0, l1, l2, l3)
}
func X_Py_BuildValue(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5125(m, l0, l1)
}
func X_PyErr_SetRaisedException(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4456(m, l0)
}
func X_PyUnicode_CompareWithASCIIString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3444(m, l0, l1)
}
func X_PyOS_strtoul(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5148(m, l0, l1, l2)
}
func X_PyLong_FromString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1831(m, l0, l1, l2)
}
func X_PyOS_strtol(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5149(m, l0, l1, l2)
}
func X_PyLong_FromLong(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1784(m, l0)
}
func X_PyOS_string_to_double(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5793(m, l0, l1, l2)
}
func X_PyComplex_FromCComplex(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1053(m, l0)
}
func X_PyFloat_FromDouble(m *base.Module, l0 float64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1445(m, l0)
}
func X_PyErr_Fetch(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4478(m, l0, l1, l2)
}
func X_PyObject_Str(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2333(m, l0)
}
func X_PyUnicode_FromFormatV(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3324(m, l0, l1)
}
func X__PyErr_ProgramDecodedTextObject(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4520(m, l0, l1, l2)
}
func X_Py_GetConstant(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2414(m, l0)
}
func X__PyTuple_FromPair(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2799(m, l0, l1)
}
func X_PyErr_SetObject(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4462(m, l0, l1)
}
func X_PyErr_Restore(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4455(m, l0, l1, l2)
}
func X_PyUnicode_FromFormat(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3330(m, l0, l1)
}
func X_PyBytesWriter_Create(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn777(m, l0)
}
func X_PyBytesWriter_GetData(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn788(m, l0)
}
func X_PyBytesWriter_Finish(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn823(m, l0)
}
func X_PyUnicodeWriter_Create(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3246(m, l0)
}
func X_PyUnicodeWriter_WriteStr(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3255(m, l0, l1)
}
func X_PyUnicodeWriter_Discard(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3248(m, l0)
}
func X_PyUnicodeWriter_Finish(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3265(m, l0)
}
func X__PyUnicode_IsWhitespace(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3267(m, l0)
}
func X_PyUnicode_Substring(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3456(m, l0, l1, l2)
}
func X_PyMem_RawMalloc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2575(m, l0)
}
func X_PyMem_RawFree(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2578(m, l0)
}
func X__PyErr_EmitSyntaxWarning(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4524(m, l0, l1, l2, l3, l4, l5, l6)
}
func X_PyThreadState_Get(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5331(m)
}
func X__Py_ReachedRecursionLimitWithMargin(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4006(m, l0, l1)
}
func X_PyUnicode_DecodeUTF8Stateful(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3309(m, l0, l1, l2, l3)
}
func X__PyUnicode_DecodeUnicodeEscapeInternal2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3402(m, l0, l1, l2, l3, l4, l5)
}
func X__PyErr_BadInternalCall(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4503(m, l0, l1)
}
func X__PyBytes_DecodeEscape2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn790(m, l0, l1, l2, l3, l4)
}
func X_PyBytes_Size(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn792(m, l0)
}
func X_PyErr_WarnExplicitObject(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3703(m, l0, l1, l2, l3, l4, l5)
}
func X_PySys_Audit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5583(m, l0, l1, l2)
}
func X_memchr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9529(m, l0, l1, l2)
}
func X__Py_FatalErrorFunc(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5245(m, l0, l1)
}
func X__PyUnicode_ScanIdentifier(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3453(m, l0)
}
func X_PyUnicode_AsUTF8String(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3397(m, l0)
}
func X__PyUnicode_IsPrintable(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3278(m, l0)
}
func X_PyOS_Readline(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn499(m, l0, l1, l2)
}
func X_PySys_WriteStderr(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5579(m, l0, l1)
}
func X_PyObject_CallNoArgs(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn888(m, l0)
}
func X_PyUnicode_AsUTF8AndSize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3380(m, l0, l1)
}
func X__Py_UniversalNewlineFgetsWithSize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1427(m, l0, l1, l2, l3, l4)
}
func X_PyErr_SetFromErrnoWithFilename(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4496(m, l0, l1)
}
func X_PyObject_CallFunction(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn909(m, l0, l1, l2)
}
func X_PyObject_GetAttr(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2349(m, l0, l1)
}
func X__PyObject_MakeTpCall(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn889(m, l0, l1, l2, l3, l4)
}
func X__Py_CheckFunctionResult(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn887(m, l0, l1, l2, l3)
}
func X_PyErr_GivenExceptionMatches(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4470(m, l0, l1)
}
func X_PyObject_SetAttr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2355(m, l0, l1, l2)
}
func X_PyMem_RawRealloc(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2577(m, l0, l1)
}
func X_PyEval_RestoreThread(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4658(m, l0)
}
func X_PyEval_SaveThread(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4657(m)
}
func X__PyInterpreterState_Main(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5336(m)
}
func X_PyErr_CheckSignals(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7545(m)
}
func X_PyMutex_Lock(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5082(m, l0)
}
func X_PyMutex_Unlock(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5083(m, l0)
}
func X_PyObject_Type(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn500(m, l0)
}
func X__PyErr_SetString(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4466(m, l0, l1, l2)
}
func X_PyObject_Size(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn501(m, l0)
}
func X_PyMapping_Size(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn502(m, l0)
}
func X_PyObject_Length(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn503(m, l0)
}
func X__PyObject_HasLen(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn504(m, l0)
}
func X_PyObject_LengthHint(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn505(m, l0, l1)
}
func X__PyErr_ExceptionMatches(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4473(m, l0, l1)
}
func X__PyErr_Clear(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4460(m, l0)
}
func X__PyObject_LookupSpecial(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2867(m, l0, l1)
}
func X_PyLong_AsSsize_t(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1792(m, l0)
}
func X_PyObject_GetItem(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn506(m, l0, l1)
}
func X_PyNumber_AsSsize_t(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn507(m, l0, l1)
}
func X_PySequence_GetItem(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn508(m, l0, l1)
}
func X_Py_GenericAlias(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1323(m, l0, l1)
}
func X_PyObject_GetOptionalAttr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2340(m, l0, l1, l2)
}
func X_PyObject_CallOneArg(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn903(m, l0, l1)
}
func X__PyNumber_Index(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn509(m, l0)
}
func X__PyErr_Format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4459(m, l0, l1, l2, l3)
}
func X_PyMapping_GetOptionalItem(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn510(m, l0, l1, l2)
}
func X_PyDict_GetItemRef(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1954(m, l0, l1, l2)
}
func X__PyMapping_GetOptionalItem2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn511(m, l0, l1, l2)
}
func X_PyObject_SetItem(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn512(m, l0, l1, l2)
}
func X_PySequence_SetItem(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn513(m, l0, l1, l2)
}
func X_PyObject_DelItem(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn514(m, l0, l1)
}
func X_PySequence_DelItem(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn515(m, l0, l1)
}
func X_PyObject_DelItemString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn516(m, l0, l1)
}
func X_PyObject_CheckBuffer(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn517(m, l0)
}
func X_PyObject_CheckReadBuffer(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn518(m, l0)
}
func X_PyObject_AsCharBuffer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn520(m, l0, l1, l2)
}
func X_PyObject_AsReadBuffer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn522(m, l0, l1, l2)
}
func X_PyObject_AsWriteBuffer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn523(m, l0, l1, l2)
}
func X_PyBuffer_IsContiguous(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn525(m, l0, l1)
}
func X_PyBuffer_GetPointer(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn526(m, l0, l1)
}
func X_PyBuffer_SizeFromFormat(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn527(m, l0)
}
func X_PyObject_CallFunctionObjArgs(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn923(m, l0, l1)
}
func X_PyBuffer_FromContiguous(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn528(m, l0, l1, l2, l3)
}
func X_PyObject_CopyData(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn531(m, l0, l1)
}
func X_PyBuffer_FillContiguousStrides(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn532(m, l0, l1, l2, l3, l4)
}
func X_PyBuffer_FillInfo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn533(m, l0, l1, l2, l3, l4, l5)
}
func X__PyBuffer_ReleaseInInterpreter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn534(m, l0, l1)
}
func X__PyBuffer_ReleaseInInterpreterAndRawFree(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn536(m, l0, l1)
}
func X_PyObject_Format(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn537(m, l0, l1)
}
func X_PyNumber_Check(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn538(m, l0)
}
func X_PyNumber_Or(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn539(m, l0, l1)
}
func X_PyNumber_Xor(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn541(m, l0, l1)
}
func X_PyNumber_And(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn542(m, l0, l1)
}
func X_PyNumber_Lshift(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn543(m, l0, l1)
}
func X_PyNumber_Rshift(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn544(m, l0, l1)
}
func X_PyNumber_Subtract(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn545(m, l0, l1)
}
func X_PyNumber_Divmod(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn546(m, l0, l1)
}
func X_PyNumber_Add(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn547(m, l0, l1)
}
func X_PyNumber_Multiply(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn548(m, l0, l1)
}
func X_PyNumber_MatrixMultiply(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn549(m, l0, l1)
}
func X_PyNumber_FloorDivide(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn550(m, l0, l1)
}
func X_PyNumber_TrueDivide(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn551(m, l0, l1)
}
func X_PyNumber_Remainder(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn552(m, l0, l1)
}
func X_PyNumber_Power(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn553(m, l0, l1, l2)
}
func X__PyNumber_PowerNoMod(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn555(m, l0, l1)
}
func X_PyNumber_InPlaceOr(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn556(m, l0, l1)
}
func X_PyNumber_InPlaceXor(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn558(m, l0, l1)
}
func X_PyNumber_InPlaceAnd(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn559(m, l0, l1)
}
func X_PyNumber_InPlaceLshift(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn560(m, l0, l1)
}
func X_PyNumber_InPlaceRshift(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn561(m, l0, l1)
}
func X_PyNumber_InPlaceSubtract(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn562(m, l0, l1)
}
func X_PyNumber_InPlaceMatrixMultiply(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn563(m, l0, l1)
}
func X_PyNumber_InPlaceFloorDivide(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn564(m, l0, l1)
}
func X_PyNumber_InPlaceTrueDivide(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn565(m, l0, l1)
}
func X_PyNumber_InPlaceRemainder(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn566(m, l0, l1)
}
func X_PyNumber_InPlaceAdd(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn567(m, l0, l1)
}
func X_PyNumber_InPlaceMultiply(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn568(m, l0, l1)
}
func X_PyNumber_InPlacePower(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn569(m, l0, l1, l2)
}
func X__PyNumber_InPlacePowerNoMod(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn570(m, l0, l1)
}
func X_PyNumber_Negative(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn571(m, l0)
}
func X_PyNumber_Positive(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn572(m, l0)
}
func X_PyNumber_Invert(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn573(m, l0)
}
func X_PyNumber_Absolute(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn574(m, l0)
}
func X_PyIndex_Check(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn575(m, l0)
}
func X_PyErr_WarnFormat(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3699(m, l0, l1, l2, l3)
}
func X_PyNumber_Index(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn576(m, l0)
}
func X__PyLong_Copy(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1783(m, l0)
}
func X_PyNumber_Long(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn577(m, l0)
}
func X_PyLong_FromUnicodeObject(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1839(m, l0, l1)
}
func X_PyNumber_Float(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn578(m, l0)
}
func X_PyLong_AsDouble(m *base.Module, l0 int32) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1841(m, l0)
}
func X_PyFloat_FromString(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1446(m, l0)
}
func X_PyNumber_ToBase(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn579(m, l0, l1)
}
func X__PyLong_Format(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1826(m, l0, l1)
}
func X_PySequence_Check(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn580(m, l0)
}
func X_PySequence_Size(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn581(m, l0)
}
func X_PySequence_Length(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn582(m, l0)
}
func X_PySequence_Concat(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn583(m, l0, l1)
}
func X_PySequence_Repeat(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn584(m, l0, l1)
}
func X_PyLong_FromSsize_t(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1812(m, l0)
}
func X_PySequence_InPlaceConcat(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn585(m, l0, l1)
}
func X_PySequence_InPlaceRepeat(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn586(m, l0, l1)
}
func X_PySequence_GetSlice(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn587(m, l0, l1, l2)
}
func X__PySlice_FromIndices(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2747(m, l0, l1)
}
func X_PySequence_SetSlice(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn588(m, l0, l1, l2, l3)
}
func X_PySequence_DelSlice(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn589(m, l0, l1, l2)
}
func X_PySequence_Tuple(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn590(m, l0)
}
func X_PyList_AsTuple(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1729(m, l0)
}
func X_PyObject_GetIter(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn591(m, l0)
}
func X_PyList_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1692(m, l0)
}
func X__PyList_AppendTakeRefListResize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1700(m, l0, l1)
}
func X__PyList_AsTupleAndClear(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1730(m, l0)
}
func X__PyTuple_FromArraySteal(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2804(m, l0, l1)
}
func X_PySeqIter_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1652(m, l0)
}
func X_PyIter_Next(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn592(m, l0)
}
func X_PySequence_List(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn593(m, l0)
}
func X__PyList_Extend(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1709(m, l0, l1)
}
func X_PySequence_Fast(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn594(m, l0, l1)
}
func X_PyObject_RichCompareBool(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2344(m, l0, l1, l2)
}
func X_PySequence_Count(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn596(m, l0, l1)
}
func X_PySequence_Contains(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn597(m, l0, l1)
}
func X_PySequence_In(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn598(m, l0, l1)
}
func X_PySequence_Index(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn599(m, l0, l1)
}
func X_PyMapping_Check(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn600(m, l0)
}
func X_PyMapping_Length(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn601(m, l0)
}
func X_PyMapping_GetItemString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn602(m, l0, l1)
}
func X_PyMapping_GetOptionalItemString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn603(m, l0, l1, l2)
}
func X_PyMapping_SetItemString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn604(m, l0, l1, l2)
}
func X_PyMapping_HasKeyStringWithError(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn605(m, l0, l1)
}
func X_PyMapping_HasKeyWithError(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn606(m, l0, l1)
}
func X_PyMapping_HasKeyString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn607(m, l0, l1)
}
func X_PyErr_FormatUnraisable(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4471(m, l0, l1)
}
func X_PyMapping_HasKey(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn608(m, l0, l1)
}
func X_PyMapping_Keys(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn609(m, l0)
}
func X_PyDict_Keys(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1993(m, l0)
}
func X_PyObject_VectorcallMethod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn920(m, l0, l1, l2, l3)
}
func X_PyMapping_Items(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn611(m, l0)
}
func X_PyDict_Items(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1995(m, l0)
}
func X_PyMapping_Values(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn612(m, l0)
}
func X_PyDict_Values(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1994(m, l0)
}
func X_PyObject_IsInstance(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn613(m, l0, l1)
}
func X__Py_CheckRecursiveCall(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4010(m, l0, l1)
}
func X_PyObject_IsTrue(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2345(m, l0)
}
func X_PyObject_IsSubclass(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn616(m, l0, l1)
}
func X_PyIter_Check(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn623(m, l0)
}
func X_PyObject_GetAIter(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn624(m, l0)
}
func X_PyAIter_Check(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn625(m, l0)
}
func X_PyIter_NextItem(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn626(m, l0, l1)
}
func X_PyIter_Send(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn627(m, l0, l1, l2)
}
func X__PyGen_FetchStopIterationValue(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1346(m, l0)
}
func X__PyIter_Send(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn628(m, l0, l1, l2)
}
func X_PyBool_FromLong(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn629(m, l0)
}
func X__Py_SetImmortal(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2389(m, l0)
}
func X__PyArg_NoKeywords(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4629(m, l0, l1)
}
func X_PyArg_UnpackTuple(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4627(m, l0, l1, l2, l3, l4)
}
func X__PyArg_CheckPositional(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4626(m, l0, l1, l2, l3)
}
func X_PyErr_WarnEx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3702(m, l0, l1, l2)
}
func X_memcmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9530(m, l0, l1, l2)
}
func X_PyByteArray_FromObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn669(m, l0)
}
func X_PyByteArray_FromStringAndSize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn670(m, l0, l1)
}
func X__PyObject_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2328(m, l0)
}
func X_PyByteArray_Size(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn671(m, l0)
}
func X_PyByteArray_AsString(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn672(m, l0)
}
func X_PyByteArray_Resize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn673(m, l0, l1)
}
func X_PyByteArray_Concat(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn675(m, l0, l1)
}
func X_PyErr_Print(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5384(m)
}
func X__Py_GetConfig(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5356(m)
}
func X__PyObject_GC_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4588(m, l0)
}
func X__PyArg_UnpackKeywords(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4625(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9)
}
func X__PyArg_BadArgument(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4614(m, l0, l1, l2, l3)
}
func X_PyUnicode_AsEncodedString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3357(m, l0, l1, l2)
}
func X_PyBuffer_ToContiguous(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2171(m, l0, l1, l2, l3)
}
func X_PyLong_AsLongAndOverflow(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1789(m, l0, l1)
}
func X_PyType_GenericNew(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2865(m, l0, l1, l2)
}
func X_PyObject_GC_Del(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4593(m, l0)
}
func X__PyBytes_Repeat(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn822(m, l0, l1, l2, l3)
}
func X_PySlice_Unpack(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2749(m, l0, l1, l2, l3)
}
func X_PySlice_AdjustIndices(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2750(m, l0, l1, l2, l3)
}
func X__PyObject_GetState(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2952(m, l0)
}
func X_PyUnicode_DecodeLatin1(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3348(m, l0, l1, l2)
}
func X_PyLong_AsInt(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1791(m, l0)
}
func X__PyEval_SliceIndex(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4095(m, l0, l1)
}
func X_PyUnicode_GetDefaultEncoding(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3350(m)
}
func X_PyUnicode_FromEncodedObject(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3337(m, l0, l1, l2)
}
func X_PyTuple_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2792(m, l0)
}
func X_PyList_Append(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1701(m, l0, l1)
}
func X_PyList_Reverse(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1728(m, l0)
}
func X__PyEval_GetBuiltin(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4082(m, l0)
}
func X_PyObject_GenericGetAttr(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2342(m, l0, l1)
}
func X_PyType_GenericAlloc(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2864(m, l0, l1)
}
func X_PyObject_Free(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2592(m, l0)
}
func X_PyObject_SelfIter(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2365(m, l0)
}
func X_PyObject_Malloc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2589(m, l0)
}
func X__Py_NewReference(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2386(m, l0)
}
func X_PyObject_Calloc(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2590(m, l0, l1)
}
func X_PyBytes_FromString(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn772(m, l0)
}
func X_PyBytes_FromFormatV(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn773(m, l0, l1)
}
func X_PyBytesWriter_FinishWithSize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn776(m, l0, l1)
}
func X_PyBytesWriter_Grow(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn778(m, l0, l1)
}
func X_PyBytesWriter_Discard(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn779(m, l0)
}
func X_PyBytesWriter_FinishWithPointer(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn780(m, l0, l1)
}
func X_PyBytes_FromFormat(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn781(m, l0, l1)
}
func X_PyTuple_GetItem(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2794(m, l0, l1)
}
func X_PyObject_ASCII(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2336(m, l0)
}
func X__PyBytesWriter_CreateByteArray(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn787(m, l0)
}
func X_PyFloat_AsDouble(m *base.Module, l0 int32) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1450(m, l0)
}
func X_PyOS_double_to_string(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5795(m, l0, l1, l2, l3, l4)
}
func X_PyBytesWriter_GrowAndUpdatePointer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn789(m, l0, l1, l2)
}
func X_PyBytes_DecodeEscape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn791(m, l0, l1, l2, l3, l4)
}
func X__PyBytes_Find(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn795(m, l0, l1, l2, l3, l4)
}
func X__PyBytes_ReverseFind(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn797(m, l0, l1, l2, l3, l4)
}
func X_PyBytes_Repr(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn798(m, l0, l1)
}
func X_PyUnicode_New(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3297(m, l0, l1)
}
func X_PyBytes_Join(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn801(m, l0, l1)
}
func X_PyBytes_FromObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn804(m, l0)
}
func X__PyList_GetItemRef(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1696(m, l0, l1)
}
func X_PyBytesWriter_Resize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn805(m, l0, l1)
}
func X_Py_HashBuffer(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5202(m, l0, l1)
}
func X_PyErr_BadArgument(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4492(m)
}
func X_PyBytes_Concat(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn815(m, l0, l1)
}
func X__PyBytes_Resize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn817(m, l0, l1)
}
func X_PyBytes_ConcatAndDel(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn818(m, l0, l1)
}
func X_PyObject_Realloc(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2591(m, l0, l1)
}
func X__Py_NewReferenceNoTotal(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2387(m, l0)
}
func X_PyBytesWriter_GetSize(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn824(m, l0)
}
func X_PyBytesWriter_WriteBytes(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn825(m, l0, l1, l2)
}
func X_PyBytesWriter_Format(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn826(m, l0, l1, l2)
}
func X__PyStack_UnpackDict(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn891(m, l0, l1, l2, l3, l4)
}
func X_PyVectorcall_Function(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn892(m, l0)
}
func X_PyTuple_FromArray(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2802(m, l0, l1)
}
func X__PyDict_FromItems(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1945(m, l0, l1, l2, l3, l4)
}
func X_PyDict_Next(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1939(m, l0, l1, l2, l3)
}
func X__PyStack_UnpackDict_Free(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn894(m, l0, l1, l2)
}
func X_PyObject_VectorcallDict(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn895(m, l0, l1, l2, l3)
}
func X_PyModule_GetNameObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2268(m, l0)
}
func X_PyCallable_Check(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2373(m, l0)
}
func X__PyStack_AsDict(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn896(m, l0, l1)
}
func X_PyVectorcall_Call(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn897(m, l0, l1, l2)
}
func X_PyObject_Call(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn901(m, l0, l1, l2)
}
func X_PyCFunction_Call(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn902(m, l0, l1, l2)
}
func X__PyFunction_Vectorcall(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn904(m, l0, l1, l2, l3)
}
func X_PyEval_CallObjectWithKeywords(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn905(m, l0, l1, l2)
}
func X_PyObject_CallObject(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn906(m, l0, l1)
}
func X_PyEval_CallFunction(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn911(m, l0, l1, l2)
}
func X__PyObject_CallFunction_SizeT(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn912(m, l0, l1, l2)
}
func X_PyObject_CallMethod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn913(m, l0, l1, l2, l3)
}
func X_PyObject_GetAttrString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2348(m, l0, l1)
}
func X_PyEval_CallMethod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn914(m, l0, l1, l2, l3)
}
func X__PyObject_CallMethod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn915(m, l0, l1, l2, l3)
}
func X__PyObject_CallMethodId(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn916(m, l0, l1, l2, l3)
}
func X__PyObject_GetAttrId(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2358(m, l0, l1)
}
func X__PyObject_CallMethod_SizeT(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn918(m, l0, l1, l2, l3)
}
func X_PyObject_CallMethodObjArgs(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn921(m, l0, l1, l2)
}
func X__PyStack_UnpackDict_FreeNoDecRef(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn924(m, l0, l1)
}
func X_PyVectorcall_NARGS(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn925(m, l0)
}
func X_PyCapsule_New(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn926(m, l0, l1, l2)
}
func X_PyCapsule_IsValid(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn927(m, l0, l1)
}
func X_PyCapsule_GetPointer(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn928(m, l0, l1)
}
func X_PyCapsule_GetName(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn929(m, l0)
}
func X_PyCapsule_GetDestructor(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn930(m, l0)
}
func X_PyCapsule_GetContext(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn931(m, l0)
}
func X_PyCapsule_SetPointer(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn932(m, l0, l1)
}
func X_PyCapsule_SetName(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn933(m, l0, l1)
}
func X_PyCapsule_SetDestructor(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn934(m, l0, l1)
}
func X_PyCapsule_SetContext(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn935(m, l0, l1)
}
func X__PyCapsule_SetTraverse(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn936(m, l0, l1, l2)
}
func X_PyCapsule_Import(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn937(m, l0, l1)
}
func X_PyImport_ImportModule(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4798(m, l0)
}
func X_PyObject_GC_UnTrack(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4584(m, l0)
}
func X_PyCell_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn942(m, l0)
}
func X_PyCell_Get(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn943(m, l0)
}
func X_PyCell_Set(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn944(m, l0, l1)
}
func X_PyObject_RichCompare(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2341(m, l0, l1, l2)
}
func X_PyMethod_Function(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn953(m, l0)
}
func X_PyMethod_Self(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn954(m, l0)
}
func X_PyMethod_New(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn955(m, l0, l1)
}
func X_PyObject_ClearWeakRefs(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3649(m, l0)
}
func X_PyObject_GenericHash(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5200(m, l0)
}
func X_PyObject_Hash(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2347(m, l0)
}
func X__PyType_GetDict(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2836(m, l0)
}
func X_PyType_Ready(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2928(m, l0)
}
func X__PyType_LookupRef(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2869(m, l0, l1)
}
func X_PyInstanceMethod_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn965(m, l0)
}
func X_PyInstanceMethod_Function(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn966(m, l0)
}
func X__Py_IsPrivateName(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5562(m, l0)
}
func X_PyType_GetName(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2895(m, l0)
}
func X__Py_Mangle(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5561(m, l0, l1)
}
func X_PyObject_GenericSetAttr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2370(m, l0, l1, l2)
}
func X_PyCode_AddWatcher(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn978(m, l0)
}
func X_PyCode_ClearWatcher(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn979(m, l0)
}
func X__PyObject_NewVar(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2329(m, l0, l1)
}
func X__PyUnicode_InternMortal(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3486(m, l0, l1)
}
func X_PyUnstable_Code_NewWithPosOnlyArgs(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn986(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9, l10, l11, l12, l13, l14, l15, l16, l17)
}
func X_PyUnicode_Compare(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3442(m, l0, l1)
}
func X__PyTuple_Resize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2818(m, l0, l1)
}
func X_PyUnstable_Code_New(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn987(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9, l10, l11, l12, l13, l14, l15, l16)
}
func X_PyCode_NewEmpty(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn988(m, l0, l1, l2)
}
func X_PyUnicode_DecodeFSDefault(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3373(m, l0)
}
func X_PyCode_Addr2Line(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn989(m, l0, l1)
}
func X__PyCode_CheckLineNumber(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn990(m, l0, l1)
}
func X__PyCode_InitAddressRange(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn991(m, l0, l1)
}
func X__PyLineTable_NextAddressRange(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn993(m, l0)
}
func X_PyCode_Addr2Location(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn994(m, l0, l1, l2, l3, l4, l5)
}
func X_PyUnstable_Code_GetExtra(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1001(m, l0, l1, l2)
}
func X_PyUnstable_Code_SetExtra(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1002(m, l0, l1, l2)
}
func X_PyCode_GetVarnames(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1004(m, l0)
}
func X_PyCode_GetCellvars(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1006(m, l0)
}
func X_PyCode_GetFreevars(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1008(m, l0)
}
func X__PyCode_GetVarCounts(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1009(m, l0, l1)
}
func X__PyCode_SetUnboundVarCounts(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1010(m, l0, l1, l2, l3, l4, l5, l6)
}
func X_PySet_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2681(m, l0)
}
func X__Py_GetBaseCodeUnit(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4939(m, l0, l1, l2)
}
func X_PySet_Contains(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2687(m, l0, l1)
}
func X_PySet_Add(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2690(m, l0, l1)
}
func X_PyDict_Contains(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2016(m, l0, l1)
}
func X__PyCode_CheckNoInternalState(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1011(m, l0, l1)
}
func X__PyCode_CheckNoExternalState(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1012(m, l0, l1, l2)
}
func X__PyCode_VerifyStateless(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1013(m, l0, l1, l2, l3, l4)
}
func X__PyCode_CheckPureFunction(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1014(m, l0, l1)
}
func X__PyCode_ReturnsOnlyNone(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1015(m, l0)
}
func X_PyTuple_Size(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2793(m, l0)
}
func X_PyCode_GetCode(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1017(m, l0)
}
func X_PyTuple_Pack(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2798(m, l0, l1)
}
func X_PyComplex_AsCComplex(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1058(m, l0, l1)
}
func X__PySet_NextEntry(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2692(m, l0, l1, l2, l3)
}
func X_PyFrozenSet_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2682(m, l0)
}
func X_PySlice_New(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2744(m, l0, l1, l2)
}
func X_PyLong_FromVoidPtr(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1809(m, l0)
}
func X_PyLong_FromSize_t(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1787(m, l0)
}
func X__PyUnicode_Copy(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3320(m, l0)
}
func X__Py_c_sum(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1040(m, l0, l1, l2)
}
func X__Py_cr_sum(m *base.Module, l0 int32, l1 int32, l2 float64) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1041(m, l0, l1, l2)
}
func X__Py_c_diff(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1042(m, l0, l1, l2)
}
func X__Py_cr_diff(m *base.Module, l0 int32, l1 int32, l2 float64) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1043(m, l0, l1, l2)
}
func X__Py_rc_diff(m *base.Module, l0 int32, l1 float64, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1044(m, l0, l1, l2)
}
func X__Py_c_neg(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1045(m, l0, l1)
}
func X__Py_c_prod(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1046(m, l0, l1, l2)
}
func X__Py_cr_prod(m *base.Module, l0 int32, l1 int32, l2 float64) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1047(m, l0, l1, l2)
}
func X__Py_c_quot(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1048(m, l0, l1, l2)
}
func X__Py_cr_quot(m *base.Module, l0 int32, l1 int32, l2 float64) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1049(m, l0, l1, l2)
}
func X__Py_rc_quot(m *base.Module, l0 int32, l1 float64, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1050(m, l0, l1, l2)
}
func X__Py_c_pow(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1051(m, l0, l1, l2)
}
func X_pow(m *base.Module, l0 float64, l1 float64) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9446(m, l0, l1)
}
func X__Py_c_abs(m *base.Module, l0 int32) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1052(m, l0)
}
func X_PyComplex_FromDoubles(m *base.Module, l0 float64, l1 float64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1054(m, l0, l1)
}
func X_PyComplex_RealAsDouble(m *base.Module, l0 int32) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1055(m, l0)
}
func X_PyComplex_ImagAsDouble(m *base.Module, l0 int32) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1057(m, l0)
}
func X__Py_HashDouble(m *base.Module, l0 int32, l1 float64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5199(m, l0, l1)
}
func X__PyUnicode_TransformDecimalAndSpaceToASCII(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3423(m, l0)
}
func X__PyUnicodeWriter_Init(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3245(m, l0)
}
func X__PyUnicodeWriter_Dealloc(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3249(m, l0)
}
func X__PyUnicodeWriter_Finish(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3264(m, l0)
}
func X_PyCMethod_New(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2236(m, l0, l1, l2, l3)
}
func X_PyMember_GetOne(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5519(m, l0, l1)
}
func X_PyMember_SetOne(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5520(m, l0, l1, l2)
}
func X_PyTuple_GetSlice(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2806(m, l0, l1, l2)
}
func X_PyDescr_NewMethod(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1096(m, l0, l1)
}
func X__PyObject_FunctionStr(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2339(m, l0)
}
func X_PyDescr_NewClassMethod(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1105(m, l0, l1)
}
func X_PyDescr_NewMember(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1106(m, l0, l1)
}
func X_PyDescr_NewGetSet(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1107(m, l0, l1)
}
func X_PyDescr_NewWrapper(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1108(m, l0, l1, l2)
}
func X_PyDescr_IsData(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1109(m, l0)
}
func X_PyDictProxy_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1110(m, l0)
}
func X_Py_HashPointer(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5201(m, l0)
}
func X_PyWrapper_New(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1117(m, l0, l1)
}
func X_PyDict_Copy(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2002(m, l0)
}
func X_PyType_GetQualName(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2897(m, l0)
}
func X__PyTuple_FromPairSteal(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2800(m, l0, l1)
}
func X_PyException_GetTraceback(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1181(m, l0)
}
func X_PyException_SetTraceback(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1182(m, l0, l1)
}
func X_PyException_GetCause(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1184(m, l0)
}
func X_PyException_SetCause(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1185(m, l0, l1)
}
func X_PyException_GetContext(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1186(m, l0)
}
func X_PyException_SetContext(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1187(m, l0, l1)
}
func X_PyException_GetArgs(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1188(m, l0)
}
func X_PyException_SetArgs(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1189(m, l0, l1)
}
func X_PyExceptionClass_Name(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1190(m, l0)
}
func X__PyExc_CreateExceptionGroup(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1191(m, l0, l1)
}
func X_PyList_GetItem(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1694(m, l0, l1)
}
func X_PyUnstable_Exc_PrepReraiseStar(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1195(m, l0, l1)
}
func X_PyArg_ParseTuple(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4602(m, l0, l1, l2)
}
func X_PyUnicodeEncodeError_GetEncoding(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1203(m, l0)
}
func X_PyUnicodeDecodeError_GetEncoding(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1204(m, l0)
}
func X_PyUnicodeEncodeError_GetObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1205(m, l0)
}
func X_PyUnicodeDecodeError_GetObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1206(m, l0)
}
func X_PyUnicodeTranslateError_GetObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1207(m, l0)
}
func X_PyUnicodeEncodeError_GetStart(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1208(m, l0, l1)
}
func X_PyUnicodeDecodeError_GetStart(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1209(m, l0, l1)
}
func X_PyUnicodeTranslateError_GetStart(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1210(m, l0, l1)
}
func X_PyUnicodeEncodeError_SetStart(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1211(m, l0, l1)
}
func X_PyUnicodeDecodeError_SetStart(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1212(m, l0, l1)
}
func X_PyUnicodeTranslateError_SetStart(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1213(m, l0, l1)
}
func X_PyUnicodeEncodeError_GetEnd(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1214(m, l0, l1)
}
func X_PyUnicodeDecodeError_GetEnd(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1215(m, l0, l1)
}
func X_PyUnicodeTranslateError_GetEnd(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1216(m, l0, l1)
}
func X_PyUnicodeEncodeError_SetEnd(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1217(m, l0, l1)
}
func X_PyUnicodeDecodeError_SetEnd(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1218(m, l0, l1)
}
func X_PyUnicodeTranslateError_SetEnd(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1219(m, l0, l1)
}
func X_PyUnicodeEncodeError_GetReason(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1220(m, l0)
}
func X_PyUnicodeDecodeError_GetReason(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1221(m, l0)
}
func X_PyUnicodeTranslateError_GetReason(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1222(m, l0)
}
func X_PyUnicodeEncodeError_SetReason(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1223(m, l0, l1)
}
func X_PyUnicodeDecodeError_SetReason(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1224(m, l0, l1)
}
func X_PyUnicodeTranslateError_SetReason(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1225(m, l0, l1)
}
func X_PyUnicodeDecodeError_Create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1226(m, l0, l1, l2, l3, l4, l5)
}
func X__PyErr_SetRaisedException(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4451(m, l0, l1)
}
func X_PyDict_New(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1927(m)
}
func X_PyDict_SetItem(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1964(m, l0, l1, l2)
}
func X_PyModule_GetDict(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2277(m, l0)
}
func X_PyDict_SetItemString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2031(m, l0, l1, l2)
}
func X_PyErr_NewException(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4508(m, l0, l1, l2)
}
func X__PyException_AddNote(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1241(m, l0, l1)
}
func X_PyObject_Repr(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2334(m, l0)
}
func X_PyUnicodeWriter_WriteSubstring(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3259(m, l0, l1, l2, l3)
}
func X_PyUnicodeWriter_WriteASCII(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3260(m, l0, l1, l2)
}
func X_PyUnicodeWriter_Format(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3331(m, l0, l1, l2)
}
func X_PyUnicodeWriter_WriteChar(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3253(m, l0, l1)
}
func X_PyArg_ParseTupleAndKeywords(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4615(m, l0, l1, l2, l3, l4)
}
func X_PyDict_GetItemWithError(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1956(m, l0, l1)
}
func X_PyUnicode_ReadChar(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3385(m, l0, l1)
}
func X_PyObject_GenericGetDict(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2060(m, l0, l1)
}
func X_PyObject_GenericSetDict(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2371(m, l0, l1, l2)
}
func X_Py_EnterRecursiveCall(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4101(m, l0)
}
func X_PyObject_HasAttrWithError(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2360(m, l0, l1)
}
func X_Py_LeaveRecursiveCall(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4102(m)
}
func X_PyList_SetSlice(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1707(m, l0, l1, l2, l3)
}
func X_PyList_GetItemRef(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1695(m, l0, l1)
}
func X_PyObject_GC_Track(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4583(m, l0)
}
func X_PyObject_Dir(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2374(m, l0)
}
func X__Py_union_type_or(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3604(m, l0, l1)
}
func X_PyGen_GetCode(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1343(m, l0)
}
func X__PyFrame_ClearExceptCode(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4554(m, l0)
}
func X__PyGen_SetStopIterationValue(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1345(m, l0)
}
func X_PyObject_CallFinalizerFromDealloc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2331(m, l0)
}
func X__PyGC_VisitStackRef(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4562(m, l0, l1, l2)
}
func X__Py_MakeCoro(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1354(m, l0)
}
func X__PyObject_GC_NewVar(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4590(m, l0, l1)
}
func X__PyCoro_ComputeOrigin(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1355(m, l0, l1)
}
func X_PyUnstable_InterpreterFrame_GetLine(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4557(m, l0)
}
func X_PyGen_NewWithQualName(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1356(m, l0, l1, l2)
}
func X_PyGen_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1358(m, l0)
}
func X__PyCoro_GetAwaitableIter(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1359(m, l0)
}
func X_PyCoro_New(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1364(m, l0, l1, l2)
}
func X_PyAsyncGen_New(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1367(m, l0, l1, l2)
}
func X__PyAsyncGenASend_Send(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1368(m, l0, l1, l2)
}
func X__PyAsyncGenValueWrapperNew(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1378(m, l0, l1)
}
func X__PyEval_EvalFrameDefault(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4015(m, l0, l1, l2)
}
func X__PyEval_NoToolsForUnwind(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4064(m, l0, l1)
}
func X_PyErr_NormalizeException(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4476(m, l0, l1, l2)
}
func X__PyFrame_MakeAndSetFrameObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4552(m, l0)
}
func X_PyFile_FromFd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1421(m, l0, l1, l2, l3, l4, l5, l6, l7)
}
func X_PyFile_GetLine(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1422(m, l0, l1)
}
func X_PyFile_WriteObject(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1423(m, l0, l1, l2)
}
func X_PyFile_WriteString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1424(m, l0, l1)
}
func X_PyObject_AsFileDescriptor(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1425(m, l0)
}
func X__PyLong_FileDescriptor_Converter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1426(m, l0, l1)
}
func X_Py_UniversalNewlineFgets(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1428(m, l0, l1, l2, l3)
}
func X_PyFile_NewStdPrinter(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1429(m, l0)
}
func X_PyFile_SetOpenCodeHook(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1431(m, l0, l1)
}
func X_Py_IsInitialized(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5212(m)
}
func X_PyFile_OpenCodeObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1432(m, l0)
}
func X_PyFile_OpenCode(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1433(m, l0)
}
func X__PyUnicode_AsUTF8String(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3364(m, l0, l1)
}
func X__Py_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5843(m, l0, l1, l2)
}
func X_PyFloat_GetMax(m *base.Module) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1442(m)
}
func X_PyFloat_GetMin(m *base.Module) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1443(m)
}
func X_PyFloat_GetInfo(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1444(m)
}
func X_PyStructSequence_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2762(m, l0)
}
func X_PyStructSequence_SetItem(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2763(m, l0, l1, l2)
}
func X__PyFloat_ExactDealloc(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1449(m, l0)
}
func X_PyLong_GetSign(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1800(m, l0, l1)
}
func X__PyLong_NumBits(m *base.Module, l0 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1801(m, l0)
}
func X_PyLong_FromDouble(m *base.Module, l0 float64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1788(m, l0)
}
func X_PyFloat_Pack2(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1462(m, l0, l1, l2)
}
func X_PyFloat_Pack4(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1463(m, l0, l1, l2)
}
func X_PyFloat_Pack8(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1464(m, l0, l1, l2)
}
func X_PyFloat_Unpack2(m *base.Module, l0 int32, l1 int32) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1465(m, l0, l1)
}
func X_PyFloat_Unpack4(m *base.Module, l0 int32, l1 int32) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1466(m, l0, l1)
}
func X_PyFloat_Unpack8(m *base.Module, l0 int32, l1 int32) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1467(m, l0, l1)
}
func X_PyErr_SetFromErrno(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4497(m, l0)
}
func X_round(m *base.Module, l0 float64) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9449(m, l0)
}
func X_Py_ReprEnter(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2399(m, l0)
}
func X_PyDict_Update(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1999(m, l0, l1)
}
func X_Py_ReprLeave(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2400(m, l0)
}
func X_PyDict_Size(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2007(m, l0)
}
func X_PyFrame_GetLineNumber(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1505(m, l0)
}
func X__PyFrame_New_NoTrack(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1510(m, l0)
}
func X_PyFrame_New(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1511(m, l0, l1, l2, l3)
}
func X_PyFrame_GetVar(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1513(m, l0, l1)
}
func X__PyUnicode_Equal(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3440(m, l0, l1)
}
func X_PyFrame_GetVarString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1514(m, l0, l1)
}
func X_PyFrame_FastToLocalsWithError(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1515(m, l0)
}
func X_PyFrame_FastToLocals(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1516(m, l0)
}
func X_PyFrame_LocalsToFast(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1517(m, l0, l1)
}
func X__PyFrame_IsEntryFrame(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1518(m, l0)
}
func X_PyFrame_GetCode(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1519(m, l0)
}
func X_PyFrame_GetBack(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1520(m, l0)
}
func X_PyFrame_GetLocals(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1521(m, l0)
}
func X_PyFrame_GetGlobals(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1523(m, l0)
}
func X_PyFrame_GetBuiltins(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1525(m, l0)
}
func X_PyFrame_GetLasti(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1527(m, l0)
}
func X_PyFrame_GetGenerator(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1528(m, l0)
}
func X__PyErr_SetKeyError(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4463(m, l0)
}
func X_PyDict_DelItem(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1969(m, l0, l1)
}
func X_PyDict_Pop(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1979(m, l0, l1, l2)
}
func X_PyUnstable_InterpreterFrame_GetLasti(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4556(m, l0)
}
func X_PyCompile_OpcodeStackEffect(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4549(m, l0, l1)
}
func X_PyFunction_AddWatcher(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1562(m, l0)
}
func X_PyFunction_ClearWatcher(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1563(m, l0)
}
func X_PyFunction_NewWithQualName(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1565(m, l0, l1, l2)
}
func X__PyFunction_SetVersion(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1566(m, l0, l1)
}
func X__PyFunction_GetVersionForCurrentState(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1568(m, l0)
}
func X_PyFunction_New(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1569(m, l0, l1)
}
func X_PyFunction_GetCode(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1570(m, l0)
}
func X_PyFunction_GetGlobals(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1571(m, l0)
}
func X_PyFunction_GetModule(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1572(m, l0)
}
func X_PyFunction_GetDefaults(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1573(m, l0)
}
func X_PyFunction_SetDefaults(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1574(m, l0, l1)
}
func X__PyEval_StopTheWorld(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5327(m, l0)
}
func X__PyEval_StartTheWorld(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5328(m, l0)
}
func X_PyFunction_SetVectorcall(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1575(m, l0, l1)
}
func X_PyFunction_GetKwDefaults(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1576(m, l0)
}
func X_PyFunction_SetKwDefaults(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1577(m, l0, l1)
}
func X_PyFunction_GetClosure(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1578(m, l0)
}
func X_PyFunction_SetClosure(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1579(m, l0, l1)
}
func X_PyFunction_GetAnnotations(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1580(m, l0)
}
func X_PyFunction_SetAnnotations(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1582(m, l0, l1)
}
func X__PyFunction_VerifyStateless(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1590(m, l0, l1)
}
func X_PyClassMethod_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1599(m, l0)
}
func X_PyStaticMethod_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1608(m, l0)
}
func X__PyInterpolation_Build(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1649(m, l0, l1, l2, l3)
}
func X_PyCallIter_New(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1656(m, l0, l1)
}
func X__PyLazyImport_New(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1673(m, l0, l1, l2, l3)
}
func X__PyEval_LazyImportFrom(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1674(m, l0, l1, l2, l3)
}
func X__PyImport_LoadLazyImportTstate(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1677(m, l0, l1)
}
func X_PyErr_SetImportErrorSubclass(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4498(m, l0, l1, l2, l3)
}
func X_PyEval_GetGlobals(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4085(m)
}
func X_PyUnicode_FindChar(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3433(m, l0, l1, l2, l3, l4)
}
func X__PyErr_GetRaisedException(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4461(m, l0)
}
func X__PyTraceback_Add(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5732(m, l0, l1, l2)
}
func X_PySet_Discard(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2688(m, l0, l1)
}
func X_PySet_Clear(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2685(m, l0)
}
func X__PyLazyImport_Reify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1684(m, l0, l1, l2, l3)
}
func X_PyUnicode_Tailmatch(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3434(m, l0, l1, l2, l3, l4)
}
func X__PyObject_GenericGetAttrWithDict(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2343(m, l0, l1, l2, l3)
}
func X__PyEval_ImportFrom(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4048(m, l0, l1, l2)
}
func X_PyList_Size(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1693(m, l0)
}
func X_PyList_SetItem(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1697(m, l0, l1, l2)
}
func X_PyList_Insert(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1698(m, l0, l1, l2)
}
func X__PyList_BinarySlice(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1702(m, l0, l1, l2)
}
func X_PyList_GetSlice(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1705(m, l0, l1, l2)
}
func X__PyList_Concat(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1706(m, l0, l1)
}
func X_PyList_Extend(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1712(m, l0, l1)
}
func X__PySet_NextEntryRef(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2693(m, l0, l1, l2, l3)
}
func X_PyList_Clear(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1718(m, l0)
}
func X_PyList_Sort(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1719(m, l0)
}
func X__PyList_FromStackRefStealOnSuccess(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1731(m, l0, l1)
}
func X__PyList_SliceSubscript(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1732(m, l0, l1)
}
func X_PyUnicodeWriter_WriteRepr(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3256(m, l0, l1)
}
func X__PyEval_SliceIndexNotNone(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4096(m, l0, l1)
}
func X_PyObject_HashNotImplemented(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2346(m, l0)
}
func X__PyLong_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1780(m, l0)
}
func X__PyLong_FromDigits(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1782(m, l0, l1, l2)
}
func X_PyLong_FromUnsignedLong(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1785(m, l0)
}
func X_PyLong_FromUnsignedLongLong(m *base.Module, l0 int64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1786(m, l0)
}
func X_PyLong_AsLong(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1790(m, l0)
}
func X_PyLong_AsUnsignedLong(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1793(m, l0)
}
func X_PyLong_AsSize_t(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1794(m, l0)
}
func X_PyLong_AsUnsignedLongMask(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1795(m, l0)
}
func X_PyLong_IsPositive(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1796(m, l0)
}
func X_PyLong_IsNegative(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1797(m, l0)
}
func X_PyLong_IsZero(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1798(m, l0)
}
func X__PyLong_Sign(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1799(m, l0)
}
func X__PyLong_FromByteArray(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1802(m, l0, l1, l2, l3)
}
func X__PyLong_AsByteArray(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1805(m, l0, l1, l2, l3, l4, l5)
}
func X_PyLong_AsNativeBytes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1806(m, l0, l1, l2, l3)
}
func X_PyLong_FromNativeBytes(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1807(m, l0, l1, l2)
}
func X_PyLong_FromUnsignedNativeBytes(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1808(m, l0, l1, l2)
}
func X_PyLong_AsVoidPtr(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1810(m, l0)
}
func X_PyLong_FromLongLong(m *base.Module, l0 int64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1811(m, l0)
}
func X_PyLong_AsUnsignedLongLong(m *base.Module, l0 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1814(m, l0)
}
func X_PyLong_AsUnsignedLongLongMask(m *base.Module, l0 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1815(m, l0)
}
func X_PyLong_AsLongLongAndOverflow(m *base.Module, l0 int32, l1 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1816(m, l0, l1)
}
func X__PyLong_UnsignedShort_Converter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1817(m, l0, l1)
}
func X__PyLong_UnsignedInt_Converter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1818(m, l0, l1)
}
func X__PyLong_UnsignedLong_Converter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1819(m, l0, l1)
}
func X__PyLong_UnsignedLongLong_Converter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1820(m, l0, l1)
}
func X__PyLong_Size_t_Converter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1821(m, l0, l1)
}
func X__PyLong_UInt8_Converter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1822(m, l0, l1)
}
func X__PyLong_UInt16_Converter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1823(m, l0, l1)
}
func X__PyLong_UInt32_Converter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1824(m, l0, l1)
}
func X__PyLong_UInt64_Converter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1825(m, l0, l1)
}
func X__PyUnicodeWriter_PrepareInternal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3247(m, l0, l1, l2)
}
func X__PyUnicodeWriter_WriteStr(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3254(m, l0, l1)
}
func X_PyUnicode_FromStringAndSize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3307(m, l0, l1)
}
func X__PyLong_Frexp(m *base.Module, l0 int32, l1 int32) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1840(m, l0, l1)
}
func X__PyLong_ExactDealloc(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1842(m, l0)
}
func X__PyCompactLong_Add(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1843(m, l0, l1)
}
func X__PyCompactLong_Subtract(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1844(m, l0, l1)
}
func X__PyCompactLong_Multiply(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1845(m, l0, l1)
}
func X__PyLong_Rshift(m *base.Module, l0 int32, l1 int64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1846(m, l0, l1)
}
func X__PyLong_Lshift(m *base.Module, l0 int32, l1 int64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1847(m, l0, l1)
}
func X__PyLong_GCD(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1849(m, l0, l1)
}
func X__PyLong_DivmodNear(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1854(m, l0, l1)
}
func X_PyLong_GetInfo(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1866(m)
}
func X_PyUnstable_Long_IsCompact(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1869(m, l0)
}
func X_PyUnstable_Long_CompactValue(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1870(m, l0)
}
func X_PyLong_FromInt32(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1871(m, l0)
}
func X_PyLong_FromUInt32(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1872(m, l0)
}
func X_PyLong_FromInt64(m *base.Module, l0 int64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1873(m, l0)
}
func X_PyLong_FromUInt64(m *base.Module, l0 int64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1874(m, l0)
}
func X_PyLong_AsInt32(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1875(m, l0, l1)
}
func X_PyLong_AsInt64(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1876(m, l0, l1)
}
func X_PyLong_AsUInt32(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1877(m, l0, l1)
}
func X_PyLong_AsUInt64(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1878(m, l0, l1)
}
func X_PyLong_GetNativeLayout(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1879(m)
}
func X_PyLong_Export(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1880(m, l0, l1)
}
func X_PyLong_FreeExport(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1881(m, l0)
}
func X_PyLongWriter_Create(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1882(m, l0, l1, l2)
}
func X_PyLongWriter_Discard(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1883(m, l0)
}
func X_PyLongWriter_Finish(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1884(m, l0)
}
func X_PyObject_Bytes(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2337(m, l0)
}
func X__PyObject_AssertFailed(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2318(m, l0, l1, l2, l3, l4, l5)
}
func X__PyDictKeys_StringLookup(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1929(m, l0, l1)
}
func X__PyDictKeys_StringLookupAndVersion(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1931(m, l0, l1, l2)
}
func X__PyDictKeys_GetVersionForCurrentState(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1932(m, l0, l1)
}
func X__PyDictKeys_StringLookupSplit(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1933(m, l0, l1)
}
func X__Py_dict_lookup(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1934(m, l0, l1, l2, l3)
}
func X__PyDict_InsertSplitValue(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1941(m, l0, l1, l2, l3)
}
func X__PyDict_SendEvent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1942(m, l0, l1, l2, l3, l4)
}
func X__PyDict_NewPresized(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1943(m, l0)
}
func X_PyDict_GetItem(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1947(m, l0, l1)
}
func X__PyDict_LookupIndexAndValue(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1949(m, l0, l1, l2)
}
func X__PyDict_LookupIndex(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1950(m, l0, l1)
}
func X__PyDict_GetItem_KnownHash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1951(m, l0, l1, l2)
}
func X__PyDict_GetItemRef_KnownHash_LockHeld(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1952(m, l0, l1, l2, l3)
}
func X__PyDict_GetItemRef_KnownHash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1953(m, l0, l1, l2, l3)
}
func X__PyDict_GetItemStringWithError(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1957(m, l0, l1)
}
func X__PyDict_LoadGlobalStackRef(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1958(m, l0, l1, l2, l3)
}
func X_PyEval_GetBuiltins(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4081(m)
}
func X__PyDict_SetItem_Take2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1960(m, l0, l1, l2)
}
func X__PyDict_SetItem_Take2_KnownHash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1963(m, l0, l1, l2, l3)
}
func X__PyDict_SetItem_KnownHash_LockHeld(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1965(m, l0, l1, l2, l3)
}
func X__PyDict_SetItem_KnownHash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1968(m, l0, l1, l2, l3)
}
func X__PyDict_DelItem_KnownHash_LockHeld(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1970(m, l0, l1, l2)
}
func X__PyDict_DelItem_KnownHash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1971(m, l0, l1, l2)
}
func X__PyDict_DelItemIf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1973(m, l0, l1, l2, l3)
}
func X_PyDict_Clear(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1977(m, l0)
}
func X_PyDict_PopString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1980(m, l0, l1, l2)
}
func X__PyDict_Pop(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1981(m, l0, l1, l2)
}
func X__PyType_AllocNoTrack(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2863(m, l0, l1)
}
func X__PyDict_SubscriptKnownHash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1990(m, l0, l1, l2)
}
func X__PyDict_Subscript(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1991(m, l0, l1)
}
func X__PyDict_StoreSubscript(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1992(m, l0, l1, l2)
}
func X_PyDict_MergeFromSeq2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1996(m, l0, l1, l2)
}
func X__PyErr_FormatNote(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4507(m, l0, l1)
}
func X_PyDict_Merge(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2000(m, l0, l1, l2)
}
func X__PyDict_MergeUniq(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2001(m, l0, l1, l2)
}
func X__PyDict_CopyAsDict(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2006(m, l0)
}
func X_PyDict_SetDefaultRef(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2008(m, l0, l1, l2, l3)
}
func X_PyDict_SetDefault(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2009(m, l0, l1, l2)
}
func X__PyDict_SizeOf(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2013(m, l0)
}
func X_PyDict_ContainsString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2017(m, l0, l1)
}
func X_PyDict_GetItemString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2029(m, l0, l1)
}
func X_PyDict_GetItemStringRef(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2030(m, l0, l1, l2)
}
func X_PyDict_DelItemString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2032(m, l0, l1)
}
func X__PyDict_SetItem_LockHeld(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2058(m, l0, l1, l2)
}
func X__PyObject_SetAttributeErrorContext(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2350(m, l0, l1)
}
func X_PyObject_VisitManagedDict(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2065(m, l0, l1, l2)
}
func X_PyObject_ClearManagedDict(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2068(m, l0)
}
func X__PyObjectDict_SetItem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2069(m, l0, l1, l2, l3, l4)
}
func X__PyDict_GetKeysVersionForCurrentState(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2071(m, l0, l1)
}
func X_PyDict_Watch(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2072(m, l0, l1)
}
func X_PyDict_Unwatch(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2073(m, l0, l1)
}
func X_PyDict_AddWatcher(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2074(m, l0)
}
func X_PyDict_ClearWatcher(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2075(m, l0)
}
func X_PyFrozenDict_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2076(m, l0)
}
func X_Py_GetConstantBorrowed(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2415(m, l0)
}
func X_PyArg_ValidateKeywordArguments(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4624(m, l0)
}
func X__PySet_Update(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2696(m, l0, l1)
}
func X_PyODict_New(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2121(m)
}
func X_PyODict_SetItem(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2122(m, l0, l1, l2)
}
func X_PyODict_DelItem(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2126(m, l0, l1)
}
func X__PyErr_ChainExceptions1(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4487(m, l0)
}
func X_PyMemoryView_FromMemory(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2161(m, l0, l1, l2)
}
func X_PyMemoryView_FromBuffer(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2164(m, l0)
}
func X_PyMemoryView_FromObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2166(m, l0)
}
func X_PyMemoryView_GetContiguous(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2168(m, l0, l1, l2)
}
func X_PyUnicode_AsASCIIString(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3412(m, l0)
}
func X_PyCFunction_New(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2235(m, l0, l1)
}
func X_PyCFunction_NewEx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2237(m, l0, l1, l2)
}
func X_PyCFunction_GetFunction(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2243(m, l0)
}
func X_PyCFunction_GetSelf(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2244(m, l0)
}
func X_PyCFunction_GetFlags(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2245(m, l0)
}
func X_PyModule_NewObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2262(m, l0)
}
func X_PyModule_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2265(m, l0)
}
func X_PyModule_Create2(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2266(m, l0, l1)
}
func X_PyModule_AddFunctions(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2270(m, l0, l1)
}
func X_PyModule_SetDocString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2271(m, l0, l1)
}
func X_PyModule_FromDefAndSpec2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2272(m, l0, l1, l2)
}
func X__PySlotIterator_Init(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5512(m, l0, l1, l2)
}
func X__PySlotIterator_InitLegacy(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5513(m, l0, l1, l2)
}
func X__PySlotIterator_Next(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5516(m, l0)
}
func X_PyABIInfo_Check(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5141(m, l0, l1)
}
func X__PySlotIterator_SawSlot(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5515(m, l0, l1)
}
func X__PyErr_FormatFromCause(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4491(m, l0, l1, l2)
}
func X_PyModule_FromSlotsAndSpec(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2274(m, l0, l1)
}
func X_PyModule_Exec(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2275(m, l0)
}
func X_PyModule_ExecDef(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2276(m, l0, l1)
}
func X_PyObject_SetAttrString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2354(m, l0, l1, l2)
}
func X_PyModule_GetStateSize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2278(m, l0, l1)
}
func X_PyModule_GetToken_DuringGC(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2279(m, l0, l1)
}
func X_PyModule_GetToken(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2280(m, l0, l1)
}
func X_PyModule_GetName(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2281(m, l0)
}
func X_PyModule_GetFilenameObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2282(m, l0)
}
func X_PyModule_GetFilename(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2283(m, l0)
}
func X_PyModule_GetDef(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2285(m, l0)
}
func X_PyModule_GetState_DuringGC(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2286(m, l0)
}
func X_PyModule_GetState(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2287(m, l0)
}
func X_PyUnicode_AsWideCharString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3334(m, l0, l1)
}
func X_PySys_GetOptionalAttrString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5573(m, l0, l1)
}
func X_PySys_FormatStderr(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5621(m, l0, l1)
}
func X_PyUnicode_Join(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3436(m, l0, l1)
}
func X__PyNamespace_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2315(m, l0)
}
func X__PyArg_NoPositional(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4630(m, l0, l1)
}
func X__PyUnicode_CheckConsistency(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3294(m, l0, l1)
}
func X__PyObject_IsFreed(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2319(m, l0)
}
func X_PyObject_Dump(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2320(m, l0)
}
func X_Py_IncRef(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2321(m, l0)
}
func X_Py_DecRef(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2322(m, l0)
}
func X__Py_IncRef(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2324(m, l0)
}
func X__Py_DecRef(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2325(m, l0)
}
func X_PyObject_Init(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2326(m, l0, l1)
}
func X_PyObject_InitVar(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2327(m, l0, l1, l2)
}
func X_PyObject_CallFinalizer(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2330(m, l0)
}
func X_PyObject_Print(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2332(m, l0, l1, l2)
}
func X__Py_BreakPoint(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2335(m)
}
func X_PyGILState_Ensure(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5348(m)
}
func X_PyGILState_Release(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5351(m, l0)
}
func X_PyUnicode_DecodeASCII(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3342(m, l0, l1, l2)
}
func X_PyObject_HasAttrStringWithError(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2351(m, l0, l1)
}
func X_PyObject_GetOptionalAttrString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2352(m, l0, l1, l2)
}
func X_PyObject_HasAttrString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2353(m, l0, l1)
}
func X_PyObject_DelAttrString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2356(m, l0, l1)
}
func X__PyUnicode_FromId(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3311(m, l0)
}
func X__PyObject_GetAttrStackRef(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2359(m, l0, l1)
}
func X_PyObject_HasAttr(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2361(m, l0, l1)
}
func X_PyObject_DelAttr(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2362(m, l0, l1)
}
func X__PyObject_GetDictPtr(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2364(m, l0)
}
func X__PyObject_GetMethod(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2367(m, l0, l1, l2)
}
func X__PyObject_GenericSetAttrWithDict(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2369(m, l0, l1, l2, l3)
}
func X_PyObject_Not(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2372(m, l0)
}
func X_PyObject_IS_GC(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4585(m, l0)
}
func X__Py_SetImmortalUntracked(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2388(m, l0)
}
func X_PyUnstable_Object_EnableDeferredRefcount(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2391(m, l0)
}
func X_PyUnstable_Object_IsUniqueReferencedTemporary(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2392(m, l0)
}
func X_PyUnstable_TryIncRef(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2393(m, l0)
}
func X_PyUnstable_EnableTryIncRef(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2394(m, l0)
}
func X_PyUnstable_SetImmortal(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2395(m, l0)
}
func X__Py_ResurrectReference(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2396(m, l0)
}
func X__Py_ForgetReference(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2397(m, l0)
}
func X_PyThreadState_GetDict(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5319(m)
}
func X__PyTrash_thread_deposit_object(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2401(m, l0, l1)
}
func X__PyTrash_thread_destroy_chain(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2402(m, l0)
}
func X_PyObject_GET_WEAKREFS_LISTPTR(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2403(m, l0)
}
func X__PyStaticType_GetState(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2834(m, l0, l1)
}
func X_Py_NewRef(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2404(m, l0)
}
func X_Py_XNewRef(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2405(m, l0)
}
func X_Py_Is(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2406(m, l0, l1)
}
func X_Py_IsNone(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2407(m, l0)
}
func X_Py_IsTrue(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2408(m, l0)
}
func X_Py_IsFalse(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2409(m, l0)
}
func X__Py_SetRefcnt(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2410(m, l0, l1)
}
func X_PyRefTracer_SetTracer(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2411(m, l0, l1)
}
func X_PyRefTracer_GetTracer(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2412(m, l0)
}
func X_PyUnstable_IsImmortal(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2416(m, l0)
}
func X_PyUnstable_Object_IsUniquelyReferenced(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2417(m, l0)
}
func X__PyObject_VisitType(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2418(m, l0, l1, l2)
}
func X_Py_TYPE(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2419(m, l0)
}
func X_Py_REFCNT(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2420(m, l0)
}
func X_Py_SIZE(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2421(m, l0)
}
func X_Py_IS_TYPE(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2422(m, l0, l1)
}
func X_Py_SET_SIZE(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2423(m, l0, l1)
}
func X_abort(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn9233(m)
}
func X_getenv(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9306(m, l0)
}
func X_clock_gettime(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9177(m, l0, l1)
}
func X_calloc(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9582(m, l0, l1)
}
func X_realloc(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9583(m, l0, l1)
}
func X__PyMem_GetCurrentAllocatorName(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2567(m)
}
func X_PyMem_SetupDebugHooks(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2568(m)
}
func X_PyMem_GetAllocator(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2569(m, l0, l1)
}
func X_PyMem_SetAllocator(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2570(m, l0, l1)
}
func X_PyObject_GetArenaAllocator(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2571(m, l0)
}
func X_PyObject_SetArenaAllocator(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2572(m, l0)
}
func X_PyMem_RawCalloc(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2576(m, l0, l1)
}
func X__PyMem_Strdup(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2585(m, l0)
}
func X__PyMutex_LockTimed(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5057(m, l0, l1, l2)
}
func X_PyPickleBuffer_FromObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2606(m, l0)
}
func X_PyPickleBuffer_GetBuffer(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2607(m, l0)
}
func X_PyPickleBuffer_Release(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2608(m, l0)
}
func X__PySlice_GetLongIndices(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2752(m, l0, l1, l2, l3, l4)
}
func X_PySentinel_New(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2647(m, l0, l1, l2)
}
func X__PySet_AddTakeRef(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2656(m, l0, l1)
}
func X__PySet_Contains(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2662(m, l0, l1)
}
func X_PySet_Size(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2683(m, l0)
}
func X_PyObject_GC_IsTracked(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4594(m, l0)
}
func X_PySet_Pop(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2694(m, l0)
}
func X__PyBuildSlice_ConsumeRefs(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2746(m, l0, l1)
}
func X_PySlice_GetIndices(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2748(m, l0, l1, l2, l3, l4)
}
func X_PySlice_GetIndicesEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2751(m, l0, l1, l2, l3, l4, l5)
}
func X_PyStructSequence_GetItem(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2764(m, l0, l1)
}
func X_PyStructSequence_InitType2(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2771(m, l0, l1)
}
func X_PyStructSequence_InitType(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2772(m, l0, l1)
}
func X__PyStructSequence_NewType(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2774(m, l0, l1)
}
func X_PyType_FromSpecWithBases(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2893(m, l0, l1)
}
func X_PyUnicodeWriter_WriteUTF8(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3261(m, l0, l1, l2)
}
func X_PyStructSequence_NewType(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2775(m, l0)
}
func X_PyUnicode_Concat(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3450(m, l0, l1)
}
func X__PyTemplate_Build(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2789(m, l0, l1)
}
func X_PyTuple_SetItem(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2795(m, l0, l1, l2)
}
func X__PyStolenTuple_Free(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2801(m, l0)
}
func X__PyTuple_FromStackRefStealOnSuccess(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2803(m, l0, l1)
}
func X__PyTuple_BinarySlice(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2805(m, l0, l1, l2)
}
func X__PyEval_UnpackIndices(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4097(m, l0, l1, l2, l3, l4)
}
func X__PyTuple_Concat(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2807(m, l0, l1)
}
func X__PyObject_GC_Resize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4592(m, l0, l1)
}
func X__PyStaticType_GetBuiltins(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2835(m)
}
func X_PyType_GetDict(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2837(m, l0)
}
func X__PyType_LookupSubclasses(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2838(m, l0)
}
func X__PyType_InitSubclasses(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2839(m, l0)
}
func X_strrchr(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9547(m, l0, l1)
}
func X_PyType_ClearCache(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2846(m)
}
func X_PyType_AddWatcher(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2848(m, l0)
}
func X_PyType_ClearWatcher(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2849(m, l0)
}
func X_PyType_Watch(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2850(m, l0, l1)
}
func X_PyType_Unwatch(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2852(m, l0, l1)
}
func X_PyType_Modified(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2853(m, l0)
}
func X__PyType_SetVersion(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn2855(m, l0, l1)
}
func X_PyUnstable_Type_AssignVersionTag(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2856(m, l0)
}
func X_PyType_GetFullyQualifiedName(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2861(m, l0)
}
func X__PyType_NewManagedObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2862(m, l0)
}
func X__PyObject_LookupSpecialMethod(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2870(m, l0, l1)
}
func X__PyObject_MaybeCallSpecialNoArgs(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2872(m, l0, l1)
}
func X__PyObject_MaybeCallSpecialOneArg(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2875(m, l0, l1, l2)
}
func X_PyType_GetFlags(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2878(m, l0)
}
func X_PyType_SUPPORTS_WEAKREFS(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2879(m, l0)
}
func X_PyType_FromSlots(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2881(m, l0)
}
func X__PySlotIterator_Rewind(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5514(m, l0, l1)
}
func X_PyType_FromMetaclass(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2891(m, l0, l1, l2, l3)
}
func X_PyType_FromModuleAndSpec(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2892(m, l0, l1, l2)
}
func X_PyType_FromSpec(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2894(m, l0)
}
func X_PyType_GetModuleName(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2898(m, l0)
}
func X_PyType_GetSlot(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2899(m, l0, l1)
}
func X_PyType_GetModule_DuringGC(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2901(m, l0)
}
func X_PyType_GetModule(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2902(m, l0)
}
func X_PyType_GetModuleState_DuringGC(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2903(m, l0)
}
func X_PyType_GetModuleState(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2904(m, l0)
}
func X_PyType_GetModuleByToken_DuringGC(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2905(m, l0, l1)
}
func X_PyType_GetModuleByToken(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2906(m, l0, l1)
}
func X_PyType_GetModuleByDef(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2907(m, l0, l1)
}
func X_PyType_GetBaseByToken_DuringGC(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2908(m, l0, l1, l2)
}
func X_PyType_GetBaseByToken(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2910(m, l0, l1, l2)
}
func X_PyObject_GetTypeData_DuringGC(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2911(m, l0, l1)
}
func X_PyObject_GetTypeData(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2912(m, l0, l1)
}
func X_PyType_GetTypeDataSize(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2913(m, l0)
}
func X_PyObject_GetItemData_DuringGC(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2914(m, l0)
}
func X_PyObject_GetItemData(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2915(m, l0)
}
func X__PyType_LookupRefAndVersion(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2916(m, l0, l1, l2)
}
func X__PyType_Lookup(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2918(m, l0, l1)
}
func X__PyType_CacheInitForSpecialization(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2919(m, l0, l1, l2)
}
func X_PyUnicode_IsIdentifier(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3454(m, l0)
}
func X__PyStaticType_InitForExtension(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2966(m, l0, l1)
}
func X__PyType_GetSlotWrapperNames(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2976(m)
}
func X_PyType_Freeze(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2977(m, l0)
}
func X__PySuper_Lookup(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn2980(m, l0, l1, l2, l3)
}
func X_PyWeakref_NewRef(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3643(m, l0, l1)
}
func X_PyInterpreterState_Get(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5303(m)
}
func X_PyImport_GetModule(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4741(m, l0)
}
func X_PyImport_Import(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4799(m, l0)
}
func X_PyUnicode_Resize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3303(m, l0, l1)
}
func X_PyUnicode_Format(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3226(m, l0, l1)
}
func X__PyUnicodeWriter_WriteSubstring(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3258(m, l0, l1, l2, l3)
}
func X_PyUnicode_FromOrdinal(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3335(m, l0)
}
func X__PyUnicodeWriter_WriteASCIIString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3257(m, l0, l1, l2)
}
func X_PyUnicode_FromKindAndData(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3316(m, l0, l1, l2)
}
func X__PyUnicode_ToDecimalDigit(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3273(m, l0)
}
func X__PyUnicodeWriter_PrepareKindInternal(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3251(m, l0, l1)
}
func X__PyUnicodeWriter_WriteChar(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3252(m, l0, l1)
}
func X_PyUnicodeWriter_DecodeUTF8Stateful(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3262(m, l0, l1, l2, l3, l4)
}
func X__PyUnicodeWriter_WriteLatin1String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3263(m, l0, l1, l2)
}
func X__PyUnicode_ToNumeric(m *base.Module, l0 int32) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3266(m, l0)
}
func X__PyUnicode_IsLinebreak(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3268(m, l0)
}
func X__PyUnicode_ToTitlecase(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3269(m, l0)
}
func X__PyUnicode_IsTitlecase(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3270(m, l0)
}
func X__PyUnicode_IsXidStart(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3271(m, l0)
}
func X__PyUnicode_IsXidContinue(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3272(m, l0)
}
func X__PyUnicode_IsDecimalDigit(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3274(m, l0)
}
func X__PyUnicode_ToDigit(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3275(m, l0)
}
func X__PyUnicode_IsDigit(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3276(m, l0)
}
func X__PyUnicode_IsNumeric(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3277(m, l0)
}
func X__PyUnicode_IsLowercase(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3279(m, l0)
}
func X__PyUnicode_IsUppercase(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3280(m, l0)
}
func X__PyUnicode_ToUppercase(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3281(m, l0)
}
func X__PyUnicode_ToLowercase(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3282(m, l0)
}
func X__PyUnicode_IsAlpha(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3289(m, l0)
}
func X__Py_hashtable_len(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4720(m, l0)
}
func X__Py_GetErrorHandler(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3293(m, l0)
}
func X_PyUnicode_CopyCharacters(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3300(m, l0, l1, l2, l3, l4)
}
func X_PyUnicode_FromWideChar(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3305(m, l0, l1)
}
func X_PyUnicodeWriter_WriteWideChar(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3306(m, l0, l1, l2)
}
func X_PyUnicodeWriter_WriteUCS4(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3315(m, l0, l1, l2)
}
func X_PyUnicode_AsUCS4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3321(m, l0, l1, l2, l3)
}
func X_PyUnicode_AsUCS4Copy(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3323(m, l0)
}
func X_PyUnicode_Fill(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3329(m, l0, l1, l2, l3)
}
func X_PyUnicode_AsWideChar(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3333(m, l0, l1, l2)
}
func X_PyUnicode_FromObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3336(m, l0)
}
func X_PyCodec_LookupError(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4125(m, l0)
}
func X_PyUnicode_DecodeUTF16Stateful(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3340(m, l0, l1, l2, l3, l4)
}
func X_PyUnicode_DecodeUTF32Stateful(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3341(m, l0, l1, l2, l3, l4)
}
func X_PyUnicode_DecodeUTF16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3344(m, l0, l1, l2, l3)
}
func X_PyUnicode_DecodeUTF32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3345(m, l0, l1, l2, l3)
}
func X_PyUnicode_AsDecodedObject(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3349(m, l0, l1, l2)
}
func X_PyCodec_Decode(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4118(m, l0, l1, l2)
}
func X_PyUnicode_AsDecodedUnicode(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3351(m, l0, l1, l2)
}
func X_PyUnicode_AsEncodedObject(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3352(m, l0, l1, l2)
}
func X_PyCodec_Encode(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4116(m, l0, l1, l2)
}
func X_PyUnicode_EncodeLocale(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3353(m, l0, l1)
}
func X__Py_EncodeLocaleEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5826(m, l0, l1, l2, l3, l4, l5)
}
func X_PyCodec_StrictErrors(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4126(m, l0)
}
func X_PyUnicode_EncodeFSDefault(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3355(m, l0)
}
func X__PyUnicode_EncodeUTF16(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3361(m, l0, l1, l2)
}
func X__PyUnicode_EncodeUTF32(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3362(m, l0, l1, l2)
}
func X_PyUnicode_AsEncodedUnicode(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3369(m, l0, l1, l2)
}
func X_PyUnicode_DecodeLocaleAndSize(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3370(m, l0, l1, l2)
}
func X__Py_DecodeLocaleEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5822(m, l0, l1, l2, l3, l4, l5)
}
func X_PyUnicode_DecodeLocale(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3372(m, l0, l1)
}
func X_PyUnicode_DecodeFSDefaultAndSize(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3374(m, l0, l1)
}
func X_PyUnicode_FSConverter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3376(m, l0, l1)
}
func X_PyOS_FSPath(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7427(m, l0)
}
func X_PyUnicode_FSDecoder(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3377(m, l0, l1)
}
func X__PyUnicode_AsUTF8NoNUL(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3382(m, l0)
}
func X_PyUnicode_GetSize(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3383(m, l0)
}
func X_PyUnicode_GetLength(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3384(m, l0)
}
func X_PyUnicode_WriteChar(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3386(m, l0, l1, l2)
}
func X_PyUnicode_DecodeUTF7(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3387(m, l0, l1, l2)
}
func X_PyUnicode_DecodeUTF7Stateful(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3388(m, l0, l1, l2, l3)
}
func X_PyUnicode_AsUTF32String(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3399(m, l0)
}
func X_PyUnicode_AsUTF16String(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3400(m, l0)
}
func X_PyUnicode_DecodeUnicodeEscape(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3404(m, l0, l1, l2)
}
func X_PyUnicode_AsUnicodeEscapeString(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3405(m, l0)
}
func X_PyUnicode_DecodeRawUnicodeEscape(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3407(m, l0, l1, l2)
}
func X_PyUnicode_AsRawUnicodeEscapeString(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3408(m, l0)
}
func X_PyUnicode_AsLatin1String(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3411(m, l0)
}
func X_PyUnicode_DecodeCharmap(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3413(m, l0, l1, l2, l3)
}
func X_PyUnicode_BuildEncodingMap(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3414(m, l0)
}
func X_PyUnicode_AsCharmapString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3419(m, l0, l1)
}
func X_PyUnicode_Translate(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3420(m, l0, l1, l2)
}
func X_PyUnicode_Count(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3424(m, l0, l1, l2, l3)
}
func X_PyUnicode_Find(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3430(m, l0, l1, l2, l3, l4)
}
func X__PyUnicode_JoinArray(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3437(m, l0, l1, l2)
}
func X_PyUnicode_Splitlines(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3439(m, l0, l1)
}
func X_PyUnicode_Equal(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3441(m, l0, l1)
}
func X_PyUnicode_EqualToUTF8(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3445(m, l0, l1)
}
func X_PyUnicode_EqualToUTF8AndSize(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3446(m, l0, l1, l2)
}
func X_PyUnicode_RichCompare(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3448(m, l0, l1, l2)
}
func X_PyUnicode_Contains(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3449(m, l0, l1)
}
func X_PyUnicode_Append(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3451(m, l0, l1)
}
func X_PyUnicode_AppendAndDel(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3452(m, l0, l1)
}
func X__PyUnicode_BinarySlice(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3458(m, l0, l1, l2)
}
func X_PyUnicode_Replace(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3459(m, l0, l1, l2, l3)
}
func X_PyUnicode_Split(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3464(m, l0, l1, l2)
}
func X_PyUnicode_Partition(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3466(m, l0, l1)
}
func X_PyUnicode_RPartition(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3467(m, l0, l1)
}
func X_PyUnicode_RSplit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3468(m, l0, l1, l2)
}
func X__PyUnicode_ExactDealloc(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3471(m, l0)
}
func X__Py_hashtable_new_full(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4726(m, l0, l1, l2, l3, l4)
}
func X__Py_hashtable_get(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4724(m, l0, l1)
}
func X__Py_hashtable_set(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4723(m, l0, l1, l2)
}
func X__PyUnicode_InternInPlace(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3487(m, l0, l1)
}
func X_PyUnicode_InternInPlace(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3488(m, l0)
}
func X_PyUnicode_InternImmortal(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3489(m, l0)
}
func X__Py_hashtable_destroy(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4730(m, l0)
}
func X_PyInit__string(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3500(m)
}
func X_PyUnicode_KIND(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3501(m, l0)
}
func X_PyUnicode_DATA(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3502(m, l0)
}
func X__PyWeakref_ClearRef(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3624(m, l0)
}
func X_PyWeakref_NewProxy(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3645(m, l0, l1)
}
func X_PyWeakref_IsDead(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3646(m, l0)
}
func X_PyWeakref_GetRef(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3647(m, l0, l1)
}
func X_PyWeakref_GetObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3648(m, l0)
}
func X_PyUnstable_Object_ClearWeakRefsNoCallbacks(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn3651(m, l0)
}
func X__PyWeakref_IsDead(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3653(m, l0)
}
func X_PyInit__contextvars(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3695(m)
}
func X_PyContext_CopyCurrent(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4289(m)
}
func X_PyModule_AddType(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5140(m, l0, l1)
}
func X_PyContextVar_New(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4296(m, l0, l1)
}
func X_PyErr_ResourceWarning(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3701(m, l0, l1, l2, l3)
}
func X__PyRecursiveMutex_Lock(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5068(m, l0)
}
func X_PyContextVar_Get(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4298(m, l0, l1, l2)
}
func X_PyErr_WarnExplicit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3710(m, l0, l1, l2, l3, l4, l5)
}
func X_PyErr_WarnExplicitFormat(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3711(m, l0, l1, l2, l3, l4, l5, l6)
}
func X__Py_IsInterpreterFinalizing(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5246(m, l0)
}
func X__PyWarnings_Init(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3716(m)
}
func X_PyThreadState_GetFrame(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5321(m, l0)
}
func X_PySys_GetOptionalAttr(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5572(m, l0, l1)
}
func X__Py_DisplaySourceLine(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5733(m, l0, l1, l2, l3, l4, l5)
}
func X_PyModule_AddObjectRef(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5134(m, l0, l1, l2)
}
func X_PyInit__ast(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3819(m)
}
func X__PyOnceFlag_CallOnceSlow(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5066(m, l0, l1, l2)
}
func X_PyModule_AddIntConstant(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5138(m, l0, l1, l2)
}
func X_PyInit__tokenize(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3880(m)
}
func X_PyErr_SyntaxLocationObject(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4519(m, l0, l1, l2)
}
func X_PyImport_ImportModuleLevelObject(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4802(m, l0, l1, l2, l3, l4)
}
func X_PySys_GetAttrString(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5571(m, l0)
}
func X_PyEval_MergeCompilerFlags(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4092(m, l0)
}
func X__PyArena_New(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5195(m)
}
func X__PyArena_Free(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5196(m, l0)
}
func X__PyAST_Compile(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4276(m, l0, l1, l2, l3, l4, l5)
}
func X_PyEval_EvalCode(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4013(m, l0, l1, l2)
}
func X_PyRun_StringFlags(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5401(m, l0, l1, l2, l3, l4)
}
func X_PyEval_EvalCodeEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4063(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9, l10)
}
func X_PySys_GetAttr(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5570(m, l0)
}
func X__PyArg_ParseStackAndKeywords(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4621(m, l0, l1, l2, l3, l4)
}
func X_Py_GetRecursionLimit(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4004(m)
}
func X_Py_SetRecursionLimit(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4005(m, l0)
}
func X__Py_InitializeRecursionLimits(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4007(m, l0)
}
func X_PyUnstable_ThreadState_SetStackProtection(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4008(m, l0, l1, l2)
}
func X_PyUnstable_ThreadState_ResetStackProtection(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4009(m, l0)
}
func X__PyEval_MatchKeys(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4011(m, l0, l1, l2)
}
func X__PyEval_MatchClass(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4012(m, l0, l1, l2, l3, l4)
}
func X__PyEvalFramePushAndInit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4014(m, l0, l1, l2, l3, l4, l5, l6)
}
func X_PyEval_EvalFrame(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4017(m, l0)
}
func X_PyEval_EvalFrameEx(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4018(m, l0, l1)
}
func X__Py_VectorCall_StackRefSteal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4019(m, l0, l1, l2, l3)
}
func X__PyObjectArray_FromStackRefArray(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4020(m, l0, l1, l2)
}
func X__PyObjectArray_Free(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4021(m, l0, l1)
}
func X__Py_VectorCallInstrumentation_StackRefSteal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4022(m, l0, l1, l2, l3, l4, l5, l6, l7)
}
func X__Py_call_instrumentation_exc2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4946(m, l0, l1, l2, l3, l4, l5)
}
func X__Py_call_instrumentation_2args(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4944(m, l0, l1, l2, l3, l4, l5)
}
func X__Py_BuiltinCallFast_StackRef(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4023(m, l0, l1, l2)
}
func X__Py_BuiltinCallFastWithKeywords_StackRef(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4024(m, l0, l1, l2)
}
func X__PyCallMethodDescriptorFast_StackRef(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4025(m, l0, l1, l2, l3, l4)
}
func X__PyCallMethodDescriptorFastWithKeywords_StackRef(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4026(m, l0, l1, l2, l3, l4)
}
func X__Py_CallBuiltinClass_StackRef(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4027(m, l0, l1, l2)
}
func X__Py_BuildString_StackRefSteal(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4028(m, l0, l1)
}
func X__Py_BuildMap_StackRefSteal(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4029(m, l0, l1)
}
func X__Py_LoadAttr_StackRefSteal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4030(m, l0, l1, l2, l3)
}
func X__Py_CheckRecursiveCallPy(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4031(m, l0)
}
func X__PyEval_GetIter(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4032(m, l0, l1, l2)
}
func X__Py_ReachedRecursionLimit(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4033(m, l0)
}
func X__PyEval_FrameClearAndPop(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4034(m, l0, l1)
}
func X__Py_Instrument(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4950(m, l0, l1)
}
func X__Py_call_instrumentation_arg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4943(m, l0, l1, l2, l3, l4)
}
func X_PyTraceBack_Here(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5731(m, l0)
}
func X__Py_Specialize_BinaryOp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5479(m, l0, l1, l2, l3, l4)
}
func X__Py_HandlePending(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4668(m, l0)
}
func X__PyEvalFramePushAndInit_Ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4039(m, l0, l1, l2, l3, l4, l5, l6)
}
func X__Py_Specialize_CallFunctionEx(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5484(m, l0, l1)
}
func X__Py_Specialize_CallKw(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5478(m, l0, l1, l2)
}
func X__Py_Specialize_Call(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5476(m, l0, l1, l2, l3)
}
func X__PyEval_CheckExceptStarTypeValid(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4041(m, l0, l1)
}
func X__PyEval_ExceptionGroupMatch(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4042(m, l0, l1, l2, l3, l4)
}
func X_PyErr_SetHandledException(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4482(m, l0)
}
func X__Py_Specialize_CompareOp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5480(m, l0, l1, l2, l3)
}
func X__Py_Specialize_ContainsOp(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5487(m, l0, l1)
}
func X__PyEval_FormatExcCheckArg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4043(m, l0, l1, l2, l3)
}
func X__PyEval_FormatKwargsError(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4044(m, l0, l1, l2, l3)
}
func X__Py_Specialize_ForIter(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5482(m, l0, l1, l2, l3)
}
func X__PyForIter_VirtualIteratorNext(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4045(m, l0, l1, l2, l3)
}
func X__PyEval_GetANext(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4046(m, l0)
}
func X__PyEval_GetAwaitable(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4047(m, l0, l1)
}
func X__Py_Specialize_GetIter(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5488(m, l0, l1)
}
func X__PyEval_LazyImportName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4049(m, l0, l1, l2, l3, l4, l5, l6, l7)
}
func X__PyEval_ImportName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4050(m, l0, l1, l2, l3, l4, l5, l6)
}
func X__Py_call_instrumentation_jump(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4945(m, l0, l1, l2, l3, l4, l5)
}
func X__Py_call_instrumentation_instruction(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4949(m, l0, l1, l2)
}
func X__Py_call_instrumentation_line(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4948(m, l0, l1, l2, l3)
}
func X__Py_call_instrumentation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4940(m, l0, l1, l2, l3)
}
func X__Py_Specialize_LoadAttr(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5470(m, l0, l1, l2)
}
func X__PyEval_FormatExcUnbound(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4052(m, l0, l1, l2)
}
func X__PyEval_LoadGlobalStackRef(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4053(m, l0, l1, l2, l3)
}
func X__Py_Specialize_LoadGlobal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5474(m, l0, l1, l2, l3)
}
func X__PyEval_LoadName(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4054(m, l0, l1, l2)
}
func X__PyEval_SpecialMethodCanSuggest(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4055(m, l0, l1)
}
func X__Py_Specialize_LoadSuperAttr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5469(m, l0, l1, l2, l3)
}
func X__Py_Specialize_Resume(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5489(m, l0, l1, l2)
}
func X__PyThreadState_PopFrame(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5359(m, l0, l1)
}
func X__Py_Specialize_Send(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5483(m, l0, l1)
}
func X__Py_Specialize_StoreAttr(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5473(m, l0, l1, l2)
}
func X__Py_Specialize_StoreSubscr(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5475(m, l0, l1, l2)
}
func X__Py_Specialize_ToBool(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5485(m, l0, l1)
}
func X__PyEval_UnpackIterableStackRef(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4058(m, l0, l1, l2, l3, l4)
}
func X__Py_Specialize_UnpackSequence(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5481(m, l0, l1, l2)
}
func X__PyThreadState_PushFrame(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5358(m, l0, l1)
}
func X__Py_CalculateSuggestions(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5863(m, l0, l1)
}
func X__Py_Check_ArgsIterable(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4060(m, l0, l1, l2)
}
func X__PyTraceBack_FromFrame(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5730(m, l0, l1)
}
func X__PyEval_CheckExceptTypeValid(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4061(m, l0, l1)
}
func X_PyImport_GetLazyImportsMode(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4826(m)
}
func X__PyErr_GetTopmostException(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4457(m, l0)
}
func X__PyErr_SetObject(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4458(m, l0, l1, l2)
}
func X__PyEval_MonitorRaise(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4062(m, l0, l1, l2)
}
func X_PyThreadState_EnterTracing(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4065(m, l0)
}
func X_PyThreadState_LeaveTracing(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4066(m, l0)
}
func X_PyEval_SetProfile(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4068(m, l0, l1)
}
func X__PyEval_SetProfile(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5035(m, l0, l1, l2)
}
func X_PyEval_SetProfileAllThreads(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4069(m, l0, l1)
}
func X_PyEval_SetTrace(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4070(m, l0, l1)
}
func X_PyEval_SetTraceAllThreads(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4071(m, l0, l1)
}
func X_PyEval_GetFrame(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4079(m)
}
func X_PyEval_GetLocals(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4083(m)
}
func X__PyInterpreterState_IsRunningMain(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5285(m, l0)
}
func X_PyImport_ImportModuleLevel(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4811(m, l0, l1, l2, l3, l4)
}
func X_PyEval_GetFrameLocals(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4089(m)
}
func X_PyEval_GetFrameGlobals(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4090(m)
}
func X_PyEval_GetFrameBuiltins(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4091(m)
}
func X_PyEval_GetFuncName(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4093(m, l0)
}
func X_PyEval_GetFuncDesc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4094(m, l0)
}
func X__PyEval_FormatAwaitableError(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4099(m, l0, l1, l2)
}
func X_PyUnstable_Eval_RequestCodeExtraIndex(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4100(m, l0)
}
func X_PyCodec_Register(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4103(m, l0)
}
func X_PyCodec_Unregister(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4104(m, l0)
}
func X_PyCodec_KnownEncoding(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4106(m, l0)
}
func X_PyCodec_Encoder(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4110(m, l0)
}
func X_PyCodec_Decoder(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4111(m, l0)
}
func X_PyCodec_IncrementalEncoder(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4112(m, l0, l1)
}
func X_PyCodec_IncrementalDecoder(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4113(m, l0, l1)
}
func X_PyCodec_StreamReader(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4114(m, l0, l1, l2)
}
func X_PyCodec_StreamWriter(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4115(m, l0, l1, l2)
}
func X_PyCodec_RegisterError(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4123(m, l0, l1)
}
func X_PyCodec_IgnoreErrors(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4127(m, l0)
}
func X_PyCodec_ReplaceErrors(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4128(m, l0)
}
func X_PyCodec_XMLCharRefReplaceErrors(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4129(m, l0)
}
func X_PyCodec_BackslashReplaceErrors(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4130(m, l0)
}
func X_PyCodec_NameReplaceErrors(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4132(m, l0)
}
func X_PyStatus_NoMemory(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4863(m, l0)
}
func X_PyStatus_Error(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4862(m, l0, l1)
}
func X_PyStatus_Ok(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4861(m, l0)
}
func X__PyCompile_CleanDoc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4281(m, l0)
}
func X__PyInstructionSequence_New(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5010(m)
}
func X__PyCompile_CodeGen(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4282(m, l0, l1, l2, l3, l4)
}
func X__PyCompile_Assemble(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4283(m, l0, l1, l2)
}
func X_PyCode_Optimize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4284(m, l0, l1, l2, l3)
}
func X__PyContext_NewHamtForTests(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4285(m)
}
func X_PyContext_New(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4286(m)
}
func X_PyContext_Copy(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4288(m, l0)
}
func X_PyContext_AddWatcher(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4290(m, l0)
}
func X_PyContext_ClearWatcher(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4291(m, l0)
}
func X__PyContext_Enter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4292(m, l0, l1)
}
func X_PyContext_Enter(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4293(m, l0)
}
func X__PyContext_Exit(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4294(m, l0, l1)
}
func X_PyContext_Exit(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4295(m, l0)
}
func X_PyContextVar_Set(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4299(m, l0, l1)
}
func X_PyContextVar_Reset(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4301(m, l0, l1)
}
func X__PyCriticalSection_BeginSlow(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4339(m, l0, l1, l2)
}
func X__PyCriticalSection2_BeginSlow(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4340(m, l0, l1, l2, l3, l4)
}
func X__PyCriticalSection_SuspendAll(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4341(m, l0)
}
func X__PyCriticalSection_Resume(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4342(m, l0)
}
func X_PyCriticalSection_Begin(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4343(m, l0, l1)
}
func X_PyCriticalSection_BeginMutex(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4344(m, l0, l1)
}
func X_PyCriticalSection_End(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4345(m, l0)
}
func X_PyCriticalSection2_Begin(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4346(m, l0, l1, l2)
}
func X_PyCriticalSection2_BeginMutex(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4347(m, l0, l1, l2)
}
func X_PyCriticalSection2_End(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4348(m, l0)
}
func X__PyEval_AddPendingCall(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4660(m, l0, l1, l2, l3)
}
func X__PyXIData_GetNotShareableErrorType(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4351(m, l0)
}
func X__PyXIData_SetNotShareableError(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4352(m, l0, l1)
}
func X__PyXIData_FormatNotShareableError(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4353(m, l0, l1, l2)
}
func X__PyXI_UnwrapNotShareableError(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4354(m, l0, l1)
}
func X__PyXI_InitFailure(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4355(m, l0, l1, l2)
}
func X__PyXIData_Lookup(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4356(m, l0, l1, l2)
}
func X__PyXIData_RegisterClass(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4358(m, l0, l1, l2)
}
func X__PyXIData_UnregisterClass(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4359(m, l0, l1)
}
func X__PyBytes_GetData(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4360(m, l0, l1)
}
func X__PyBytes_FromData(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4361(m, l0)
}
func X__PyBytes_FromXIData(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4362(m, l0)
}
func X__PyBytes_GetXIData(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4363(m, l0, l1, l2)
}
func X_PyInterpreterState_GetID(m *base.Module, l0 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5294(m, l0)
}
func X__PyBytes_GetXIDataWrapped(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4365(m, l0, l1, l2, l3, l4)
}
func X__PyCode_FromXIData(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4366(m, l0)
}
func X__PyMarshal_ReadObjectFromXIData(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4367(m, l0)
}
func X_PyMarshal_ReadObjectFromString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5098(m, l0, l1)
}
func X__PyCode_GetXIData(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4369(m, l0, l1, l2)
}
func X__PyMarshal_GetXIData(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4370(m, l0, l1, l2)
}
func X_PyMarshal_WriteObjectToString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5101(m, l0, l1)
}
func X__PyFunction_FromXIData(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4371(m, l0)
}
func X__PyFunction_GetXIData(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4372(m, l0, l1, l2)
}
func X__PyXIData_New(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4374(m)
}
func X__PyXIData_Free(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4375(m, l0)
}
func X__PyXIData_Clear(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4376(m, l0, l1)
}
func X__PyXIData_Init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4377(m, l0, l1, l2, l3, l4)
}
func X__PyXIData_InitWithSize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4378(m, l0, l1, l2, l3, l4)
}
func X__PyObject_CheckXIData(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4379(m, l0, l1)
}
func X__PyObject_GetXIDataNoFallback(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4381(m, l0, l1, l2)
}
func X__PyObject_GetXIData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4384(m, l0, l1, l2, l3)
}
func X__PyPickle_GetXIData(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4385(m, l0, l1, l2)
}
func X__PyPickle_LoadFromXIData(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4386(m, l0)
}
func X_PyInterpreterState_GetDict(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5292(m, l0)
}
func X__PyImport_SetModule(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4736(m, l0, l1)
}
func X__PyCode_GetScriptXIData(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4390(m, l0, l1, l2)
}
func X_Py_CompileStringExFlags(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5405(m, l0, l1, l2, l3, l4)
}
func X__PyCode_GetPureScriptXIData(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4392(m, l0, l1, l2)
}
func X__PyXIData_NewObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4393(m, l0)
}
func X__PyXIData_Release(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4394(m, l0)
}
func X__PyInterpreterState_LookUpID(m *base.Module, l0 int64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5304(m, l0)
}
func X__PyXIData_ReleaseAndRawFree(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4396(m, l0)
}
func X__PyXI_NewExcInfo(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4398(m, l0)
}
func X__PyXI_FreeExcInfo(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4400(m, l0)
}
func X__PyXI_FormatExcInfo(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4401(m, l0)
}
func X__PyXI_ExcInfoAsObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4402(m, l0)
}
func X__PyXI_NewFailure(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4404(m)
}
func X__PyXI_FreeFailure(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4405(m, l0)
}
func X__PyXI_GetFailureCode(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4406(m, l0)
}
func X__PyXI_InitFailureUTF8(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4407(m, l0, l1, l2)
}
func X__PyXI_NewSession(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4408(m)
}
func X__PyXI_FreeSession(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4409(m, l0)
}
func X__PyXI_Enter(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4410(m, l0, l1, l2, l3)
}
func X__PyThreadState_NewBound(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5300(m, l0, l1)
}
func X_PyThreadState_Swap(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5332(m, l0)
}
func X__PyInterpreterState_SetRunningMain(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5283(m, l0)
}
func X__PyInterpreterState_SetNotRunningMain(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5284(m, l0)
}
func X_PyThreadState_Clear(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5277(m, l0)
}
func X_PyThreadState_Delete(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5312(m, l0)
}
func X__PyErr_SetInterpreterAlreadyRunning(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5282(m)
}
func X__PyXI_Exit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4425(m, l0, l1, l2)
}
func X__PyXI_ClearResult(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4426(m, l0)
}
func X__PyXI_GetMainNamespace(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4427(m, l0, l1)
}
func X__PyXI_Preserve(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4428(m, l0, l1, l2, l3)
}
func X__PyXI_GetPreserved(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4429(m, l0, l1)
}
func X_PyErr_PrintEx(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5395(m, l0)
}
func X__PyXI_NewInterpreter(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4442(m, l0, l1, l2, l3)
}
func X_Py_NewInterpreterFromConfig(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5239(m, l0, l1, l2)
}
func X__PyErr_SetFromPyStatus(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4868(m, l0)
}
func X_PyThreadState_GetInterpreter(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5320(m, l0)
}
func X__PyXI_EndInterpreter(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4443(m, l0, l1, l2)
}
func X__PyInterpreterState_IsReady(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5287(m, l0)
}
func X_PyInterpreterState_Delete(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5279(m, l0)
}
func X_Py_EndInterpreter(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5243(m, l0)
}
func X__PyErr_SetLocaleString(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4468(m, l0, l1)
}
func X__PyErr_GetHandledException(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4480(m, l0)
}
func X_PyErr_GetHandledException(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4481(m)
}
func X_PyErr_GetExcInfo(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4483(m, l0, l1, l2)
}
func X_PyErr_SetExcInfo(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4484(m, l0, l1, l2)
}
func X_PyErr_SetFromErrnoWithFilenameObject(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4494(m, l0, l1)
}
func X_PyErr_SetFromErrnoWithFilenameObjects(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4495(m, l0, l1, l2)
}
func X__Py_strerror(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5862(m, l0)
}
func X_PyErr_SetImportError(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4501(m, l0, l1, l2)
}
func X_PyErr_BadInternalCall(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4504(m)
}
func X__PyErr_FormatV(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4505(m, l0, l1, l2, l3)
}
func X_PyErr_FormatV(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4506(m, l0, l1, l2)
}
func X_PyErr_NewExceptionWithDoc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4509(m, l0, l1, l2, l3)
}
func X_PyTraceBack_Print(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5736(m, l0, l1)
}
func X_PyErr_WriteUnraisable(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4514(m, l0)
}
func X_PyErr_SyntaxLocation(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4516(m, l0, l1)
}
func X_PyErr_SyntaxLocationEx(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4517(m, l0, l1, l2)
}
func X_PyErr_RangedSyntaxLocationObject(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4521(m, l0, l1, l2, l3, l4)
}
func X_PyErr_ProgramTextObject(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4523(m, l0, l1)
}
func X_PyErr_ProgramText(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4525(m, l0, l1)
}
func X_Py_fopen(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5840(m, l0, l1)
}
func X__Py_hashtable_hash_ptr(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4717(m, l0)
}
func X__Py_hashtable_compare_direct(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4718(m, l0, l1)
}
func X__Py_hashtable_new(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4728(m, l0, l1)
}
func X_PyCompile_OpcodeStackEffectWithJump(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4548(m, l0, l1, l2)
}
func X__PyCompile_OptimizeCfg(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4550(m, l0, l1, l2)
}
func X__PyGC_VisitFrameStack(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4564(m, l0, l1, l2)
}
func X__PyFrame_ClearLocals(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4553(m, l0)
}
func X_PyUnstable_InterpreterFrame_GetCode(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4555(m, l0)
}
func X_Py_FrozenMain(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4558(m, l0, l1)
}
func X_PyConfig_InitPythonConfig(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4880(m, l0)
}
func X_PyConfig_SetBytesArgv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4893(m, l0, l1, l2, l3)
}
func X_Py_GETENV(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4860(m, l0)
}
func X_PyConfig_GetInt(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4923(m, l0, l1)
}
func X_Py_GetVersion(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4641(m)
}
func X_Py_GetCopyright(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4638(m)
}
func X_PyImport_ImportFrozenModule(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4789(m, l0)
}
func X_PyRun_AnyFileExFlags(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5383(m, l0, l1, l2, l3)
}
func X_Py_FinalizeEx(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5232(m)
}
func X_Py_ExitStatusException(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5227(m, l0)
}
func X_PyGC_Enable(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4571(m)
}
func X_PyGC_Disable(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4572(m)
}
func X_PyGC_IsEnabled(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4573(m)
}
func X_PyGC_Collect(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4574(m)
}
func X_PyTime_PerfCounterRaw(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5456(m, l0)
}
func X_PyTime_AsSecondsDouble(m *base.Module, l0 int64) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5438(m, l0)
}
func X_PyUnstable_Object_GC_NewWithExtraData(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4591(m, l0, l1)
}
func X_PyObject_GC_IsFinalized(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4595(m, l0)
}
func X_PyUnstable_GC_VisitObjects(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4596(m, l0, l1)
}
func X_PyArg_Parse(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4599(m, l0, l1, l2)
}
func X__PyArg_Parse_SizeT(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4601(m, l0, l1, l2)
}
func X__PyArg_ParseTuple_SizeT(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4603(m, l0, l1, l2)
}
func X__PyArg_ParseStack(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4604(m, l0, l1, l2, l3)
}
func X_PyArg_ParseArray(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4608(m, l0, l1, l2, l3)
}
func X_PyArg_ParseArrayAndKeywords(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4609(m, l0, l1, l2, l3, l4, l5)
}
func X_PyArg_VaParse(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4612(m, l0, l1, l2)
}
func X__PyArg_VaParse_SizeT(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4613(m, l0, l1, l2)
}
func X__PyArg_ParseTupleAndKeywords_SizeT(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4616(m, l0, l1, l2, l3, l4)
}
func X_PyArg_VaParseTupleAndKeywords(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4617(m, l0, l1, l2, l3, l4)
}
func X__PyArg_VaParseTupleAndKeywords_SizeT(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4618(m, l0, l1, l2, l3, l4)
}
func X__PyArg_ParseTupleAndKeywordsFast(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4619(m, l0, l1, l2, l3)
}
func X_PyThreadState_New(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5306(m, l0)
}
func X_Py_GetCompiler(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4637(m)
}
func X_Py_GetPlatform(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4639(m)
}
func X_PyEval_ThreadsInitialized(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4644(m)
}
func X_PyThread_init_thread(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5688(m)
}
func X_PyEval_InitThreads(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4647(m)
}
func X_PyEval_AcquireLock(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4649(m)
}
func X_PyEval_ReleaseLock(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4652(m)
}
func X_PyEval_AcquireThread(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4655(m, l0)
}
func X_PyEval_ReleaseThread(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4656(m, l0)
}
func X_Py_AddPendingCall(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4661(m, l0, l1)
}
func X__PyEval_MakePendingCalls(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4665(m, l0)
}
func X_Py_MakePendingCalls(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4666(m)
}
func X__PyEval_RaiseAsyncExc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4669(m, l0)
}
func X__Py_hashtable_size(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4719(m, l0)
}
func X__Py_hashtable_steal(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4722(m, l0, l1)
}
func X__Py_hashtable_foreach(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4725(m, l0, l1, l2)
}
func X__Py_hashtable_clear(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4729(m, l0)
}
func X__PyRecursiveMutex_Unlock(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5070(m, l0)
}
func X_PyThread_get_thread_ident_ex(m *base.Module) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5697(m)
}
func X_PyImport_GetModuleDict(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4735(m)
}
func X__PyImport_SetModuleString(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4737(m, l0, l1)
}
func X_PyImport_AddModuleRef(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4746(m, l0)
}
func X_PyImport_AddModuleObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4748(m, l0)
}
func X_PyImport_AddModule(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4749(m, l0)
}
func X_PyState_FindModule(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4751(m, l0)
}
func X__PyState_AddModule(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4752(m, l0, l1, l2)
}
func X_PyState_AddModule(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4753(m, l0, l1)
}
func X_PyState_RemoveModule(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4754(m, l0)
}
func X__PyImport_ClearExtension(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4760(m, l0, l1)
}
func X_PyImport_CreateModuleFromInitfunc(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4770(m, l0, l1)
}
func X_PyImport_ExtendInittab(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4774(m, l0)
}
func X_PyImport_GetMagicNumber(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4777(m)
}
func X_PyImport_GetMagicTag(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4778(m)
}
func X_PyImport_ExecCodeModule(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4779(m, l0, l1)
}
func X_PyImport_ExecCodeModuleObject(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4780(m, l0, l1, l2, l3)
}
func X_PyImport_ExecCodeModuleWithPathnames(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4781(m, l0, l1, l2, l3)
}
func X_PyImport_ExecCodeModuleEx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4782(m, l0, l1, l2)
}
func X_PyImport_ImportFrozenModuleObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4786(m, l0)
}
func X_PyImport_GetImporter(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4794(m, l0)
}
func X_PyImport_ImportModuleNoBlock(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4800(m, l0)
}
func X__PyTime_AsMicroseconds(m *base.Module, l0 int64, l1 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5439(m, l0, l1)
}
func X_PyImport_GetLazyImportsFilter(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4810(m)
}
func X_PyImport_ReloadModule(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4812(m, l0)
}
func X_PyImport_ImportModuleAttr(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4823(m, l0, l1)
}
func X_PyImport_SetLazyImportsFilter(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4824(m, l0)
}
func X_PyImport_SetLazyImportsMode(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4825(m, l0)
}
func X_PyInit__imp(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4827(m)
}
func X__PyRecursiveMutex_IsLockedByCurrentThread(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5067(m, l0)
}
func X_PyModule_Add(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5135(m, l0, l1, l2)
}
func X_PyStatus_Exit(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4864(m, l0, l1)
}
func X_PyStatus_IsError(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4865(m, l0)
}
func X_PyStatus_IsExit(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4866(m, l0)
}
func X_PyWideStringList_Insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4872(m, l0, l1, l2, l3)
}
func X_Py_GetArgcArgv(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4877(m, l0, l1)
}
func X__PyConfig_InitCompatConfig(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4879(m, l0)
}
func X_PyConfig_SetBytesString(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4883(m, l0, l1, l2, l3)
}
func X_Py_DecodeLocale(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5823(m, l0, l1)
}
func X__PyConfig_AsDict(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4885(m, l0)
}
func X__PyConfig_FromDict(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4888(m, l0, l1)
}
func X_PyConfig_SetArgv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4894(m, l0, l1, l2, l3)
}
func X_PyConfig_SetWideStringList(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4895(m, l0, l1, l2, l3, l4)
}
func X_PyConfig_Read(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4901(m, l0, l1)
}
func X__Py_GetConfigsAsDict(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4902(m)
}
func X_PyInitConfig_Create(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4905(m)
}
func X_PyPreConfig_InitIsolatedConfig(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5186(m, l0)
}
func X_PyInitConfig_Free(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4906(m, l0)
}
func X_PyInitConfig_GetError(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4907(m, l0, l1)
}
func X_PyInitConfig_GetExitCode(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4908(m, l0, l1)
}
func X_PyInitConfig_HasOption(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4909(m, l0, l1)
}
func X_PyInitConfig_GetInt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4910(m, l0, l1, l2)
}
func X_PyInitConfig_GetStr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4912(m, l0, l1, l2)
}
func X_PyInitConfig_GetStrList(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4914(m, l0, l1, l2, l3)
}
func X_PyInitConfig_FreeStrList(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn4915(m, l0, l1)
}
func X_PyInitConfig_SetInt(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4916(m, l0, l1, l2)
}
func X_PyInitConfig_SetStr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4917(m, l0, l1, l2)
}
func X_PyInitConfig_SetStrList(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4919(m, l0, l1, l2, l3)
}
func X_PyInitConfig_AddModule(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4920(m, l0, l1, l2)
}
func X_Py_InitializeFromInitConfig(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4921(m, l0)
}
func X_Py_PreInitializeFromArgs(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5219(m, l0, l1, l2, l3)
}
func X_PyConfig_Get(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4922(m, l0)
}
func X_PyConfig_Names(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4924(m)
}
func X_PyConfig_Set(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4925(m, l0, l1)
}
func X_PySys_SetObject(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5576(m, l0, l1)
}
func X__PyInterpreterConfig_AsDict(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4928(m, l0)
}
func X__PyInterpreterConfig_InitFromDict(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4929(m, l0, l1)
}
func X__PyInterpreterConfig_UpdateFromDict(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4935(m, l0, l1)
}
func X__PyInterpreterConfig_InitFromState(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4936(m, l0, l1)
}
func X__PyCode_Deinstrument(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4937(m, l0)
}
func X_PyMonitoring_EnterScope(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4959(m, l0, l1, l2, l3)
}
func X_PyMonitoring_ExitScope(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4960(m)
}
func X__PyMonitoring_FirePyStartEvent(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4961(m, l0, l1, l2)
}
func X__PyMonitoring_FirePyResumeEvent(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4963(m, l0, l1, l2)
}
func X__PyMonitoring_FirePyReturnEvent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4964(m, l0, l1, l2, l3)
}
func X__PyMonitoring_FirePyYieldEvent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4965(m, l0, l1, l2, l3)
}
func X__PyMonitoring_FireCallEvent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4966(m, l0, l1, l2, l3, l4)
}
func X__PyMonitoring_FireLineEvent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4967(m, l0, l1, l2, l3)
}
func X__PyMonitoring_FireJumpEvent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4968(m, l0, l1, l2, l3)
}
func X__PyMonitoring_FireBranchEvent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4969(m, l0, l1, l2, l3)
}
func X__PyMonitoring_FireBranchRightEvent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4970(m, l0, l1, l2, l3)
}
func X__PyMonitoring_FireBranchLeftEvent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4971(m, l0, l1, l2, l3)
}
func X__PyMonitoring_FireCReturnEvent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4972(m, l0, l1, l2, l3)
}
func X__PyMonitoring_FirePyThrowEvent(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4973(m, l0, l1, l2)
}
func X__PyMonitoring_FireRaiseEvent(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4974(m, l0, l1, l2)
}
func X__PyMonitoring_FireCRaiseEvent(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4975(m, l0, l1, l2)
}
func X__PyMonitoring_FireReraiseEvent(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4976(m, l0, l1, l2)
}
func X__PyMonitoring_FireExceptionHandledEvent(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4977(m, l0, l1, l2)
}
func X__PyMonitoring_FirePyUnwindEvent(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4978(m, l0, l1, l2)
}
func X__PyMonitoring_FireStopIterationEvent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn4979(m, l0, l1, l2, l3)
}
func X__PyCompile_GetUnaryIntrinsicName(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5032(m, l0)
}
func X__PyCompile_GetBinaryIntrinsicName(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5033(m, l0)
}
func X_PyTime_MonotonicRaw(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5452(m, l0)
}
func X_Py_IsFinalizing(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5210(m)
}
func X__PyParkingLot_Park(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5156(m, l0, l1, l2, l3, l4, l5)
}
func X__PyDeadline_Get(m *base.Module, l0 int64) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5460(m, l0)
}
func X__PyParkingLot_Unpark(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5157(m, l0, l1, l2)
}
func X__PySemaphore_Init(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5152(m, l0)
}
func X__PySemaphore_Wait(m *base.Module, l0 int32, l1 int64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5154(m, l0, l1)
}
func X__PySemaphore_Destroy(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5153(m, l0)
}
func X__PySemaphore_Wakeup(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5155(m, l0)
}
func X__PyEvent_IsSet(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5062(m, l0)
}
func X__PyEvent_Notify(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5063(m, l0)
}
func X__PyParkingLot_UnparkAll(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5158(m, l0)
}
func X_PyEvent_Wait(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5064(m, l0)
}
func X_PyEvent_WaitTimed(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5065(m, l0, l1, l2)
}
func X__PyRWMutex_RLock(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5072(m, l0)
}
func X__PyRWMutex_RUnlock(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5073(m, l0)
}
func X__PyRWMutex_Lock(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5074(m, l0)
}
func X__PyRWMutex_Unlock(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5075(m, l0)
}
func X__PySeqLock_LockWrite(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5076(m, l0)
}
func X__PySeqLock_AbandonWrite(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5077(m, l0)
}
func X__PySeqLock_UnlockWrite(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5078(m, l0)
}
func X__PySeqLock_BeginRead(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5079(m, l0)
}
func X__PySeqLock_EndRead(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5080(m, l0, l1)
}
func X__PySeqLock_AfterFork(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5081(m, l0)
}
func X_PyMutex_IsLocked(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5084(m, l0)
}
func X_PyMarshal_WriteLongToFile(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5085(m, l0, l1, l2)
}
func X_PyMarshal_WriteObjectToFile(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5087(m, l0, l1, l2)
}
func X_PyMarshal_ReadShortFromFile(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5093(m, l0)
}
func X_PyMarshal_ReadLongFromFile(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5095(m, l0)
}
func X_PyMarshal_ReadLastObjectFromFile(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5096(m, l0)
}
func X__Py_fstat_noraise(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5829(m, l0, l1)
}
func X_PyMarshal_ReadObjectFromFile(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5099(m, l0)
}
func X_PyMarshal_Init(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5103(m)
}
func X__Py_convert_optional_to_ssize_t(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5123(m, l0, l1)
}
func X__Py_convert_optional_to_non_negative_ssize_t(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5124(m, l0, l1)
}
func X__Py_BuildValue_SizeT(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5129(m, l0, l1)
}
func X_Py_VaBuildValue(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5130(m, l0, l1)
}
func X__Py_VaBuildValue_SizeT(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5131(m, l0, l1)
}
func X_PyModule_AddObject(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5137(m, l0, l1, l2)
}
func X_PyModule_AddStringConstant(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5139(m, l0, l1, l2)
}
func X_Py_PACK_FULL_VERSION(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5143(m, l0, l1, l2, l3, l4)
}
func X_Py_PACK_VERSION(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5144(m, l0, l1)
}
func X_PyOS_vsnprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5147(m, l0, l1, l2, l3)
}
func X_PyTime_TimeRaw(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5448(m, l0)
}
func X__PyTime_AsTimespec_clamp(m *base.Module, l0 int64, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5445(m, l0, l1)
}
func X__PyParkingLot_AfterFork(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5159(m)
}
func X__PyPathConfig_ClearGlobal(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5161(m)
}
func X_Py_SetPath(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5164(m, l0)
}
func X_Py_SetPythonHome(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5166(m, l0)
}
func X_Py_SetProgramName(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5167(m, l0)
}
func X_Py_GetPath(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5168(m)
}
func X__Py_GetStdlibDir(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5169(m)
}
func X_Py_GetPrefix(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5170(m)
}
func X_Py_GetExecPrefix(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5171(m)
}
func X_Py_GetProgramFullPath(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5172(m)
}
func X_Py_GetPythonHome(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5173(m)
}
func X_Py_GetProgramName(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5174(m)
}
func X__PyPreConfig_InitCompatConfig(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5184(m, l0)
}
func X_PyPreConfig_InitPythonConfig(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5185(m, l0)
}
func X__Py_SetLocaleFromEnv(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5216(m, l0)
}
func X_PyHash_GetFuncDef(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5204(m)
}
func X_Py_PreInitializeFromBytesArgs(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5218(m, l0, l1, l2, l3)
}
func X_Py_PreInitialize(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5220(m, l0, l1)
}
func X_Py_InitializeEx(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5226(m, l0)
}
func X_Py_FatalError(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5229(m, l0)
}
func X_Py_Initialize(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5230(m)
}
func X__Py_InitializeMain(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5231(m, l0)
}
func X__PyThreadState_New(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5307(m, l0, l1)
}
func X_Py_Finalize(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5238(m)
}
func X__PyInterpreterState_New(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5272(m, l0, l1, l2)
}
func X_Py_NewInterpreter(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5244(m)
}
func X__Py_write_noraise(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5844(m, l0, l1, l2)
}
func X_PyGILState_GetThisThreadState(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5346(m)
}
func X_PyErr_DisplayException(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5400(m, l0)
}
func X_PyUnstable_DumpTracebackThreads(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5742(m, l0, l1, l2, l3)
}
func X__Py_FatalRefcountErrorFunc(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5250(m, l0, l1)
}
func X_Py_AtExit(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5251(m, l0)
}
func X_Py_Exit(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5252(m, l0)
}
func X_Py_FdIsInteractive(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5253(m, l0, l1)
}
func X_PyOS_getsig(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5255(m, l0)
}
func X_PyOS_setsig(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5256(m, l0, l1)
}
func X__Py_IsValidFD(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5861(m, l0)
}
func X_PyOS_mystrnicmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5790(m, l0, l1, l2)
}
func X__PyThreadState_GetCurrent(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5268(m)
}
func X_PyThread_get_thread_ident(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5698(m)
}
func X_PyInterpreterState_New(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5274(m)
}
func X_PyInterpreterState_Clear(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5275(m, l0)
}
func X__PyInterpreterState_GetWhence(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5288(m, l0)
}
func X__PyInterpreterState_ObjectToID(m *base.Module, l0 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5293(m, l0)
}
func X__PyInterpreterState_GetIDObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5295(m, l0)
}
func X__PyInterpreterState_IDIncref(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5296(m, l0)
}
func X__PyInterpreterState_IDDecref(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5297(m, l0)
}
func X__PyInterpreterState_RequiresIDRef(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5301(m, l0)
}
func X__PyInterpreterState_RequireIDRef(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5302(m, l0, l1)
}
func X__PyInterpreterState_LookUpIDObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5305(m, l0)
}
func X__PyThreadState_Prealloc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5308(m, l0)
}
func X__PyThreadState_Init(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5309(m, l0)
}
func X_PyThreadState_DeleteCurrent(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5314(m)
}
func X__PyThreadState_GetDict(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5318(m, l0)
}
func X_PyThreadState_GetID(m *base.Module, l0 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5322(m, l0)
}
func X_PyThreadState_SetAsyncExc(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5329(m, l0, l1)
}
func X_PyThreadState_GetUnchecked(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5330(m)
}
func X_PyInterpreterState_Head(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5334(m)
}
func X_PyInterpreterState_Main(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5335(m)
}
func X_PyInterpreterState_Next(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5337(m, l0)
}
func X_PyInterpreterState_ThreadHead(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5338(m, l0)
}
func X_PyThreadState_Next(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5339(m, l0)
}
func X__PyThread_CurrentFrames(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5340(m)
}
func X_PyGILState_Check(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5347(m)
}
func X_PyInterpreterGuard_FromView(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5349(m, l0)
}
func X_PyInterpreterGuard_Close(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5350(m, l0)
}
func X__PyInterpreterState_GetEvalFrameFunc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5352(m, l0)
}
func X__PyInterpreterState_SetEvalFrameFunc(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5353(m, l0, l1)
}
func X__PyInterpreterState_SetEvalFrameAllowSpecialization(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5354(m, l0, l1)
}
func X__PyInterpreterState_IsSpecializationEnabled(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5355(m, l0)
}
func X__PyInterpreterState_GuardCountdown(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5363(m, l0)
}
func X__PyInterpreterGuard_GetInterpreter(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5364(m, l0)
}
func X_PyInterpreterGuard_FromCurrent(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5365(m)
}
func X_PyInterpreterView_FromCurrent(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5368(m)
}
func X_PyInterpreterView_Close(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5369(m, l0)
}
func X_PyInterpreterView_FromMain(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5370(m)
}
func X_PyThreadState_Ensure(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5371(m, l0)
}
func X_PyThreadState_EnsureFromView(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5372(m, l0)
}
func X_PyThreadState_Release(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5373(m, l0)
}
func X_PyRun_InteractiveLoopFlags(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5385(m, l0, l1, l2)
}
func X_PyRun_InteractiveOneObject(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5386(m, l0, l1, l2)
}
func X_PyRun_InteractiveOneFlags(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5387(m, l0, l1, l2)
}
func X_PyRun_SimpleFileExFlags(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5388(m, l0, l1, l2, l3)
}
func X_PyErr_Display(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5394(m, l0, l1, l2)
}
func X_PyRun_FileExFlags(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5402(m, l0, l1, l2, l3, l4, l5, l6)
}
func X_Py_CompileStringObject(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5403(m, l0, l1, l2, l3, l4)
}
func X_PyRun_AnyFile(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5408(m, l0, l1)
}
func X_PyRun_AnyFileEx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5409(m, l0, l1, l2)
}
func X_PyRun_AnyFileFlags(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5410(m, l0, l1, l2)
}
func X_PyRun_File(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5411(m, l0, l1, l2, l3, l4)
}
func X_PyRun_FileEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5412(m, l0, l1, l2, l3, l4, l5)
}
func X_PyRun_FileFlags(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5413(m, l0, l1, l2, l3, l4, l5)
}
func X_PyRun_SimpleFile(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5414(m, l0, l1)
}
func X_PyRun_SimpleFileEx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5415(m, l0, l1, l2)
}
func X_PyRun_String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5416(m, l0, l1, l2, l3)
}
func X_PyRun_SimpleString(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5417(m, l0)
}
func X_Py_CompileString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5418(m, l0, l1, l2)
}
func X_Py_CompileStringFlags(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5419(m, l0, l1, l2, l3)
}
func X_PyRun_InteractiveOne(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5420(m, l0, l1)
}
func X_PyRun_InteractiveLoop(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5421(m, l0, l1)
}
func X__PyLong_AsTime_t(m *base.Module, l0 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5426(m, l0)
}
func X__PyLong_FromTime_t(m *base.Module, l0 int64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5427(m, l0)
}
func X__PyTime_ObjectToTime_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5428(m, l0, l1, l2)
}
func X__PyTime_ObjectToTimespec(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5429(m, l0, l1, l2, l3)
}
func X__PyTime_ObjectToTimeval(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5431(m, l0, l1, l2, l3)
}
func X__PyTime_FromSeconds(m *base.Module, l0 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5432(m, l0)
}
func X__PyTime_FromSecondsObject(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5435(m, l0, l1, l2)
}
func X__PyTime_FromMillisecondsObject(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5437(m, l0, l1, l2)
}
func X__PyTime_AsMilliseconds(m *base.Module, l0 int64, l1 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5440(m, l0, l1)
}
func X__PyTime_AsTimeval(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5441(m, l0, l1, l2)
}
func X__PyTime_AsTimeval_clamp(m *base.Module, l0 int64, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5443(m, l0, l1, l2)
}
func X__PyTime_AsTimevalTime_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5444(m, l0, l1, l2, l3)
}
func X__PyTime_AsTimespec(m *base.Module, l0 int64, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5446(m, l0, l1)
}
func X_PyTime_Time(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5447(m, l0)
}
func X_PyTime_Monotonic(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5451(m, l0)
}
func X__PyTime_MonotonicWithInfo(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5453(m, l0, l1)
}
func X_PyTime_PerfCounter(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5455(m, l0)
}
func X__PyTime_localtime(m *base.Module, l0 int64, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5457(m, l0, l1)
}
func X__PyTime_gmtime(m *base.Module, l0 int64, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5458(m, l0, l1)
}
func X__PyDeadline_Init(m *base.Module, l0 int64) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5459(m, l0)
}
func X__Py_open(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5836(m, l0, l1)
}
func X__Py_fstat(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5830(m, l0, l1)
}
func X__Py_open_noraise(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5838(m, l0, l1)
}
func X__PyOS_URandomNonblock(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5465(m, l0, l1)
}
func X_PySys_GetObject(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5574(m, l0)
}
func X_PySys_AuditTuple(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5584(m, l0, l1)
}
func X_PySys_AddAuditHook(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5586(m, l0, l1)
}
func X__PySys_GetSizeOf(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5587(m, l0)
}
func X_PyUnstable_PerfMapState_Init(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5588(m)
}
func X_PyThread_allocate_lock(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5711(m)
}
func X_PyUnstable_WritePerfMapEntry(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5589(m, l0, l1, l2)
}
func X_PyThread_acquire_lock(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5715(m, l0, l1)
}
func X_PyThread_release_lock(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5714(m, l0)
}
func X_PyUnstable_PerfMapState_Fini(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5590(m)
}
func X_PyThread_free_lock(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5712(m, l0)
}
func X_PyUnstable_CopyPerfMapFile(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5591(m, l0)
}
func X_PySys_ResetWarnOptions(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5594(m)
}
func X_PySys_AddWarnOptionUnicode(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5595(m, l0)
}
func X_PySys_AddWarnOption(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5596(m, l0)
}
func X_PySys_HasWarnOptions(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5597(m)
}
func X_PySys_AddXOption(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5598(m, l0)
}
func X_PySys_GetXOptions(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5600(m)
}
func X_PyThread_GetInfo(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5723(m)
}
func X_PySys_SetPath(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5615(m, l0)
}
func X_PySys_SetArgvEx(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5616(m, l0, l1, l2)
}
func X_PySys_SetArgv(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5617(m, l0, l1)
}
func X_PySys_WriteStdout(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5618(m, l0, l1)
}
func X_PySys_FormatStdout(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5619(m, l0, l1)
}
func X_PyThread_start_joinable_thread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5691(m, l0, l1, l2, l3)
}
func X_PyThread_start_new_thread(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5694(m, l0, l1)
}
func X_PyThread_join_thread(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5695(m, l0)
}
func X_PyThread_detach_thread(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5696(m, l0)
}
func X_PyThread_exit_thread(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5699(m)
}
func X_PyThread_create_key(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5701(m)
}
func X_pthread_key_create(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9337(m, l0, l1)
}
func X_pthread_key_delete(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9339(m, l0)
}
func X_PyThread_delete_key(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5702(m, l0)
}
func X_PyThread_delete_key_value(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5703(m, l0)
}
func X_pthread_setspecific(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9343(m, l0, l1)
}
func X_PyThread_set_key_value(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5704(m, l0, l1)
}
func X_PyThread_get_key_value(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5705(m, l0)
}
func X_PyThread_ReInitTLS(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5706(m)
}
func X_PyThread_tss_create(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5707(m, l0)
}
func X_PyThread_tss_delete(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5708(m, l0)
}
func X_PyThread_tss_set(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5709(m, l0, l1)
}
func X_PyThread_tss_get(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5710(m, l0)
}
func X_PyThread_acquire_lock_timed(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5713(m, l0, l1, l2)
}
func X_PyThread_get_stacksize(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5716(m)
}
func X_PyThread_set_stacksize(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5717(m, l0)
}
func X_PyThread_ParseTimeoutArg(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5718(m, l0, l1, l2)
}
func X_PyThread_acquire_lock_timed_with_retries(m *base.Module, l0 int32, l1 int64) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5719(m, l0, l1)
}
func X_PyThread_tss_alloc(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5720(m)
}
func X_PyThread_tss_free(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5721(m, l0)
}
func X_PyThread_tss_is_created(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5722(m, l0)
}
func X_PyUnstable_DumpTraceback(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5740(m, l0, l1)
}
func X__Py_DumpStack(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5743(m, l0)
}
func X__Py_InitDumpStack(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5744(m)
}
func X_PyTraceMalloc_Track(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5770(m, l0, l1, l2)
}
func X_PyTraceMalloc_Untrack(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5771(m, l0, l1)
}
func X__PyTraceMalloc_GetTraceback(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5773(m, l0, l1)
}
func X_PyOS_mystricmp(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5791(m, l0, l1)
}
func X__Py_strhex(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5796(m, l0, l1)
}
func X__Py_strhex_bytes_with_sep(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5799(m, l0, l1, l2, l3)
}
func X_Py_EncodeLocale(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5824(m, l0, l1)
}
func X__Py_stat(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5832(m, l0, l1)
}
func X__Py_set_inheritable(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5834(m, l0, l1, l2)
}
func X__Py_set_inheritable_async_safe(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5835(m, l0, l1, l2)
}
func X_Py_fclose(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5841(m, l0)
}
func X_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9189(m, l0, l1, l2)
}
func X_getcwd(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9264(m, l0, l1)
}
func X__Py_normpath(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5854(m, l0, l1)
}
func X__Py_dup(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5855(m, l0)
}
func X__Py_closerange(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn5859(m, l0, l1)
}
func X_sysconf(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9392(m, l0)
}
func X_strerror_r(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9539(m, l0, l1, l2)
}
func X__Py_UTF8_Edit_Cost(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5865(m, l0, l1, l2)
}
func X_PyUnstable_PerfTrampoline_CompileCode(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5866(m, l0)
}
func X_PyUnstable_PerfTrampoline_SetPersistAfterFork(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5869(m, l0)
}
func X_PyInit_zlib(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5905(m)
}
func X_PyInit__interpreters(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5939(m)
}
func X_PyInit__interpqueues(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5970(m)
}
func X_PyInit_array(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5999(m)
}
func X_PyInit__bisect(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6106(m)
}
func X_PyInit__csv(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6116(m)
}
func X_PyInit__heapq(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6156(m)
}
func X_PyInit__json(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6174(m)
}
func X_PyInit__lsprof(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6210(m)
}
func X_PyInit__math_integer(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6237(m)
}
func X_PyInit__pickle(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6248(m)
}
func X_PyInit__queue(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6354(m)
}
func X_PyInit__random(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6373(m)
}
func X_PyInit__struct(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6386(m)
}
func X_PyInit__zoneinfo(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6508(m)
}
func X_PyInit_math(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6543(m)
}
func X_PyInit_cmath(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6616(m)
}
func X_PyInit__statistics(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6648(m)
}
func X_PyInit_binascii(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6650(m)
}
func X_PyInit__md5(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6677(m)
}
func X_PyInit__sha1(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6691(m)
}
func X_PyInit__sha2(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6705(m)
}
func X_PyInit__sha3(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6730(m)
}
func X_PyInit__blake2(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6752(m)
}
func X_PyInit__hmac(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6769(m)
}
func X_PyInit_pyexpat(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6815(m)
}
func X_PyInit__elementtree(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn6919(m)
}
func X_PyInit__codecs_cn(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7023(m)
}
func X_PyInit__codecs_hk(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7040(m)
}
func X_PyInit__codecs_iso2022(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7048(m)
}
func X_PyInit__codecs_jp(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7091(m)
}
func X_PyInit__codecs_kr(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7107(m)
}
func X_PyInit__codecs_tw(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7118(m)
}
func X_PyInit__multibytecodec(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7127(m)
}
func X_PyInit_unicodedata(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7177(m)
}
func X_PyInit_select(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7220(m)
}
func X_PyInit__socket(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7234(m)
}
func X_PyInit__asyncio(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7283(m)
}
func X_PyInit_atexit(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7390(m)
}
func X_PyInit_faulthandler(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7396(m)
}
func X_PyInit_posix(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7428(m)
}
func X_PyInit__signal(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7543(m)
}
func X_PyInit__tracemalloc(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7565(m)
}
func X_PyInit__suggestions(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7576(m)
}
func X_PyInit__datetime(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7584(m)
}
func X_PyInit__codecs(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7764(m)
}
func X_PyInit__collections(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7806(m)
}
func X_PyInit_errno(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7883(m)
}
func X_PyInit__io(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7890(m)
}
func X_PyInit_itertools(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8161(m)
}
func X_PyInit__sre(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8266(m)
}
func X_PyInit__sysconfig(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8347(m)
}
func X_PyInit__thread(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8349(m)
}
func X_PyInit_time(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8420(m)
}
func X_PyInit__types(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8449(m)
}
func X_PyInit__typing(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8451(m)
}
func X_PyInit__weakref(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8454(m)
}
func X_PyInit__abc(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8461(m)
}
func X_PyInit__functools(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8482(m)
}
func X_PyInit__locale(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8525(m)
}
func X_PyInit__opcode(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8539(m)
}
func X_PyInit__operator(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8556(m)
}
func X_PyInit__stat(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8644(m)
}
func X_PyInit__symtable(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8659(m)
}
func X_PyInit_gc(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5884(m)
}
func X_Py_RunMain(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5872(m)
}
func X_Py_Main(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5879(m, l0, l1)
}
func X_Py_BytesMain(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn5882(m, l0, l1)
}
func X_PyUnstable_AtExit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7385(m, l0, l1, l2)
}
func X_PyOS_AfterFork(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn7422(m)
}
func X__PyLong_FromGid(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7424(m, l0)
}
func X__Py_Uid_Converter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7425(m, l0, l1)
}
func X__Py_Gid_Converter(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7426(m, l0, l1)
}
func X_PySignal_SetWakeupFd(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7542(m, l0)
}
func X_PyErr_SetInterruptEx(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7547(m, l0)
}
func X_PyErr_SetInterrupt(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn7549(m)
}
func X__Py_RestoreSignals(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn7550(m)
}
func X_PyOS_InterruptOccurred(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7553(m)
}
func X__PyOS_IsMainThread(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn7554(m)
}
func X__Py_Get_Getpath_CodeObject(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn8662(m)
}
func X_writev(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9467(m, l0, l1, l2)
}
func X_cpow(m *base.Module, l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn9601(m, l0, l1, l2)
}
func X___multi3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn9588(m, l0, l1, l2, l3, l4)
}
func X_posix_memalign(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9585(m, l0, l1, l2)
}
func X___ashlti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn9589(m, l0, l1, l2, l3)
}
func X___lshrti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn9592(m, l0, l1, l2, l3)
}
func X___modti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn9593(m, l0, l1, l2, l3, l4)
}
func X___powidf2(m *base.Module, l0 float64, l1 int32) float64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn9594(m, l0, l1)
}
// Memory returns the linear memory. A memory in a guarded reservation
// (on 64-bit linux and darwin) lives outside the Go heap, so
// the slice is valid only while m is reachable and its memory has
// not been released.
func Memory(m *base.Module) []byte {
	return m.Memory
}
// GrowMemory grows the module's linear memory by pages wasm pages (64 KiB
// each), as memory.grow does when the guest executes it, and returns the
// previous size in pages, or -1 when the memory cannot grow that far. It is
// the embedder's side of memory.grow: a module that imports its memory is
// given its size this way before it runs. It must not be called while
// guest code runs on another goroutine, unless the memory is shared.
func GrowMemory(m *base.Module, pages int32) int32 {
	return base.MemoryGrow(m, pages)
}
// ReleaseMemory gives back now the address space the runtime reserved for
// the module's linear memory (on 64-bit linux and darwin), instead of when
// the garbage collector finds the module unreachable: a process that makes
// modules faster than it collects them runs out of address space. Nothing
// may run the module's code or touch its memory any more; the module is left
// without a memory. A memory the constructor was handed stays its caller's
// to release (UnmapMemory), and a heap memory the collector's.
func ReleaseMemory(m *base.Module) {
	base.ReleaseMemory(m)
}
//go:embed data.bin
var wasm2goData_data_bin []byte
