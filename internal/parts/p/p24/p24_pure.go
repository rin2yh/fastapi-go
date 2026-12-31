//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p23"
	"unsafe"
)

func Fn191(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, f, d, g, h, b, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	f = m.G2
	d = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(f+d)<<32 | base.I64_extend_i32_u(c)
	g = m.G1
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 3861
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2771(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn194(m *base.Module, l0 int32, l1 int32) {
	Fn3901(m, l0, l1)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, d, g, c int32
	var h int64
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	f = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	d = b + 20
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = h
	Fn3887(m, c+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, h, s, t, c, u, v, i, j, w, x, d, y, z int32
	var k, l, A, B, e, C, n, D, E, f, F int32
	var g, o, p int64
	q = m.G0
	b = q - 32
	m.G0 = b
	if uint32(l2) < uint32(l0) {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		v = m.G2
		i = 32
		o = base.I64_extend_i32_u(v+i) << 32
		j = 12
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+j)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
		w = m.G1
		x = m.G0
		d = x - i
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 16
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = w + 1824
		y = 1
		*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(y)
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = l3
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + j
		Fn2771(m, d+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if uint32(l2) < uint32(l1) {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
			z = m.G2
			k = 32
			p = base.I64_extend_i32_u(z+k) << 32
			l = 12
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+l)
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
			A = m.G1
			B = m.G0
			e = B - k
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 16
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = A + 1881
			C = 1
			*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(C)
			*(*int32)(unsafe.Add(a, uint32(e)+24)) = l3
			*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + l
			Fn2771(m, e+20)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			r = m.G2
			g = base.I64_extend_i32_u(r+32) << 32
			if uint32(l0) <= uint32(l1) {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
				n = 12
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+n)
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
				D = m.G1
				E = m.G0
				f = E - 32
				m.G0 = f
				*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 16
				*(*int32)(unsafe.Add(a, uint32(f)+12)) = D + 1881
				F = 1
				*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(F)
				*(*int32)(unsafe.Add(a, uint32(f)+24)) = l3
				*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + n
				Fn2771(m, f+20)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
				h = 12
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+h)
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
				s = m.G1
				t = m.G0
				c = t - 32
				m.G0 = c
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 1206
				u = 1
				*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(u)
				*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
				*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + h
				Fn2771(m, c+20)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func Fn256(m *base.Module) {
	b := m.M
	var c, d, a, e int32
	c = m.G1
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 35
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 201954
	e = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 521316
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn2771(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn257(m *base.Module, l0 int32, l1 int32) {
	var a int32
	if l0 == 0 {
		a = m.G1
		Fn217(m, a+201954, 35, a+521316)
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn2746(m, l1, l0)
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn517(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dk, b, dl, b1, f, aM, dm, c, aN, aJ, dn, bj, do, dp, aO, dq int32
	var dr, ds, dt, aP, b2, du, dv, dw, dx, aQ, dy, dz, dA, dB, dC, g int32
	var dD, bz, dE, b3, bA, dF, dG, dH, dI, b4, dJ, dK, dL, dM, dN, aR int32
	var dO, dP, dQ, dR, b5, b6, aS, b7, dS, bk, dT, b8, dU, dV, dW, b9 int32
	var bl, ca, dX, cb, e, dY, cc, dZ, bm, cd, ce, cf, cg, d0, bB, bC int32
	var ch, ci, bD, d1, d2, d3, cj, d4, d5, d6, d, aK, d7, bn, d8, d9 int32
	var aT, ea, eb, ec, ed, aU, ee, ef, eg, eh, aV, ei, ej, ek, el, em int32
	var au, en, bE, eo, ck, bF, ep, eq, er, es, cl, et, eu, ev, ew, ex int32
	var aW, ey, ez, eA, eB, cm, cn, bG, eC, bH, co, bo, cp, eD, cq, bp int32
	var aX, cr, eE, cs, eF, eG, bI, eH, bJ, ct, bq, cu, eI, cv, br, cw int32
	var eJ, bK, bL, cx, cy, bs, eK, aL, eL, eM, cz, eN, eO, eP, bM, eQ int32
	var bN, cA, bt, cB, eR, cC, bu, bO, cD, cE, cF, cG, cH, eS, bP, cI int32
	var bv, cJ, eT, eU, bQ, cK, bw, cL, eV, cM, cN, eW, bR, cO, bx, cP int32
	var eX, cQ, eY, bS, cR, by, cS, eZ, cT int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, fj, fk, fl, fm, fn, cU, cV, cW, cX, fo, fp, fq, fr int64
	var fs, ft, bT, cY, cZ, c0, fu, fv, fw, fx, fy, fz, fA, fB, aY, aZ int64
	var h, i, j, k, l, n, o, av, p, an, aw, c1, bU, c2, a0, a1 int64
	var a2, q, r, s, t, u, v, w, ax, x, ao, ay, c3, bV, c4, a3 int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, c5, c6, c7, c8, fK, fL, fM, fN int64
	var fO, a4, a5, y, z, A, B, C, D, E, az, F, ap, aA, c9, bW int64
	var da, a6, a7, db, a8, G, H, I, J, K, L, N, aB, O, aq, aC int64
	var dc, bX, dd, a9, ba, bb, P, Q, R, S, T, U, V, aD, W, ar int64
	var aE, de, bY, df, bc, bd, be, X, Y, Z, aa, ab, ac, ad, aF, ae int64
	var as, aG, dg, bZ, dh, bf, bg, bh, af, ag, ah, ai, aj, ak, al, aH int64
	var am, at, aI, di, b0, dj, bi int64
	dk = m.G0
	b = dk - 208
	m.G0 = b
	Fn518(m, b+160, l1)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dl != 1 {
		goto C
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 208
	return
C:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dm = *(*int32)(unsafe.Add(a, uint32(aM)))
	c = *(*int32)(unsafe.Add(a, uint32(b1)))
	aN = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aJ == aN {
		d = aN
		goto b
	}
	dn = m.G15
	if aJ == dn {
		d = aN
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+87)))
	if do&32 != 0 {
		goto D
	}
	dp = m.G14
	aO = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < aO {
		aP = bj
		goto h
	}
	dq = m.G14
	*(*int32)(unsafe.Add(a, uint32(dq))) = aO + 1
	if aO == 1073741823 {
		aP = bj
		goto h
	}
	dr = m.G14
	*(*int32)(unsafe.Add(a, uint32(dr))) = aO
	if aO != 0 {
		aP = bj
		goto h
	}
	ds = m.G14
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aP = dt
h:
	b2 = aM + 4
	du = m.G22
	if aP == du {
		goto s
	}
	dv = m.G22
	dw = m.Env.PyType_IsSubtype(m, aP, dv)
	a = m.M
	if dw != 0 {
		goto s
	}
	dx = m.G22
	aQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741824 <= aQ {
		goto i
	}
	dy = m.G22
	*(*int32)(unsafe.Add(a, uint32(dy))) = aQ + 1
	if aQ == 1073741823 {
		goto i
	}
	dz = m.G22
	*(*int32)(unsafe.Add(a, uint32(dz))) = aQ
	if aQ != 0 {
		goto i
	}
	dA = m.G22
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
i:
	Fn464(m, b+88, b2, l2)
	a = m.M
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if dB == 0 {
		goto E
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	if dm == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aM)))
	d7 = m.G15
	if aK == d7 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+87)))
	if d8&32 != 0 {
		goto F
	}
	d9 = m.G14
	aT = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < aT {
		aU = bn
		goto j
	}
	ea = m.G14
	*(*int32)(unsafe.Add(a, uint32(ea))) = aT + 1
	if aT == 1073741823 {
		aU = bn
		goto j
	}
	eb = m.G14
	*(*int32)(unsafe.Add(a, uint32(eb))) = aT
	if aT != 0 {
		aU = bn
		goto j
	}
	ec = m.G14
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aU = ed
j:
	ee = m.G22
	if aU == ee {
		goto t
	}
	ef = m.G22
	eg = m.Env.PyType_IsSubtype(m, aU, ef)
	a = m.M
	if eg != 0 {
		goto t
	}
	eh = m.G22
	aV = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741824 <= aV {
		goto k
	}
	ei = m.G22
	*(*int32)(unsafe.Add(a, uint32(ei))) = aV + 1
	if aV == 1073741823 {
		goto k
	}
	ej = m.G22
	*(*int32)(unsafe.Add(a, uint32(ej))) = aV
	if aV != 0 {
		goto k
	}
	ek = m.G22
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
k:
	Fn464(m, b+160, aM, l2)
	a = m.M
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if el == 0 {
		goto G
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	if d == 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
l:
	ch = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ch {
		goto u
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ci
	if ci != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	if bB == 0 {
		goto H
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+118))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+110))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+102))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+94))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cX
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cU
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cV
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cW
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
I:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	d0 = m.G1
	Fn167(m, d0+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	switch dZ {
	case 0:
		d = aN
		goto b
	default:
	case 2:
		goto K
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(l0))) = cg
	goto a
s:
	aS = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(l2))
	a = m.M
	if aS == 0 {
		goto J
	}
	b7 = 1
	dS = m.Env.PySet_Contains(m, aJ, aS)
	a = m.M
	switch dS {
	case 0:
		goto L
	case 1:
		bB = 0
		bC = b7
		goto l
	default:
	}
	bk = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bk == 0 {
		goto M
	}
	dT = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[0])))
	if dU == 2 {
		goto N
	}
	Fn187(m, b+207)
	a = m.M
N:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	if b8 != dW {
		goto O
	}
	Fn193(m, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn465(m, b+160, aJ, l2)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dC == 1 {
		e8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e8
		e9 = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e9
		fa = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fa
		fb = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fb
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if g == 0 {
		d = aN
		goto b
	}
	dD = m.G28
	bz = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bz {
		bA = bz
		goto P
	}
	dE = m.G28
	b3 = bz + 1
	*(*int32)(unsafe.Add(a, uint32(dE))) = b3
	bA = b3
P:
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[2])))
	if 0 < dG {
		goto Q
	}
	dH = m.G28
	Fn224(m, dH)
	a = m.M
m:
	dK = m.G28
	if g == dK {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dM = m.G18
	if dL == dM {
		goto R
	}
	dN = m.G18
	aR = *(*int32)(unsafe.Add(a, uint32(dN)))
	if aR <= 1073741823 {
		goto S
	}
	d = g
	goto b
Q:
	if 1073741823 < bA {
		goto m
	}
	dI = m.G28
	b4 = bA + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = b4
	if b4 != 0 {
		goto m
	}
	dJ = m.G28
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	goto m
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
R:
	dR = m.G19
	if g == dR {
		goto v
	}
	d = g
	goto b
S:
	dO = m.G18
	*(*int32)(unsafe.Add(a, uint32(dO))) = aR + 1
	if aR == 1073741823 {
		d = g
		goto b
	}
	dP = m.G18
	*(*int32)(unsafe.Add(a, uint32(dP))) = aR
	if aR != 0 {
		d = g
		goto b
	}
	dQ = m.G18
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	d = g
	goto b
w:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+94)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+102)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+110)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+118)) = fn
	bB = 1
	bC = cc
	goto l
M:
	Fn189(m, b+8)
	a = m.M
	cc = b7
	goto w
O:
	bl = b + 168
	ca = 0
	dX = m.G0
	cb = 48
	e = dX - cb
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bk
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ca)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ca)
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(dY)
	Fn3039(m, e+36, e+47)
	a = m.M
	fc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(bl)+24)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(bl)+16)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(bl))) = ff
	m.G0 = e + cb
	fg = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	cc = b8
	goto w
L:
	b9 = 0
	bB = b9
	bC = b9
	goto l
K:
	bm = m.Env.Malloc(m, int32(8))
	a = m.M
	if bm == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = 41
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bm
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ce
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ce
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cf + 42603
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cf + 493472
	goto a
H:
	if bC&1 != 0 {
		goto x
	}
	bD = m.G1
	fo = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fo
	d1 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if d1 != 2 {
		goto T
	}
	cj = bD + 504252
U:
	d4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	d6 = m.Env.PySet_Contains(m, d4, d5)
	a = m.M
	switch d6 {
	case 0:
		goto V
	case 1:
		goto x
	default:
	}
	Fn286(m, b+160)
	a = m.M
	fp = *(*int64)(unsafe.Add(a, uint32(b)+160))
	if fp != 1 {
		goto W
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ft
X:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+110)) = bT
	cY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bT
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
T:
	d2 = m.G1
	d3 = Fn272(m, d2+504248, b+160)
	a = m.M
	cj = d3
	goto U
V:
	d = 0
	goto b
W:
	Fn189(m, b+8)
	a = m.M
	goto X
e:
	if d == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
Z:
	bO = Fn289(m, 4, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = 41
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(bO))) = cD + 42644
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(cE)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cD + 493472
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bO
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cF
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cE)
	*(*int32)(unsafe.Add(a, uint32(l0))) = cF
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
n:
	cx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cx {
		goto y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cy
	if cy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
y:
	if bK == 0 {
		goto aa
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+38)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+14)) = c8
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c5
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c6
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c7
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
z:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fJ
	bK = 1
	bL = cr
	goto n
ab:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fF
	goto z
ac:
	eJ = m.G1
	Fn167(m, eJ+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	switch eG {
	case 0:
		goto ad
	default:
	case 2:
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
t:
	aX = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(l2))
	a = m.M
	if aX == 0 {
		goto ac
	}
	cr = 1
	eE = m.Env.PySet_Contains(m, aK, aX)
	a = m.M
	switch eE {
	case 0:
		goto ae
	case 1:
		bK = 0
		bL = cr
		goto n
	default:
	}
	Fn286(m, b+160)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if eF != 0 {
		goto ab
	}
	Fn189(m, b+128)
	a = m.M
	goto z
F:
	Fn465(m, b+160, aK, l2)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if em == 1 {
		fy = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fy
		fz = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fz
		fA = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fA
		fB = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fB
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if au == 0 {
		goto af
	}
	en = m.G28
	bE = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < bE {
		bF = bE
		goto ag
	}
	eo = m.G28
	ck = bE + 1
	*(*int32)(unsafe.Add(a, uint32(eo))) = ck
	bF = ck
ag:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[2])))
	if 0 < eq {
		goto ah
	}
	er = m.G28
	Fn224(m, er)
	a = m.M
o:
	eu = m.G28
	if au == eu {
		goto A
	}
	ev = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ew = m.G18
	if ev == ew {
		goto ai
	}
	ex = m.G18
	aW = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < aW {
		goto f
	}
	ey = m.G18
	*(*int32)(unsafe.Add(a, uint32(ey))) = aW + 1
	if aW == 1073741823 {
		goto f
	}
	ez = m.G18
	*(*int32)(unsafe.Add(a, uint32(ez))) = aW
	if aW != 0 {
		goto f
	}
	eA = m.G18
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	goto f
af:
	bG = 0
	if c == bG {
		bp = bG
		goto p
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eC == 0 {
		bp = bG
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aZ = aY ^ base.I64_extend_i32_u(l2)
	h = 56
	i = 65280
	j = 40
	k = 16711680
	l = 24
	n = 4278190080
	o = 8
	av = (aZ<<(uint(h)%64) | aZ&i<<(uint(j)%64) | (aZ&k<<(uint(l)%64) | aZ&n<<(uint(o)%64)) | (int64(uint64(aY)>>(uint(o)%64))&n | int64(uint64(aY)>>(uint(l)%64))&k | (int64(uint64(aY)>>(uint(j)%64))&i | int64(uint64(aY)>>(uint(h)%64))))) * -6364136223846793006
	p = av<<(uint(h)%64) | av&i<<(uint(j)%64) | (av&k<<(uint(l)%64) | av&n<<(uint(o)%64)) | (int64(uint64(av)>>(uint(o)%64))&n | int64(uint64(av)>>(uint(l)%64))&k | (int64(uint64(av)>>(uint(j)%64))&i | int64(uint64(av)>>(uint(h)%64)))) ^ aZ*3278503208170049880
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aw = (p<<(uint(h)%64) | p&i<<(uint(j)%64) | (p&k<<(uint(l)%64) | p&n<<(uint(o)%64)) | (int64(uint64(p)>>(uint(o)%64))&n | int64(uint64(p)>>(uint(l)%64))&k | (int64(uint64(p)>>(uint(j)%64))&i | int64(uint64(p)>>(uint(h)%64))))) * (an ^ -1)
	c1 = base.I64_rotl(aw<<(uint(h)%64)|aw&i<<(uint(j)%64)|(aw&k<<(uint(l)%64)|aw&n<<(uint(o)%64))|(int64(uint64(aw)>>(uint(o)%64))&n|int64(uint64(aw)>>(uint(l)%64))&k|(int64(uint64(aw)>>(uint(j)%64))&i|int64(uint64(aw)>>(uint(h)%64))))^p*(an<<(uint(h)%64)|an&i<<(uint(j)%64)|(an&k<<(uint(l)%64)|an&n<<(uint(o)%64))|(int64(uint64(an)>>(uint(o)%64))&n|int64(uint64(an)>>(uint(l)%64))&k|(int64(uint64(an)>>(uint(j)%64))&i|int64(uint64(an)>>(uint(h)%64))))), p)
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = bH & base.I32_wrap_i64(c1)
	cp = 0
aj:
	bU = *(*int64)(unsafe.Add(a, uint32(co+bo)))
	c2 = bU ^ int64(uint64(c1)>>25)&127*72340172838076673
	a0 = (c2 ^ -1) & (c2 + -72340172838076673) & -9187201950435737472
ak:
	if a0 == 0 {
		goto al
	}
	eD = *(*int32)(unsafe.Add(a, uint32(co-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(a0)))>>3)+bo)&bH<<2+-4)))
	if l2 != eD {
		a0 = (a0 + -1) & a0
		goto ak
	}
	bp = 1
p:
	if bp != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ah:
	if 1073741823 < bF {
		goto o
	}
	es = m.G28
	cl = bF + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = cl
	if cl != 0 {
		goto o
	}
	et = m.G28
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	goto o
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	cm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cm {
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cn
	if cn != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto a
ai:
	eB = m.G19
	if au != eB {
		goto f
	}
	goto A
al:
	if bU&(bU<<1)&-9187201950435737472 != 0 {
		bp = 0
		goto p
	}
	cq = cp + 8
	bo = (bo + cq) & bH
	cp = cq
	goto aj
ae:
	cs = 0
	bK = cs
	bL = cs
	goto n
ad:
	bI = 0
	if c == bI {
		br = bI
		goto q
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eH == 0 {
		br = bI
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	a2 = a1 ^ base.I64_extend_i32_u(l2)
	q = 56
	r = 65280
	s = 40
	t = 16711680
	u = 24
	v = 4278190080
	w = 8
	ax = (a2<<(uint(q)%64) | a2&r<<(uint(s)%64) | (a2&t<<(uint(u)%64) | a2&v<<(uint(w)%64)) | (int64(uint64(a1)>>(uint(w)%64))&v | int64(uint64(a1)>>(uint(u)%64))&t | (int64(uint64(a1)>>(uint(s)%64))&r | int64(uint64(a1)>>(uint(q)%64))))) * -6364136223846793006
	x = ax<<(uint(q)%64) | ax&r<<(uint(s)%64) | (ax&t<<(uint(u)%64) | ax&v<<(uint(w)%64)) | (int64(uint64(ax)>>(uint(w)%64))&v | int64(uint64(ax)>>(uint(u)%64))&t | (int64(uint64(ax)>>(uint(s)%64))&r | int64(uint64(ax)>>(uint(q)%64)))) ^ a2*3278503208170049880
	ao = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ay = (x<<(uint(q)%64) | x&r<<(uint(s)%64) | (x&t<<(uint(u)%64) | x&v<<(uint(w)%64)) | (int64(uint64(x)>>(uint(w)%64))&v | int64(uint64(x)>>(uint(u)%64))&t | (int64(uint64(x)>>(uint(s)%64))&r | int64(uint64(x)>>(uint(q)%64))))) * (ao ^ -1)
	c3 = base.I64_rotl(ay<<(uint(q)%64)|ay&r<<(uint(s)%64)|(ay&t<<(uint(u)%64)|ay&v<<(uint(w)%64))|(int64(uint64(ay)>>(uint(w)%64))&v|int64(uint64(ay)>>(uint(u)%64))&t|(int64(uint64(ay)>>(uint(s)%64))&r|int64(uint64(ay)>>(uint(q)%64))))^x*(ao<<(uint(q)%64)|ao&r<<(uint(s)%64)|(ao&t<<(uint(u)%64)|ao&v<<(uint(w)%64))|(int64(uint64(ao)>>(uint(w)%64))&v|int64(uint64(ao)>>(uint(u)%64))&t|(int64(uint64(ao)>>(uint(s)%64))&r|int64(uint64(ao)>>(uint(q)%64))))), x)
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = bJ & base.I32_wrap_i64(c3)
	cu = 0
am:
	bV = *(*int64)(unsafe.Add(a, uint32(ct+bq)))
	c4 = bV ^ int64(uint64(c3)>>25)&127*72340172838076673
	a3 = (c4 ^ -1) & (c4 + -72340172838076673) & -9187201950435737472
an:
	if a3 == 0 {
		goto ao
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ct-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(a3)))>>3)+bq)&bJ<<2+-4)))
	if l2 != eI {
		a3 = (a3 + -1) & a3
		goto an
	}
	br = 1
q:
	if br != 0 {
		goto e
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(l0))) = cw
	goto c
ao:
	if bV&(bV<<1)&-9187201950435737472 != 0 {
		br = 0
		goto q
	}
	cv = cu + 8
	bq = (bq + cv) & bJ
	cu = cv
	goto am
aa:
	if bL&1 != 0 {
		goto B
	}
	bs = m.G1
	eK = m.G0
	aL = eK - 16
	m.G0 = aL
	fK = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(aL)+4)) = fK
	eL = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aL + 15
	if eL != 2 {
		goto ap
	}
	cz = bs + 504268
aq:
	m.G0 = aL + 16
	eN = *(*int32)(unsafe.Add(a, uint32(cz)))
	Fn466(m, b+160, aK, eN)
	a = m.M
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if eO != 1 {
		goto ar
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
ap:
	eM = Fn272(m, bs+504264, aL)
	a = m.M
	cz = eM
	goto aq
ar:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	if eP != 0 {
		goto B
	}
	bM = 0
	if c == bM {
		bu = bM
		goto r
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eQ == 0 {
		bu = bM
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	a5 = a4 ^ base.I64_extend_i32_u(l2)
	y = 56
	z = 65280
	A = 40
	B = 16711680
	C = 24
	D = 4278190080
	E = 8
	az = (a5<<(uint(y)%64) | a5&z<<(uint(A)%64) | (a5&B<<(uint(C)%64) | a5&D<<(uint(E)%64)) | (int64(uint64(a4)>>(uint(E)%64))&D | int64(uint64(a4)>>(uint(C)%64))&B | (int64(uint64(a4)>>(uint(A)%64))&z | int64(uint64(a4)>>(uint(y)%64))))) * -6364136223846793006
	F = az<<(uint(y)%64) | az&z<<(uint(A)%64) | (az&B<<(uint(C)%64) | az&D<<(uint(E)%64)) | (int64(uint64(az)>>(uint(E)%64))&D | int64(uint64(az)>>(uint(C)%64))&B | (int64(uint64(az)>>(uint(A)%64))&z | int64(uint64(az)>>(uint(y)%64)))) ^ a5*3278503208170049880
	ap = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aA = (F<<(uint(y)%64) | F&z<<(uint(A)%64) | (F&B<<(uint(C)%64) | F&D<<(uint(E)%64)) | (int64(uint64(F)>>(uint(E)%64))&D | int64(uint64(F)>>(uint(C)%64))&B | (int64(uint64(F)>>(uint(A)%64))&z | int64(uint64(F)>>(uint(y)%64))))) * (ap ^ -1)
	c9 = base.I64_rotl(aA<<(uint(y)%64)|aA&z<<(uint(A)%64)|(aA&B<<(uint(C)%64)|aA&D<<(uint(E)%64))|(int64(uint64(aA)>>(uint(E)%64))&D|int64(uint64(aA)>>(uint(C)%64))&B|(int64(uint64(aA)>>(uint(A)%64))&z|int64(uint64(aA)>>(uint(y)%64))))^F*(ap<<(uint(y)%64)|ap&z<<(uint(A)%64)|(ap&B<<(uint(C)%64)|ap&D<<(uint(E)%64))|(int64(uint64(ap)>>(uint(E)%64))&D|int64(uint64(ap)>>(uint(C)%64))&B|(int64(uint64(ap)>>(uint(A)%64))&z|int64(uint64(ap)>>(uint(y)%64))))), F)
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = bN & base.I32_wrap_i64(c9)
	cB = 0
as:
	bW = *(*int64)(unsafe.Add(a, uint32(cA+bt)))
	da = bW ^ int64(uint64(c9)>>25)&127*72340172838076673
	a6 = (da ^ -1) & (da + -72340172838076673) & -9187201950435737472
at:
	if a6 == 0 {
		goto au
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cA-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(a6)))>>3)+bt)&bN<<2+-4)))
	if l2 != eR {
		a6 = (a6 + -1) & a6
		goto at
	}
	bu = 1
r:
	if bu != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
au:
	if bW&(bW<<1)&-9187201950435737472 != 0 {
		bu = 0
		goto r
	}
	cC = cB + 8
	bt = (bt + cC) & bN
	cB = cC
	goto as
Y:
	if c == 0 {
		goto av
	}
	if f == 0 {
		goto aw
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eS == 0 {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	db = base.I64_extend_i32_u(l2)
	a8 = a7 ^ db
	G = 56
	H = 65280
	I = 40
	J = 16711680
	K = 24
	L = 4278190080
	N = 8
	aB = (a8<<(uint(G)%64) | a8&H<<(uint(I)%64) | (a8&J<<(uint(K)%64) | a8&L<<(uint(N)%64)) | (int64(uint64(a7)>>(uint(N)%64))&L | int64(uint64(a7)>>(uint(K)%64))&J | (int64(uint64(a7)>>(uint(I)%64))&H | int64(uint64(a7)>>(uint(G)%64))))) * -6364136223846793006
	O = aB<<(uint(G)%64) | aB&H<<(uint(I)%64) | (aB&J<<(uint(K)%64) | aB&L<<(uint(N)%64)) | (int64(uint64(aB)>>(uint(N)%64))&L | int64(uint64(aB)>>(uint(K)%64))&J | (int64(uint64(aB)>>(uint(I)%64))&H | int64(uint64(aB)>>(uint(G)%64)))) ^ a8*3278503208170049880
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aC = (O<<(uint(G)%64) | O&H<<(uint(I)%64) | (O&J<<(uint(K)%64) | O&L<<(uint(N)%64)) | (int64(uint64(O)>>(uint(N)%64))&L | int64(uint64(O)>>(uint(K)%64))&J | (int64(uint64(O)>>(uint(I)%64))&H | int64(uint64(O)>>(uint(G)%64))))) * (aq ^ -1)
	dc = base.I64_rotl(aC<<(uint(G)%64)|aC&H<<(uint(I)%64)|(aC&J<<(uint(K)%64)|aC&L<<(uint(N)%64))|(int64(uint64(aC)>>(uint(N)%64))&L|int64(uint64(aC)>>(uint(K)%64))&J|(int64(uint64(aC)>>(uint(I)%64))&H|int64(uint64(aC)>>(uint(G)%64))))^O*(aq<<(uint(G)%64)|aq&H<<(uint(I)%64)|(aq&J<<(uint(K)%64)|aq&L<<(uint(N)%64))|(int64(uint64(aq)>>(uint(N)%64))&L|int64(uint64(aq)>>(uint(K)%64))&J|(int64(uint64(aq)>>(uint(I)%64))&H|int64(uint64(aq)>>(uint(G)%64))))), O)
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = bP & base.I32_wrap_i64(dc)
	cJ = 0
ax:
	bX = *(*int64)(unsafe.Add(a, uint32(cI+bv)))
	dd = bX ^ int64(uint64(dc)>>25)&127*72340172838076673
	a9 = (dd ^ -1) & (dd + -72340172838076673) & -9187201950435737472
ay:
	if a9 == 0 {
		goto az
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cI-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(a9)))>>3)+bv)&bP<<2+-4)))
	if l2 != eT {
		a9 = (a9 + -1) & a9
		goto ay
	}
	eU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eU == 0 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ba = *(*int64)(unsafe.Add(a, uint32(f)+24))
	bb = ba ^ db
	P = 56
	Q = 65280
	R = 40
	S = 16711680
	T = 24
	U = 4278190080
	V = 8
	aD = (bb<<(uint(P)%64) | bb&Q<<(uint(R)%64) | (bb&S<<(uint(T)%64) | bb&U<<(uint(V)%64)) | (int64(uint64(ba)>>(uint(V)%64))&U | int64(uint64(ba)>>(uint(T)%64))&S | (int64(uint64(ba)>>(uint(R)%64))&Q | int64(uint64(ba)>>(uint(P)%64))))) * -6364136223846793006
	W = aD<<(uint(P)%64) | aD&Q<<(uint(R)%64) | (aD&S<<(uint(T)%64) | aD&U<<(uint(V)%64)) | (int64(uint64(aD)>>(uint(V)%64))&U | int64(uint64(aD)>>(uint(T)%64))&S | (int64(uint64(aD)>>(uint(R)%64))&Q | int64(uint64(aD)>>(uint(P)%64)))) ^ bb*3278503208170049880
	ar = *(*int64)(unsafe.Add(a, uint32(f)+16))
	aE = (W<<(uint(P)%64) | W&Q<<(uint(R)%64) | (W&S<<(uint(T)%64) | W&U<<(uint(V)%64)) | (int64(uint64(W)>>(uint(V)%64))&U | int64(uint64(W)>>(uint(T)%64))&S | (int64(uint64(W)>>(uint(R)%64))&Q | int64(uint64(W)>>(uint(P)%64))))) * (ar ^ -1)
	de = base.I64_rotl(aE<<(uint(P)%64)|aE&Q<<(uint(R)%64)|(aE&S<<(uint(T)%64)|aE&U<<(uint(V)%64))|(int64(uint64(aE)>>(uint(V)%64))&U|int64(uint64(aE)>>(uint(T)%64))&S|(int64(uint64(aE)>>(uint(R)%64))&Q|int64(uint64(aE)>>(uint(P)%64))))^W*(ar<<(uint(P)%64)|ar&Q<<(uint(R)%64)|(ar&S<<(uint(T)%64)|ar&U<<(uint(V)%64))|(int64(uint64(ar)>>(uint(V)%64))&U|int64(uint64(ar)>>(uint(T)%64))&S|(int64(uint64(ar)>>(uint(R)%64))&Q|int64(uint64(ar)>>(uint(P)%64))))), W)
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = bQ & base.I32_wrap_i64(de)
	cL = 0
aA:
	bY = *(*int64)(unsafe.Add(a, uint32(cK+bw)))
	df = bY ^ int64(uint64(de)>>25)&127*72340172838076673
	bc = (df ^ -1) & (df + -72340172838076673) & -9187201950435737472
aB:
	if bc == 0 {
		goto aC
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cK-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bc)))>>3)+bw)&bQ<<2+-4)))
	if l2 != eV {
		bc = (bc + -1) & bc
		goto aB
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
aD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 1
	goto aD
av:
	if f == 0 {
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eY == 0 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = *(*int64)(unsafe.Add(a, uint32(f)+24))
	bh = bg ^ base.I64_extend_i32_u(l2)
	af = 56
	ag = 65280
	ah = 40
	ai = 16711680
	aj = 24
	ak = 4278190080
	al = 8
	aH = (bh<<(uint(af)%64) | bh&ag<<(uint(ah)%64) | (bh&ai<<(uint(aj)%64) | bh&ak<<(uint(al)%64)) | (int64(uint64(bg)>>(uint(al)%64))&ak | int64(uint64(bg)>>(uint(aj)%64))&ai | (int64(uint64(bg)>>(uint(ah)%64))&ag | int64(uint64(bg)>>(uint(af)%64))))) * -6364136223846793006
	am = aH<<(uint(af)%64) | aH&ag<<(uint(ah)%64) | (aH&ai<<(uint(aj)%64) | aH&ak<<(uint(al)%64)) | (int64(uint64(aH)>>(uint(al)%64))&ak | int64(uint64(aH)>>(uint(aj)%64))&ai | (int64(uint64(aH)>>(uint(ah)%64))&ag | int64(uint64(aH)>>(uint(af)%64)))) ^ bh*3278503208170049880
	at = *(*int64)(unsafe.Add(a, uint32(f)+16))
	aI = (am<<(uint(af)%64) | am&ag<<(uint(ah)%64) | (am&ai<<(uint(aj)%64) | am&ak<<(uint(al)%64)) | (int64(uint64(am)>>(uint(al)%64))&ak | int64(uint64(am)>>(uint(aj)%64))&ai | (int64(uint64(am)>>(uint(ah)%64))&ag | int64(uint64(am)>>(uint(af)%64))))) * (at ^ -1)
	di = base.I64_rotl(aI<<(uint(af)%64)|aI&ag<<(uint(ah)%64)|(aI&ai<<(uint(aj)%64)|aI&ak<<(uint(al)%64))|(int64(uint64(aI)>>(uint(al)%64))&ak|int64(uint64(aI)>>(uint(aj)%64))&ai|(int64(uint64(aI)>>(uint(ah)%64))&ag|int64(uint64(aI)>>(uint(af)%64))))^am*(at<<(uint(af)%64)|at&ag<<(uint(ah)%64)|(at&ai<<(uint(aj)%64)|at&ak<<(uint(al)%64))|(int64(uint64(at)>>(uint(al)%64))&ak|int64(uint64(at)>>(uint(aj)%64))&ai|(int64(uint64(at)>>(uint(ah)%64))&ag|int64(uint64(at)>>(uint(af)%64))))), am)
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	by = bS & base.I32_wrap_i64(di)
	cS = 0
aE:
	b0 = *(*int64)(unsafe.Add(a, uint32(cR+by)))
	dj = b0 ^ int64(uint64(di)>>25)&127*72340172838076673
	bi = (dj ^ -1) & (dj + -72340172838076673) & -9187201950435737472
aF:
	if bi == 0 {
		goto aG
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(cR-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bi)))>>3)+by)&bS<<2+-4)))
	if l2 == eZ {
		goto g
	}
	bi = (bi + -1) & bi
	goto aF
aw:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eW == 0 {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int64)(unsafe.Add(a, uint32(c)+24))
	be = bd ^ base.I64_extend_i32_u(l2)
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	aF = (be<<(uint(X)%64) | be&Y<<(uint(Z)%64) | (be&aa<<(uint(ab)%64) | be&ac<<(uint(ad)%64)) | (int64(uint64(bd)>>(uint(ad)%64))&ac | int64(uint64(bd)>>(uint(ab)%64))&aa | (int64(uint64(bd)>>(uint(Z)%64))&Y | int64(uint64(bd)>>(uint(X)%64))))) * -6364136223846793006
	ae = aF<<(uint(X)%64) | aF&Y<<(uint(Z)%64) | (aF&aa<<(uint(ab)%64) | aF&ac<<(uint(ad)%64)) | (int64(uint64(aF)>>(uint(ad)%64))&ac | int64(uint64(aF)>>(uint(ab)%64))&aa | (int64(uint64(aF)>>(uint(Z)%64))&Y | int64(uint64(aF)>>(uint(X)%64)))) ^ be*3278503208170049880
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aG = (ae<<(uint(X)%64) | ae&Y<<(uint(Z)%64) | (ae&aa<<(uint(ab)%64) | ae&ac<<(uint(ad)%64)) | (int64(uint64(ae)>>(uint(ad)%64))&ac | int64(uint64(ae)>>(uint(ab)%64))&aa | (int64(uint64(ae)>>(uint(Z)%64))&Y | int64(uint64(ae)>>(uint(X)%64))))) * (as ^ -1)
	dg = base.I64_rotl(aG<<(uint(X)%64)|aG&Y<<(uint(Z)%64)|(aG&aa<<(uint(ab)%64)|aG&ac<<(uint(ad)%64))|(int64(uint64(aG)>>(uint(ad)%64))&ac|int64(uint64(aG)>>(uint(ab)%64))&aa|(int64(uint64(aG)>>(uint(Z)%64))&Y|int64(uint64(aG)>>(uint(X)%64))))^ae*(as<<(uint(X)%64)|as&Y<<(uint(Z)%64)|(as&aa<<(uint(ab)%64)|as&ac<<(uint(ad)%64))|(int64(uint64(as)>>(uint(ad)%64))&ac|int64(uint64(as)>>(uint(ab)%64))&aa|(int64(uint64(as)>>(uint(Z)%64))&Y|int64(uint64(as)>>(uint(X)%64))))), ae)
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = bR & base.I32_wrap_i64(dg)
	cP = 0
aH:
	bZ = *(*int64)(unsafe.Add(a, uint32(cO+bx)))
	dh = bZ ^ int64(uint64(dg)>>25)&127*72340172838076673
	bf = (dh ^ -1) & (dh + -72340172838076673) & -9187201950435737472
aI:
	if bf == 0 {
		goto aJ
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cO-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bf)))>>3)+bx)&bR<<2+-4)))
	if l2 != eX {
		bf = (bf + -1) & bf
		goto aI
	}
	goto d
az:
	if bX&(bX<<1)&-9187201950435737472 != 0 {
		goto g
	}
	cN = cJ + 8
	bv = (bv + cN) & bP
	cJ = cN
	goto ax
aC:
	if bY&(bY<<1)&-9187201950435737472 != 0 {
		goto d
	}
	cM = cL + 8
	bw = (bw + cM) & bQ
	cL = cM
	goto aA
aJ:
	if bZ&(bZ<<1)&-9187201950435737472 != 0 {
		goto g
	}
	cQ = cP + 8
	bx = (bx + cQ) & bR
	cP = cQ
	goto aH
aG:
	if b0&(b0<<1)&-9187201950435737472 != 0 {
		goto d
	}
	cT = cS + 8
	by = (by + cT) & bS
	cS = cT
	goto aE
}
func Fn542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c5, b, aI, bX, bw, d, bf, c6, c7, c8, c9, da, bg, bY, db, bZ int32
	var e, dc, bh, aJ, dd, bi, de, df, aM, dg, dh, di, dj, aN, b0, dk int32
	var dl, dm, dn, aO, do, dp, dq, dr, ds, f, dt, bx, du, b1, by, dv int32
	var dw, dx, dy, b2, dz, dA, dB, dC, dD, aP, dE, dF, dG, dH, b3, b4 int32
	var dI, bz, dJ, dK, dL, b5, dM, dN, dO, dP, bj, b6, b7, b8, b9, c int32
	var ca, aK, dQ, bk, dR, dS, aQ, dT, dU, dV, dW, aR, dX, dY, dZ, d0 int32
	var aS, d1, d2, d3, d4, d5, d6, at, d7, bA, d8, cb, bB, d9, ea, eb int32
	var ec, cc, ed, ee, ef, eg, eh, aT, ei, ej, ek, el, cd, ce, bC, em int32
	var bD, cf, bl, cg, en, ch, bm, eo, ep, bn, eq, aL, er, es, ci, et int32
	var eu, ev, bE, ew, bF, cj, bo, ck, ex, cl, bp, ey, bG, cm, cn, co int32
	var bH, ez, bI, cp, bq, cq, eA, cr, br, cs, ct, cu, eB, bJ, cv, cw int32
	var bs, eC, eD, bK, cx, bt, cy, eE, cz, cA, eF, bL, cB, cC, bu, eG int32
	var cD, eH, bM, cE, bv, cF, eI, cG int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, bN, cH, cI, cJ, e4, e5, e6, e7, e8, e9, bO int64
	var cK, cL, cM, fa, fb, fc, fd, fe, ff, fg, fh, aU, aV, g, h, i int64
	var j, k, l, n, au, o, am, av, cN, bP, cO, aW, fi, fj, fk, fl int64
	var fm, bQ, cP, cQ, cR, fn, aX, aY, p, q, r, s, t, u, v, aw int64
	var w, an, ax, cS, bR, cT, aZ, a0, a1, x, y, z, A, B, C, D int64
	var ay, E, ao, az, cU, bS, cV, a2, fo, fp, fq, fr, a3, cW, a4, F int64
	var G, H, I, J, K, L, aA, N, ap, aB, cX, bT, cY, a5, a6, a7 int64
	var O, P, Q, R, S, T, U, aC, V, aq, aD, cZ, bU, c0, a8, a9 int64
	var ba, W, X, Y, Z, aa, ab, ac, aE, ad, ar, aF, c1, bV, c2, bb int64
	var bc, bd, ae, af, ag, ah, ai, aj, ak, aG, al, as, aH, c3, bW, c4 int64
	var be int64
	c5 = m.G0
	b = c5 - 240
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	bX = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if l1 != 0 {
		goto h
	}
	if l2 != 0 {
		goto h
	}
	if bX != 0 {
		goto h
	}
	if aI == 0 {
		goto x
	}
h:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = m.Env.PyObject_Hash(m, bw)
	a = m.M
	if d != -1 {
		goto y
	}
	bf = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bf == 0 {
		goto z
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[0])))
	if c8 == 2 {
		goto A
	}
	Fn187(m, b+239)
	a = m.M
A:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	if c7 == da {
		goto B
	}
	bg = b + 200
	bY = 0
	db = m.G0
	bZ = 48
	e = db - bZ
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bY)
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(dc)
	Fn3039(m, e+36, e+47)
	a = m.M
	eJ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(bg)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(bg)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(bg))) = eM
	m.G0 = e + bZ
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bh = b + 200
	eN = *(*int64)(unsafe.Add(a, uint32(bh)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(bh)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eQ
a:
	m.G0 = b + 240
	return
b:
	if bX == 0 {
		goto e
	}
	ca = l4 + 160
	aK = *(*int32)(unsafe.Add(a, uint32(ca)))
	dQ = m.G15
	if aK == dQ {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+87)))
	if dR&32 != 0 {
		goto D
	}
	dS = m.G14
	aQ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < aQ {
		aR = bk
		goto i
	}
	dT = m.G14
	*(*int32)(unsafe.Add(a, uint32(dT))) = aQ + 1
	if aQ == 1073741823 {
		aR = bk
		goto i
	}
	dU = m.G14
	*(*int32)(unsafe.Add(a, uint32(dU))) = aQ
	if aQ != 0 {
		aR = bk
		goto i
	}
	dV = m.G14
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aR = dW
i:
	dX = m.G22
	if aR == dX {
		goto r
	}
	dY = m.G22
	dZ = m.Env.PyType_IsSubtype(m, aR, dY)
	a = m.M
	if dZ != 0 {
		goto r
	}
	d0 = m.G22
	aS = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741824 <= aS {
		goto j
	}
	d1 = m.G22
	*(*int32)(unsafe.Add(a, uint32(d1))) = aS + 1
	if aS == 1073741823 {
		goto j
	}
	d2 = m.G22
	*(*int32)(unsafe.Add(a, uint32(d2))) = aS
	if aS != 0 {
		goto j
	}
	d3 = m.G22
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
j:
	Fn767(m, b+152, ca, l3)
	a = m.M
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if d4 == 0 {
		goto E
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	if c == 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	if cu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
F:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn193(m, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aJ = 0
	if aI == aJ {
		c = aJ
		goto b
	}
	dd = m.G15
	if aI == dd {
		c = aJ
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+87)))
	if de&32 != 0 {
		goto G
	}
	df = m.G14
	aM = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aM {
		aN = bi
		goto k
	}
	dg = m.G14
	*(*int32)(unsafe.Add(a, uint32(dg))) = aM + 1
	if aM == 1073741823 {
		aN = bi
		goto k
	}
	dh = m.G14
	*(*int32)(unsafe.Add(a, uint32(dh))) = aM
	if aM != 0 {
		aN = bi
		goto k
	}
	di = m.G14
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aN = dj
k:
	b0 = l4 + 164
	dk = m.G22
	if aN == dk {
		goto s
	}
	dl = m.G22
	dm = m.Env.PyType_IsSubtype(m, aN, dl)
	a = m.M
	if dm != 0 {
		goto s
	}
	dn = m.G22
	aO = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741824 <= aO {
		goto l
	}
	do = m.G22
	*(*int32)(unsafe.Add(a, uint32(do))) = aO + 1
	if aO == 1073741823 {
		goto l
	}
	dp = m.G22
	*(*int32)(unsafe.Add(a, uint32(dp))) = aO
	if aO != 0 {
		goto l
	}
	dq = m.G22
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
l:
	Fn767(m, b+80, b0, l3)
	a = m.M
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if dr == 0 {
		goto H
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
z:
	Fn189(m, b+200)
	a = m.M
	goto C
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
H:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	switch dP {
	case 0:
		c = aJ
		goto b
	default:
	case 2:
		goto I
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0))) = b9
	goto a
s:
	dI = m.Env.PySet_Contains(m, aI, bw)
	a = m.M
	switch dI {
	case 0:
		goto J
	case 1:
		goto t
	default:
	}
	Fn286(m, b+152)
	a = m.M
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if eZ != 1 {
		goto K
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = e3
L:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+102)) = bN
	cH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
G:
	Fn768(m, b+152, aI, bw)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ds == 1 {
		eV = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eV
		eW = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eW
		eX = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eX
		eY = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f == 0 {
		c = aJ
		goto b
	}
	dt = m.G28
	bx = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < bx {
		by = bx
		goto M
	}
	du = m.G28
	b1 = bx + 1
	*(*int32)(unsafe.Add(a, uint32(du))) = b1
	by = b1
M:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[2])))
	if 0 < dw {
		goto N
	}
	dx = m.G28
	Fn224(m, dx)
	a = m.M
m:
	dA = m.G28
	if f == dA {
		goto u
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dC = m.G18
	if dB == dC {
		goto O
	}
	dD = m.G18
	aP = *(*int32)(unsafe.Add(a, uint32(dD)))
	if aP <= 1073741823 {
		goto P
	}
	c = f
	goto b
N:
	if 1073741823 < by {
		goto m
	}
	dy = m.G28
	b2 = by + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = b2
	if b2 != 0 {
		goto m
	}
	dz = m.G28
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto m
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
O:
	dH = m.G19
	if f == dH {
		goto u
	}
	c = f
	goto b
P:
	dE = m.G18
	*(*int32)(unsafe.Add(a, uint32(dE))) = aP + 1
	if aP == 1073741823 {
		c = f
		goto b
	}
	dF = m.G18
	*(*int32)(unsafe.Add(a, uint32(dF))) = aP
	if aP != 0 {
		c = f
		goto b
	}
	dG = m.G18
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	c = f
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
J:
	bz = m.G1
	e4 = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = e4
	dJ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 239
	if dJ != 2 {
		goto Q
	}
	b5 = bz + 504252
R:
	dM = *(*int32)(unsafe.Add(a, uint32(b0)))
	dN = *(*int32)(unsafe.Add(a, uint32(b5)))
	dO = m.Env.PySet_Contains(m, dM, dN)
	a = m.M
	switch dO {
	case 0:
		c = aJ
		goto b
	case 1:
		goto t
	default:
	}
	Fn286(m, b+152)
	a = m.M
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if e5 != 1 {
		goto S
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = e9
T:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+102)) = bO
	cK = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	cM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cM
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cL
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
K:
	Fn189(m, b)
	a = m.M
	goto L
Q:
	dK = m.G1
	dL = Fn272(m, dK+504248, b+152)
	a = m.M
	b5 = dL
	goto R
S:
	Fn189(m, b)
	a = m.M
	goto T
I:
	bj = m.Env.Malloc(m, int32(8))
	a = m.M
	if bj == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = 41
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bj
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b7
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(l0))) = b7
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bj))) = b8 + 42603
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b8 + 493472
	goto a
e:
	if c == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
V:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
E:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	switch ey {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
r:
	eo = *(*int32)(unsafe.Add(a, uint32(l3)))
	ep = m.Env.PySet_Contains(m, aK, eo)
	a = m.M
	switch ep {
	case 0:
		goto Y
	case 1:
		goto v
	default:
	}
	Fn286(m, b+152)
	a = m.M
	fi = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if fi != 1 {
		goto Z
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fm
aa:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	cP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+6)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+14)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = bQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = cR
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cR
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cQ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
D:
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn768(m, b+152, aK, d5)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if d6 == 1 {
		fe = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fe
		ff = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ff
		fg = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fg
		fh = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fh
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if at == 0 {
		goto ab
	}
	d7 = m.G28
	bA = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bA {
		bB = bA
		goto ac
	}
	d8 = m.G28
	cb = bA + 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = cb
	bB = cb
ac:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[2])))
	if 0 < ea {
		goto ad
	}
	eb = m.G28
	Fn224(m, eb)
	a = m.M
n:
	ee = m.G28
	if at == ee {
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eg = m.G18
	if ef == eg {
		goto ae
	}
	eh = m.G18
	aT = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < aT {
		goto f
	}
	ei = m.G18
	*(*int32)(unsafe.Add(a, uint32(ei))) = aT + 1
	if aT == 1073741823 {
		goto f
	}
	ej = m.G18
	*(*int32)(unsafe.Add(a, uint32(ej))) = aT
	if aT != 0 {
		goto f
	}
	ek = m.G18
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	goto f
ab:
	bC = 0
	if l1 == bC {
		bm = bC
		goto o
	}
	em = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if em == 0 {
		bm = bC
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aV = aU ^ base.I64_extend_i32_u(d)
	g = 56
	h = 65280
	i = 40
	j = 16711680
	k = 24
	l = 4278190080
	n = 8
	au = (aV<<(uint(g)%64) | aV&h<<(uint(i)%64) | (aV&j<<(uint(k)%64) | aV&l<<(uint(n)%64)) | (int64(uint64(aU)>>(uint(n)%64))&l | int64(uint64(aU)>>(uint(k)%64))&j | (int64(uint64(aU)>>(uint(i)%64))&h | int64(uint64(aU)>>(uint(g)%64))))) * -6364136223846793006
	o = au<<(uint(g)%64) | au&h<<(uint(i)%64) | (au&j<<(uint(k)%64) | au&l<<(uint(n)%64)) | (int64(uint64(au)>>(uint(n)%64))&l | int64(uint64(au)>>(uint(k)%64))&j | (int64(uint64(au)>>(uint(i)%64))&h | int64(uint64(au)>>(uint(g)%64)))) ^ aV*3278503208170049880
	am = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	av = (o<<(uint(g)%64) | o&h<<(uint(i)%64) | (o&j<<(uint(k)%64) | o&l<<(uint(n)%64)) | (int64(uint64(o)>>(uint(n)%64))&l | int64(uint64(o)>>(uint(k)%64))&j | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))))) * (am ^ -1)
	cN = base.I64_rotl(av<<(uint(g)%64)|av&h<<(uint(i)%64)|(av&j<<(uint(k)%64)|av&l<<(uint(n)%64))|(int64(uint64(av)>>(uint(n)%64))&l|int64(uint64(av)>>(uint(k)%64))&j|(int64(uint64(av)>>(uint(i)%64))&h|int64(uint64(av)>>(uint(g)%64))))^o*(am<<(uint(g)%64)|am&h<<(uint(i)%64)|(am&j<<(uint(k)%64)|am&l<<(uint(n)%64))|(int64(uint64(am)>>(uint(n)%64))&l|int64(uint64(am)>>(uint(k)%64))&j|(int64(uint64(am)>>(uint(i)%64))&h|int64(uint64(am)>>(uint(g)%64))))), o)
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = bD & base.I32_wrap_i64(cN)
	cg = 0
af:
	bP = *(*int64)(unsafe.Add(a, uint32(cf+bl)))
	cO = bP ^ int64(uint64(cN)>>25)&127*72340172838076673
	aW = (cO ^ -1) & (cO + -72340172838076673) & -9187201950435737472
ag:
	if aW == 0 {
		goto ah
	}
	en = *(*int32)(unsafe.Add(a, uint32(cf-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(aW)))>>3)+bl)&bD<<2+-4)))
	if d != en {
		aW = (aW + -1) & aW
		goto ag
	}
	bm = 1
o:
	if bm != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ad:
	if 1073741823 < bB {
		goto n
	}
	ec = m.G28
	cc = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = cc
	if cc != 0 {
		goto n
	}
	ed = m.G28
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	goto n
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	cd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cd {
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ce
	if ce != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto a
ae:
	el = m.G19
	if at != el {
		goto f
	}
	goto w
ah:
	if bP&(bP<<1)&-9187201950435737472 != 0 {
		bm = 0
		goto o
	}
	ch = cg + 8
	bl = (bl + ch) & bD
	cg = ch
	goto af
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
Y:
	bn = m.G1
	eq = m.G0
	aL = eq - 16
	m.G0 = aL
	fn = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(aL)+4)) = fn
	er = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aL + 15
	if er != 2 {
		goto ai
	}
	ci = bn + 504268
aj:
	m.G0 = aL + 16
	et = *(*int32)(unsafe.Add(a, uint32(ci)))
	Fn466(m, b+152, aK, et)
	a = m.M
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if eu != 0 {
		goto V
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if ev != 0 {
		goto v
	}
	bE = 0
	if l1 == bE {
		bp = bE
		goto p
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ew == 0 {
		bp = bE
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aY = aX ^ base.I64_extend_i32_u(d)
	p = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	u = 4278190080
	v = 8
	aw = (aY<<(uint(p)%64) | aY&q<<(uint(r)%64) | (aY&s<<(uint(t)%64) | aY&u<<(uint(v)%64)) | (int64(uint64(aX)>>(uint(v)%64))&u | int64(uint64(aX)>>(uint(t)%64))&s | (int64(uint64(aX)>>(uint(r)%64))&q | int64(uint64(aX)>>(uint(p)%64))))) * -6364136223846793006
	w = aw<<(uint(p)%64) | aw&q<<(uint(r)%64) | (aw&s<<(uint(t)%64) | aw&u<<(uint(v)%64)) | (int64(uint64(aw)>>(uint(v)%64))&u | int64(uint64(aw)>>(uint(t)%64))&s | (int64(uint64(aw)>>(uint(r)%64))&q | int64(uint64(aw)>>(uint(p)%64)))) ^ aY*3278503208170049880
	an = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ax = (w<<(uint(p)%64) | w&q<<(uint(r)%64) | (w&s<<(uint(t)%64) | w&u<<(uint(v)%64)) | (int64(uint64(w)>>(uint(v)%64))&u | int64(uint64(w)>>(uint(t)%64))&s | (int64(uint64(w)>>(uint(r)%64))&q | int64(uint64(w)>>(uint(p)%64))))) * (an ^ -1)
	cS = base.I64_rotl(ax<<(uint(p)%64)|ax&q<<(uint(r)%64)|(ax&s<<(uint(t)%64)|ax&u<<(uint(v)%64))|(int64(uint64(ax)>>(uint(v)%64))&u|int64(uint64(ax)>>(uint(t)%64))&s|(int64(uint64(ax)>>(uint(r)%64))&q|int64(uint64(ax)>>(uint(p)%64))))^w*(an<<(uint(p)%64)|an&q<<(uint(r)%64)|(an&s<<(uint(t)%64)|an&u<<(uint(v)%64))|(int64(uint64(an)>>(uint(v)%64))&u|int64(uint64(an)>>(uint(t)%64))&s|(int64(uint64(an)>>(uint(r)%64))&q|int64(uint64(an)>>(uint(p)%64))))), w)
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = bF & base.I32_wrap_i64(cS)
	ck = 0
ak:
	bR = *(*int64)(unsafe.Add(a, uint32(cj+bo)))
	cT = bR ^ int64(uint64(cS)>>25)&127*72340172838076673
	aZ = (cT ^ -1) & (cT + -72340172838076673) & -9187201950435737472
al:
	if aZ == 0 {
		goto am
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cj-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(aZ)))>>3)+bo)&bF<<2+-4)))
	if d != ex {
		aZ = (aZ + -1) & aZ
		goto al
	}
	bp = 1
p:
	if bp != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
Z:
	Fn189(m, b+120)
	a = m.M
	goto aa
ai:
	es = Fn272(m, bn+504264, aL)
	a = m.M
	ci = es
	goto aj
am:
	if bR&(bR<<1)&-9187201950435737472 != 0 {
		bp = 0
		goto p
	}
	cl = ck + 8
	bo = (bo + cl) & bF
	ck = cl
	goto ak
W:
	bH = 0
	if l1 == bH {
		br = bH
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ez == 0 {
		br = bH
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	a1 = a0 ^ base.I64_extend_i32_u(d)
	x = 56
	y = 65280
	z = 40
	A = 16711680
	B = 24
	C = 4278190080
	D = 8
	ay = (a1<<(uint(x)%64) | a1&y<<(uint(z)%64) | (a1&A<<(uint(B)%64) | a1&C<<(uint(D)%64)) | (int64(uint64(a0)>>(uint(D)%64))&C | int64(uint64(a0)>>(uint(B)%64))&A | (int64(uint64(a0)>>(uint(z)%64))&y | int64(uint64(a0)>>(uint(x)%64))))) * -6364136223846793006
	E = ay<<(uint(x)%64) | ay&y<<(uint(z)%64) | (ay&A<<(uint(B)%64) | ay&C<<(uint(D)%64)) | (int64(uint64(ay)>>(uint(D)%64))&C | int64(uint64(ay)>>(uint(B)%64))&A | (int64(uint64(ay)>>(uint(z)%64))&y | int64(uint64(ay)>>(uint(x)%64)))) ^ a1*3278503208170049880
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	az = (E<<(uint(x)%64) | E&y<<(uint(z)%64) | (E&A<<(uint(B)%64) | E&C<<(uint(D)%64)) | (int64(uint64(E)>>(uint(D)%64))&C | int64(uint64(E)>>(uint(B)%64))&A | (int64(uint64(E)>>(uint(z)%64))&y | int64(uint64(E)>>(uint(x)%64))))) * (ao ^ -1)
	cU = base.I64_rotl(az<<(uint(x)%64)|az&y<<(uint(z)%64)|(az&A<<(uint(B)%64)|az&C<<(uint(D)%64))|(int64(uint64(az)>>(uint(D)%64))&C|int64(uint64(az)>>(uint(B)%64))&A|(int64(uint64(az)>>(uint(z)%64))&y|int64(uint64(az)>>(uint(x)%64))))^E*(ao<<(uint(x)%64)|ao&y<<(uint(z)%64)|(ao&A<<(uint(B)%64)|ao&C<<(uint(D)%64))|(int64(uint64(ao)>>(uint(D)%64))&C|int64(uint64(ao)>>(uint(B)%64))&A|(int64(uint64(ao)>>(uint(z)%64))&y|int64(uint64(ao)>>(uint(x)%64))))), E)
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = bI & base.I32_wrap_i64(cU)
	cq = 0
an:
	bS = *(*int64)(unsafe.Add(a, uint32(cp+bq)))
	cV = bS ^ int64(uint64(cU)>>25)&127*72340172838076673
	a2 = (cV ^ -1) & (cV + -72340172838076673) & -9187201950435737472
ao:
	if a2 == 0 {
		goto ap
	}
	eA = *(*int32)(unsafe.Add(a, uint32(cp-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(a2)))>>3)+bq)&bI<<2+-4)))
	if d != eA {
		a2 = (a2 + -1) & a2
		goto ao
	}
	br = 1
q:
	if br != 0 {
		goto e
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0))) = cs
	goto c
X:
	bG = Fn289(m, 4, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = 41
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(bG))) = cm + 42644
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cm + 493472
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bG
	co = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(l0))) = co
	goto c
ap:
	if bS&(bS<<1)&-9187201950435737472 != 0 {
		br = 0
		goto q
	}
	cr = cq + 8
	bq = (bq + cr) & bI
	cq = cr
	goto an
U:
	if l1 == 0 {
		goto aq
	}
	if l2 == 0 {
		goto ar
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if eB == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	cW = base.I64_extend_i32_u(d)
	a4 = a3 ^ cW
	F = 56
	G = 65280
	H = 40
	I = 16711680
	J = 24
	K = 4278190080
	L = 8
	aA = (a4<<(uint(F)%64) | a4&G<<(uint(H)%64) | (a4&I<<(uint(J)%64) | a4&K<<(uint(L)%64)) | (int64(uint64(a3)>>(uint(L)%64))&K | int64(uint64(a3)>>(uint(J)%64))&I | (int64(uint64(a3)>>(uint(H)%64))&G | int64(uint64(a3)>>(uint(F)%64))))) * -6364136223846793006
	N = aA<<(uint(F)%64) | aA&G<<(uint(H)%64) | (aA&I<<(uint(J)%64) | aA&K<<(uint(L)%64)) | (int64(uint64(aA)>>(uint(L)%64))&K | int64(uint64(aA)>>(uint(J)%64))&I | (int64(uint64(aA)>>(uint(H)%64))&G | int64(uint64(aA)>>(uint(F)%64)))) ^ a4*3278503208170049880
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aB = (N<<(uint(F)%64) | N&G<<(uint(H)%64) | (N&I<<(uint(J)%64) | N&K<<(uint(L)%64)) | (int64(uint64(N)>>(uint(L)%64))&K | int64(uint64(N)>>(uint(J)%64))&I | (int64(uint64(N)>>(uint(H)%64))&G | int64(uint64(N)>>(uint(F)%64))))) * (ap ^ -1)
	cX = base.I64_rotl(aB<<(uint(F)%64)|aB&G<<(uint(H)%64)|(aB&I<<(uint(J)%64)|aB&K<<(uint(L)%64))|(int64(uint64(aB)>>(uint(L)%64))&K|int64(uint64(aB)>>(uint(J)%64))&I|(int64(uint64(aB)>>(uint(H)%64))&G|int64(uint64(aB)>>(uint(F)%64))))^N*(ap<<(uint(F)%64)|ap&G<<(uint(H)%64)|(ap&I<<(uint(J)%64)|ap&K<<(uint(L)%64))|(int64(uint64(ap)>>(uint(L)%64))&K|int64(uint64(ap)>>(uint(J)%64))&I|(int64(uint64(ap)>>(uint(H)%64))&G|int64(uint64(ap)>>(uint(F)%64))))), N)
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = 0
	bs = bJ & base.I32_wrap_i64(cX)
as:
	bT = *(*int64)(unsafe.Add(a, uint32(cv+bs)))
	cY = bT ^ int64(uint64(cX)>>25)&127*72340172838076673
	a5 = (cY ^ -1) & (cY + -72340172838076673) & -9187201950435737472
at:
	if a5 == 0 {
		goto au
	}
	eC = *(*int32)(unsafe.Add(a, uint32(cv-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(a5)))>>3)+bs)&bJ<<2+-4)))
	if d != eC {
		a5 = (a5 + -1) & a5
		goto at
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if eD == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	a7 = a6 ^ cW
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	S = 24
	T = 4278190080
	U = 8
	aC = (a7<<(uint(O)%64) | a7&P<<(uint(Q)%64) | (a7&R<<(uint(S)%64) | a7&T<<(uint(U)%64)) | (int64(uint64(a6)>>(uint(U)%64))&T | int64(uint64(a6)>>(uint(S)%64))&R | (int64(uint64(a6)>>(uint(Q)%64))&P | int64(uint64(a6)>>(uint(O)%64))))) * -6364136223846793006
	V = aC<<(uint(O)%64) | aC&P<<(uint(Q)%64) | (aC&R<<(uint(S)%64) | aC&T<<(uint(U)%64)) | (int64(uint64(aC)>>(uint(U)%64))&T | int64(uint64(aC)>>(uint(S)%64))&R | (int64(uint64(aC)>>(uint(Q)%64))&P | int64(uint64(aC)>>(uint(O)%64)))) ^ a7*3278503208170049880
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	aD = (V<<(uint(O)%64) | V&P<<(uint(Q)%64) | (V&R<<(uint(S)%64) | V&T<<(uint(U)%64)) | (int64(uint64(V)>>(uint(U)%64))&T | int64(uint64(V)>>(uint(S)%64))&R | (int64(uint64(V)>>(uint(Q)%64))&P | int64(uint64(V)>>(uint(O)%64))))) * (aq ^ -1)
	cZ = base.I64_rotl(aD<<(uint(O)%64)|aD&P<<(uint(Q)%64)|(aD&R<<(uint(S)%64)|aD&T<<(uint(U)%64))|(int64(uint64(aD)>>(uint(U)%64))&T|int64(uint64(aD)>>(uint(S)%64))&R|(int64(uint64(aD)>>(uint(Q)%64))&P|int64(uint64(aD)>>(uint(O)%64))))^V*(aq<<(uint(O)%64)|aq&P<<(uint(Q)%64)|(aq&R<<(uint(S)%64)|aq&T<<(uint(U)%64))|(int64(uint64(aq)>>(uint(U)%64))&T|int64(uint64(aq)>>(uint(S)%64))&R|(int64(uint64(aq)>>(uint(Q)%64))&P|int64(uint64(aq)>>(uint(O)%64))))), V)
	cx = *(*int32)(unsafe.Add(a, uint32(l2)))
	bt = bK & base.I32_wrap_i64(cZ)
	cy = 0
av:
	bU = *(*int64)(unsafe.Add(a, uint32(cx+bt)))
	c0 = bU ^ int64(uint64(cZ)>>25)&127*72340172838076673
	a8 = (c0 ^ -1) & (c0 + -72340172838076673) & -9187201950435737472
aw:
	if a8 == 0 {
		goto ax
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cx-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(a8)))>>3)+bt)&bK<<2+-4)))
	if d != eE {
		a8 = (a8 + -1) & a8
		goto aw
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
ay:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 1
	goto ay
aq:
	if l2 == 0 {
		goto d
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if eH == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	bd = bc ^ base.I64_extend_i32_u(d)
	ae = 56
	af = 65280
	ag = 40
	ah = 16711680
	ai = 24
	aj = 4278190080
	ak = 8
	aG = (bd<<(uint(ae)%64) | bd&af<<(uint(ag)%64) | (bd&ah<<(uint(ai)%64) | bd&aj<<(uint(ak)%64)) | (int64(uint64(bc)>>(uint(ak)%64))&aj | int64(uint64(bc)>>(uint(ai)%64))&ah | (int64(uint64(bc)>>(uint(ag)%64))&af | int64(uint64(bc)>>(uint(ae)%64))))) * -6364136223846793006
	al = aG<<(uint(ae)%64) | aG&af<<(uint(ag)%64) | (aG&ah<<(uint(ai)%64) | aG&aj<<(uint(ak)%64)) | (int64(uint64(aG)>>(uint(ak)%64))&aj | int64(uint64(aG)>>(uint(ai)%64))&ah | (int64(uint64(aG)>>(uint(ag)%64))&af | int64(uint64(aG)>>(uint(ae)%64)))) ^ bd*3278503208170049880
	as = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	aH = (al<<(uint(ae)%64) | al&af<<(uint(ag)%64) | (al&ah<<(uint(ai)%64) | al&aj<<(uint(ak)%64)) | (int64(uint64(al)>>(uint(ak)%64))&aj | int64(uint64(al)>>(uint(ai)%64))&ah | (int64(uint64(al)>>(uint(ag)%64))&af | int64(uint64(al)>>(uint(ae)%64))))) * (as ^ -1)
	c3 = base.I64_rotl(aH<<(uint(ae)%64)|aH&af<<(uint(ag)%64)|(aH&ah<<(uint(ai)%64)|aH&aj<<(uint(ak)%64))|(int64(uint64(aH)>>(uint(ak)%64))&aj|int64(uint64(aH)>>(uint(ai)%64))&ah|(int64(uint64(aH)>>(uint(ag)%64))&af|int64(uint64(aH)>>(uint(ae)%64))))^al*(as<<(uint(ae)%64)|as&af<<(uint(ag)%64)|(as&ah<<(uint(ai)%64)|as&aj<<(uint(ak)%64))|(int64(uint64(as)>>(uint(ak)%64))&aj|int64(uint64(as)>>(uint(ai)%64))&ah|(int64(uint64(as)>>(uint(ag)%64))&af|int64(uint64(as)>>(uint(ae)%64))))), al)
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	bv = bM & base.I32_wrap_i64(c3)
	cF = 0
az:
	bW = *(*int64)(unsafe.Add(a, uint32(cE+bv)))
	c4 = bW ^ int64(uint64(c3)>>25)&127*72340172838076673
	be = (c4 ^ -1) & (c4 + -72340172838076673) & -9187201950435737472
aA:
	if be == 0 {
		goto aB
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cE-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(be)))>>3)+bv)&bM<<2+-4)))
	if d == eI {
		goto g
	}
	be = (be + -1) & be
	goto aA
ar:
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if eF == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ba = a9 ^ base.I64_extend_i32_u(d)
	W = 56
	X = 65280
	Y = 40
	Z = 16711680
	aa = 24
	ab = 4278190080
	ac = 8
	aE = (ba<<(uint(W)%64) | ba&X<<(uint(Y)%64) | (ba&Z<<(uint(aa)%64) | ba&ab<<(uint(ac)%64)) | (int64(uint64(a9)>>(uint(ac)%64))&ab | int64(uint64(a9)>>(uint(aa)%64))&Z | (int64(uint64(a9)>>(uint(Y)%64))&X | int64(uint64(a9)>>(uint(W)%64))))) * -6364136223846793006
	ad = aE<<(uint(W)%64) | aE&X<<(uint(Y)%64) | (aE&Z<<(uint(aa)%64) | aE&ab<<(uint(ac)%64)) | (int64(uint64(aE)>>(uint(ac)%64))&ab | int64(uint64(aE)>>(uint(aa)%64))&Z | (int64(uint64(aE)>>(uint(Y)%64))&X | int64(uint64(aE)>>(uint(W)%64)))) ^ ba*3278503208170049880
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aF = (ad<<(uint(W)%64) | ad&X<<(uint(Y)%64) | (ad&Z<<(uint(aa)%64) | ad&ab<<(uint(ac)%64)) | (int64(uint64(ad)>>(uint(ac)%64))&ab | int64(uint64(ad)>>(uint(aa)%64))&Z | (int64(uint64(ad)>>(uint(Y)%64))&X | int64(uint64(ad)>>(uint(W)%64))))) * (ar ^ -1)
	c1 = base.I64_rotl(aF<<(uint(W)%64)|aF&X<<(uint(Y)%64)|(aF&Z<<(uint(aa)%64)|aF&ab<<(uint(ac)%64))|(int64(uint64(aF)>>(uint(ac)%64))&ab|int64(uint64(aF)>>(uint(aa)%64))&Z|(int64(uint64(aF)>>(uint(Y)%64))&X|int64(uint64(aF)>>(uint(W)%64))))^ad*(ar<<(uint(W)%64)|ar&X<<(uint(Y)%64)|(ar&Z<<(uint(aa)%64)|ar&ab<<(uint(ac)%64))|(int64(uint64(ar)>>(uint(ac)%64))&ab|int64(uint64(ar)>>(uint(aa)%64))&Z|(int64(uint64(ar)>>(uint(Y)%64))&X|int64(uint64(ar)>>(uint(W)%64))))), ad)
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = 0
	bu = bL & base.I32_wrap_i64(c1)
aC:
	bV = *(*int64)(unsafe.Add(a, uint32(cB+bu)))
	c2 = bV ^ int64(uint64(c1)>>25)&127*72340172838076673
	bb = (c2 ^ -1) & (c2 + -72340172838076673) & -9187201950435737472
aD:
	if bb == 0 {
		goto aE
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cB-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bb)))>>3)+bu)&bL<<2+-4)))
	if d != eG {
		bb = (bb + -1) & bb
		goto aD
	}
	goto d
au:
	if bT&(bT<<1)&-9187201950435737472 != 0 {
		goto g
	}
	cA = cw + 8
	cw = cA
	bs = (bs + cA) & bJ
	goto as
ax:
	if bU&(bU<<1)&-9187201950435737472 != 0 {
		goto d
	}
	cz = cy + 8
	bt = (bt + cz) & bK
	cy = cz
	goto av
aE:
	if bV&(bV<<1)&-9187201950435737472 != 0 {
		goto g
	}
	cD = cC + 8
	cC = cD
	bu = (bu + cD) & bL
	goto aC
aB:
	if bW&(bW<<1)&-9187201950435737472 != 0 {
		goto d
	}
	cG = cF + 8
	bv = (bv + cG) & bM
	cF = cG
	goto az
}
func Fn781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var q, b, r, g, e, h, s, i, t, c, u, j, k, v, l, w int32
	var d, x int32
	var f, n, o, p int64
	q = m.G0
	b = q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	r = m.G1
	if l0&1 != 0 {
		g = 211880
	} else {
		g = 76198
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + g
	if l5 == 0 {
		j = m.G2
		o = 32
		p = base.I64_extend_i32_u(j+28) << (uint(o) % 64)
		k = 8
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = p | base.I64_extend_i32_u(b+k)
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = p | base.I64_extend_i32_u(b)
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(j+k)<<(uint(o)%64) | base.I64_extend_i32_u(b+16)
		v = m.G1
		l = 32
		w = m.G0
		d = w - l
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + l
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = v + 2585
		x = 1
		*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(x)
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = l7
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
		Fn2771(m, d+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
		e = m.G2
		f = 32
		n = base.I64_extend_i32_u(e+28) << (uint(f) % 64)
		h = 8
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = n | base.I64_extend_i32_u(b+h)
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = n | base.I64_extend_i32_u(b)
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(e+73)<<(uint(f)%64) | base.I64_extend_i32_u(b+24)
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(e+h)<<(uint(f)%64) | base.I64_extend_i32_u(b+16)
		s = m.G1
		i = 32
		t = m.G0
		c = t - i
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + i
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 2640
		u = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(u)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = l7
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
		Fn2771(m, c+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, u, Q, c, g, v, w, R, x, y, z, A, B, C, S int32
	var T, D, h, E, U, F, G, H, I, V, i, J, W, X, j, K int32
	var Y, k, Z, aa, l, ab, ac, n, ad, ae, o, af, ag, p int32
	var d, e, L, q, f, r, ah, s, N, ai, t, O int64
	P = m.G0
	b = P - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u&33554432 != 0 {
		goto b
	}
	if u&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 32
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(d) < 1000 {
		h = 20
		f = d
		goto d
	}
	g = 20
	e = d
e:
	v = c + 12 + g
	w = -4
	R = m.G1
	x = R + 489720
	L = 10000
	q = base.I64_div_u_s(e, L)
	y = base.I32_wrap_i64(e - q*L)
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	C = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(x+B<<(uint(C)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(x+(y-B*A)&z<<(uint(C)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+-2))) = uint16(T)
	D = g + w
	if 9999999 < uint64(e) {
		g = D
		e = q
		goto e
	}
	h = D
	f = q
d:
	if uint64(f) <= 9 {
		i = h
		r = f
		goto f
	}
	E = h + -2
	U = m.G1
	F = base.I32_wrap_i64(f)
	G = 65535
	H = 100
	I = base.I32_div_u_s(F&G, H)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U+489720+(F-I*H)&G<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+E))) = uint16(V)
	i = E
	r = base.I64_extend_i32_u(I)
f:
	if d == 0 {
		goto g
	}
	if r == 0 {
		j = i
		goto h
	}
g:
	J = i + -1
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+489720+base.I32_wrap_i64(r)<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+12+J))) = uint8(X)
	j = J
h:
	K = 1
	Y = Fn786(m, l1, K, K, 0, c+12+j, 20-j)
	a = m.M
	m.G0 = c + 32
	p = Y
a:
	m.G0 = b + 16
	return p
c:
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = 17
	t = ai
i:
	ad = m.G1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+85823+base.I32_wrap_i64(t)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+n+-2))) = uint8(ae)
	o = n + -1
	O = int64(uint64(t) >> 4)
	if O != 0 {
		n = o
		t = O
		goto i
	}
	af = m.G1
	ag = Fn786(m, l1, 1, af+476257, 2, b+o+-1, 17-o)
	a = m.M
	p = ag
	goto a
b:
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	k = 17
	s = ah
j:
	Z = m.G1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+477012+base.I32_wrap_i64(s)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+k+-2))) = uint8(aa)
	l = k + -1
	N = int64(uint64(s) >> 4)
	if N != 0 {
		k = l
		s = N
		goto j
	}
	ab = m.G1
	ac = Fn786(m, l1, 1, ab+476257, 2, b+l+-1, 17-l)
	a = m.M
	p = ac
	goto a
}
func Fn1022(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, o, p, q, g, O, r, e, s, t, u, v, w, x, h int32
	var y, z, A, B, C, D, i, E, F, G, H, I, J, c, j, P int32
	var K, L, n, d, k, f, l int32
	N = m.G0
	b = N - 384
	m.G0 = b
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, b, l1, l2)
e:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l2))) = uint8(o)
	p = (b + 3) & -4
	if p == b {
		e = o
		goto f
	}
	q = p - b
	g = 0
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	if O == 0 {
		L = g
		goto c
	}
	r = g + 1
	if q != r {
		g = r
		goto g
	}
	e = q
f:
	s = l2 + 1
	t = 16843008
	u = b + e
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(u+4)))
	x = -2139062144
	if (t-v|v)&(t-w|w)&x == x {
		goto h
	}
	c = e
a:
	if s == c {
		goto d
	}
	j = 0
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+j))))
	if P == 0 {
		goto j
	}
	K = j + 1
	if s-c != K {
		j = K
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
k:
	m.G0 = b + 384
	return
c:
	if L != l2 {
		goto d
	}
	n = m.Env.Getenv(m, b)
	a = m.M
	if n != 0 {
		goto l
	}
	f = -1
	l = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto k
h:
	h = e | 8
	y = l2 + -7
	if uint32(y) < uint32(h) {
		c = h
		goto a
	}
	z = 16843008
	A = b + h
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(A+4)))
	D = -2139062144
	if (z-B|B)&(z-C|C)&D != D {
		c = h
		goto a
	}
	i = e | 16
	if uint32(y) < uint32(i) {
		c = i
		goto a
	}
	E = 16843008
	F = b + i
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(F+4)))
	I = -2139062144
	if (E-G|G)&(E-H|H)&I == I {
		goto m
	}
	J = i
n:
	c = J
	goto a
m:
	J = e | 24
	goto n
j:
	L = j + c
	goto c
o:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d = m.Env.Strlen(m, n)
	a = m.M
	if d == 0 {
		f = 0
		l = 1
		goto b
	}
	k = m.Env.Malloc(m, d)
	a = m.M
	if k == 0 {
		goto o
	}
	if d == 0 {
		f = d
		l = k
		goto b
	}
	base.MemoryCopy(m, k, n, d)
	f = d
	l = k
	goto b
}
func Fn1425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b5, b, b6, aA, aT, b7, aU, b8, b9, ca, cb, r, aV, ad, cc, cd int32
	var ce, cf, aW, cg, aX, ch, ci, cj, ck, cl, k, aY, aZ, cm, a0, cn int32
	var co, a1, cp, a2, cq, aB, cr, cs, ct, a3, cu, V, cv, a4, a5, a6 int32
	var cw, cx, cy, cz, ae, a7, aC, aD, aE, a8, aF, a9, ba, bb, bc, aG int32
	var bd, aH, cA, cB, cC, cD, am, cE, cF, be, bf, aI, cG, cH, cI, cJ int32
	var bg, Z, cK, bh, af, cL, ag, bi, aJ, cM, bj, an, bk, cN, cO, cP int32
	var cQ, ao, bl, cR, bm, j, cS, cT, cU, cV, cW, cX, aK, cY, bn, aL int32
	var bo, bp, cZ, F, c0, c1, ap, aM, aq, ar, c2, c3, c4, bq, br, c5 int32
	var c6, bs, c7, bt, aa, ab, aN, c8, c9, da, bu, db, dc, dd, de, bv int32
	var bw, aO, df, dg, dh, bx, di, dj, dk, dl, dm, dn, do, by, aP, aQ int32
	var dp, dq, dr, bz, bA, ds, bB, aR, as, bC, dt, du, dv, dw, dx, dy int32
	var dz, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, dA, dB, dC, dD, bN int32
	var dE, dF, dG, dH, dI, dJ, W, X, Y, dK, dL, bO, bP, ah, ai, aj int32
	var s, dM, dN, bQ, bR, dO, dP, bS, bT, at, au, av, bU, G, l, t int32
	var bV, dQ, ac, dR, bW, dS, dT, dU, bX, bY, dV int32
	var dW, ak, u, dX, dY, bZ, b0, b1, al, c, d, e, f, g, h, i int64
	var v, H, w, aw, b2, x, I, y, J, n, ax, K, ay, z, L, A int64
	var N, o, O, B, P, C, Q, p, R, D, S, E, T, q, U, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, aS, d7, b3, b4, az, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int64
	b5 = m.G0
	b = b5 - 512
	m.G0 = b
	b6 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[2])))
	if aA <= -1 {
		goto r
	}
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[2]))) = aA + 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[7]))))
	if b7 == 0 {
		goto s
	}
	Fn186(m)
	a = m.M
s:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	b8 = m.G1
	Fn232(m, b+48, b8+497816, l1, l2, b+16, 3)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if dW != 1 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = cb
	l = b9
	t = ca
a:
	if G != 1 {
		goto u
	}
	if t != 0 {
		goto v
	}
	m.Env.PyErr_SetRaisedException(m, l)
	a = m.M
w:
	bX = 0
x:
	bY = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[2]))) = dV + -1
	m.G0 = b + 512
	return bX
c:
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bU + -1
	if bU != 1 {
		G = at
		l = au
		t = av
		goto a
	}
	Fn1372(m, b+260)
	a = m.M
	G = at
	l = au
	t = av
	goto a
b:
	if s == 0 {
		goto d
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[2])))
	if 0 < dN {
		goto y
	}
	Fn224(m, s)
	a = m.M
d:
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[2])))
	if 0 < dP {
		goto i
	}
	Fn224(m, r)
	a = m.M
e:
	Fn1373(m, b+264)
	a = m.M
	at = ah
	au = ai
	av = aj
	goto c
j:
	aN = m.G1
	eq = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = eq
	c8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 511
	if c8 != 2 {
		goto z
	}
	bu = aN + 502220
A:
	if k != 0 {
		goto B
	}
	db = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(db)
C:
	bw = 0
D:
	aO = m.G1
	er = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = er
	df = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 511
	if df != 2 {
		goto E
	}
	bx = aO + 502252
F:
	if k != 0 {
		goto G
	}
	di = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+352)) = uint16(di)
H:
	aP = 0
I:
	aQ = m.G1
	es = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = es
	dp = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 511
	if dp != 2 {
		goto J
	}
	bz = aQ + 502236
K:
	if k == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	ds = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bB
	aR = m.Env.PyDict_GetItemRef(m, bA, ds, b+468)
	a = m.M
	if aR < bB {
		goto L
	}
	if aR == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+468))
	Fn1256(m, b+424, as)
	a = m.M
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if bC == 0 {
		goto M
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+456))
	du = *(*int32)(unsafe.Add(a, uint32(b)+452))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bD = dv
	bE = dt
	bF = du
	bG = k
N:
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	if bC == 0 {
		bJ = bG
		goto m
	}
	W = bD
	X = bE
	Y = bF
f:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[2])))
	if 0 < dL {
		goto O
	}
	Fn224(m, ab)
	a = m.M
	ah = W
	ai = X
	aj = Y
	s = aa
	goto b
n:
	Fn1427(m, b, ae+8)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = m.Env.PyUnicode_FromStringAndSize(m, c5, c6)
	a = m.M
	if bs != 0 {
		bt = bq
		aa = br
		ab = bs
		goto j
	}
	c7 = m.G1
	Fn167(m, c7+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		ar = aM
		goto o
	}
	aq = aM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aq
	if aq != 0 {
		ar = aq
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ar = aq
o:
	if -1 < aJ {
		goto P
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ah = c4
	ai = c2
	aj = c3
	s = af
	goto b
Q:
	Fn193(m, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c1 = m.G1
	Fn167(m, c1+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bp = m.G1
	cZ = m.G0
	F = cZ - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bp + 202213
	c0 = 1
	*(*uint16)(unsafe.Add(a, uint32(F)+28)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = bp + 523636
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = F + 12
	Fn2771(m, F+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cX = m.G0
	aK = cX - 16
	m.G0 = aK
	if aA != -1 {
		goto U
	}
	cY = m.G2
	bn = 8
	aL = m.G1
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = base.I64_extend_i32_u(cY+bn)<<32 | base.I64_extend_i32_u(aL+525684)
	Fn217(m, aL+3861, aK+bn, aL+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	aV = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ad == aV {
		k = aV
		goto h
	}
	cc = m.G15
	if ad == cc {
		k = 0
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+87)))
	if ce&32 != 0 {
		goto V
	}
	cf = m.G14
	aW = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aW {
		goto W
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = aW + 1
W:
	aX = b + 48
	ch = m.G14
	Fn274(m, aX, ad, ch)
	a = m.M
	ci = m.G1
	Fn265(m, b+128, ci+209805, 6, aX)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	G = cl
	l = cj
	t = ck
	goto a
h:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aZ == aY {
		goto X
	}
	Fn310(m, b+48, aZ)
	a = m.M
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if cm != 0 {
		goto Y
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	*(*uint8)(unsafe.Add(a, uint32(b)+161)) = uint8(a0)
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(cn)
	a1 = a0
Z:
	cp = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[14])))
	if a2 != 0 {
		aB = a2
		goto aa
	}
	cq = Fn267(m)
	a = m.M
	aB = cq
aa:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(aB)))
	a3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[15])))
	if a3 != 0 {
		V = a3
		goto ab
	}
	cu = Fn268(m)
	a = m.M
	V = cu
ab:
	cv = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	a4 = m.T0[cv].(func(*base.Module, int32) int32)(m, ct)
	a = m.M
	a5 = 8
	ak = *(*int64)(unsafe.Add(a, uint32(V+a5)))
	a6 = m.G1
	u = *(*int64)(unsafe.Add(a, uint32(V)))
	dX = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dY
	bZ = *(*int64)(unsafe.Add(a, uint32(V)+40))
	b0 = *(*int64)(unsafe.Add(a, uint32(V)+48))
	b1 = *(*int64)(unsafe.Add(a, uint32(V)+32))
	*(*uint8)(unsafe.Add(a, uint32(b)+248)) = uint8(a1)
	al = ak ^ base.I64_extend_i32_u(a4)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	v = -6364136223846793006
	H = (al<<(uint(c)%64) | al&d<<(uint(e)%64) | (al&f<<(uint(g)%64) | al&h<<(uint(i)%64)) | (int64(uint64(ak)>>(uint(i)%64))&h | int64(uint64(ak)>>(uint(g)%64))&f | (int64(uint64(ak)>>(uint(e)%64))&d | int64(uint64(ak)>>(uint(c)%64))))) * v
	w = 3278503208170049880
	aw = H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64)))) ^ al*w
	b2 = *(*int64)(unsafe.Add(a, uint32(V)+56))
	x = aw ^ b2
	I = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * v
	y = b1 ^ (x*w ^ (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))))
	J = (y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))) * v
	n = J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64)))) ^ y*w
	ax = u ^ -1
	K = (n<<(uint(c)%64) | n&d<<(uint(e)%64) | (n&f<<(uint(g)%64) | n&h<<(uint(i)%64)) | (int64(uint64(n)>>(uint(i)%64))&h | int64(uint64(n)>>(uint(g)%64))&f | (int64(uint64(n)>>(uint(e)%64))&d | int64(uint64(n)>>(uint(c)%64))))) * ax
	ay = u<<(uint(c)%64) | u&d<<(uint(e)%64) | (u&f<<(uint(g)%64) | u&h<<(uint(i)%64)) | (int64(uint64(u)>>(uint(i)%64))&h | int64(uint64(u)>>(uint(g)%64))&f | (int64(uint64(u)>>(uint(e)%64))&d | int64(uint64(u)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = base.I64_rotl(K<<(uint(c)%64)|K&d<<(uint(e)%64)|(K&f<<(uint(g)%64)|K&h<<(uint(i)%64))|(int64(uint64(K)>>(uint(i)%64))&h|int64(uint64(K)>>(uint(g)%64))&f|(int64(uint64(K)>>(uint(e)%64))&d|int64(uint64(K)>>(uint(c)%64))))^n*ay, n)
	z = aw ^ b0
	L = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * v
	A = bZ ^ (z*w ^ (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))))
	N = (A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))) * v
	o = N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64)))) ^ A*w
	O = (o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))) * ax
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = base.I64_rotl(O<<(uint(c)%64)|O&d<<(uint(e)%64)|(O&f<<(uint(g)%64)|O&h<<(uint(i)%64))|(int64(uint64(O)>>(uint(i)%64))&h|int64(uint64(O)>>(uint(g)%64))&f|(int64(uint64(O)>>(uint(e)%64))&d|int64(uint64(O)>>(uint(c)%64))))^o*ay, o)
	B = aw ^ bZ
	P = (B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))) * v
	C = b2 ^ (B*w ^ (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))))
	Q = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * v
	p = Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64)))) ^ C*w
	R = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * ax
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = base.I64_rotl(R<<(uint(c)%64)|R&d<<(uint(e)%64)|(R&f<<(uint(g)%64)|R&h<<(uint(i)%64))|(int64(uint64(R)>>(uint(i)%64))&h|int64(uint64(R)>>(uint(g)%64))&f|(int64(uint64(R)>>(uint(e)%64))&d|int64(uint64(R)>>(uint(c)%64))))^p*ay, p)
	D = aw ^ b1
	S = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * v
	E = b0 ^ (D*w ^ (S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64))))))
	T = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * v
	q = T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64)))) ^ E*w
	U = (q<<(uint(c)%64) | q&d<<(uint(e)%64) | (q&f<<(uint(g)%64) | q&h<<(uint(i)%64)) | (int64(uint64(q)>>(uint(i)%64))&h | int64(uint64(q)>>(uint(g)%64))&f | (int64(uint64(q)>>(uint(e)%64))&d | int64(uint64(q)>>(uint(c)%64))))) * ax
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_rotl(U<<(uint(c)%64)|U&d<<(uint(e)%64)|(U&f<<(uint(g)%64)|U&h<<(uint(i)%64))|(int64(uint64(U)>>(uint(i)%64))&h|int64(uint64(U)>>(uint(g)%64))&f|(int64(uint64(U)>>(uint(e)%64))&d|int64(uint64(U)>>(uint(c)%64))))^q*ay, q)
	Fn1426(m, b+48, b+a5, k, b+200)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cw != 1 {
		goto ac
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1373(m, b+200)
	a = m.M
	G = cz
	l = cx
	t = cy
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	k = b + 12
	goto h
Y:
	em = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ep
	cT = m.G1
	Fn265(m, b+168, cT+52443, 13, b+200)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	G = cW
	l = cU
	t = cV
	goto a
X:
	co = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(co)
	a1 = 1
	goto Z
ac:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ae
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d5
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 == 0 {
		bf = a4
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d6 = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = aC + 8
	aE = aC
	a8 = a7
	aS = (d6 ^ -1) & -9187201950435737472
ad:
	if aS != 0 {
		bc = aD
		aG = aE
		az = aS
		goto ae
	}
	aF = aD
	a9 = aE
af:
	ba = aF + 8
	bb = a9 + -96
	d7 = *(*int64)(unsafe.Add(a, uint32(aF)))
	b3 = -9187201950435737472
	b4 = d7 & b3
	if b4 == b3 {
		aF = ba
		a9 = bb
		goto af
	}
	bc = ba
	aG = bb
	az = b4 ^ -9187201950435737472
ae:
	bd = 3
	aH = aG + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(az)))>>(uint(bd)%32)))*12
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = aH + -12
	cA = *(*int32)(unsafe.Add(a, uint32(aH+-8)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+12)))
	if cB == bd {
		goto ag
	}
	cC = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(cC+80)<<32 | base.I64_extend_i32_u(b+468)
	cD = m.G1
	Fn214(m, b+424, cD+29373, b+472)
	a = m.M
	am = m.Env.Malloc(m, int32(12))
	a = m.M
	if am == 0 {
		goto S
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cE
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(am))) = d8
	cF = m.G1
	Fn1373(m, b+48)
	a = m.M
	at = 1
	au = cF + 493424
	av = am
	goto c
p:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aI != 0 {
		goto ah
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+224))
	at = cI
	au = cG
	av = cH
	goto c
ai:
	bf = aH
	goto p
ag:
	be = a8 + -1
	if be != 0 {
		aD = bc
		aE = aG
		a8 = be
		aS = (az + -1) & az
		goto ad
	}
	goto ai
ah:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cJ
	ea = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aI
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bg + 1
aj:
	if k == 0 {
		bq = bf
		br = 0
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if cK != 0 {
		goto ak
	}
	af = 0
q:
	cL = m.G1
	ag = m.Env.PyUnicode_FromStringAndSize(m, cL+53109, int32(5))
	a = m.M
	if ag == 0 {
		goto R
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bi
	aJ = m.Env.PyDict_GetItemRef(m, Z, ag, b+424)
	a = m.M
	if aJ < bi {
		goto al
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if aJ != 0 {
		goto am
	}
	bj = 0
an:
	ap = bj
	goto g
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bh {
		af = Z
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bh + 1
	af = Z
	goto q
al:
	an = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if an == 0 {
		goto ao
	}
	bk = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[0])))
	if cO == 2 {
		goto ap
	}
	Fn187(m, b+511)
	a = m.M
ap:
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
	if cN == cQ {
		goto Q
	}
	ao = b + 56
	bl = 0
	cR = m.G0
	bm = 48
	j = cR - bm
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(bl)
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(cS)
	Fn3039(m, j+36, j+47)
	a = m.M
	ee = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(ao))) = eh
	m.G0 = j + bm
	ei = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = el
	ap = bk
	goto g
am:
	bj = cM
	goto an
ao:
	Fn189(m, b+392)
	a = m.M
	ap = 0
	goto g
U:
	bo = m.G1
	Fn217(m, bo+205296, 125, bo+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if ap != 0 {
		bt = ar
		aa = af
		ab = ap
		goto j
	}
	bq = ar
	br = af
	goto n
z:
	c9 = m.G1
	da = Fn272(m, c9+502216, b+48)
	a = m.M
	bu = da
	goto A
aq:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+344))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+340))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	W = dJ
	X = dH
	Y = dI
	goto f
B:
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	dd = *(*int32)(unsafe.Add(a, uint32(bu)))
	Fn971(m, b+312, dc, dd)
	a = m.M
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if de != 0 {
		goto aq
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+313)))
	if bv != 2 {
		bw = bv
		goto D
	}
	goto C
E:
	dg = m.G1
	dh = Fn272(m, dg+502248, b+48)
	a = m.M
	bx = dh
	goto F
G:
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	dk = *(*int32)(unsafe.Add(a, uint32(bx)))
	Fn971(m, b+352, dj, dk)
	a = m.M
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	if dl == 1 {
		dm = *(*int32)(unsafe.Add(a, uint32(b)+384))
		dn = *(*int32)(unsafe.Add(a, uint32(b)+380))
		do = *(*int32)(unsafe.Add(a, uint32(b)+376))
		W = do
		X = dm
		Y = dn
		goto f
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+353)))
	if by != 2 {
		aP = by
		goto I
	}
	goto H
J:
	dq = m.G1
	dr = Fn272(m, dq+502232, b+48)
	a = m.M
	bz = dr
	goto K
m:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ez
	bK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aP == 2 {
		G = bM
		l = bK
		t = bL
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+268))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	eB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	dC = m.G8
	Fn222(m, b+200, dC, l0)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dD != 0 {
		goto ar
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+204))
	base.MemoryCopy(m, bN+8, b+48, int32(72))
	bX = bN
	goto x
k:
	bJ = 0
	goto m
M:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+425)))
	bD = bt
	bE = bA
	bF = aR
	bG = dz
	goto N
L:
	Fn286(m, b+48)
	a = m.M
	et = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if et != 1 {
		goto as
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ex
at:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+488))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+492))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+496))
	W = dw
	X = dy
	Y = dx
	goto f
as:
	Fn189(m, b+472)
	a = m.M
	goto at
ar:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn1353(m, b+48)
	a = m.M
	G = dG
	l = dE
	t = dF
	goto a
O:
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		ah = W
		ai = X
		aj = Y
		s = aa
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		ah = W
		ai = X
		aj = Y
		s = aa
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ah = W
	ai = X
	aj = Y
	s = aa
	goto b
i:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto e
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
v:
	dT = *(*int32)(unsafe.Add(a, uint32(l+4)))
	dU = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Fn190(m, t, dT, dU)
	a = m.M
	goto w
u:
	bV = m.G1
	dQ = m.G0
	ac = dQ - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(ac))) = bV + 205095
	dR = m.G2
	bW = 8
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = base.I64_extend_i32_u(dR+bW)<<32 | base.I64_extend_i32_u(ac)
	dS = m.G1
	Fn217(m, dS+3861, ac+bW, bV+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, cs, b, af, ct, cu, cv, aH, n, aI, cw, ag, cx, cy, cz, D int32
	var ah, cA, cB, cC, aJ, aK, cD, ai, cE, cF, cG, cH, aj, cI, ak, al int32
	var cJ, cK, cL, aL, cM, aM, aN, g, cN, aO, aP, E, cO, cP, cQ, cR int32
	var cS, F, aQ, cT, aR, e, cU, G, aS, H, I, aT, aU, d, am, cV int32
	var cW, cX, aV, cY, aW, aX, h, cZ, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var c0, a6, a7, J, a8, a9, c, K, c1, o, c2, c3, ba, c4, c5, bb int32
	var bc, L, c6, p, c7, c8, bd, c9, da, N, db, an, dc, be, bf, ao int32
	var bg, bh, bi, A, bj, bk, ap, O, bl, bm, bn, bo, bp, j, f, dd int32
	var de, df, bq, dg, dh, aq, br, bs, di, P, Q, dj, R, dk, q, dl int32
	var dm, bt, ar, dn, do, bu, bv, S, bw, dp, r, dq, dr, bx, ds, dt int32
	var by, bz, T, du, dv, s, dw, dx, bA, dy, dz, bB, dA, bC, bD, t int32
	var dB, u, dC, dD, dE, v, dF, dG, bE, bF, bG, bH, dH, dI, dJ, dK int32
	var U, dL, w, dM, dN, bI, dO, i, dP, bJ, bK, dQ, k, V, dR, x int32
	var dS, dT, bL, dU, dV, dW, dX, bM, as, at, au, W, X, av, B, aw int32
	var ax, dY, dZ, bN, bO, C, bP, bQ, bR, bS, bT, bU, bV, ay, az, Y int32
	var Z, aa, ab, ac, aA, ad, d0, y, d1, d2, bW, d3, d4, bX, bY, bZ int32
	var b0, d5, b1, b2, d6, ae, d7, l, aB, b3, d8, b4, aC, d9, ea, eb int32
	var ec, ed, aD, aE, b5, b6, b7, b8, b9, ca, cb, ee, cc, cd, ce, cf int32
	var cg, ch, ci, cj, aF, ck, cl, ef, eg, cm, cn, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, co, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, aG, cp int64
	var cq, cr int64
	_, _ = dD, dG
	z = 0
	cs = m.G0
	b = cs - 752
	m.G0 = b
	af = m.G1
	ek = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = ek
	ct = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 751
	if ct != 2 {
		goto C
	}
	aH = af + 502348
D:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	Fn971(m, b+152, n, aI)
	a = m.M
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if cw != 1 {
		goto E
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eo
F:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+78)) = aG
	cp = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+14)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+38)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cr
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cq
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 752
	return
C:
	cu = m.G1
	cv = Fn272(m, cu+502344, b+152)
	a = m.M
	aH = cv
	goto D
E:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if l2 == 0 {
		D = ag
		goto h
	}
	if ag&255 != 2 {
		D = ag
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+256, cx, aI)
	a = m.M
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	if cy != 0 {
		goto F
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+257)))
	D = cz
h:
	ah = m.G1
	ep = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = ep
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 751
	if cA != 2 {
		goto G
	}
	aJ = ah + 504844
H:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Fn971(m, b+152, n, aK)
	a = m.M
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if cD != 1 {
		goto I
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = et
J:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
G:
	cB = m.G1
	cC = Fn272(m, cB+504840, b+152)
	a = m.M
	aJ = cC
	goto H
I:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if l2 == 0 {
		goto K
	}
	if ai&255 == 2 {
		goto L
	}
K:
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+392)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(b)+393)) = uint8(ai)
	aj = ai
M:
	Fn1108(m, b+432, l1, l2, 2)
	a = m.M
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if cI != 1 {
		goto N
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ex
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
L:
	cF = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+392, cF, aK)
	a = m.M
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if cG != 0 {
		goto J
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+393)))
	aj = cH
	goto M
N:
	ak = m.G1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	ey = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = ey
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 751
	if cJ != 2 {
		goto O
	}
	aL = ak + 505004
P:
	cM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = m.Env.PyDict_GetItemRef(m, n, cM, b+152)
	a = m.M
	if aN < aM {
		goto Q
	}
	if aN == 0 {
		goto R
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if al&255 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	Fn1426(m, b+152, b+256, l2, l3)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cN == 0 {
		goto T
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
O:
	cK = m.G1
	cL = Fn272(m, cK+505000, b+152)
	a = m.M
	aL = cL
	goto P
U:
	ei = m.G1
	ej = m.G1
	Fn217(m, ej+206009, 145, ei+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if an == 0 {
		goto W
	}
	Fn194(m, an, eh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn193(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if d == 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + -1
	if cn != 1 {
		goto a
	}
	Fn1372(m, b+92)
	a = m.M
	goto a
d:
	K = m.G1
	c1 = m.G0
	o = c1 - 16
	m.G0 = o
	e3 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = e3
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 15
	if c2 != 2 {
		goto Y
	}
	ba = K + 504876
Z:
	m.G0 = o + 16
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	Fn1089(m, b+152, n, c4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c5 == 0 {
		goto aa
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e7
	if c == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + -1
	if bb != 1 {
		goto b
	}
	Fn1372(m, b+96)
	a = m.M
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h
	Fn1426(m, b+152, b+256, l2, l3)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c0 != 1 {
		goto ac
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
ad:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	c = a5
	goto d
i:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
ae:
	Fn189(m, b+712)
	a = m.M
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 54
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2 + 59412
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a2 + 493408
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	am = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = eL
	cV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 751
	if cV != 2 {
		goto ag
	}
	aV = am + 504860
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aW
	aX = m.Env.PyDict_GetItemRef(m, n, cY, b+256)
	a = m.M
	if aX < aW {
		goto ai
	}
	if aX == 0 {
		goto ad
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if al&255 == 0 {
		goto ab
	}
	cZ = m.G1
	Fn973(m, b+152, cZ+59544, 119)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
T:
	I = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		d = I
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		d = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = I
	goto e
S:
	H = m.Env.Malloc(m, int32(8))
	a = m.M
	if H != 0 {
		goto af
	}
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	d = aS
	goto e
Q:
	E = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if E == 0 {
		goto aj
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[0])))
	if cQ == 2 {
		goto ak
	}
	Fn187(m, b+751)
	a = m.M
ak:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	if cP == cS {
		goto X
	}
	F = b + 680
	aQ = 0
	cT = m.G0
	aR = 48
	e = cT - aR
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aQ)
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cU)
	Fn3039(m, e+36, e+47)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = eG
	m.G0 = e + aR
al:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	G = b + 680
	eH = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	goto a
aj:
	Fn189(m, b+680)
	a = m.M
	goto al
ag:
	cW = m.G1
	cX = Fn272(m, cW+504856, b+152)
	a = m.M
	aV = cX
	goto ah
ai:
	Fn286(m, b+152)
	a = m.M
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if eQ != 1 {
		goto ae
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eU
	goto i
ac:
	J = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		c = J
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		c = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = J
	goto d
Y:
	c3 = Fn272(m, K+504872, o)
	a = m.M
	ba = c3
	goto Z
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bc == -1 {
		goto am
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
an:
	L = m.G1
	c6 = m.G0
	p = c6 - 16
	m.G0 = p
	e9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = e9
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(p))) = p + 15
	if c7 != 2 {
		goto ao
	}
	bd = L + 504892
ap:
	m.G0 = p + 16
	Fn1047(m, b+152, n, bd)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c9 != 1 {
		goto aq
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto j
	}
k:
	if c == 0 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + -1
	if cm != 1 {
		goto b
	}
	Fn1372(m, b+96)
	a = m.M
	goto b
am:
	Fn1706(m, b+100)
	a = m.M
	goto an
ao:
	c8 = Fn272(m, L+504888, p)
	a = m.M
	bd = c8
	goto ap
j:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	m.Env.Free(m, eg)
	a = m.M
	goto k
aq:
	N = *(*int32)(unsafe.Add(a, uint32(b)+156))
	db = *(*int32)(unsafe.Add(a, uint32(N)+8))
	Fn358(m, b+152, db, 76)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dc == 1 {
		goto V
	}
	if D&255 == 2 {
		goto ar
	}
	be = D
as:
	if aj&255 == 2 {
		goto at
	}
	bf = aj
au:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ao
	bg = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = an
	bh = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	bi = b + 208
	A = b + 472 | 4
	bj = N
	bk = bg
	ap = 72
	O = ao
	bl = z
	bm = z
	bn = z
	bo = z
	bp = z
av:
	Fn1707(m, b, b+116, bj)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto aw
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+87)))
	if de&32 != 0 {
		goto ax
	}
	df = m.G14
	bq = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < bq {
		goto ay
	}
	dg = m.G14
	*(*int32)(unsafe.Add(a, uint32(dg))) = bq + 1
ay:
	dh = m.G14
	Fn274(m, b+152, f, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fe = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fh
c:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
n:
	Fn1424(m, b+324)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ef == 0 {
		goto k
	}
	goto j
ar:
	be = 0
	goto as
at:
	bf = 0
	goto au
f:
	Fn683(m, b+128)
	a = m.M
	goto c
g:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
o:
	cc = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cd + -1
	if cd != cc {
		goto g
	}
	Fn1372(m, b+148)
	a = m.M
	goto g
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	goto o
ax:
	Fn1709(m, b+472, j)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if dJ != 1 {
		goto aA
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
aw:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	br = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	di = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn1708(m, b+336, di, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	R = m.G1
	dk = m.G0
	q = dk - 16
	m.G0 = q
	fi = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = fi
	dl = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 15
	if dl != 2 {
		goto aB
	}
	bt = R + 504956
aC:
	m.G0 = q + 16
	if l2 == 0 {
		goto aD
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bt)))
	Fn971(m, b+552, ar, dn)
	a = m.M
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if do != 1 {
		goto aE
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + -1
	if bu != 1 {
		goto q
	}
	Fn1372(m, b+48)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + -1
	if bv != 1 {
		goto r
	}
	Fn1372(m, b+8)
	a = m.M
r:
	if P == 0 {
		goto aF
	}
	m.Env.Free(m, Q)
	a = m.M
aF:
	Fn1424(m, b+324)
	a = m.M
	Fn1407(m, b+336)
	a = m.M
	goto a
aB:
	dm = Fn272(m, R+504952, q)
	a = m.M
	bt = dm
	goto aC
s:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dH
	fz = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fG
	base.MemoryCopy(m, b+160, b+256, int32(68))
	*(*uint8)(unsafe.Add(a, uint32(b)+253)) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(b)+251)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(b)+250)) = uint8(bF)
	*(*uint8)(unsafe.Add(a, uint32(b)+249)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(b)+248)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 8
	dI = Fn1052(m, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dI
	goto a
aD:
	t = m.G1
	dB = m.G0
	u = dB - 16
	m.G0 = u
	fx = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = fx
	dC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 15
	if dC != 2 {
		goto aG
	}
aH:
	m.G0 = u + 16
	dE = m.G0
	v = dE - 16
	m.G0 = v
	fy = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = fy
	dF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 15
	if dF != 2 {
		goto aI
	}
aJ:
	m.G0 = v + 16
	bE = 2
	bF = 1
	bG = bE
	bH = bE
	goto s
aE:
	S = m.G1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+553)))
	dp = m.G0
	r = dp - 16
	m.G0 = r
	fn = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = fn
	dq = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(r))) = r + 15
	if dq != 2 {
		goto aK
	}
	bx = S + 504972
aL:
	m.G0 = r + 16
	ds = *(*int32)(unsafe.Add(a, uint32(bx)))
	Fn971(m, b+592, ar, ds)
	a = m.M
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+592)))
	if dt != 1 {
		goto aM
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn1407(m, b+336)
	a = m.M
	if c == 0 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = by + -1
	if by != 1 {
		goto t
	}
	Fn1372(m, b+48)
	a = m.M
t:
	if d == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + -1
	if bz != 1 {
		goto u
	}
	Fn1372(m, b+8)
	a = m.M
u:
	if P == 0 {
		goto aN
	}
	m.Env.Free(m, Q)
	a = m.M
aN:
	Fn1424(m, b+324)
	a = m.M
	goto a
aK:
	dr = Fn272(m, S+504968, r)
	a = m.M
	bx = dr
	goto aL
aM:
	T = m.G1
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+593)))
	dv = m.G0
	s = dv - 16
	m.G0 = s
	fs = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = fs
	dw = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 15
	if dw != 2 {
		goto aO
	}
	bA = T + 504988
aP:
	m.G0 = s + 16
	dy = *(*int32)(unsafe.Add(a, uint32(bA)))
	Fn971(m, b+632, ar, dy)
	a = m.M
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+632)))
	if dz != 0 {
		goto aQ
	}
	if bw == 2 {
		goto aR
	}
	bB = bw
aS:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+633)))
	bF = bB
	bG = du
	bH = dA
	goto s
aO:
	dx = Fn272(m, T+504984, s)
	a = m.M
	bA = dx
	goto aP
aQ:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn1407(m, b+336)
	a = m.M
	if c == 0 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + -1
	if bC != 1 {
		goto v
	}
	Fn1372(m, b+48)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bD + -1
	if bD != 1 {
		goto w
	}
	Fn1372(m, b+8)
	a = m.M
w:
	if P == 0 {
		goto aT
	}
	m.Env.Free(m, Q)
	a = m.M
aT:
	Fn1424(m, b+324)
	a = m.M
	goto a
aR:
	bB = 1
	goto aS
aG:
	dD = Fn272(m, t+504968, u)
	a = m.M
	goto aH
aI:
	dG = Fn272(m, t+504984, v)
	a = m.M
	goto aJ
aA:
	dK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dK
	fL = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fL
	U = m.G1
	dL = m.G0
	w = dL - 16
	m.G0 = w
	fM = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = fM
	dM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(w))) = w + 15
	if dM != 2 {
		goto aU
	}
	bI = U + 504908
aV:
	m.G0 = w + 16
	Fn1112(m, b+152, f, bI)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dO != 1 {
		goto aW
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
aU:
	dN = Fn272(m, U+504904, w)
	a = m.M
	bI = dN
	goto aV
aW:
	i = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	Fn1426(m, b+152, b+144, l2, l3)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dP == 1 {
		fR = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = fR
		fS = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = fS
		fT = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = fT
		fU = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = fU
		bJ = m.G2
		co = 32
		bK = b + 48
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(bJ+59)<<(uint(co)%64) | base.I64_extend_i32_u(bK)
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(bJ+33)<<(uint(co)%64) | base.I64_extend_i32_u(b+128)
		dQ = m.G1
		Fn973(m, b+256, dQ+3815, b+8)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		fV = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fV
		fW = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fW
		fX = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fX
		fY = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fY
		Fn656(m, bK)
		a = m.M
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k
	V = m.G1
	dR = m.G0
	x = dR - 16
	m.G0 = x
	fZ = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = fZ
	dS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(x))) = x + 15
	if dS != 2 {
		goto aX
	}
	bL = V + 504924
aY:
	m.G0 = x + 16
	dU = *(*int32)(unsafe.Add(a, uint32(bL)))
	Fn1688(m, b+152, f, dU)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dV != 1 {
		goto aZ
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f2
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f0
	goto o
aX:
	dT = Fn272(m, V+504920, x)
	a = m.M
	bL = dT
	goto aY
aZ:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[2])))
	if dX <= 0 {
		goto U
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	as = *(*int32)(unsafe.Add(a, uint32(b)+180))
	at = *(*int32)(unsafe.Add(a, uint32(b)+176))
	au = *(*int32)(unsafe.Add(a, uint32(b)+172))
	W = *(*int32)(unsafe.Add(a, uint32(b)+168))
	X = *(*int32)(unsafe.Add(a, uint32(b)+164))
	av = *(*int32)(unsafe.Add(a, uint32(b)+160))
	B = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax + 1
a0:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if B != -1 {
		goto a1
	}
	bP = ax
	bQ = 0
	bR = bl
	bS = bm
	bT = bn
	bU = bo
	bV = bp
a2:
	ay = bP
	az = bQ
	Y = bR
	Z = bS
	aa = bT
	ab = bU
	ac = bV
	aA = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	ad = m.G1
	d0 = m.G0
	y = d0 - 16
	m.G0 = y
	f4 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = f4
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(y))) = y + 15
	if d1 != 2 {
		goto a3
	}
	bW = ad + 504940
a4:
	m.G0 = y + 16
	d3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	Fn971(m, b+512, f, d3)
	a = m.M
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if d4 != 1 {
		goto a5
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bY + -1
	if bY != bX {
		goto a6
	}
	Fn1372(m, b+48)
	a = m.M
a6:
	Fn1528(m, b+256)
	a = m.M
	Fn683(m, A)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
a1:
	bN = 1
	bO = 2
	if uint32(B) < uint32(bO) {
		goto a7
	}
	C = B + -2
a8:
	switch C {
	default:
		ay = C
		az = bN
		Y = 4
		Z = W
		aa = X
		ab = av
		ac = C
		aA = C
		goto x
	case 1:
		goto a9
	case 2:
		goto ba
	}
a7:
	C = bO
	goto a8
a9:
	bP = W
	bQ = bN
	bR = X
	bS = as
	bT = at
	bU = au
	bV = av
	goto a2
ba:
	if B == 2 {
		goto az
	}
	ay = W
	az = bM
	Y = X
	Z = as
	aa = at
	ab = au
	ac = av
	aA = B
	goto x
a3:
	d2 = Fn272(m, ad+504936, y)
	a = m.M
	bW = d2
	goto a4
a5:
	f9 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = f9
	d5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = d5
	ga = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gg
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	if b1 == 2 {
		goto bb
	}
	b2 = b1
bc:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if O != d6 {
		aD = bk
		goto y
	}
	ae = b + 324
	d7 = m.G0
	l = d7 - 16
	m.G0 = l
	aB = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	b4 = b3 << 1
	if uint32(aB) < uint32(b4) {
		goto bd
	}
	aC = aB
be:
	Fn259(m, l+aB, b3, d8, aC, 4, 76)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if d9 != 1 {
		goto bf
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, ea, eb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	b2 = 0
	goto bc
y:
	aE = aD + ap
	base.MemoryCopy(m, aE+-72, b+152, int32(68))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(aE+-4))) = k
	b5 = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto A
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto B
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bj = ee
	bk = aD
	ap = ap + 76
	O = b5
	bl = Y
	bm = Z
	bn = aa
	bo = ab
	bp = ac
	goto av
bg:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aD = ed
	goto y
bd:
	aC = b4
	goto be
bf:
	ec = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ec
	m.G0 = l + 16
	goto bg
W:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var n, c, o, f, p, a, q, d, g, r, h, i, s int32
	var e, j, k, l int64
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	o = m.G1
	f = o + 595032
	p = m.G0
	a = p - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = q + 76198
	if l2 == 0 {
		h = m.G2
		k = 32
		l = base.I64_extend_i32_u(h+28) << (uint(k) % 64)
		i = 8
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = l | base.I64_extend_i32_u(a+i)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = l | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(h+i)<<(uint(k)%64) | base.I64_extend_i32_u(a+16)
		s = m.G1
		Fn217(m, s+2585, a+32, l3)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = 65
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l2
		d = m.G2
		e = 32
		j = base.I64_extend_i32_u(d+28) << (uint(e) % 64)
		g = 8
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = j | base.I64_extend_i32_u(a+g)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = j | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(d+73)<<(uint(e)%64) | base.I64_extend_i32_u(a+24)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(d+g)<<(uint(e)%64) | base.I64_extend_i32_u(a+16)
		r = m.G1
		Fn217(m, r+2640, a+32, l3)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eN, eO, b, eP, a0, cd, ce, Q, eQ, eR, cf, l, cg, ch, ci, F int32
	var ag, cj, ck, cl, cm, R, ah, ai, cn, c, co, eS, eT, eU, eV, cp int32
	var cq, cr, eW, n, eX, cs, eY, o, eZ, e0, e1, e2, ct, e3, aj, cu int32
	var e4, e5, a1, e6, cv, ak, cw, a2, S, cx, e7, e8, e9, fa, fb, al int32
	var am, cy, a3, a4, a5, a6, fc, a7, cz, fd, cA, fe, ff, fg, fh, cB int32
	var T, fi, an, ao, fj, r, a8, cC, a9, cD, fk, cE, ba, bb, fl, fm int32
	var fn, fo, fp, fq, fr, bc, cF, cG, bd, be, cH, cI, cJ, bf, fs, s int32
	var bg, cK, ft, cL, bh, fu, fv, fw, fx, fy, cM, ap, cN, aq, cO, cP int32
	var cQ, cR, fz, fA, fB, fC, fD, ar, t, fE, cS, fF, U, V, cT, cU int32
	var cV, bi, G, bj, cW, fG, bk, p, W, cX, cY, cZ, c0, fH, as, c1 int32
	var fI, u, bl, c2, bm, c3, fJ, c4, bn, bo, fK, fL, fM, fN, fO, bp int32
	var c5, fP, c6, c7, c8, c9, fQ, fR, fS, da, bq, db, br, dc, dd, e int32
	var H, I, X, d, Y, bs, de, fT, df, dg, at, au, bt, bu, bv, bw int32
	var bx, J, by, K, bz, fU, dh, di, av, dj, dk, fV, v, dl, fW, dm int32
	var fX, fY, fZ, f0, f1, f2, f3, dn, Z, f4, aw, ax, f5, w, bA, do int32
	var bB, dp, f6, dq, bC, bD, f7, f8, f9, ga, gb, gc, gd, dr, bE, ds int32
	var bF, bG, dt, du, dv, bH, ge, x, bI, dw, gf, dx, bJ, gg, gh, gi int32
	var gj, gk, dy, ay, dz, az, dA, dB, dC, dD, gl, gm, gn, gp, bK, gq int32
	var dE, gr, gs, dF, bL, bM, bN, bO, bP, dG, dH, aa, aA, L, ab, N int32
	var aB, dI, aC, gt, gu, dJ, dK, O, P, dL, gv, aD, bQ, bR, gw, aE int32
	var gx, y, bS, dM, gy, dN, bT, dO, gz, gA, gB, gC, gD, dP, aF, ac int32
	var bU, gE, aG, aH, gF, z, dQ, gG, dR, bV, gH, gI, gJ, gK, gL, j int32
	var dS, gM, dT, gN, gO, gP, gQ, gR, gS, gT, dU, ad, gU, aI, aJ, gV int32
	var A, bW, dV, bX, dW, gW, dX, bY, bZ, gX, gY, gZ, g0, g1, b0, dY int32
	var g2, b1, b2, dZ, d0, d1, b3, g3, B, b4, d2, g4, d3, b5, g5, g6 int32
	var g7, g8, g9, d4, aK, d5, aL, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, aM, aN, aO, aP, ha, hb, hc, hd, eh, he, hf, hg, f, g int32
	var h, i, ei, ej, b6, ek, hh, aQ, hi, el, em, en, hj, k, C, ae int32
	var b7, hk, eo, hl, hm, ep, eq, er, es, b8, hn, aR, ho, et, eu, ev int32
	var aS, ew, hp, hq, ex, b9, hr, aT, aU, hs, D, ey, ht, ez, ca, hu int32
	var hv, hw, hx, hy, q, eA, hz, eB, eC, cb, hA, aV, hB, eD, eE, eF int32
	var aW, E, aX, aY, aZ, hC, hD, hE, cc, hF, af int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, eG, hU int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, eH, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, eI, io, ip int64
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int64
	var eJ, eK, eL, eM, iG, iH, iI, iJ int64
	eN = 0
	eO = m.G0
	b = eO - 352
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(eN)
	eP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eP == -2147483642 {
		goto Q
	}
	a0 = m.Env.Malloc(m, int32(72))
	a = m.M
	if a0 == 0 {
		goto R
	}
	cd = b + 208
	Fn2181(m, cd, l2)
	a = m.M
	ce = b + 280
	Fn2182(m, ce, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = -1
	Q = m.G1
	hG = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hK
	base.MemoryCopy(m, a0, ce, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	af = b
c:
	m.G0 = af + 352
	return
q:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 34359738368
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l2
	ch = 4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg + l<<(uint(ch)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 40
	if ci != 0 {
		goto S
	}
	ag = F
T:
	if ag == 0 {
		cl = ch
		goto U
	}
	cj = ag << 2
	ck = m.Env.Malloc(m, cj)
	a = m.M
	if ck == 0 {
		goto V
	}
	cl = ck
U:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
	if ci == cm {
		goto W
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(F) < uint32(R) {
		goto X
	}
	if F == R {
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn2211(m, b+280, ah, ai, l2, l3, b+132, b+4, cn, R, b+108, l, c)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if co == -1 {
		goto Z
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hN
	eh = co
aa:
	he = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+288))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+284))
	f = hf
	g = he
	h = eh
	i = hg
b:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ej == 0 {
		goto ab
	}
	b6 = ei
	ek = ej
ac:
	hh = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[2])))
	if 0 < hi {
		goto ad
	}
	Fn224(m, aQ)
	a = m.M
i:
	en = ek + -1
	if en != 0 {
		b6 = b6 + 4
		ek = en
		goto ac
	}
ab:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if hj == 0 {
		goto ae
	}
	m.Env.Free(m, ei)
	a = m.M
ae:
	if h != -1 {
		goto af
	}
	k = g
	C = f
	ae = i
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b7 != -1 {
		goto ag
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if hk == 0 {
		goto ah
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(k) < uint32(eo) {
		goto ai
	}
ah:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if hl != 0 {
		goto s
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae
	hC = m.G1
	Fn412(m, b+280, b+208, hC+493968)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if hD == 0 {
		goto ak
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = eM
	iG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = eL
	iH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = eK
	iI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = eJ
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iJ
	hE = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hE
	cc = b
al:
	Fn1266(m, cc+4)
	a = m.M
	af = cc
	goto c
R:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if eQ != 2 {
		goto q
	}
	eR = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(eR)
	goto q
ak:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hF
	Fn1266(m, b+4)
	a = m.M
	af = b
	goto c
d:
	iD = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iF
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	cc = E
	goto al
am:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hz
	iC = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iC
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = eB
	if k == eB {
		goto an
	}
	eC = k
	cb = C
ao:
	hA = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cb)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[2])))
	if 0 < hB {
		goto ap
	}
	Fn224(m, aV)
	a = m.M
j:
	eF = eC + -1
	if eF != 0 {
		eC = eF
		cb = cb + 4
		goto ao
	}
an:
	if ae == 0 {
		af = b
		goto c
	}
	m.Env.Free(m, C)
	a = m.M
	af = b
	goto c
ai:
	aS = m.Env.Malloc(m, int32(5))
	a = m.M
	if aS == 0 {
		goto am
	}
	ew = m.G1
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(aS)+4)) = uint8(hp)
	hq = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aS))) = hq
	ex = b + 280
	Fn2181(m, ex, l2)
	a = m.M
	Fn2182(m, b+208, ex)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b9 != hr {
		goto t
	}
	aT = 4
	aU = b + aT
	hs = m.G0
	D = hs - 16
	m.G0 = D
	ey = *(*int32)(unsafe.Add(a, uint32(aU)))
	ht = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ez = ey << 1
	if uint32(aT) < uint32(ez) {
		goto aq
	}
	ca = aT
ar:
	Fn259(m, D+aT, ey, ht, ca, 8, 72)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hu != 1 {
		goto as
	}
	hv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn257(m, hv, hw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iz
	ep = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	er = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k == 0 {
		goto at
	}
	es = k
	b8 = C
au:
	hn = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b8)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[2])))
	if 0 < ho {
		goto av
	}
	Fn224(m, aR)
	a = m.M
k:
	ev = es + -1
	if ev != 0 {
		es = ev
		b8 = b8 + 4
		goto au
	}
at:
	if ae == 0 {
		aW = eq
		E = b
		aX = ep
		aY = b7
		aZ = er
		goto d
	}
	m.Env.Free(m, C)
	a = m.M
	aW = eq
	E = b
	aX = ep
	aY = b7
	aZ = er
	goto d
af:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iw
	hm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hm == -1 {
		aW = f
		E = b
		aX = g
		aY = h
		aZ = i
		goto d
	}
	Fn1259(m, b+40)
	a = m.M
	aW = f
	E = b
	aX = g
	aY = h
	aZ = i
	goto d
a:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	k = hb
	C = hc
	ae = hd
	goto r
u:
	a2 = cn + R<<2
	S = F + (R ^ -1)
	if S != 0 {
		goto aw
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if e7 != -1 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	al = b + 336
	am = e9
	cy = fa
	a3 = fb
ax:
	if am == e8 {
		goto a
	}
	a4 = 1
	a5 = cy + a4
	a6 = a3 + a4
	fc = *(*int32)(unsafe.Add(a, uint32(a2)))
	Fn1871(m, b+168, fc+8, am, l3)
	a = m.M
	a7 = am + 16
	cz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	switch cz + a4 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
	case 3:
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	hU = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hW
	fA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	f = fB
	g = fA
	h = cz
	i = fC
	goto b
v:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if e2 != -1 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ct == e3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct + 16
	aj = m.Env.Malloc(m, int32(5))
	a = m.M
	if aj == 0 {
		goto aB
	}
	cu = m.G1
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(aj)+4)) = uint8(e4)
	e5 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aj))) = e5
	a1 = m.Env.Malloc(m, int32(72))
	a = m.M
	if a1 == 0 {
		goto aC
	}
	e6 = m.G0
	cv = 16
	ak = e6 - cv
	m.G0 = ak
	Fn2181(m, ak, l2)
	a = m.M
	Fn2182(m, b+280, ak)
	a = m.M
	m.G0 = ak + cv
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6442450970
	base.MemoryCopy(m, a1, b+280, int32(72))
	cw = 1
	f = a1
	g = cw
	h = 0
	i = cw
	goto b
aD:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e0 != 0 {
		goto a
	}
	goto v
Y:
	cs = m.G1
	eY = m.G0
	o = eY - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 183
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cs + 40156
	eZ = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(eZ)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = cs + 493376
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn2771(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cr = m.G1
	eW = m.G0
	n = eW - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cr + 210882
	eX = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(eX)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = cr + 493360
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn2771(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn194(m, 4, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ag = l
	goto T
W:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn2211(m, b+280, eT, eU, l2, l3, b+132, b+4, eV, F, b+108, l, cp)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cq == -1 {
		goto aE
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hQ
	eh = cq
	goto aa
Z:
	if c == 0 {
		goto u
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eS == 0 {
		goto u
	}
	goto a
aE:
	if cp != 0 {
		goto aD
	}
	goto v
aC:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fE = *(*int32)(unsafe.Add(a, uint32(t)))
	if fE == -1 {
		goto aF
	}
	cS = 0
	fF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e = cS
	H = fF
	I = cS
	X = ar
	d = 4
	Y = t
l:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	de = bs + 1
	fT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fT != -1 {
		dF = X
		goto w
	}
	df = X + 1
	dg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == dg {
		dF = df
		goto w
	}
	if I == 0 {
		goto aG
	}
	at = b + 336
	bt = bs
	bv = 0
	bx = H
	by = df
	bz = de
	au = bt
	bu = bv
	bw = bx
	J = by
	K = bz
aH:
	fU = *(*int32)(unsafe.Add(a, uint32(d+bu<<2)))
	dh = bu + 1
	if uint32(dh) < uint32(e) {
		goto aI
	}
	di = e
aJ:
	av = dh - di
	dj = av + (I + -1)
	if uint32(dj) < uint32(e) {
		goto aK
	}
	dk = e
aL:
	*(*int32)(unsafe.Add(a, uint32(d+(dj-dk)<<2))) = bw
	fV = *(*int32)(unsafe.Add(a, uint32(a2)))
	Fn1871(m, b+168, fV+8, fU, l3)
	a = m.M
	v = bw + 16
	dl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	switch dl + 1 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
	case 3:
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h2
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	m.Env.Free(m, d)
	a = m.M
	f = f1
	g = f0
	h = dl
	i = f2
	goto b
e:
	fD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if fD == -1 {
		am = a7
		cy = a5
		a3 = a6
		goto ax
	}
	goto a
aP:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fz != 0 {
		goto a
	}
	goto e
aQ:
	if c == 0 {
		goto e
	}
	goto m
aA:
	Fn1259(m, b+168)
	a = m.M
	if c != 0 {
		goto m
	}
	goto e
az:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	T = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(T) <= uint32(fi-an) {
		goto aR
	}
	ao = b + 4
	fj = m.G0
	r = fj - 16
	m.G0 = r
	a8 = T + an
	if uint32(T) <= uint32(a8) {
		goto aS
	}
	cC = 0
	Fn257(m, cC, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2212(m, b+280, ah, ai, l2, b+132, fd, l)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cA == -1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	hR = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hT
	fe = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+288))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+292))
	f = ff
	g = fg
	h = cA
	i = fe
	goto b
x:
	if fh == 0 {
		goto aT
	}
	m.Env.Free(m, cB)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cR
	if c == 0 {
		goto e
	}
	goto m
y:
	cG = 72
	eG = base.I64_extend_i32_u(a3)
	bd = cF + bc*cG
	be = cB
	cH = bc
	cI = T * cG
aU:
	base.MemoryCopy(m, b+280, be, int32(72))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if cJ == -1 {
		goto aV
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bf != cJ {
		goto z
	}
	fs = m.G0
	s = fs - 16
	m.G0 = s
	bg = 4
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	ft = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cL = cK << 1
	if uint32(bg) < uint32(cL) {
		goto aW
	}
	bh = bg
aX:
	Fn259(m, s+bg, cK, ft, bh, 8, 16)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fu != 1 {
		goto aY
	}
	fv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, fv, fw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if T == 0 {
		cR = an
		goto x
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = an
	cF = fr
	goto y
aZ:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = fq
	cF = fp
	goto y
aS:
	a9 = 4
	cD = *(*int32)(unsafe.Add(a, uint32(ao)))
	fk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cE = cD << 1
	if uint32(a8) < uint32(cE) {
		goto a0
	}
	ba = a8
a1:
	if uint32(ba) < uint32(a9) {
		goto a2
	}
	bb = ba
a3:
	Fn259(m, r+a9, cD, fk, bb, 8, 72)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fl != 1 {
		goto a4
	}
	fm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, fm, fn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	ba = cE
	goto a1
a2:
	bb = a9
	goto a3
a4:
	fo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bb
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = fo
	m.G0 = r + 16
	goto aZ
a5:
	cR = cP
	goto x
A:
	aq = 72
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cN
	cO = b + 208
	base.MemoryCopy(m, cO, b+280, aq)
	base.MemoryCopy(m, bd, cO, aq)
	cP = cH + 1
	cQ = cI + -72
	if cQ != 0 {
		bd = bd + aq
		be = be + aq
		cH = cP
		cI = cQ
		goto aU
	}
	goto a5
aV:
	ap = m.Env.Malloc(m, int32(48))
	a = m.M
	if ap == 0 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(ap))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 3
	cN = 1
	goto A
z:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+340))
	cM = fy + bf<<4
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(cM))) = 2
	cN = bf + 1
	goto A
aW:
	bh = cL
	goto aX
aY:
	fx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = bh
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = fx
	m.G0 = s + 16
	goto z
n:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	dG = a2 + 4
	dH = dG + S<<2
	aa = b + 296
	aA = b + 336
	L = bM
	ab = dG
	N = bO
	aB = I
B:
	dI = N + 1
	aC = ab + 4
	if aB == 0 {
		goto a6
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ab)))
	gu = *(*int32)(unsafe.Add(a, uint32(d+L<<2)))
	Fn1871(m, b+168, gt+8, gu, l3)
	a = m.M
	dJ = L + 1
	if uint32(dJ) < uint32(e) {
		goto a7
	}
	dK = e
a8:
	O = dJ - dK
	P = aB + -1
	dL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	switch dL + 1 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	case 3:
		goto bb
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = in
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ec = gR
	ed = gQ
	ee = dL
	ef = gS
bc:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = it
	m.Env.Free(m, d)
	a = m.M
	f = ec
	g = ed
	h = ee
	i = ef
	goto b
w:
	bL = de
	bM = 0
	bN = H
	bO = bs
	bP = dF
	goto n
aG:
	gr = m.G1
	gs = m.G1
	Fn296(m, gs+76155, 43, gr+493392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	U = ar + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == cT {
		cU = 0
		e = cU
		H = V
		I = cU
		X = U
		d = 4
		Y = t
		goto l
	}
	cV = 16
	bi = V + cV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	G = m.Env.Malloc(m, cV)
	a = m.M
	if G == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = G
	cW = 4
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cW
	if S == bj {
		e = cW
		H = bi
		I = bj
		X = U
		d = G
		Y = t
		goto l
	}
	fG = *(*int32)(unsafe.Add(a, uint32(t)))
	if fG == -1 {
		goto be
	}
	da = 4
	bq = bi
	db = 1
	br = U
	dc = G
	dd = t
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br
	e = da
	H = bq
	I = db
	X = br
	d = dc
	Y = dd
	goto l
be:
	bk = 4
	p = 0
	W = V + 32
	cX = U
	cY = G
bg:
	cZ = W + -16
	if cZ == cT {
		goto bh
	}
	c0 = p + 1
	fH = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if c0 != fH {
		bp = cY
		goto C
	}
	as = b + 280
	c1 = 4
	fI = m.G0
	u = fI - 16
	m.G0 = u
	bl = p + 2
	if 1 <= uint32(bl) {
		goto bi
	}
	c2 = 0
	Fn257(m, c2, c2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+284))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+280))
	da = fS
	bq = c7
	db = c8
	br = c9
	dc = fR
	dd = fQ
	goto bf
bh:
	c7 = W + -16
	c8 = p + 1
	c9 = ar + p + 2
	goto D
E:
	c7 = W
	c8 = p + 2
	c9 = c6
	goto D
bj:
	c6 = S + ar
	goto E
C:
	*(*int32)(unsafe.Add(a, uint32(bp+bk))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = p + 2
	if S+-2 == p {
		goto bj
	}
	c5 = cX + 1
	fP = *(*int32)(unsafe.Add(a, uint32(t)))
	if fP != -1 {
		c6 = c5
		goto E
	}
	bk = bk + 4
	p = c0
	W = W + 16
	cX = c5
	cY = bp
	goto bg
bk:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bp = fO
	goto C
bi:
	bm = 4
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	fJ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	c4 = c3 << 1
	if uint32(bl) < uint32(c4) {
		goto bl
	}
	bn = bl
bm:
	if uint32(bn) < uint32(bm) {
		goto bn
	}
	bo = bn
bo:
	Fn259(m, u+bm, c3, fJ, bo, c1, c1)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fK != 1 {
		goto bp
	}
	fL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, fL, fM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	bn = c4
	goto bm
bn:
	bo = bm
	goto bo
bp:
	fN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = bo
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = fN
	m.G0 = u + 16
	goto bk
aI:
	di = 0
	goto aJ
aK:
	dk = 0
	goto aL
f:
	bK = K + 1
	gq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if gq != -1 {
		bL = bK
		bM = av
		bN = v
		bO = au
		bP = J
		goto n
	}
	dE = J + 1
	if v == dg {
		bL = bK
		bM = av
		bN = v
		bO = au
		bP = dE
		goto n
	}
	bt = K
	bv = av
	bx = v
	by = dE
	bz = bK
	au = bt
	bu = bv
	bw = bx
	J = by
	K = bz
	goto aH
bq:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gl == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	gm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.Env.Free(m, d)
	a = m.M
	k = gp
	C = gn
	ae = gm
	goto r
br:
	if c == 0 {
		goto f
	}
	goto o
aO:
	Fn1259(m, b+168)
	a = m.M
	if c != 0 {
		goto o
	}
	goto f
aN:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+180))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(Z) <= uint32(f4-aw) {
		goto bs
	}
	ax = b + 4
	f5 = m.G0
	w = f5 - 16
	m.G0 = w
	bA = Z + aw
	if uint32(Z) <= uint32(bA) {
		goto bt
	}
	do = 0
	Fn257(m, do, do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2212(m, b+280, ah, ai, l2, b+132, fW, l)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dm == -1 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	hX = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hZ
	fX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+288))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	m.Env.Free(m, d)
	a = m.M
	f = fY
	g = fZ
	h = dm
	i = fX
	goto b
F:
	if f3 == 0 {
		goto bu
	}
	m.Env.Free(m, dn)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dD
	if c == 0 {
		goto f
	}
	goto o
G:
	ds = 72
	eH = base.I64_extend_i32_u(au)
	bF = dr + bE*ds
	bG = dn
	dt = bE
	du = Z * ds
bv:
	base.MemoryCopy(m, b+280, bG, int32(72))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dv == -1 {
		goto bw
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bH != dv {
		goto H
	}
	ge = m.G0
	x = ge - 16
	m.G0 = x
	bI = 4
	dw = *(*int32)(unsafe.Add(a, uint32(at)))
	gf = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dx = dw << 1
	if uint32(bI) < uint32(dx) {
		goto bx
	}
	bJ = bI
by:
	Fn259(m, x+bI, dw, gf, bJ, 8, 16)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if gg != 1 {
		goto bz
	}
	gh = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, gh, gi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	if Z == 0 {
		dD = aw
		goto F
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dr = gd
	bE = aw
	goto G
bA:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dr = gb
	bE = gc
	goto G
bt:
	bB = 4
	dp = *(*int32)(unsafe.Add(a, uint32(ax)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dq = dp << 1
	if uint32(bA) < uint32(dq) {
		goto bB
	}
	bC = bA
bC:
	if uint32(bC) < uint32(bB) {
		goto bD
	}
	bD = bC
bE:
	Fn259(m, w+bB, dp, f6, bD, 8, 72)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if f7 != 1 {
		goto bF
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, f8, f9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	bC = dq
	goto bC
bD:
	bD = bB
	goto bE
bF:
	ga = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bD
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ga
	m.G0 = w + 16
	goto bA
bG:
	dD = dB
	goto F
I:
	az = 72
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dz
	dA = b + 208
	base.MemoryCopy(m, dA, b+280, az)
	base.MemoryCopy(m, bF, dA, az)
	dB = dt + 1
	dC = du + -72
	if dC != 0 {
		bF = bF + az
		bG = bG + az
		dt = dB
		du = dC
		goto bv
	}
	goto bG
bw:
	ay = m.Env.Malloc(m, int32(48))
	a = m.M
	if ay == 0 {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(ay))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 3
	dz = 1
	goto I
H:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+340))
	dy = gk + bH<<4
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(dy))) = 2
	dz = bH + 1
	goto I
bx:
	bJ = dx
	goto by
bz:
	gj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(at))) = bJ
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = gj
	m.G0 = x + 16
	goto H
p:
	if e == 0 {
		goto a
	}
	m.Env.Free(m, d)
	a = m.M
	goto a
g:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ha != 0 {
		goto p
	}
	if aC != dH {
		L = aO
		ab = aC
		N = dI
		aB = aP
		goto B
	}
	goto p
h:
	if aC != dH {
		L = aM
		ab = aC
		N = dI
		aB = aN
		goto B
	}
	goto p
J:
	eg = 0
	if c != 0 {
		aO = L
		aP = eg
		goto g
	}
	aM = L
	aN = eg
	goto h
bH:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	io = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iq
	ea = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if e == 0 {
		f = eb
		g = ea
		h = bQ
		i = aD
		goto b
	}
	m.Env.Free(m, d)
	a = m.M
	f = eb
	g = ea
	h = bQ
	i = aD
	goto b
bK:
	if c == 0 {
		aM = O
		aN = P
		goto h
	}
	aO = O
	aP = P
	goto g
bb:
	Fn1259(m, b+168)
	a = m.M
	if c != 0 {
		aO = O
		aP = P
		goto g
	}
	aM = O
	aN = P
	goto h
ba:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ad) <= uint32(gU-aI) {
		goto bL
	}
	aJ = b + 4
	gV = m.G0
	A = gV - 16
	m.G0 = A
	bW = ad + aI
	if uint32(ad) <= uint32(bW) {
		goto bM
	}
	dV = 0
	Fn257(m, dV, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2212(m, b+280, ah, ai, l2, b+132, gM, l)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dT == -1 {
		goto bK
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ik
	gN = *(*int32)(unsafe.Add(a, uint32(b)+292))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ec = gO
	ed = gN
	ee = dT
	ef = gP
	goto bc
a6:
	gv = *(*int32)(unsafe.Add(a, uint32(ab)))
	Fn2213(m, b+280, gv+8, 1, N, l3)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bQ != -1 {
		goto bJ
	}
	if aD == 0 {
		goto bN
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bR != gw {
		goto K
	}
	aE = b + 132
	gx = m.G0
	y = gx - 16
	m.G0 = y
	bS = 4
	dM = *(*int32)(unsafe.Add(a, uint32(aE)))
	gy = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dN = dM << 1
	if uint32(bS) < uint32(dN) {
		goto bO
	}
	bT = bS
bP:
	dO = 4
	Fn3040(m, y+bS, dM, gy, bT, dO, dO)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if gz != 1 {
		goto bQ
	}
	gA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, gA, gB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	dK = 0
	goto a8
bN:
	dP = b + 208
	Fn2181(m, dP, l2)
	a = m.M
	Fn2182(m, b+168, dP)
	a = m.M
	aF = m.Env.Malloc(m, int32(48))
	a = m.M
	if aF == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 2
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = base.I64_extend_i32_u(N)
	ac = m.G1
	h3 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(aa))) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(aa)+32)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h9
	bU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bU != gE {
		goto L
	}
	aG = 4
	aH = b + aG
	gF = m.G0
	z = gF - 16
	m.G0 = z
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	gG = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dR = dQ << 1
	if uint32(aG) < uint32(dR) {
		goto bR
	}
	bV = aG
bS:
	Fn259(m, z+aG, dQ, gG, bV, 8, 72)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if gH != 1 {
		goto bT
	}
	gI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, gI, gJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(gD+bR<<2))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR + 1
	goto J
bO:
	bT = dN
	goto bP
bQ:
	gC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bT
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = gC
	m.G0 = y + 16
	goto K
L:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = gL + bU*72
	ia = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(j))) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = ih
	dS = 1
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = dS
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU + dS
	goto J
bR:
	bV = dR
	goto bS
bT:
	gK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bV
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = gK
	m.G0 = z + 16
	goto L
M:
	if gT == 0 {
		goto bU
	}
	m.Env.Free(m, dU)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d9
	if c == 0 {
		aM = O
		aN = P
		goto h
	}
	aO = O
	aP = P
	goto g
N:
	dY = 72
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eI = base.I64_extend_i32_u(N)
	b1 = g2 + b0*dY
	b2 = dU
	dZ = b0
	d0 = ad * dY
bV:
	base.MemoryCopy(m, b+280, b2, int32(72))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if d1 == -1 {
		goto bW
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if b3 != d1 {
		goto O
	}
	g3 = m.G0
	B = g3 - 16
	m.G0 = B
	b4 = 4
	d2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	d3 = d2 << 1
	if uint32(b4) < uint32(d3) {
		goto bX
	}
	b5 = b4
bY:
	Fn259(m, B+b4, d2, g4, b5, 8, 16)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if g5 != 1 {
		goto bZ
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn257(m, g6, g7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	if ad == 0 {
		d9 = aI
		goto M
	}
	b0 = aI
	goto N
b0:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b0 = g1
	goto N
bM:
	bX = 4
	dW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	gW = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dX = dW << 1
	if uint32(bW) < uint32(dX) {
		goto b1
	}
	bY = bW
b2:
	if uint32(bY) < uint32(bX) {
		goto b3
	}
	bZ = bY
b4:
	Fn259(m, A+bX, dW, gW, bZ, 8, 72)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if gX != 1 {
		goto b5
	}
	gY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn257(m, gY, gZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	bY = dX
	goto b2
b3:
	bZ = bX
	goto b4
b5:
	g0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = g0
	m.G0 = A + 16
	goto b0
b6:
	d9 = d7
	goto M
P:
	aL = 72
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d5
	d6 = b + 208
	base.MemoryCopy(m, d6, b+280, aL)
	base.MemoryCopy(m, b1, d6, aL)
	d7 = dZ + 1
	d8 = d0 + -72
	if d8 != 0 {
		b1 = b1 + aL
		b2 = b2 + aL
		dZ = d7
		d0 = d8
		goto bV
	}
	goto b6
bW:
	aK = m.Env.Malloc(m, int32(48))
	a = m.M
	if aK == 0 {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(aK))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 3
	d5 = 1
	goto P
O:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	d4 = g9 + b3<<4
	*(*int64)(unsafe.Add(a, uint32(d4)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(d4))) = 2
	d5 = b3 + 1
	goto P
bX:
	b5 = d3
	goto bY
bZ:
	g8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(aA))) = b5
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = g8
	m.G0 = B + 16
	goto O
ad:
	el = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < el {
		goto i
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = em
	if em != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto i
av:
	et = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < et {
		goto k
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eu
	if eu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto k
t:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = hy + b9*72
	iA = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(q))) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = iB
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = eo
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 23622320153
	eA = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eA
	if eA == 0 {
		goto aj
	}
	goto s
aq:
	ca = ez
	goto ar
as:
	hx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ca
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = hx
	m.G0 = D + 16
	goto t
ap:
	eD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eD {
		goto j
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eE
	if eE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto j
}
func Fn2746(m *base.Module, l0 int32, l1 int32) {
	Fn3884(m, l1, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2771(m *base.Module, l0 int32) {
	b := m.M
	var c, a int32
	var d int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int64)(unsafe.Add(b, uint32(a)+4)) = d
	Fn3888(m, a+4)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var hx, c, j, hy, b, hz, dh, bK, di, hA, hB, dj, v, a5, w, bL int32
	var aL, dk, aM, hC, a6, L, dl, hD, a7, hE, d, hF, hG, hH, hI, hJ int32
	var hK, hL, dm, a8, hM, dn, do, x, P, bM, dp, bN, ax, bO, a9, bP int32
	var bQ, bR, bS, dq, dr, bT, bU, ds, an, dt, ba, hN, du, bV, dv, B int32
	var bW, dw, dx, aN, ao, hO, hP, hQ, hR, dy, Q, hS, hT, dz, hU, hV int32
	var dA, R, hW, hX, dB, bX, hY, bY, hZ, k, h0, h1, h2, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, ib, dC, S, ic, id, ie, ig, dD, T, ih, ii int32
	var dE, dF, dG, ij, U, ik, bb, il, bc, im, e, in, io, ip, iq, ir int32
	var is, it, V, iu, dH, dI, aO, dJ, aP, aQ, iv, bZ, dK, b0, dL, dM int32
	var dN, dO, b1, dP, aR, ap, dQ, b2, dR, iw, dS, ix, iy, iz, dT, dU int32
	var b3, iA, iB, iC, iD, E, iE, b4, dV, bd, dW, dX, iF, aq, b5, dY int32
	var dZ, iG, d0, d1, b6, b7, iH, iI, iJ, iK, iL, b8, iM, d2, d3, d4 int32
	var be, iN, d5, d6, ay, aS, bf, iO, iP, iQ, iR, iS, bg, iT, bh, iU int32
	var f, iV, iW, iX, iY, iZ, i0, i1, i2, i3, W, i4, i5, d7, b9, i6 int32
	var ca, i7, l, i8, i9, ja, jb, jc, jd, ar, d8, d9, az, aT, bi, je int32
	var ea, jf, jg, jh, ji, jj, jk, X, jl, jm, eb, cb, jn, cc, jo, n int32
	var jp, jq, jr, js, jt, ju, bj, jv, jw, ec, aA, aU, cd, jx, ed, jy int32
	var jz, jA, jB, Y, jC, jD, ee, ce, jE, cf, jF, o, jG, jH, jI, jJ int32
	var jK, jL, aB, cg, ch, ef, eg, eh, ci, ei, Z, ej, ek, bk, jM, N int32
	var jN, aV, el, cj, em, jO, bl, en, eo, jP, as, ck, ep, eq, jQ, er int32
	var es, cl, cm, jR, jS, jT, jU, jV, jW, aC, aW, et, C, cn, jX, jY int32
	var bm, eu, jZ, at, co, ev, ew, j0, ex, ey, cp, cq, j1, j2, j3, j4 int32
	var j5, j6, bn, cr, y, aD, ez, cs, j7, ct, j8, p, j9, ka, kb, kc int32
	var kd, ke, kf, bo, kg, g, kh, ki, kj, kk, kl, km, kn, ko, kp, kq int32
	var kr, eA, aE, ks, kt, ku, kv, aa, kw, kx, eB, cu, ky, cv, kz, q int32
	var kA, kB, kC, kD, kE, kF, kG, kH, aX, cw, kI, kJ, eC, aF, kK, kL int32
	var kM, kN, ab, kO, kP, eD, cx, kQ, cy, kR, r, kS, kT, kU, kV, kW int32
	var kX, eE, kY, eF, eG, aG, kZ, cz, cA, k0, k1, k2, ac, k3, k4, eH int32
	var cB, k5, cC, k6, s, k7, k8, k9, la, lb, lc, eI, ld, le, eJ, ad int32
	var lf, lg, eK, lh, li, eL, ae, lj, lk, ll, lm, eM, af, ln, lo, A int32
	var lp, bp, eN, eO, lq, au, cD, eP, eQ, lr, eR, eS, cE, cF, ls, lt int32
	var lu, lv, lw, cG, eT, z, aH, eU, cH, lx, cI, ly, t, lz, lA, lB int32
	var lC, lD, lE, lF, bq, lG, h, lH, lI, lJ, lK, lL, lM, lN, cJ, eV int32
	var lO, br, lP, lQ, lR, eW, lS, lT, lU, bs, eX, lV, eY, lW, lX, eZ int32
	var lY, lZ, e0, ag, l4, l5, e1, l6, l7, e2, ah, l8, l9, bt, ma, bu int32
	var mb, i, mc, md, me, mf, mg, mh, mi, O, mj, cK, mk, e3, e4, e5 int32
	var cL, D, e6, ml, mm, mn, mo, e7, mp, mq, mr, ms, mt, e8, mu, e9 int32
	var cM, mv, cN, fa, fb, mw, mx, my, fc, fd, mz, mA, fe, mB, mC, ff int32
	var ai, mD, mE, fg, cO, mF, aY, mG, fh, fi, cP, mH, cQ, mI, u, mJ int32
	var mK, mL, mM, mN, mO, mP, mQ, fj, aj, mR, mS, fk, fl, fm, fn, mT int32
	var mU, fo, F, fp, fq, mV, mW, mX, mY, cR, mZ, m0, m1, m2, m3, m4 int32
	var m5, m6, m7, m8, m9, fr, na, nb, cS, cT, fs, nc, ak, nd, cU, ft int32
	var ne, bv, nf, ng, nh, ni, nj, fu, nk, cV, cW, cX, fv, cY, cZ, nl int32
	var G, fw, fx, nm, bw, fy, fz, fA, nn, no, aZ, fB, np, fC, a0, nq int32
	var bx, fD, nr, av, c0, fE, c1, fF, ns, fG, c2, c3, nt, nu, nv, nw int32
	var nx, a1, fH, fI, c4, fJ, fK, by, fL, fM, fN, fO, fP, a2, ny, bz int32
	var c5, fQ, aI, a3, fR, nz, nA, H, c6, bA, fS, nB, fT, fU, nC, fV int32
	var c7, nD, nE, fW, nF, fX, nG, c8, nH, I, fY, fZ, nI, c9, nJ, J int32
	var f0, f1, nK, f2, nL, nM, f3, al, nN, nO, nP, f4, da, nQ, bB, nR int32
	var aw, db, f5, nS, f6, dc, nT, nU, nV, nW, nX, f7, f8, nY, nZ, f9 int32
	var ga, aJ, n0, dd, n1, de, gb, gc, n2, aK, n3, gd, n4, a4, n5, K int32
	var df, bC, ge, n6, gf, gg, n7, gh, dg, n8, n9, gi, oa, gj, ob, gk int32
	var gl, gm, gn, oc, od, gp, am, oe, of int32
	var og, bD, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, bE, gB, gC int64
	var oh, oi, oj, ok, bF, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, bG, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, bH, he, hf, hg, hh int64
	var bI, hi, hj, bJ, hk, hl, hm, hn, ho, hp, ol, hq, hr, hs, om, on int64
	var oo, op, oq, or, ht, hu, hv, hw int64
	hx = m.G0
	c = hx - 80
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	hy = *(*int32)(unsafe.Add(a, uint32(j)+644))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	og = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = og
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hz
	dh = l2 & 134217727
	bK = int32(uint32(dh) >> (uint(hy) % 32))
	di = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(di) <= uint32(bK) {
		goto S
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+88)))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dj = hB + bK<<3
	v = *(*int32)(unsafe.Add(a, uint32(dj+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(dj)))
	w = *(*int32)(unsafe.Add(a, uint32(j)+640))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	if v == bL {
		goto T
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+356)))
	dk = 9
	aM = a5 + 8
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if hC&2 == 0 {
		L = dk
		goto o
	}
	if uint32(v) <= 12 {
		goto U
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+17))
	if a6 == 0 {
		L = dk
		goto o
	}
	if 1073741823 < uint32(a6) {
		goto V
	}
	if 1073741820 < uint32(a6) {
		goto W
	}
	L = a6<<2 + 13
o:
	if uint32(v) < uint32(L) {
		goto X
	}
	dl = v - L
	if dl != 0 {
		goto Y
	}
	B = 0
Z:
	bW = b + 76
	dw = b + 152
	dx = *(*int32)(unsafe.Add(a, uint32(a5)+13))
	if dx == 0 {
		E = B
		goto p
	}
	aN = int32(uint32(l3) >> 8)
	ao = *(*int32)(unsafe.Add(a, uint32(a5)+9))
	if l3&1 == 0 {
		goto aa
	}
	V = ao | 42
c:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(w)+352)))
	if iu != aN&255 {
		goto ab
	}
	dH = V | 8
ac:
	dI = l3 & 1
	if dI != 0 {
		goto ad
	}
	aO = dH
ae:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if dJ&8 == 0 {
		aP = aO
		goto g
	}
	if aL&1 == 0 {
		goto af
	}
	if l3&1 != 0 {
		goto h
	}
	if aN&255 == 13 {
		aP = aO
		goto g
	}
h:
	aP = aO | 16
g:
	aQ = dJ & 4
	if dI != 0 {
		goto ag
	}
	iv = m.G1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(iv+206968+aN&255))))
	if base.B2i32(aQ != 0)^bZ != 0 {
		goto ah
	}
	dK = 640
ai:
	b0 = dK | aP
	if bZ != 0 {
		goto aj
	}
	dL = b0 | 163840
	if aQ != 0 {
		dO = dL
		goto q
	}
	b1 = dL
ak:
	if bZ != 0 {
		goto al
	}
	dP = b1
am:
	aR = dP
i:
	if dx&(ao^-1)&aR == 0 {
		E = B
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(ap) < uint32(B) {
		goto an
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B != 0 {
		goto ao
	}
	dT = dQ
	dU = ap
	b3 = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b3
	iA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iA
	oh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+88))
	oj = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oj
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = oi
	iC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iC
	E = b3
p:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 8 < uint32(iE-b4) {
		b8 = b4
		goto r
	}
	dV = 16
	bd = c + dV
	dW = 9
	dX = 1
	iF = m.G0
	aq = iF - dV
	m.G0 = aq
	b5 = dW + b4
	if uint32(dW) <= uint32(b5) {
		goto aq
	}
	dY = 0
	Fn257(m, dY, dY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if ar&48 == 0 {
		bj = ar
		goto j
	}
	d8 = l3 & 65281
	if aL&1 != 0 {
		goto ar
	}
	if d8 == 2560 {
		goto s
	}
	bj = ar
j:
	if bj&262080 == 0 {
		goto t
	}
	if l3&1 != 0 {
		goto as
	}
	jv = m.G1
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(jv+206968+int32(uint32(l3)>>8)&255))))
	if jw != 0 {
		goto t
	}
as:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ec == 0 {
		goto at
	}
	aA = ec + -1
	if uint32(aA) <= 3 {
		goto au
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cd = *(*int32)(unsafe.Add(a, uint32(aU)+1))
	*(*uint8)(unsafe.Add(a, uint32(aU)+1)) = uint8(cd)
	jx = int32(uint32(cd) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aU)+4)) = uint8(jx)
	ed = cd | 81920
	jy = int32(uint32(ed) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aU)+3)) = uint8(jy)
	jz = int32(uint32(ed) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aU)+2)) = uint8(jz)
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(aB) < uint32(E) {
		goto av
	}
	if E == 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ef = *(*int32)(unsafe.Add(a, uint32(w)+336))
	if uint32(ef) <= uint32(ch) {
		gm = ch
		gn = ef
		goto u
	}
	eg = 2
	eh = cg + E<<(uint(eg)%32)
	ci = l3 & 1
	ei = 255
	Z = int32(uint32(l3)>>8) & ei
	ej = cg
	ek = ch
aw:
	bk = ej + 4
	jM = *(*int32)(unsafe.Add(a, uint32(w)+332))
	N = jM + ek*20
	jN = *(*int32)(unsafe.Add(a, uint32(N)))
	switch jN {
	default:
	case 1:
		goto ax
	case 2:
		goto ay
	case 3, 4, 5, 6, 7:
		goto a
	case 8:
		goto az
	}
	if ci != 0 {
		goto a
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if uint32(Z) < uint32(kq) {
		goto a
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if uint32(kr) < uint32(Z) {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eA == 0 {
		goto aA
	}
	aE = eA + -1
	if uint32(aE) <= 3 {
		goto aB
	}
	ks = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cz = ks
	cA = kt
v:
	k0 = *(*int32)(unsafe.Add(a, uint32(cA)+1))
	Fn3173(m, w, cz, k0, dw, bW)
	a = m.M
a:
	if bk == eh {
		goto k
	}
aC:
	cJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	eV = *(*int32)(unsafe.Add(a, uint32(w)+336))
	if uint32(eV) <= uint32(cJ) {
		gm = cJ
		gn = eV
		goto u
	}
	ej = bk
	ek = cJ
	goto aw
aD:
	d7 = 0
	b9 = 4
	i6 = m.G1
	ca = i6 + 530344
	i7 = m.G0
	l = i7 - 32
	m.G0 = l
	if uint32(ay) < uint32(d7) {
		goto aE
	}
	if uint32(ay) < uint32(b9) {
		goto aF
	}
	i8 = m.G2
	gG = base.I64_extend_i32_u(i8+32) << 32
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ay
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gG | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gG | base.I64_extend_i32_u(l+8)
	jd = m.G1
	Fn217(m, jd+1881, l+16, ca)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	i2 = m.G1
	i3 = m.G0
	W = i3 - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 0
	i4 = m.G2
	gF = base.I64_extend_i32_u(i4+32) << 32
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = gF | base.I64_extend_i32_u(W+12)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = gF | base.I64_extend_i32_u(W+8)
	i5 = m.G1
	Fn217(m, i5+1824, W+16, i2+530904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bg = 0
	iT = m.G1
	bh = iT + 531272
	iU = m.G0
	f = iU - 32
	m.G0 = f
	if uint32(ap) < uint32(bg) {
		goto aH
	}
	if uint32(ap) < uint32(B) {
		goto aI
	}
	iV = m.G2
	bF = base.I64_extend_i32_u(iV+32) << 32
	if uint32(bg) <= uint32(B) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bF | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bF | base.I64_extend_i32_u(f+8)
	iW = m.G1
	Fn217(m, iW+1206, f+16, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	V = ao | 32
	goto c
x:
	V = ao | 32
	goto c
aK:
	bb = ax + 1
	il = m.G1
	bc = il + 527164
	im = m.G0
	e = im - 32
	m.G0 = e
	if uint32(x) < uint32(bb) {
		goto aL
	}
	if uint32(x) < uint32(x) {
		goto aM
	}
	in = m.G2
	bE = base.I64_extend_i32_u(in+32) << 32
	if uint32(bb) <= uint32(x) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bE | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bE | base.I64_extend_i32_u(e+8)
	io = m.G1
	Fn217(m, io+1206, e+16, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a8
	dE = m.G2
	gz = 32
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(dE+359)<<(uint(gz)%64) | base.I64_extend_i32_u(c+48)
	gA = base.I64_extend_i32_u(dE+39) << (uint(gz) % 64)
	dF = 32
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gA | base.I64_extend_i32_u(c+dF)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gA | base.I64_extend_i32_u(c+52)
	dG = m.G1
	ij = m.G0
	U = ij - dF
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dG + 1936
	ik = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+28)) = uint16(ik)
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = dG + 531288
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = U + 12
	Fn2771(m, U+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	ie = m.G1
	ig = m.G0
	dD = 32
	T = ig - dD
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ba
	ih = m.G2
	gy = base.I64_extend_i32_u(ih+dD) << 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = gy | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = gy | base.I64_extend_i32_u(T+12)
	ii = m.G1
	Fn217(m, ii+1375, T+16, ie+531352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	ia = m.G1
	ib = m.G0
	dC = 32
	S = ib - dC
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = an
	ic = m.G2
	gx = base.I64_extend_i32_u(ic+dC) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = gx | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = gx | base.I64_extend_i32_u(S+12)
	id = m.G1
	Fn217(m, id+1375, S+16, ia+531336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	h8 = m.G1
	h9 = m.G1
	Fn296(m, h9+76155, 43, h8+530856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	h6 = m.G1
	h7 = m.G1
	Fn296(m, h7+76155, 43, h6+530872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dB = 9
	bX = 13
	hY = m.G1
	bY = hY + 530888
	hZ = m.G0
	k = hZ - 32
	m.G0 = k
	if uint32(v) < uint32(dB) {
		goto aR
	}
	if uint32(v) < uint32(bX) {
		goto aS
	}
	h0 = m.G2
	gu = base.I64_extend_i32_u(h0+32) << 32
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gu | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gu | base.I64_extend_i32_u(k+8)
	h5 = m.G1
	Fn217(m, h5+1881, k+16, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dz = 0
	hU = m.G1
	hV = m.G0
	dA = 32
	R = hV - dA
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = dz
	hW = m.G2
	gt = base.I64_extend_i32_u(hW+dA) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = gt | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = gt | base.I64_extend_i32_u(R+12)
	hX = m.G1
	Fn217(m, hX+1375, R+16, hU+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	hQ = m.G1
	hR = m.G0
	dy = 32
	Q = hR - dy
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bK
	hS = m.G2
	gs = base.I64_extend_i32_u(hS+dy) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = gs | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = gs | base.I64_extend_i32_u(Q+12)
	hT = m.G1
	Fn217(m, hT+1375, Q+16, hQ+530232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	do = 0
	x = dl
	P = do
	bM = aM + L
	dp = do
aT:
	bN = 0
	bO = bN
	bP = bN
	bR = bN
	ax = bO
	a9 = bP
	bQ = bR
aU:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(bM+ax))))
	if -1 < bS {
		goto aV
	}
	dq = ax + 1
	if x != dq {
		bO = dq
		bP = a9 + 7
		bR = int32(int64(bS&127<<(uint(a9)%32)) | int64(bQ))
		ax = bO
		a9 = bP
		bQ = bR
		goto aU
	}
	dr = 0
	bT = dr
	bU = dr
aW:
	ds = 1
	an = int32(uint32(bT)>>(uint(ds)%32)) ^ (0 - bT&ds) + dp
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = an
	if uint32(dn) <= uint32(an) {
		goto aQ
	}
	dt = hM + an<<2
	ba = *(*int32)(unsafe.Add(a, uint32(dt)))
	if uint32(P) <= uint32(ba) {
		goto aX
	}
	if uint32(a8) <= uint32(ba) {
		goto aP
	}
	hN = *(*int32)(unsafe.Add(a, uint32(dm+ba<<2)))
	if hN == an {
		bV = P
		goto aY
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	if uint32(a8) <= uint32(P) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(dm+P<<2))) = an
	du = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = du
	*(*int32)(unsafe.Add(a, uint32(dt))) = P
	bV = du
aY:
	dv = x - bU
	if dv != 0 {
		x = dv
		P = bV
		bM = bM + bU
		dp = an
		goto aT
	}
	B = bV
	goto Z
X:
	hD = m.G1
	a7 = hD + 527180
	hE = m.G0
	d = hE - 32
	m.G0 = d
	if uint32(v) < uint32(L) {
		goto aZ
	}
	if uint32(v) < uint32(v) {
		goto a0
	}
	hF = m.G2
	bD = base.I64_extend_i32_u(hF+32) << 32
	if uint32(L) <= uint32(v) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bD | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bD | base.I64_extend_i32_u(d+8)
	hG = m.G1
	Fn217(m, hG+1206, d+16, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bD | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bD | base.I64_extend_i32_u(d+8)
	hL = m.G1
	Fn217(m, hL+1881, d+16, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	hJ = m.G2
	gr = base.I64_extend_i32_u(hJ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gr | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gr | base.I64_extend_i32_u(d+8)
	hK = m.G1
	Fn217(m, hK+1881, d+16, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	hH = m.G2
	gq = base.I64_extend_i32_u(hH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gq | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gq | base.I64_extend_i32_u(d+8)
	hI = m.G1
	Fn217(m, hI+1824, d+16, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	if uint32(x) <= uint32(ax) {
		goto aK
	}
	bT = int32(int64(bS<<(uint(a9)%32)) | int64(bQ))
	bU = ax + 1
	goto aW
aa:
	switch aN&255 + -10 {
	case 0:
	default:
		V = ao
		goto c
	case 3:
		goto a2
	}
	if aL&1 != 0 {
		goto x
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if hP&8 == 0 {
		goto x
	}
	V = ao
	goto c
a2:
	if aL&1 == 0 {
		goto w
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if hO&8 == 0 {
		goto w
	}
	V = ao
	goto c
aS:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	h3 = m.G2
	gw = base.I64_extend_i32_u(h3+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gw | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gw | base.I64_extend_i32_u(k+8)
	h4 = m.G1
	Fn217(m, h4+1881, k+16, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	h1 = m.G2
	gv = base.I64_extend_i32_u(h1+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gv | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gv | base.I64_extend_i32_u(k+8)
	h2 = m.G1
	Fn217(m, h2+1824, k+16, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bE | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bE | base.I64_extend_i32_u(e+8)
	it = m.G1
	Fn217(m, it+1881, e+16, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ir = m.G2
	gC = base.I64_extend_i32_u(ir+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gC | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gC | base.I64_extend_i32_u(e+8)
	is = m.G1
	Fn217(m, is+1881, e+16, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ip = m.G2
	gB = base.I64_extend_i32_u(ip+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gB | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gB | base.I64_extend_i32_u(e+8)
	iq = m.G1
	Fn217(m, iq+1824, e+16, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dH = V
	goto ac
ad:
	aO = V
	goto ae
af:
	if l3&1 != 0 {
		goto h
	}
	if aN&255 == 10 {
		aP = aO
		goto g
	}
	goto h
aj:
	if aQ != 0 {
		aR = b0
		goto i
	}
	b1 = b0
	goto ak
q:
	aR = dO | 10240
	goto i
ag:
	if aQ != 0 {
		goto a3
	}
	dM = 164480
a4:
	dN = aP | dM
	if aQ == 0 {
		aR = dN
		goto i
	}
	dO = dN
	goto q
ah:
	dK = 320
	goto ai
a3:
	dM = 164160
	goto a4
al:
	dP = b1 | 5120
	goto am
ao:
	b2 = dQ
	dR = B << 2
a5:
	iw = *(*int32)(unsafe.Add(a, uint32(b2)))
	Fn3173(m, w, iw, aR, dw, bW)
	a = m.M
	dS = dR + -4
	if dS != 0 {
		b2 = b2 + 4
		dR = dS
		goto a5
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+100))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dT = iz
	dU = iy
	b3 = ix
	goto ap
r:
	iM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d2 = iM + b8
	*(*int64)(unsafe.Add(a, uint32(d2))) = 0
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(d2)+8)) = uint8(d3)
	ok = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ok
	d4 = b8 + 9
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d4
	be = *(*int32)(unsafe.Add(a, uint32(w)+312))
	if be&60 == d3 {
		ar = be
		goto d
	}
	if l3&1 != 0 {
		ar = be
		goto d
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(w)+352)))
	d5 = 255
	if iN&d5 != int32(uint32(l3)>>8)&d5 {
		ar = be
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d6 == 0 {
		goto aG
	}
	ay = d6 + -1
	if uint32(ay) <= 3 {
		goto aD
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(aS)+1))
	iO = int32(uint32(bf) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aS)+4)) = uint8(iO)
	iP = int32(uint32(bf) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aS)+3)) = uint8(iP)
	iQ = int32(uint32(bf) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aS)+2)) = uint8(iQ)
	iR = bf | 4
	*(*uint8)(unsafe.Add(a, uint32(aS)+1)) = uint8(iR)
	iS = *(*int32)(unsafe.Add(a, uint32(w)+312))
	ar = iS
	goto d
a6:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b8 = iL
	goto r
aq:
	dZ = *(*int32)(unsafe.Add(a, uint32(bd)))
	iG = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	d0 = 8
	d1 = dZ << 1
	if uint32(b5) < uint32(d1) {
		goto a7
	}
	b6 = b5
a8:
	if uint32(b6) < uint32(d0) {
		goto a9
	}
	b7 = b6
ba:
	Fn3157(m, aq+4, dZ, iG, b7, dX, dX)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if iH != 1 {
		goto bb
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	Fn257(m, iI, iJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	b6 = d1
	goto a8
a9:
	b7 = d0
	goto ba
bb:
	iK = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(bd))) = b7
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = iK
	m.G0 = aq + 16
	goto a6
aJ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bF | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bF | base.I64_extend_i32_u(f+8)
	i1 = m.G1
	Fn217(m, i1+1881, f+16, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	iZ = m.G2
	gE = base.I64_extend_i32_u(iZ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gE | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gE | base.I64_extend_i32_u(f+8)
	i0 = m.G1
	Fn217(m, i0+1881, f+16, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	iX = m.G2
	gD = base.I64_extend_i32_u(iX+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gD | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gD | base.I64_extend_i32_u(f+8)
	iY = m.G1
	Fn217(m, iY+1824, f+16, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ay
	jb = m.G2
	gI = base.I64_extend_i32_u(jb+32) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gI | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gI | base.I64_extend_i32_u(l+8)
	jc = m.G1
	Fn217(m, jc+1881, l+16, ca)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ay
	i9 = m.G2
	gH = base.I64_extend_i32_u(i9+32) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gH | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gH | base.I64_extend_i32_u(l+8)
	ja = m.G1
	Fn217(m, ja+1824, l+16, ca)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d9 == 0 {
		goto bc
	}
	az = d9 + -1
	if uint32(az) <= 3 {
		goto bd
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(aT)+1))
	je = int32(uint32(bi) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aT)+4)) = uint8(je)
	ea = 16
	jf = int32(uint32(bi) >> (uint(ea) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aT)+3)) = uint8(jf)
	jg = int32(uint32(bi) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aT)+2)) = uint8(jg)
	jh = bi | ea
	*(*uint8)(unsafe.Add(a, uint32(aT)+1)) = uint8(jh)
	ji = *(*int32)(unsafe.Add(a, uint32(w)+312))
	bj = ji
	goto j
ar:
	if d8 != 3328 {
		bj = ar
		goto j
	}
	goto s
bd:
	eb = 0
	cb = 4
	jn = m.G1
	cc = jn + 530344
	jo = m.G0
	n = jo - 32
	m.G0 = n
	if uint32(az) < uint32(eb) {
		goto be
	}
	if uint32(az) < uint32(cb) {
		goto bf
	}
	jp = m.G2
	gK = base.I64_extend_i32_u(jp+32) << 32
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = az
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gK | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gK | base.I64_extend_i32_u(n+8)
	ju = m.G1
	Fn217(m, ju+1881, n+16, cc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	jj = m.G1
	jk = m.G0
	X = jk - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 0
	jl = m.G2
	gJ = base.I64_extend_i32_u(jl+32) << 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = gJ | base.I64_extend_i32_u(X+12)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = gJ | base.I64_extend_i32_u(X+8)
	jm = m.G1
	Fn217(m, jm+1824, X+16, jj+530904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = az
	js = m.G2
	gM = base.I64_extend_i32_u(js+32) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gM | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gM | base.I64_extend_i32_u(n+8)
	jt = m.G1
	Fn217(m, jt+1881, n+16, cc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = az
	jq = m.G2
	gL = base.I64_extend_i32_u(jq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gL | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gL | base.I64_extend_i32_u(n+8)
	jr = m.G1
	Fn217(m, jr+1824, n+16, cc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	ee = 0
	ce = 4
	jE = m.G1
	cf = jE + 530344
	jF = m.G0
	o = jF - 32
	m.G0 = o
	if uint32(aA) < uint32(ee) {
		goto bg
	}
	if uint32(aA) < uint32(ce) {
		goto bh
	}
	jG = m.G2
	gO = base.I64_extend_i32_u(jG+32) << 32
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aA
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gO | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gO | base.I64_extend_i32_u(o+8)
	jL = m.G1
	Fn217(m, jL+1881, o+16, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	jA = m.G1
	jB = m.G0
	Y = jB - 32
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 0
	jC = m.G2
	gN = base.I64_extend_i32_u(jC+32) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = gN | base.I64_extend_i32_u(Y+12)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = gN | base.I64_extend_i32_u(Y+8)
	jD = m.G1
	Fn217(m, jD+1824, Y+16, jA+530904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aA
	jJ = m.G2
	gQ = base.I64_extend_i32_u(jJ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gQ | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gQ | base.I64_extend_i32_u(o+8)
	jK = m.G1
	Fn217(m, jK+1881, o+16, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aA
	jH = m.G2
	gP = base.I64_extend_i32_u(jH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gP | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gP | base.I64_extend_i32_u(o+8)
	jI = m.G1
	Fn217(m, jI+1824, o+16, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	oc = m.G1
	od = m.G0
	gp = 32
	am = od - gp
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = gn
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = gm
	oe = m.G2
	hw = base.I64_extend_i32_u(oe+gp) << 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = hw | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = hw | base.I64_extend_i32_u(am+12)
	of = m.G1
	Fn217(m, of+1375, am+16, oc+528584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if O == 0 {
		goto bi
	}
	mj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if mk&2 == 0 {
		goto bj
	}
	e3 = O + -13
	e4 = e3 & 3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e4
	if e4 != 0 {
		goto bk
	}
	if uint32(O) <= 12 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cK)+9)) = int32(uint32(e3) >> 2)
bj:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mj
	Fn3174(m, w, bW, c+56)
	a = m.M
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+56))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	D = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e6 = D + 20
	ml = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	mp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+644))
	mu = *(*int32)(unsafe.Add(a, uint32(j)+648))
	e9 = base.B2i32(uint32(mu) < uint32(int32(int64(cL<<3+e6+ml*12+mm+mn+(mo+e7+mp+mq+mr+ms+mt)<<2)+int64(int32(4)<<(uint(e8)%32))))) | base.B2i32(134217726 < uint32(e7))
	if e9 == e5 {
		goto bm
	}
	cM = int32(uint32(dh) >> (uint(e8&31) % 32))
	if uint32(cL) <= uint32(cM) {
		goto bn
	}
	mv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cN = mv + cM<<3
	fa = *(*int32)(unsafe.Add(a, uint32(cN)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb + 1
	if fb < 0 {
		goto y
	}
	mw = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(cN)))
	my = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if my != 1 {
		goto z
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fd + -1
	if fd != 1 {
		goto z
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mA = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Fn1414(m, mz, mA)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
bm:
	fk = base.I32_wrap_i64(int64(uint64(bJ) >> 32))
	fl = Fn3175(m, b, fk, D)
	a = m.M
	if fl == 0 {
		goto bo
	}
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fn
	mT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	mU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bJ
	if mU == fn {
		aJ = fm
		goto A
	}
	f9 = mT
	ga = fm
bp:
	m.Env.Free(m, f9)
	a = m.M
	aJ = ga
A:
	if e9 == 0 {
		a4 = l2
		goto e
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch n0 {
	default:
	case 1:
		goto bq
	case 2:
		a4 = dd
		goto e
	}
	gc = m.G1
	n2 = m.G0
	aK = n2 - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(aK))) = gc + 207412
	n3 = m.G2
	gd = 8
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = base.I64_extend_i32_u(n3+gd)<<32 | base.I64_extend_i32_u(aK)
	n4 = m.G1
	Fn217(m, n4+3861, aK+gd, gc+530120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bt = 0
	ma = m.G1
	bu = ma + 531272
	mb = m.G0
	i = mb - 32
	m.G0 = i
	if uint32(aB) < uint32(bt) {
		goto br
	}
	if uint32(aB) < uint32(E) {
		goto bs
	}
	mc = m.G2
	bI = base.I64_extend_i32_u(mc+32) << 32
	if uint32(bt) <= uint32(E) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bI | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bI | base.I64_extend_i32_u(i+8)
	md = m.G1
	Fn217(m, md+1206, i+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if lO == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(w)+312))
	if br&262080 == 0 {
		bs = br
		goto l
	}
	if l3&1 != 0 {
		bs = br
		goto l
	}
	lP = m.G1
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(lP+206968+Z))))
	if lQ != 1 {
		bs = br
		goto l
	}
	lR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if lR == 0 {
		goto bu
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	lT = lS | 4
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(lT)
	lU = *(*int32)(unsafe.Add(a, uint32(w)+312))
	bs = lU
l:
	if bs&48 == 0 {
		goto b
	}
	eX = l3 & 65281
	if aL&1 != 0 {
		goto bv
	}
	if eX == 3328 {
		goto B
	}
	goto b
C:
	if hA&ei != 0 {
		goto k
	}
	if bk == eh {
		goto k
	}
	goto aC
m:
	lp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 3 < uint32(lp-A) {
		cG = A
		goto D
	}
	bp = c + 32
	eN = 4
	eO = 1
	lq = m.G0
	au = lq - 16
	m.G0 = au
	cD = eN + A
	if uint32(eN) <= uint32(cD) {
		goto bw
	}
	eP = 0
	Fn257(m, eP, eP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(cr+C))) = 0
	A = y
	goto m
by:
	ll = m.G1
	lm = m.G0
	eM = 32
	af = lm - eM
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = Z
	ln = m.G2
	ha = base.I64_extend_i32_u(ln+eM) << 32
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = ha | base.I64_extend_i32_u(af+8)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = ha | base.I64_extend_i32_u(af+12)
	lo = m.G1
	Fn217(m, lo+1375, af+16, ll+530712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	eK = 0
	lh = m.G1
	li = m.G0
	eL = 32
	ae = li - eL
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = eK
	lj = m.G2
	g9 = base.I64_extend_i32_u(lj+eL) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = g9 | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = g9 | base.I64_extend_i32_u(ae+12)
	lk = m.G1
	Fn217(m, lk+1375, ae+16, lh+531208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	eI = 0
	ld = m.G1
	le = m.G0
	eJ = 32
	ad = le - eJ
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = eI
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = eI
	lf = m.G2
	g8 = base.I64_extend_i32_u(lf+eJ) << 32
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = g8 | base.I64_extend_i32_u(ad+8)
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = g8 | base.I64_extend_i32_u(ad+12)
	lg = m.G1
	Fn217(m, lg+1375, ad+16, ld+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	eH = 0
	cB = 4
	k5 = m.G1
	cC = k5 + 530344
	k6 = m.G0
	s = k6 - 32
	m.G0 = s
	if uint32(aG) < uint32(eH) {
		goto bC
	}
	if uint32(aG) < uint32(cB) {
		goto bD
	}
	k7 = m.G2
	g5 = base.I64_extend_i32_u(k7+32) << 32
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aG
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = g5 | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = g5 | base.I64_extend_i32_u(s+8)
	lc = m.G1
	Fn217(m, lc+1881, s+16, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	k1 = m.G1
	k2 = m.G0
	ac = k2 - 32
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 0
	k3 = m.G2
	g4 = base.I64_extend_i32_u(k3+32) << 32
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = g4 | base.I64_extend_i32_u(ac+12)
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = g4 | base.I64_extend_i32_u(ac+8)
	k4 = m.G1
	Fn217(m, k4+1824, ac+16, k1+530360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if ci != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(eE) <= uint32(Z) {
		goto by
	}
	kY = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(kY+Z<<(uint(eg)%32))))
	if eF == 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eG == 0 {
		goto bE
	}
	aG = eG + -1
	if uint32(aG) <= 3 {
		goto bB
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cz = eF
	cA = kZ
	goto v
ax:
	if ci != 0 {
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(N+8)))
	aX = kG + 5
	cw = kH << 3
bF:
	if cw == 0 {
		goto a
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(aX+-1))))
	if uint32(Z) < uint32(kI) {
		goto a
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if uint32(kJ) < uint32(Z) {
		aX = aX + 8
		cw = cw + -8
		goto bF
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eC == 0 {
		goto bG
	}
	aF = eC + -1
	if uint32(aF) <= 3 {
		goto bH
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aX+-5)))
	kL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cz = kK
	cA = kL
	goto v
az:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aV == 0 {
		goto bA
	}
	el = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if em&2 != 0 {
		A = aV
		goto m
	}
	if el == 0 {
		goto bI
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(jO-aV) <= 3 {
		goto bJ
	}
	aC = cj
	aW = aV
bK:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(aC+aW))) = et
	C = aW + 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	if C == et {
		goto bz
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	jX = cn | 2
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(jX)
	if cn&1 == 0 {
		goto bL
	}
	jY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 3 < uint32(jY-C) {
		bn = C
		cr = aC
		goto E
	}
	bm = c + 32
	eu = 1
	jZ = m.G0
	at = jZ - 16
	m.G0 = at
	co = aW + 8
	if 4 <= uint32(co) {
		goto bM
	}
	ev = 0
	Fn257(m, ev, ev)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	kp = em | 1
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(kp)
	goto C
bJ:
	bl = c + 32
	en = 4
	eo = 1
	jP = m.G0
	as = jP - 16
	m.G0 = as
	ck = en + aV
	if uint32(en) <= uint32(ck) {
		goto bN
	}
	ep = 0
	Fn257(m, ep, ep)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = jV
	aW = jW
	goto bK
bN:
	eq = *(*int32)(unsafe.Add(a, uint32(bl)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	er = 8
	es = eq << 1
	if uint32(ck) < uint32(es) {
		goto bP
	}
	cl = ck
bQ:
	if uint32(cl) < uint32(er) {
		goto bR
	}
	cm = cl
bS:
	Fn3157(m, as+4, eq, jQ, cm, eo, eo)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if jR != 1 {
		goto bT
	}
	jS = *(*int32)(unsafe.Add(a, uint32(as)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Fn257(m, jS, jT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	cl = es
	goto bQ
bR:
	cm = er
	goto bS
bT:
	jU = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cm
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = jU
	m.G0 = as + 16
	goto bO
bL:
	ko = cn | 3
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(ko)
	A = C
	goto m
E:
	*(*int32)(unsafe.Add(a, uint32(cr+bn))) = 0
	y = bn + 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	if uint32(y) < uint32(C) {
		goto bU
	}
	aD = bn - aW
	if 3 < uint32(aD) {
		goto bx
	}
	ez = 0
	cs = 4
	j7 = m.G1
	ct = j7 + 533388
	j8 = m.G0
	p = j8 - 32
	m.G0 = p
	if uint32(aD) < uint32(ez) {
		goto bV
	}
	if uint32(aD) < uint32(cs) {
		goto bW
	}
	j9 = m.G2
	gR = base.I64_extend_i32_u(j9+32) << 32
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aD
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gR | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gR | base.I64_extend_i32_u(p+8)
	ke = m.G1
	Fn217(m, ke+1881, p+16, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bn = j6
	cr = j5
	goto E
bM:
	ew = *(*int32)(unsafe.Add(a, uint32(bm)))
	j0 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ex = 8
	ey = ew << 1
	if uint32(co) < uint32(ey) {
		goto bY
	}
	cp = co
bZ:
	if uint32(cp) < uint32(ex) {
		goto b0
	}
	cq = cp
b1:
	Fn3157(m, at+4, ew, j0, cq, eu, eu)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if j1 != 1 {
		goto b2
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn257(m, j2, j3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	cp = ey
	goto bZ
b0:
	cq = ex
	goto b1
b2:
	j4 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cq
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = j4
	m.G0 = at + 16
	goto bX
bU:
	kf = m.G1
	bo = kf + 532768
	kg = m.G0
	g = kg - 32
	m.G0 = g
	if uint32(y) < uint32(C) {
		goto b3
	}
	if uint32(y) < uint32(y) {
		goto b4
	}
	kh = m.G2
	bG = base.I64_extend_i32_u(kh+32) << 32
	if uint32(C) <= uint32(y) {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bG | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bG | base.I64_extend_i32_u(g+8)
	ki = m.G1
	Fn217(m, ki+1206, g+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aD
	kc = m.G2
	gT = base.I64_extend_i32_u(kc+32) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gT | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gT | base.I64_extend_i32_u(p+8)
	kd = m.G1
	Fn217(m, kd+1881, p+16, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aD
	ka = m.G2
	gS = base.I64_extend_i32_u(ka+32) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gS | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gS | base.I64_extend_i32_u(p+8)
	kb = m.G1
	Fn217(m, kb+1824, p+16, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bG | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bG | base.I64_extend_i32_u(g+8)
	kn = m.G1
	Fn217(m, kn+1881, g+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	kl = m.G2
	gV = base.I64_extend_i32_u(kl+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gV | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gV | base.I64_extend_i32_u(g+8)
	km = m.G1
	Fn217(m, km+1881, g+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	kj = m.G2
	gU = base.I64_extend_i32_u(kj+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gU | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gU | base.I64_extend_i32_u(g+8)
	kk = m.G1
	Fn217(m, kk+1824, g+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	eB = 0
	cu = 4
	ky = m.G1
	cv = ky + 530344
	kz = m.G0
	q = kz - 32
	m.G0 = q
	if uint32(aE) < uint32(eB) {
		goto b6
	}
	if uint32(aE) < uint32(cu) {
		goto b7
	}
	kA = m.G2
	gX = base.I64_extend_i32_u(kA+32) << 32
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aE
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gX | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gX | base.I64_extend_i32_u(q+8)
	kF = m.G1
	Fn217(m, kF+1881, q+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	ku = m.G1
	kv = m.G0
	aa = kv - 32
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 0
	kw = m.G2
	gW = base.I64_extend_i32_u(kw+32) << 32
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = gW | base.I64_extend_i32_u(aa+12)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = gW | base.I64_extend_i32_u(aa+8)
	kx = m.G1
	Fn217(m, kx+1824, aa+16, ku+530360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aE
	kD = m.G2
	gZ = base.I64_extend_i32_u(kD+32) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gZ | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gZ | base.I64_extend_i32_u(q+8)
	kE = m.G1
	Fn217(m, kE+1881, q+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aE
	kB = m.G2
	gY = base.I64_extend_i32_u(kB+32) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gY | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gY | base.I64_extend_i32_u(q+8)
	kC = m.G1
	Fn217(m, kC+1824, q+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	eD = 0
	cx = 4
	kQ = m.G1
	cy = kQ + 530344
	kR = m.G0
	r = kR - 32
	m.G0 = r
	if uint32(aF) < uint32(eD) {
		goto b8
	}
	if uint32(aF) < uint32(cx) {
		goto b9
	}
	kS = m.G2
	g1 = base.I64_extend_i32_u(kS+32) << 32
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aF
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = g1 | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = g1 | base.I64_extend_i32_u(r+8)
	kX = m.G1
	Fn217(m, kX+1881, r+16, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	kM = m.G1
	kN = m.G0
	ab = kN - 32
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 0
	kO = m.G2
	g0 = base.I64_extend_i32_u(kO+32) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = g0 | base.I64_extend_i32_u(ab+12)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = g0 | base.I64_extend_i32_u(ab+8)
	kP = m.G1
	Fn217(m, kP+1824, ab+16, kM+530360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aF
	kV = m.G2
	g3 = base.I64_extend_i32_u(kV+32) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = g3 | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = g3 | base.I64_extend_i32_u(r+8)
	kW = m.G1
	Fn217(m, kW+1881, r+16, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aF
	kT = m.G2
	g2 = base.I64_extend_i32_u(kT+32) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = g2 | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = g2 | base.I64_extend_i32_u(r+8)
	kU = m.G1
	Fn217(m, kU+1824, r+16, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aG
	la = m.G2
	g7 = base.I64_extend_i32_u(la+32) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = g7 | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = g7 | base.I64_extend_i32_u(s+8)
	lb = m.G1
	Fn217(m, lb+1881, s+16, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aG
	k8 = m.G2
	g6 = base.I64_extend_i32_u(k8+32) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = g6 | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = g6 | base.I64_extend_i32_u(s+8)
	k9 = m.G1
	Fn217(m, k9+1824, s+16, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(eT+cG))) = 0
	z = cG + 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	if uint32(z) < uint32(A) {
		goto ca
	}
	aH = z - A
	if 3 < uint32(aH) {
		goto cb
	}
	eU = 0
	cH = 4
	lx = m.G1
	cI = lx + 533388
	ly = m.G0
	t = ly - 32
	m.G0 = t
	if uint32(aH) < uint32(eU) {
		goto cc
	}
	if uint32(aH) < uint32(cH) {
		goto cd
	}
	lz = m.G2
	hb = base.I64_extend_i32_u(lz+32) << 32
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aH
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = hb | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = hb | base.I64_extend_i32_u(t+8)
	lE = m.G1
	Fn217(m, lE+1881, t+16, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	lw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cG = lw
	goto D
bw:
	eQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	lr = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	eR = 8
	eS = eQ << 1
	if uint32(cD) < uint32(eS) {
		goto cf
	}
	cE = cD
cg:
	if uint32(cE) < uint32(eR) {
		goto ch
	}
	cF = cE
ci:
	Fn3157(m, au+4, eQ, lr, cF, eO, eO)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if ls != 1 {
		goto cj
	}
	lt = *(*int32)(unsafe.Add(a, uint32(au)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn257(m, lt, lu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	cE = eS
	goto cg
ch:
	cF = eR
	goto ci
cj:
	lv = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cF
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = lv
	m.G0 = au + 16
	goto ce
cb:
	*(*int32)(unsafe.Add(a, uint32(eT+A))) = el
	goto C
ca:
	lF = m.G1
	bq = lF + 532768
	lG = m.G0
	h = lG - 32
	m.G0 = h
	if uint32(z) < uint32(A) {
		goto ck
	}
	if uint32(z) < uint32(z) {
		goto cl
	}
	lH = m.G2
	bH = base.I64_extend_i32_u(lH+32) << 32
	if uint32(A) <= uint32(z) {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bH | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bH | base.I64_extend_i32_u(h+8)
	lI = m.G1
	Fn217(m, lI+1206, h+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aH
	lC = m.G2
	hd = base.I64_extend_i32_u(lC+32) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = hd | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = hd | base.I64_extend_i32_u(t+8)
	lD = m.G1
	Fn217(m, lD+1881, t+16, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aH
	lA = m.G2
	hc = base.I64_extend_i32_u(lA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = hc | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = hc | base.I64_extend_i32_u(t+8)
	lB = m.G1
	Fn217(m, lB+1824, t+16, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bH | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bH | base.I64_extend_i32_u(h+8)
	lN = m.G1
	Fn217(m, lN+1881, h+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	lL = m.G2
	hf = base.I64_extend_i32_u(lL+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = hf | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = hf | base.I64_extend_i32_u(h+8)
	lM = m.G1
	Fn217(m, lM+1881, h+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	lJ = m.G2
	he = base.I64_extend_i32_u(lJ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = he | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = he | base.I64_extend_i32_u(h+8)
	lK = m.G1
	Fn217(m, lK+1824, h+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	e1 = 0
	l6 = m.G1
	l7 = m.G0
	e2 = 32
	ah = l7 - e2
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = e1
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = e1
	l8 = m.G2
	hh = base.I64_extend_i32_u(l8+e2) << 32
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = hh | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = hh | base.I64_extend_i32_u(ah+12)
	l9 = m.G1
	Fn217(m, l9+1375, ah+16, l6+532480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if lV == 0 {
		goto cn
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	lX = lW | 8
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(lX)
	goto b
bv:
	if eX != 2560 {
		goto b
	}
	goto B
cn:
	eZ = 0
	lY = m.G1
	lZ = m.G0
	e0 = 32
	ag = lZ - e0
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = eZ
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = eZ
	l4 = m.G2
	hg = base.I64_extend_i32_u(l4+e0) << 32
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = hg | base.I64_extend_i32_u(ag+8)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = hg | base.I64_extend_i32_u(ag+12)
	l5 = m.G1
	Fn217(m, l5+1375, ag+16, lY+532496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bI | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bI | base.I64_extend_i32_u(i+8)
	mi = m.G1
	Fn217(m, mi+1881, i+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	mg = m.G2
	hj = base.I64_extend_i32_u(mg+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = hj | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = hj | base.I64_extend_i32_u(i+8)
	mh = m.G1
	Fn217(m, mh+1881, i+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	me = m.G2
	hi = base.I64_extend_i32_u(me+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = hi | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = hi | base.I64_extend_i32_u(i+8)
	mf = m.G1
	Fn217(m, mf+1824, i+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gl
	*(*int32)(unsafe.Add(a, uint32(l0))) = gk
	m.G0 = c + 80
	return
co:
	da = *(*int32)(unsafe.Add(a, uint32(b)+148))
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da != nQ {
		goto G
	}
	bB = b + 140
	nR = m.G0
	aw = nR - 16
	m.G0 = aw
	db = 4
	f5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	nS = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	f6 = f5 << 1
	if uint32(db) < uint32(f6) {
		goto cp
	}
	dc = db
cq:
	Fn3157(m, aw+db, f5, nS, dc, 4, 8)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if nT != 1 {
		goto cr
	}
	nU = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	nV = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Fn257(m, nU, nV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	mP = m.G1
	mQ = m.G0
	fj = 32
	aj = mQ - fj
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cM
	mR = m.G2
	ho = base.I64_extend_i32_u(mR+fj) << 32
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = ho | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = ho | base.I64_extend_i32_u(aj+12)
	mS = m.G1
	Fn217(m, mS+1375, aj+16, mP+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	fi = 9
	cP = 13
	mH = m.G1
	cQ = mH + 531224
	mI = m.G0
	u = mI - 32
	m.G0 = u
	if uint32(O) < uint32(fi) {
		goto cs
	}
	if uint32(O) < uint32(cP) {
		goto ct
	}
	mJ = m.G2
	hl = base.I64_extend_i32_u(mJ+32) << 32
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = hl | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = hl | base.I64_extend_i32_u(u+8)
	mO = m.G1
	Fn217(m, mO+1881, u+16, cQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	fg = 0
	cO = m.G1
	mF = m.G0
	aY = mF - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = cO + 211940
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = c + 56
	mG = m.G1
	fh = mG + 521628
	Fn781(m, fg, aY+8, fh, aY+12, fh, fg, cO, cO+531240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	fe = 0
	mB = m.G1
	mC = m.G0
	ff = 32
	ai = mC - ff
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = fe
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = fe
	mD = m.G2
	hk = base.I64_extend_i32_u(mD+ff) << 32
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = hk | base.I64_extend_i32_u(ai+8)
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = hk | base.I64_extend_i32_u(ai+12)
	mE = m.G1
	Fn217(m, mE+1375, ai+16, mB+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = O
	mM = m.G2
	hn = base.I64_extend_i32_u(mM+32) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = hn | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = hn | base.I64_extend_i32_u(u+8)
	mN = m.G1
	Fn217(m, mN+1881, u+16, cQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = O
	mK = m.G2
	hm = base.I64_extend_i32_u(mK+32) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = hm | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = hm | base.I64_extend_i32_u(u+8)
	mL = m.G1
	Fn217(m, mL+1824, u+16, cQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if 2147483637 <= uint32(D) {
		goto cu
	}
	fo = (D + 11) & 2147483644
	F = m.Env.Malloc(m, fo)
	a = m.M
	if F == 0 {
		goto cv
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = 4294967297
	fp = F + 8
	if D == 0 {
		goto cw
	}
	base.MemoryCopy(m, fp, fk, D)
cw:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	m4 = *(*int32)(unsafe.Add(a, uint32(j)+644))
	m5 = *(*int32)(unsafe.Add(a, uint32(j)+648))
	if uint32(int32(int64(fq<<3+e6+mV*12+mW+mX+(mY+cR+mZ+m0+m1+m2+m3)<<2)+int64(int32(4)<<(uint(m4)%32)))) <= uint32(m5) {
		bv = cR
		goto cx
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if m6 != 1 {
		goto H
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m8 = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if uint32(m7) < uint32(m8) {
		goto H
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if m9 != 1 {
		bw = cR
		goto f
	}
	fr = *(*int32)(unsafe.Add(a, uint32(j)+84))
	na = *(*int32)(unsafe.Add(a, uint32(b)+112))
	nb = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if nb != 1 {
		cU = 0
		goto I
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(cS) <= uint32(cT) {
		goto cy
	}
	cU = cS - cT
I:
	hp = base.I64_extend_i32_u(fr) * base.I64_extend_i32_u(fq)
	if base.I32_wrap_i64(int64(uint64(hp)>>32)) != 0 {
		goto cz
	}
	ft = base.I32_wrap_i64(hp)
cA:
	if uint32(cU+na) < uint32(ft) {
		bw = fr
		goto f
	}
H:
	Fn3176(m, l1)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bv = ne
cx:
	if uint32(bv) < 134217728 {
		aZ = bv
		goto J
	}
	nf = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if nf != 1 {
		goto K
	}
	ng = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nh = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if uint32(ng) < uint32(nh) {
		goto K
	}
	ni = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if ni != 1 {
		bw = bv
		goto f
	}
	nj = *(*int32)(unsafe.Add(a, uint32(j)+84))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	nk = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if nk != 1 {
		cX = 0
		goto L
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(cV) <= uint32(cW) {
		goto cB
	}
	cX = cV - cW
L:
	ol = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	hq = base.I64_extend_i32_u(nj) * ol
	if base.I32_wrap_i64(int64(uint64(hq)>>32)) != 0 {
		goto cC
	}
	fv = base.I32_wrap_i64(hq)
cD:
	if uint32(cX+fu) < uint32(fv) {
		bw = fu
		goto f
	}
K:
	Fn3176(m, l1)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(cY) < 134217728 {
		aZ = cY
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(cY)
	cZ = m.G1
	nl = m.G0
	G = nl - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(G))) = cZ + 475794
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cZ + 530088
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c + 56
	fw = m.G2
	hr = 32
	fx = 8
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = base.I64_extend_i32_u(fw+28)<<(uint(hr)%64) | base.I64_extend_i32_u(G+fx)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = base.I64_extend_i32_u(fw+fx)<<(uint(hr)%64) | base.I64_extend_i32_u(G)
	nm = m.G1
	Fn217(m, nm+3518, G+16, cZ+530104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if D == 0 {
		goto cE
	}
	fB = *(*int32)(unsafe.Add(a, uint32(j)+644))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	fC = 1
	a0 = fC << (uint(fB) % 32)
	nq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(a0) <= uint32(nq-aZ) {
		a1 = aZ
		goto M
	}
	bx = b + 116
	fD = 4
	nr = m.G0
	av = nr - 16
	m.G0 = av
	c0 = int32(int64(a0) + int64(aZ))
	if uint32(a0) <= uint32(c0) {
		goto cF
	}
	fE = 0
	Fn257(m, fE, fE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fy = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = fy + -1
	fz = 1
	if fy != fz {
		goto cG
	}
	Fn1414(m, F, D)
	a = m.M
cG:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fA
	nn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	no = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bJ
	if no == fA {
		goto cH
	}
	m.Env.Free(m, nn)
	a = m.M
cH:
	gk = fz
	gl = bw
	goto F
cv:
	Fn2746(m, fo, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	fs = m.G1
	nc = m.G0
	ak = nc - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = fs + 201954
	nd = 1
	*(*uint16)(unsafe.Add(a, uint32(ak)+28)) = uint16(nd)
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = fs + 521300
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = ak + 12
	Fn2771(m, ak+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	cU = cT - cS
	goto I
cz:
	ft = -1
	goto cA
cB:
	cX = cW - cV
	goto L
cC:
	fv = -1
	goto cD
n:
	nP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nP + D
	f4 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f4 + 1
	if 0 <= f4 {
		goto co
	}
	goto y
cE:
	f2 = 0
	nL = m.G1
	nM = m.G0
	f3 = 32
	al = nM - f3
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = f2
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = f2
	nN = m.G2
	hv = base.I64_extend_i32_u(nN+f3) << 32
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = hv | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = hv | base.I64_extend_i32_u(al+12)
	nO = m.G1
	Fn217(m, nO+1375, al+16, nL+526732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint32(fB&31) {
		goto cI
	}
	fI = a0 & 3
	c4 = fH + a1<<2
	fJ = fI
cJ:
	*(*int32)(unsafe.Add(a, uint32(c4))) = -2147483648
	fK = fJ + -1
	if fK != 0 {
		c4 = c4 + 4
		fJ = fK
		goto cJ
	}
	fP = a1 + fI
cK:
	a2 = np&fC<<27 | aZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fP
	om = *(*int64)(unsafe.Add(a, uint32(j)+608))
	on = *(*int64)(unsafe.Add(a, uint32(j+616)))
	oo = *(*int64)(unsafe.Add(a, uint32(j+624)))
	op = *(*int64)(unsafe.Add(a, uint32(j+632)))
	if om|on|(oo|op) == 0 {
		goto n
	}
	ny = *(*int32)(unsafe.Add(a, uint32(j)+644))
	bz = ny & 31
	if 27 <= uint32(bz) {
		goto cL
	}
	if bz == 26 {
		goto cM
	}
	c5 = int32(int64(int32(2)<<(uint(bz)%32)) + int64(int32(536870912)))
	fQ = 0
	aI = fQ
	a3 = fQ
cN:
	if aI == 256 {
		goto n
	}
	fR = j + 608 + int32(uint32(aI)>>3)&536870896
	oq = *(*int64)(unsafe.Add(a, uint32(fR)))
	or = *(*int64)(unsafe.Add(a, uint32(fR)+8))
	m.Env.X__lshrti3(m, c, oq, or, aI&127)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(c)))
	if nz&1 == 0 {
		goto N
	}
	if 255 < uint32(aI) {
		goto n
	}
	nA = m.G0
	H = nA - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	c6 = a2 & 134217727
	bA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(bA) <= uint32(c6) {
		goto O
	}
	fS = -1
	nB = *(*int32)(unsafe.Add(a, uint32(j)+644))
	fT = int32(int64(fS<<(uint(nB)%32)) ^ int64(fS))
	if c6&fT != 0 {
		goto O
	}
	fU = c5 & 134217727
	if uint32(bA) <= uint32(fU) {
		goto P
	}
	if fU&fT != 0 {
		goto P
	}
	if a3&1 == 0 {
		goto cO
	}
	fV = int32(uint32(a3) >> 16)
cP:
	c7 = fV + c6
	if uint32(c7) < uint32(bA) {
		goto cQ
	}
	nD = m.G1
	Fn234(m, c7, bA, nD+530168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a1 = nx
	goto M
cF:
	c1 = 4
	fF = *(*int32)(unsafe.Add(a, uint32(bx)))
	ns = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	fG = fF << 1
	if uint32(c0) < uint32(fG) {
		goto cS
	}
	c2 = c0
cT:
	if uint32(c2) < uint32(c1) {
		goto cU
	}
	c3 = c2
cV:
	Fn3157(m, av+c1, fF, ns, c3, fD, fD)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if nt != 1 {
		goto cW
	}
	nu = *(*int32)(unsafe.Add(a, uint32(av)+8))
	nv = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn257(m, nu, nv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	c2 = fG
	goto cT
cU:
	c3 = c1
	goto cV
cW:
	nw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(bx))) = c3
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = nw
	m.G0 = av + 16
	goto cR
cI:
	by = fH + a1<<2
	fL = a1
	fM = a0
cX:
	hs = -9223372034707292160
	*(*int64)(unsafe.Add(a, uint32(by))) = hs
	*(*int64)(unsafe.Add(a, uint32(by+8))) = hs
	fN = fL + 4
	fO = fM + -4
	if fO != 0 {
		by = by + 16
		fL = fN
		fM = fO
		goto cX
	}
	fP = fN
	goto cK
cL:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(int32(1) << (uint(bz) % 32))
	c9 = m.G1
	nJ = m.G0
	J = nJ - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(J))) = c9 + 475794
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c9 + 530088
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c + 56
	f0 = m.G2
	hu = 32
	f1 = 8
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = base.I64_extend_i32_u(f0+28)<<(uint(hu)%64) | base.I64_extend_i32_u(J+f1)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = base.I64_extend_i32_u(f0+f1)<<(uint(hu)%64) | base.I64_extend_i32_u(J)
	nK = m.G1
	Fn217(m, nK+3518, J+16, c9+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 134217728
	c8 = m.G1
	nH = m.G0
	I = nH - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(I))) = c8 + 475794
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = c8 + 530088
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = c + 56
	fY = m.G2
	ht = 32
	fZ = 8
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = base.I64_extend_i32_u(fY+28)<<(uint(ht)%64) | base.I64_extend_i32_u(I+fZ)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = base.I64_extend_i32_u(fY+fZ)<<(uint(ht)%64) | base.I64_extend_i32_u(I)
	nI = m.G1
	Fn217(m, nI+3518, I+16, c8+530472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aI = aI + 1
	a3 = a3 + 256
	goto cN
cQ:
	nG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(nG+c7<<2))) = c5
	m.G0 = H + 16
	goto N
P:
	nF = m.G2
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(nF+360)<<32 | base.I64_extend_i32_u(H+4)
	fX = m.G1
	Fn217(m, fX+3188, H+8, fX+530152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	nE = m.G2
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(nE+360)<<32 | base.I64_extend_i32_u(H)
	fW = m.G1
	Fn217(m, fW+3208, H+8, fW+530136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(j+int32(uint32(a3)>>8)&255)+352)))
	fV = nC
	goto cP
G:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f7 = nX + da<<3
	*(*int32)(unsafe.Add(a, uint32(f7)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(f7))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = da + 1
	Fn3178(m, b, F, D, a2)
	a = m.M
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f8
	nY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bJ
	if nZ == f8 {
		aJ = a2
		goto A
	}
	f9 = nY
	ga = a2
	goto bp
cp:
	dc = f6
	goto cq
cr:
	nW = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dc
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = nW
	m.G0 = aw + 16
	goto G
e:
	n5 = m.G0
	K = n5 - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	df = a4 & 134217727
	bC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(bC) <= uint32(df) {
		goto Q
	}
	ge = -1
	n6 = *(*int32)(unsafe.Add(a, uint32(j)+644))
	gf = int32(int64(ge<<(uint(n6)%32)) ^ int64(ge))
	if df&gf != 0 {
		goto Q
	}
	gg = aJ & 134217727
	if uint32(bC) <= uint32(gg) {
		goto R
	}
	if gg&gf != 0 {
		goto R
	}
	if l3&1 == 0 {
		goto cY
	}
	gh = int32(uint32(l3) >> 16)
cZ:
	dg = gh + df
	if uint32(dg) < uint32(bC) {
		goto c0
	}
	n8 = m.G1
	Fn234(m, dg, bC, n8+530168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	de = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gb = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = gb + -1
	if gb != 1 {
		a4 = dd
		goto e
	}
	Fn1414(m, de, n1)
	a = m.M
	a4 = dd
	goto e
c1:
	gk = 0
	gl = aJ
	goto F
c0:
	ob = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ob+dg<<2))) = aJ
	m.G0 = K + 16
	goto c1
R:
	oa = m.G2
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = base.I64_extend_i32_u(oa+360)<<32 | base.I64_extend_i32_u(K+4)
	gj = m.G1
	Fn217(m, gj+3188, K+8, gj+530152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	n9 = m.G2
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = base.I64_extend_i32_u(n9+360)<<32 | base.I64_extend_i32_u(K)
	gi = m.G1
	Fn217(m, gi+3208, K+8, gi+530136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(j+int32(uint32(l3)>>8)&255)+352)))
	gh = n7
	goto cZ
}
func Fn3188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, fi, b, l, e, aW, fj, fk, av, fl, aw, fm, aX, fn, fo, aY int32
	var b0, fp, ax, Q, b1, b2, b3, aZ, fq, b4, fr, a0, b5, fs, ft, fu int32
	var ay, fv, a1, b6, fw, n, b7, fx, b8, fy, R, W, fz, a2, fA, az int32
	var fB, fC, aA, fD, b9, a3, aB, ca, cb, S, cc, cd, ce, a4, fE, cf int32
	var fF, a5, cg, fG, fH, fI, aC, fJ, a6, fK, a7, ch, an, fL, ci, fM int32
	var cj, fN, aD, ck, fO, fP, fQ, fR, cl, fS, cm, cn, fT, fU, co, u int32
	var fV, fW, cp, a8, fX, a9, fY, f, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var cq, v, f7, f8, cr, f9, ga, cs, w, gb, gc, ct, ba, gd, bb, ge int32
	var g, gf, gg, gh, gi, gj, gk, gl, aE, gm, c, gn, gp, gq, gr, gs int32
	var gt, gu, cu, cv, gv, gw, cw, x, gx, gy, cx, bc, gz, bd, gA, h int32
	var gB, gC, gD, gE, gF, gG, gH, gI, cy, y, gJ, gK, cz, gL, be, cA int32
	var cB, bf, gM, gN, cC, z, gO, gP, gQ, cD, gR, gS, X, aF, gT, gU int32
	var bg, bh, cE, s, gV, cF, gW, bi, cG, k, bj, gX, gY, cH, A, gZ int32
	var g0, cI, cJ, g1, bk, cK, g2, cL, g3, g4, cM, q, g5, cN, g6, B int32
	var g7, g8, g9, ha, hb, cO, hc, bl, cP, hd, he, hf, cQ, cR, hg, Y int32
	var hh, cS, hi, hj, hk, hl, cT, bm, cU, ao, cV, hm, cW, hn, bn, cX int32
	var ho, hp, hq, hr, cY, cZ, aG, hs, c0, ht, Z, hu, c1, hv, T, c2 int32
	var aH, hw, hx, c3, C, hy, hz, c4, hA, aa, hB, c5, hC, c6, c7, c8 int32
	var hD, D, hE, c9, hF, bo, da, bp, hG, hH, db, E, hI, hJ, hK, dc int32
	var hL, hM, bq, hN, hO, br, dd, hP, bs, de, bt, hQ, bu, bv, df, hR int32
	var ab, hS, dg, hT, U, hU, dh, bw, di, hV, dj, hW, hX, dk, aI, hY int32
	var hZ, bx, h0, by, dl, h1, dm, h2, h3, dn, ac, h4, bz, do, h5, h6 int32
	var h7, dp, bA, dq, ap, dr, h8, ds, h9, bB, dt, ia, ib, ic, id, du int32
	var dv, ie, ig, ih, dw, F, ii, ij, ik, il, dx, G, im, in, dy, dz int32
	var dA, aJ, bC, io, dB, dC, ip, dD, iq, bD, dE, dF, ir, ad, is, dG int32
	var it, iu, dH, iv, bE, aq, bF, iw, ix, dI, iy, aK, dJ, bG, ar, dK int32
	var iz, iA, dL, H, iB, iC, iD, dM, iE, iF, t, as, iG, iH, bH, bI int32
	var dN, ae, bJ, iI, p, bK, iJ, iK, dO, I, iL, iM, dP, dQ, iN, bL int32
	var dR, iO, dS, iP, iQ, dT, r, aL, iR, iS, dU, iT, bM, dV, iU, iV int32
	var iW, dW, dX, iX, af, iY, dY, iZ, i0, i1, i2, dZ, bN, d0, at, d1 int32
	var i3, d2, i4, bO, d3, i5, i6, i7, i8, d4, d5, aM, i9, d6, ja, ag int32
	var jb, d7, jc, jd, bP, d8, je, jf, d9, J, jg, jh, ea, ji, K, jj int32
	var eb, jk, ah, jl, ec, jm, jn, bQ, ed, aN, jo, ee, jp, ai, jq, ef int32
	var jr, V, js, eg, bR, eh, jt, ei, ej, ju, jv, ek, aO, jw, bS, jx int32
	var bT, el, jy, em, en, jz, jA, eo, aj, bU, ep, eq, jB, aP, jC, aQ int32
	var jD, jE, jF, bV, er, jG, es, o, et, eu, jH, ak, jI, aR, jJ, aS int32
	var jK, d, jL, jM, jN, jO, jP, jQ, jR, jS, jT, ev, L, jU, jV, jW int32
	var jX, ew, N, jY, jZ, j0, j1, ex, O, j2, j3, ey, j4, j5, ez, P int32
	var j6, j7, eA, bW, j8, bX, j9, i, ka, kb, kc, kd, ke, kf, bY, eB int32
	var eC, au, aT, kg, eD, eE, kh, eF, ki, bZ, eG, eH, kj, al, kk, eI int32
	var kl, km, j int32
	var kn, ko, kp, kq, kr, ks, kt, ku, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, aU, eS, eT, eU, eV, eW, eX, eY, kv, kw, kx, eZ, e0, ky, kz int64
	var kA, kB, e1, e2, kC, kD, kE, e3, kF, e4, e5, kG, kH, kI, kJ, e6 int64
	var e7, e8, aV, e9, fa, fb, fc, fd, fe, ff, fg, fh, kK int64
	am = 0
	fi = m.G0
	b = fi - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l3))) = am
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(e) < uint32(l) {
		j = am
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aW != 0 {
		goto E
	}
	fj = m.G1
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if fk == 255 {
		goto F
	}
	av = l0 + 48
G:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(av)+12)))
	if fl != 2 {
		goto H
	}
E:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	fm = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if fm != 1 {
		goto I
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if fn == 0 {
		goto h
	}
	if aX&134217728 == 0 {
		goto J
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	aY = int32(uint32(aX&134217727) >> (uint(fo) % 32))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if uint32(b0) <= uint32(aY) {
		goto K
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	ax = fp + aY<<3
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if Q == 0 {
		goto L
	}
	b1 = 1
	b2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+8)))
	if b3&b1 == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if b3&2 == 0 {
		b4 = b1
		goto M
	}
	if uint32(Q) <= 12 {
		goto N
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b2)+17))
	b4 = fq
M:
	if uint32(aZ) < uint32(b4) {
		goto O
	}
h:
	fr = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	a0 = fr + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = a0
	if uint32(a0) <= uint32(e) {
		t = a0
		as = aX
		goto b
	}
	j = am
a:
	m.G0 = b + 160
	return j
c:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kK
	km = Fn3171(m, l, b+144)
	a = m.M
	j = km
	goto a
b:
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if iG&1 == 0 {
		goto P
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	if uint32(bI) < uint32(bH) {
		goto Q
	}
	dN = bI - bH
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = iH + dN
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(e) <= uint32(t) {
		V = as
		goto i
	}
	if uint32(ae) < uint32(t) {
		goto S
	}
	bJ = ae
T:
	iI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = t
	bK = as
U:
	if bJ != p {
		goto V
	}
	iJ = m.G1
	iK = m.G0
	dO = 32
	I = iK - dO
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bJ
	iL = m.G2
	e7 = base.I64_extend_i32_u(iL+dO) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = e7 | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = e7 | base.I64_extend_i32_u(I+12)
	iM = m.G1
	Fn217(m, iM+1375, I+16, iJ+532720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bF = bE & 255
	switch aW {
	default:
		ar = bF
	case 1:
		goto W
	case 2:
		goto X
	}
k:
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if uint32(ar) < uint32(dK) {
		goto Y
	}
	iz = m.G1
	iA = m.G0
	dL = 32
	H = iA - dL
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dK
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ar
	iB = m.G2
	e6 = base.I64_extend_i32_u(iB+dL) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = e6 | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = e6 | base.I64_extend_i32_u(H+12)
	iC = m.G1
	Fn217(m, iC+1375, H+16, iz+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ay)+96)))
	bE = iv
	aq = fv
	goto j
Z:
	dH = l0 + 608 + int32(uint32(ay)>>3)&16
	kH = *(*int64)(unsafe.Add(a, uint32(dH)))
	kI = *(*int64)(unsafe.Add(a, uint32(dH+8)))
	m.Env.X__lshrti3(m, b+32, kH, kI, ay&127)
	a = m.M
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if kJ&1 == 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 4
	goto c
m:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kG
	iu = Fn3171(m, l, b+144)
	a = m.M
	j = iu
	goto a
d:
	gT = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if gT&1 == 0 {
		goto aa
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	if uint32(bh) < uint32(bg) {
		goto ab
	}
	cE = bh - bg
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = gU + cE
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = X
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = X
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = 1
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(e) <= uint32(X) {
		U = aF
		goto n
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(av)))
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cG = l0 + 608
	k = X
	bj = aF
ad:
	if uint32(k) < uint32(s) {
		goto ae
	}
	gX = m.G1
	gY = m.G0
	cH = 32
	A = gY - cH
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	gZ = m.G2
	e0 = base.I64_extend_i32_u(gZ+cH) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = e0 | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = e0 | base.I64_extend_i32_u(A+12)
	g0 = m.G1
	Fn217(m, g0+1375, A+16, gX+532720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	bf = be & 255
	if uint32(bf) < uint32(cB) {
		goto af
	}
	gM = m.G1
	gN = m.G0
	cC = 32
	z = gN - cC
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bf
	gO = m.G2
	eZ = base.I64_extend_i32_u(gO+cC) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = eZ | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = eZ | base.I64_extend_i32_u(z+12)
	gP = m.G1
	Fn217(m, gP+1375, z+16, gM+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aC)+96)))
	be = gL
	cA = fJ
	goto o
ag:
	cz = l0 + 608 + int32(uint32(aC)>>3)&16
	kv = *(*int64)(unsafe.Add(a, uint32(cz)))
	kw = *(*int64)(unsafe.Add(a, uint32(cz+8)))
	m.Env.X__lshrti3(m, b+96, kv, kw, aC&127)
	a = m.M
	kx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if kx&1 == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 4
	goto m
ah:
	gH = m.G1
	gI = m.G0
	cy = 32
	y = gI - cy
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a3
	gJ = m.G2
	eY = base.I64_extend_i32_u(gJ+cy) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = eY | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = eY | base.I64_extend_i32_u(y+12)
	gK = m.G1
	Fn217(m, gK+1375, y+16, gH+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cx = 9
	bc = 13
	gz = m.G1
	bd = gz + 530888
	gA = m.G0
	h = gA - 32
	m.G0 = h
	if uint32(S) < uint32(cx) {
		goto aj
	}
	if uint32(S) < uint32(bc) {
		goto ak
	}
	gB = m.G2
	eV = base.I64_extend_i32_u(gB+32) << 32
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eV | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eV | base.I64_extend_i32_u(h+8)
	gG = m.G1
	Fn217(m, gG+1881, h+16, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cv = 0
	gv = m.G1
	gw = m.G0
	cw = 32
	x = gw - cw
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cv
	gx = m.G2
	eU = base.I64_extend_i32_u(gx+cw) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = eU | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = eU | base.I64_extend_i32_u(x+12)
	gy = m.G1
	Fn217(m, gy+1375, x+16, gv+526732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	cu = m.G1
	Fn217(m, cu+206884, 63, cu+528648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	gl = m.G1
	aE = gl + 530840
	gm = m.G0
	c = gm - 32
	m.G0 = c
	if uint32(n) < uint32(R) {
		goto ao
	}
	if uint32(n) < uint32(n) {
		goto ap
	}
	gn = m.G2
	aU = base.I64_extend_i32_u(gn+32) << 32
	if uint32(R) <= uint32(n) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aU | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aU | base.I64_extend_i32_u(c+8)
	gp = m.G1
	Fn217(m, gp+1206, c+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ct = 0
	ba = 4
	gd = m.G1
	bb = gd + 532576
	ge = m.G0
	g = ge - 32
	m.G0 = g
	if uint32(W) < uint32(ct) {
		goto as
	}
	if uint32(W) < uint32(ba) {
		goto at
	}
	gf = m.G2
	eP = base.I64_extend_i32_u(gf+32) << 32
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eP | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eP | base.I64_extend_i32_u(g+8)
	gk = m.G1
	Fn217(m, gk+1881, g+16, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cr = 0
	f9 = m.G1
	ga = m.G0
	cs = 32
	w = ga - cs
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cr
	gb = m.G2
	eO = base.I64_extend_i32_u(gb+cs) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = eO | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = eO | base.I64_extend_i32_u(w+12)
	gc = m.G1
	Fn217(m, gc+1375, w+16, f9+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	f5 = m.G1
	f6 = m.G0
	cq = 32
	v = f6 - cq
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aY
	f7 = m.G2
	eN = base.I64_extend_i32_u(f7+cq) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = eN | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = eN | base.I64_extend_i32_u(v+12)
	f8 = m.G1
	Fn217(m, f8+1375, v+16, f5+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cp = 9
	a8 = 13
	fX = m.G1
	a9 = fX + 530888
	fY = m.G0
	f = fY - 32
	m.G0 = f
	if uint32(Q) < uint32(cp) {
		goto av
	}
	if uint32(Q) < uint32(a8) {
		goto aw
	}
	fZ = m.G2
	eK = base.I64_extend_i32_u(fZ+32) << 32
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eK | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eK | base.I64_extend_i32_u(f+8)
	f4 = m.G1
	Fn217(m, f4+1881, f+16, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cn = 0
	fT = m.G1
	fU = m.G0
	co = 32
	u = fU - co
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cn
	fV = m.G2
	eJ = base.I64_extend_i32_u(fV+co) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = eJ | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = eJ | base.I64_extend_i32_u(u+12)
	fW = m.G1
	Fn217(m, fW+1375, u+16, fT+526732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cm = m.G1
	Fn217(m, cm+206884, 63, cm+528648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	fB = *(*int32)(unsafe.Add(a, uint32(az)+316))
	fC = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if fC != 1 {
		goto ax
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if fD == 0 {
		goto q
	}
	if aA&134217728 == 0 {
		goto am
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	a3 = int32(uint32(aA&134217727) >> (uint(b9) % 32))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if uint32(aB) <= uint32(a3) {
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	cb = ca + a3<<3
	S = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if S == 0 {
		goto al
	}
	cc = 1
	cd = *(*int32)(unsafe.Add(a, uint32(cb)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+8)))
	if ce&cc == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if ce&2 == 0 {
		cf = cc
		goto ay
	}
	if uint32(S) <= 12 {
		goto ai
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cd)+17))
	cf = fE
ay:
	if uint32(a4) < uint32(cf) {
		goto az
	}
q:
	fF = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	a5 = fF + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = a5
	if uint32(a5) <= uint32(e) {
		X = a5
		aF = aA
		goto d
	}
	j = am
	goto a
F:
	av = fj + 207252
	goto G
O:
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aZ + a1
	b6 = 0
	fw = *(*int32)(unsafe.Add(a, uint32(aw)+348))
	if fw == a1 {
		a2 = b6
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if n == 0 {
		goto au
	}
	b7 = 0
	fx = *(*int32)(unsafe.Add(a, uint32(ax)))
	b8 = fx + 8
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if fy&2 == b7 {
		a2 = b7
		goto r
	}
	R = aZ<<2 + 13
	if uint32(n) < uint32(R) {
		goto an
	}
	W = n - R
	if uint32(W) <= 3 {
		goto ar
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b8+R)))
	a2 = fz
r:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	fA = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fA
	j = b6
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = l
	if l == 0 {
		goto aA
	}
	b5 = l + -1
	fs = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(b5) < uint32(fs) {
		goto aB
	}
aA:
	ft = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = 2
	aq = ft
	goto j
aB:
	fu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(fu+b5))))
	fv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kn = *(*int64)(unsafe.Add(a, uint32(l0)+608))
	ko = *(*int64)(unsafe.Add(a, uint32(l0+616)))
	kp = *(*int64)(unsafe.Add(a, uint32(l0+624)))
	kq = *(*int64)(unsafe.Add(a, uint32(l0+632)))
	if base.B2i32(kn|ko|(kp|kq) == 0) == 0 {
		goto Z
	}
	goto l
az:
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = a4 + a6
	fK = *(*int32)(unsafe.Add(a, uint32(az+348)))
	if fK == a6 {
		goto aC
	}
	a7 = int32(uint32(aA&134217727) >> (uint(b9) % 32))
	if uint32(aB) <= uint32(a7) {
		goto aD
	}
	ch = ca + a7<<3
	an = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if an == 0 {
		goto aE
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = fL + 8
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if fM&2 != 0 {
		goto aF
	}
aC:
	cl = 0
aG:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	fS = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fS
	j = am
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = l
	if l == 0 {
		goto aH
	}
	cg = l + -1
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(cg) < uint32(fG) {
		goto aI
	}
aH:
	fH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	be = 2
	cA = fH
	goto o
aI:
	fI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(fI+cg))))
	fJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kr = *(*int64)(unsafe.Add(a, uint32(l0)+608))
	ks = *(*int64)(unsafe.Add(a, uint32(l0+616)))
	kt = *(*int64)(unsafe.Add(a, uint32(l0+624)))
	ku = *(*int64)(unsafe.Add(a, uint32(l0+632)))
	if base.B2i32(kr|ks|(kt|ku) == 0) == 0 {
		goto ag
	}
	goto p
aJ:
	fR = m.G1
	Fn241(m, 0, 4, ck, fR+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	fQ = m.G1
	Fn234(m, a7, aB, fQ+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aD = a4<<2 + 13
	if uint32(an) < uint32(aD) {
		goto aK
	}
	ck = an - aD
	if uint32(ck) <= 3 {
		goto aJ
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ci+aD)))
	cl = fO
	goto aG
aE:
	cj = 0
	fN = m.G1
	Fn234(m, cj, cj, fN+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	fP = m.G1
	Fn241(m, aD, an, an, fP+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	f2 = m.G2
	eM = base.I64_extend_i32_u(f2+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eM | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eM | base.I64_extend_i32_u(f+8)
	f3 = m.G1
	Fn217(m, f3+1881, f+16, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	f0 = m.G2
	eL = base.I64_extend_i32_u(f0+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eL | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eL | base.I64_extend_i32_u(f+8)
	f1 = m.G1
	Fn217(m, f1+1824, f+16, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	gi = m.G2
	eR = base.I64_extend_i32_u(gi+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eR | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eR | base.I64_extend_i32_u(g+8)
	gj = m.G1
	Fn217(m, gj+1881, g+16, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	gg = m.G2
	eQ = base.I64_extend_i32_u(gg+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eQ | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eQ | base.I64_extend_i32_u(g+8)
	gh = m.G1
	Fn217(m, gh+1824, g+16, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aU | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aU | base.I64_extend_i32_u(c+8)
	gu = m.G1
	Fn217(m, gu+1881, c+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	gs = m.G2
	eT = base.I64_extend_i32_u(gs+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eT | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eT | base.I64_extend_i32_u(c+8)
	gt = m.G1
	Fn217(m, gt+1881, c+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	gq = m.G2
	eS = base.I64_extend_i32_u(gq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eS | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eS | base.I64_extend_i32_u(c+8)
	gr = m.G1
	Fn217(m, gr+1824, c+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	gE = m.G2
	eX = base.I64_extend_i32_u(gE+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eX | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eX | base.I64_extend_i32_u(h+8)
	gF = m.G1
	Fn217(m, gF+1881, h+16, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	gC = m.G2
	eW = base.I64_extend_i32_u(gC+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eW | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eW | base.I64_extend_i32_u(h+8)
	gD = m.G1
	Fn217(m, gD+1824, h+16, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	cD = *(*int32)(unsafe.Add(a, uint32(gQ+bf<<2)))
	if -1 < cD {
		X = l
		aF = cD
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	Fn3163(m, b+112, b+144, 0, cA, be)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gR != -1 {
		goto m
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	X = l
	aF = gS
	goto d
ab:
	cE = bg - bh
	goto ac
n:
	if uint32(e) < uint32(s) {
		goto aL
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+607)))
	dh = hU + 1
	bw = dh + U&134217727
	di = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if uint32(di) <= uint32(bw) {
		goto aM
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	dj = *(*int32)(unsafe.Add(a, uint32(hV+bw<<2)))
	if dj <= -1 {
		goto aN
	}
	dk = 0
	aI = dj
aO:
	if dk&1 == 0 {
		goto aP
	}
	hY = Fn3167(m, s)
	a = m.M
	aJ = hY
	bC = U
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = 1
	io = *(*int32)(unsafe.Add(a, uint32(l3)))
	if io == 0 {
		dC = aJ
		goto aQ
	}
	dB = aJ
aR:
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = 4294967297
	dC = dB
aQ:
	ip = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = dD
	if ip&1 == dD {
		goto aS
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(e) < uint32(bD) {
		goto aT
	}
	dE = e - bD
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = iq + dE
	j = dC
	goto a
aV:
	df = m.G1
	hR = m.G0
	ab = hR - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ab))) = df + 208436
	hS = m.G2
	dg = 8
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = base.I64_extend_i32_u(hS+dg)<<32 | base.I64_extend_i32_u(ab)
	hT = m.G1
	Fn217(m, hT+3861, ab+dg, df+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cI = bi + k
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+352+cJ))))
	bk = bj&134217727 + g1
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if uint32(cK) <= uint32(bk) {
		goto aW
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	cL = *(*int32)(unsafe.Add(a, uint32(g2+bk<<2)))
	if cL <= -1 {
		goto aX
	}
	cM = 0
	q = cL
aY:
	if cM&1 == 0 {
		goto aZ
	}
	g5 = Fn3167(m, k)
	a = m.M
	j = g5
	goto a
t:
	if uint32(bu) < uint32(e) {
		k = bu
		bj = bv
		goto ad
	}
	U = bv
	goto n
u:
	bt = k + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = bt
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if hQ == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = bt
	bu = bt
	bv = q
	goto t
a0:
	hP = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(k) < uint32(bs) {
		goto a1
	}
	de = k - bs
a2:
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = hP + de
	j = cQ
	goto a
a3:
	hO = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(aG) < uint32(br) {
		goto a4
	}
	dd = aG - br
a5:
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = hO + dd
	j = 0
	goto a
v:
	kF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kF
	hN = Fn3171(m, T, b+144)
	a = m.M
	j = hN
	goto a
e:
	bu = T
	bv = bq
	goto t
w:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	bp = bo & 255
	if uint32(bp) < uint32(da) {
		goto a6
	}
	hG = m.G1
	hH = m.G0
	db = 32
	E = hH - db
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bp
	hI = m.G2
	e3 = base.I64_extend_i32_u(hI+db) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = e3 | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = e3 | base.I64_extend_i32_u(E+12)
	hJ = m.G1
	Fn217(m, hJ+1375, E+16, hG+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+96+aH))))
	bo = hF
	goto w
a7:
	c9 = cG + int32(uint32(aH)>>3)&16
	kC = *(*int64)(unsafe.Add(a, uint32(c9)))
	kD = *(*int64)(unsafe.Add(a, uint32(c9+8)))
	m.Env.X__lshrti3(m, b+64, kC, kD, aH&127)
	a = m.M
	kE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if kE&1 == 0 {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 4
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	c6 = m.G2
	c7 = 32
	e2 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(c6+c7)<<(uint(e2)%64) | base.I64_extend_i32_u(b+140)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(c6+358)<<(uint(e2)%64) | base.I64_extend_i32_u(b+128)
	c8 = m.G1
	hD = m.G0
	D = hD - c7
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c8 + 1606
	hE = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(hE)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = c8 + 526604
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn2771(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	c4 = m.G1
	hA = m.G0
	aa = hA - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aa))) = c4 + 208405
	hB = m.G2
	c5 = 8
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = base.I64_extend_i32_u(hB+c5)<<32 | base.I64_extend_i32_u(aa)
	hC = m.G1
	Fn217(m, hC+3861, aa+c5, c4+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	hw = m.G1
	hx = m.G0
	c3 = 32
	C = hx - c3
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bk
	hy = m.G2
	e1 = base.I64_extend_i32_u(hy+c3) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = e1 | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = e1 | base.I64_extend_i32_u(C+12)
	hz = m.G1
	Fn217(m, hz+1375, C+16, hw+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	Fn3166(m, b+88, b+144, bj, cJ<<8)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cM = g4
	q = g3
	goto aY
aZ:
	if uint32(q) <= 134217727 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = 1
	if q&268435456 != 0 {
		goto a9
	}
	if q&134217728 != 0 {
		goto ba
	}
	if q&1073741824 != 0 {
		goto bb
	}
	if q&536870912 != 0 {
		goto bc
	}
	cN = m.G1
	g6 = m.G0
	B = g6 - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cN + 208467
	g7 = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(g7)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cN + 532736
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + 12
	Fn2771(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(T) <= uint32(k) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = T
	if fB == 0 {
		bq = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	if uint32(s) < uint32(e) {
		goto y
	}
	if uint32(e+1) < uint32(T) {
		goto y
	}
	c2 = T + -1
	if uint32(c2) < uint32(s) {
		goto be
	}
	bo = 2
	goto w
ba:
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = 4294967297
	hj = *(*int32)(unsafe.Add(a, uint32(az+348)))
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	hl = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if hj == 1 {
		goto bf
	}
	bm = int32(uint32(q&134217727) >> (uint(hk) % 32))
	if uint32(cT) <= uint32(bm) {
		goto bg
	}
	cU = hl + bm<<3
	ao = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if ao == 0 {
		goto bh
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(cV+8))))
	if hm&2 != 0 {
		goto bi
	}
bf:
	cY = 0
bj:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cY
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = cZ
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aG
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = 0
	if hs&cZ != 0 {
		goto a3
	}
	c0 = m.G1
	ht = m.G0
	Z = ht - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(Z))) = c0 + 208405
	hu = m.G2
	c1 = 8
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = base.I64_extend_i32_u(hu+c1)<<32 | base.I64_extend_i32_u(Z)
	hv = m.G1
	Fn217(m, hv+3861, Z+c1, c0+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	hf = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = cQ
	if hf&1 != 0 {
		goto a0
	}
	cR = m.G1
	hg = m.G0
	Y = hg - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(Y))) = cR + 208405
	hh = m.G2
	cS = 8
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = base.I64_extend_i32_u(hh+cS)<<32 | base.I64_extend_i32_u(Y)
	hi = m.G1
	Fn217(m, hi+3861, Y+cS, cR+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = cO
	if hb&1 == cO {
		goto a8
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(k) < uint32(bl) {
		goto bk
	}
	cP = k - bl
bl:
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = hc + cP
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	he = Fn3169(m, hd, k)
	a = m.M
	j = he
	goto a
a9:
	g8 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(cF)+20))
	m.T0[g9].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+112, gW+(g8+-1)&-8+8, bi, s, k, e)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ha != 0 {
		goto bd
	}
	j = 0
	goto a
bk:
	cP = bl - k
	goto bl
bm:
	hr = m.G1
	Fn241(m, 0, 4, cX, hr+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	hq = m.G1
	Fn234(m, bm, cT, hq+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	bn = 13
	if uint32(ao) < uint32(bn) {
		goto bn
	}
	cX = ao - bn
	if uint32(cX) <= 3 {
		goto bm
	}
	ho = *(*int32)(unsafe.Add(a, uint32(cV+21)))
	cY = ho
	goto bj
bh:
	cW = 0
	hn = m.G1
	Fn234(m, cW, cW, hn+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	hp = m.G1
	Fn241(m, bn, ao, ao, hp+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bi+c2))))
	ky = *(*int64)(unsafe.Add(a, uint32(cG)))
	kz = *(*int64)(unsafe.Add(a, uint32(l0+616)))
	kA = *(*int64)(unsafe.Add(a, uint32(l0+624)))
	kB = *(*int64)(unsafe.Add(a, uint32(l0+632)))
	if base.B2i32(ky|kz|(kA|kB) == 0) == 0 {
		goto a7
	}
	goto x
a6:
	hK = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	dc = *(*int32)(unsafe.Add(a, uint32(hK+bp<<2)))
	if -1 < dc {
		bq = dc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	Fn3163(m, b+128, b+144, 0, gV, bo)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if hL != -1 {
		goto v
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bq = hM
	goto e
a4:
	dd = br - aG
	goto a5
a1:
	de = bs - k
	goto a2
z:
	aJ = dz
	bC = dA
	goto s
A:
	dz = 0
	dA = dy
	goto z
bo:
	ik = m.G1
	il = m.G0
	dx = 32
	G = il - dx
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = by
	im = m.G2
	e5 = base.I64_extend_i32_u(im+dx) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = e5 | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = e5 | base.I64_extend_i32_u(G+12)
	in = m.G1
	Fn217(m, in+1375, G+16, ik+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ig = m.G1
	ih = m.G0
	dw = 32
	F = ih - dw
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bw
	ii = m.G2
	e4 = base.I64_extend_i32_u(ii+dw) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = e4 | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = e4 | base.I64_extend_i32_u(F+12)
	ij = m.G1
	Fn217(m, ij+1375, F+16, ig+528632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	if ac&536870912 == 0 {
		dy = ac
		goto A
	}
	ie = Fn3169(m, bx, e)
	a = m.M
	dz = ie
	dA = ac
	goto z
B:
	h5 = *(*int32)(unsafe.Add(a, uint32(az+348)))
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	h7 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if h5 == 1 {
		goto bq
	}
	bA = int32(uint32(bz&134217727) >> (uint(h6) % 32))
	if uint32(dp) <= uint32(bA) {
		goto br
	}
	dq = h7 + bA<<3
	ap = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if ap == 0 {
		goto bs
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(dr+8))))
	if h8&2 != 0 {
		goto bt
	}
bq:
	du = 0
bu:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = bz
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(l3))) = dv
	dB = 0
	goto aR
bv:
	if ac&134217728 == 0 {
		goto bp
	}
	bz = ac
	do = e
	goto B
aP:
	if aI&134217728 != 0 {
		bz = aI
		do = s
		goto B
	}
	dy = aI
	goto A
aL:
	hZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+e))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bx)+352)))
	by = U&134217727 + h0
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if uint32(dl) <= uint32(by) {
		goto bo
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	dm = *(*int32)(unsafe.Add(a, uint32(h1+by<<2)))
	if dm <= -1 {
		goto bw
	}
	dn = 0
	ac = dm
bx:
	if dn&1 == 0 {
		goto bv
	}
	h4 = Fn3167(m, e)
	a = m.M
	aJ = h4
	bC = U
	goto s
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	Fn3166(m, b+56, b+144, U, dh<<16|1)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dk = hX
	aI = hW
	goto aO
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	Fn3166(m, b+48, b+144, U, bx<<8)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dn = h3
	ac = h2
	goto bx
by:
	id = m.G1
	Fn241(m, 0, 4, dt, id+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	ic = m.G1
	Fn234(m, bA, dp, ic+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	bB = 13
	if uint32(ap) < uint32(bB) {
		goto bz
	}
	dt = ap - bB
	if uint32(dt) <= 3 {
		goto by
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dr+21)))
	du = ia
	goto bu
bs:
	ds = 0
	h9 = m.G1
	Fn234(m, ds, ds, h9+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	ib = m.G1
	Fn241(m, bB, ap, ap, ib+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dF = m.G1
	ir = m.G0
	ad = ir - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ad))) = dF + 208405
	is = m.G2
	dG = 8
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = base.I64_extend_i32_u(is+dG)<<32 | base.I64_extend_i32_u(ad)
	it = m.G1
	Fn217(m, it+3861, ad+dG, dF+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	dE = bD - e
	goto aU
X:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if iw == 1 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	goto c
W:
	ar = bF + 6
	goto k
bA:
	ix = *(*int32)(unsafe.Add(a, uint32(aw)+348))
	if !(uint32(ix) <= uint32(aq)) {
		ar = aq*6 + bF + 12
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	iy = m.G0
	aK = iy - 16
	m.G0 = aK
	dJ = int32(1) << (uint(dI) % 32)
	if !(26 < uint32(dI&31)) {
		m.G0 = aK + 16
		t = l
		as = int32(int64(dJ) | int64(int32(1073741824)))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = base.I64_extend_i32_u(dJ)
	bG = m.G1
	Fn223(m, bG+475794, 43, aK+8, bG+530088, bG+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	iD = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	dM = *(*int32)(unsafe.Add(a, uint32(iD+ar<<2)))
	if -1 < dM {
		t = l
		as = dM
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	Fn3163(m, b+112, b+144, aW, aq, bE)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if iE != -1 {
		goto c
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	t = l
	as = iF
	goto b
Q:
	dN = bH - bI
	goto R
i:
	if uint32(e) < uint32(ae) {
		goto bB
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+607)))
	eg = js + 1
	bR = eg + V&134217727
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if uint32(eh) <= uint32(bR) {
		goto bC
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	ei = *(*int32)(unsafe.Add(a, uint32(jt+bR<<2)))
	if ei <= -1 {
		goto bD
	}
	ek = 0
	aO = ei
bE:
	if ek&1 != 0 {
		goto bF
	}
	if aO&134217728 != 0 {
		bU = aO
		ep = ae
		goto C
	}
	eC = aO
bG:
	au = 0
	aT = eC
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = 1
	kg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if kg == 0 {
		eE = au
		goto bH
	}
	eD = au
bI:
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = 4294967297
	eE = eD
bH:
	kh = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = eF
	if kh&1 == eF {
		goto bJ
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(e) < uint32(bZ) {
		goto bK
	}
	eG = e - bZ
bL:
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = ki + eG
	j = eE
	goto a
S:
	bJ = t
	goto T
bM:
	ee = m.G1
	jp = m.G0
	ai = jp - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ai))) = ee + 208436
	jq = m.G2
	ef = 8
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = base.I64_extend_i32_u(jq+ef)<<32 | base.I64_extend_i32_u(ai)
	jr = m.G1
	Fn217(m, jr+3861, ai+ef, ee+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dP = iI + p
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+352+dQ))))
	bL = bK&134217727 + iN
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if uint32(dR) <= uint32(bL) {
		goto bN
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	dS = *(*int32)(unsafe.Add(a, uint32(iO+bL<<2)))
	if dS <= -1 {
		goto bO
	}
	dT = 0
	r = dS
bP:
	if dT&1 == 0 {
		goto bQ
	}
	aL = m.Env.Malloc(m, int32(12))
	a = m.M
	if aL == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = p
	iR = 1
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(iR)
	j = aL
	goto a
D:
	aN = p + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = aN
	jo = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if jo == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = aN
	if e != aN {
		p = aN
		bK = r
		goto U
	}
	V = r
	goto i
bS:
	jn = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(aM) < uint32(bQ) {
		goto bT
	}
	ed = aM - bQ
bU:
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = jn + ed
	j = 0
	goto a
bV:
	eb = m.G1
	jk = m.G0
	ah = jk - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ah))) = eb + 208405
	jl = m.G2
	ec = 8
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = base.I64_extend_i32_u(jl+ec)<<32 | base.I64_extend_i32_u(ah)
	jm = m.G1
	Fn217(m, jm+3861, ah+ec, eb+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	ea = m.G1
	ji = m.G0
	K = ji - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ea + 208467
	jj = 1
	*(*uint16)(unsafe.Add(a, uint32(K)+28)) = uint16(jj)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = ea + 532736
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = K + 12
	Fn2771(m, K+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	je = m.G1
	jf = m.G0
	d9 = 32
	J = jf - d9
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bL
	jg = m.G2
	e8 = base.I64_extend_i32_u(jg+d9) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = e8 | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = e8 | base.I64_extend_i32_u(J+12)
	jh = m.G1
	Fn217(m, jh+1375, J+16, je+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	Fn3166(m, b+24, b+144, bK, dQ<<8)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dT = iQ
	r = iP
	goto bP
bQ:
	if uint32(r) <= 134217727 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = 1
	if r&268435456 != 0 {
		goto D
	}
	if r&134217728 != 0 {
		goto bX
	}
	if r&1073741824 != 0 {
		goto bY
	}
	if r&536870912 == 0 {
		goto bW
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = dU
	if iS&1 == dU {
		goto bV
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(p) < uint32(bM) {
		goto bZ
	}
	dV = p - bM
b0:
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = iT + dV
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	iV = Fn3169(m, iU, p)
	a = m.M
	j = iV
	goto a
b1:
	jd = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(p) < uint32(bP) {
		goto b2
	}
	d8 = p - bP
b3:
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = jd + d8
	j = dW
	goto a
bX:
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = 4294967297
	i0 = *(*int32)(unsafe.Add(a, uint32(aw+348)))
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	i2 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if i0 == 1 {
		goto b4
	}
	bN = int32(uint32(r&134217727) >> (uint(i1) % 32))
	if uint32(dZ) <= uint32(bN) {
		goto b5
	}
	d0 = i2 + bN<<3
	at = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if at == 0 {
		goto b6
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(d1+8))))
	if i3&2 != 0 {
		goto b7
	}
b4:
	d4 = 0
b8:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d4
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = d5
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aM
	i9 = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = 0
	if i9&d5 != 0 {
		goto bS
	}
	d6 = m.G1
	ja = m.G0
	ag = ja - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ag))) = d6 + 208405
	jb = m.G2
	d7 = 8
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = base.I64_extend_i32_u(jb+d7)<<32 | base.I64_extend_i32_u(ag)
	jc = m.G1
	Fn217(m, jc+3861, ag+d7, d6+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	iW = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = dW
	if iW&1 != 0 {
		goto b1
	}
	dX = m.G1
	iX = m.G0
	af = iX - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(af))) = dX + 208405
	iY = m.G2
	dY = 8
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = base.I64_extend_i32_u(iY+dY)<<32 | base.I64_extend_i32_u(af)
	iZ = m.G1
	Fn217(m, iZ+3861, af+dY, dX+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	dV = bM - p
	goto b0
b9:
	i8 = m.G1
	Fn241(m, 0, 4, d3, i8+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	i7 = m.G1
	Fn234(m, bN, dZ, i7+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	bO = 13
	if uint32(at) < uint32(bO) {
		goto ca
	}
	d3 = at - bO
	if uint32(d3) <= 3 {
		goto b9
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(d1+21)))
	d4 = i5
	goto b8
b6:
	d2 = 0
	i4 = m.G1
	Fn234(m, d2, d2, i4+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	i6 = m.G1
	Fn241(m, bO, at, at, i6+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	d8 = bP - p
	goto b3
bT:
	ed = bQ - aM
	goto bU
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = bU
	eB = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(l3))) = eB
	eD = eq
	goto bI
cb:
	eA = 0
	bW = 4
	j8 = m.G1
	bX = j8 + 532576
	j9 = m.G0
	i = j9 - 32
	m.G0 = i
	if uint32(ak) < uint32(eA) {
		goto cc
	}
	if uint32(ak) < uint32(bW) {
		goto cd
	}
	ka = m.G2
	ff = base.I64_extend_i32_u(ka+32) << 32
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ak
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ff | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ff | base.I64_extend_i32_u(i+8)
	kf = m.G1
	Fn217(m, kf+1881, i+16, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	ey = 0
	j4 = m.G1
	j5 = m.G0
	ez = 32
	P = j5 - ez
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ey
	j6 = m.G2
	fe = base.I64_extend_i32_u(j6+ez) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = fe | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = fe | base.I64_extend_i32_u(P+12)
	j7 = m.G1
	Fn217(m, j7+1375, P+16, j4+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	j0 = m.G1
	j1 = m.G0
	ex = 32
	O = j1 - ex
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bT
	j2 = m.G2
	fd = base.I64_extend_i32_u(j2+ex) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = fd | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = fd | base.I64_extend_i32_u(O+12)
	j3 = m.G1
	Fn217(m, j3+1375, O+16, j0+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	jW = m.G1
	jX = m.G0
	ew = 32
	N = jX - ew
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = eh
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bR
	jY = m.G2
	fc = base.I64_extend_i32_u(jY+ew) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = fc | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = fc | base.I64_extend_i32_u(N+12)
	jZ = m.G1
	Fn217(m, jZ+1375, N+16, jW+528632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	bV = int32(uint32(bU&134217727) >> (uint(jF) % 32))
	er = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if uint32(er) <= uint32(bV) {
		goto cj
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	es = jG + bV<<3
	o = *(*int32)(unsafe.Add(a, uint32(es)+4))
	if o == 0 {
		goto ce
	}
	et = 0
	eu = *(*int32)(unsafe.Add(a, uint32(es)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+8)))
	if jH&2 == et {
		bY = et
		goto g
	}
	if uint32(o) < 13 {
		goto ck
	}
	ak = o + -13
	if uint32(ak) <= 3 {
		goto cb
	}
	jI = *(*int32)(unsafe.Add(a, uint32(eu)+21))
	bY = jI
	goto g
cl:
	if aj&536870912 == 0 {
		eC = aj
		goto bG
	}
	jE = Fn3169(m, bS, e)
	a = m.M
	au = jE
	aT = aj
	goto f
cm:
	aQ = m.Env.Malloc(m, int32(12))
	a = m.M
	if aQ == 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = e
	jD = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(jD)
	au = aQ
	aT = V
	goto f
bF:
	aP = m.Env.Malloc(m, int32(12))
	a = m.M
	if aP == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ae
	jC = 1
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(jC)
	au = aP
	aT = V
	goto f
C:
	eq = 0
	jB = *(*int32)(unsafe.Add(a, uint32(aw)+348))
	if jB != 1 {
		goto ci
	}
	bY = eq
	goto g
bB:
	jw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(jw+e))))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bS)+352)))
	bT = V&134217727 + jx
	el = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if uint32(el) <= uint32(bT) {
		goto ch
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	em = *(*int32)(unsafe.Add(a, uint32(jy+bT<<2)))
	if em <= -1 {
		goto cn
	}
	eo = 0
	aj = em
co:
	if eo&1 != 0 {
		goto cm
	}
	if aj&134217728 == 0 {
		goto cl
	}
	bU = aj
	ep = e
	goto C
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	ej = 16
	Fn3166(m, b+ej, b+144, V, eg<<(uint(ej)%32)|1)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ek = jv
	aO = ju
	goto bE
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	en = 8
	Fn3166(m, b+en, b+144, V, bS<<(uint(en)%32))
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eo = jA
	aj = jz
	goto co
cj:
	jS = m.G1
	jT = m.G0
	ev = 32
	L = jT - ev
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = er
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bV
	jU = m.G2
	fb = base.I64_extend_i32_u(jU+ev) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = fb | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = fb | base.I64_extend_i32_u(L+12)
	jV = m.G1
	Fn217(m, jV+1375, L+16, jS+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	aR = 13
	jJ = m.G1
	aS = jJ + 530840
	jK = m.G0
	d = jK - 32
	m.G0 = d
	if uint32(o) < uint32(aR) {
		goto cp
	}
	if uint32(o) < uint32(o) {
		goto cq
	}
	jL = m.G2
	aV = base.I64_extend_i32_u(jL+32) << 32
	if uint32(aR) <= uint32(o) {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aV | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aV | base.I64_extend_i32_u(d+8)
	jM = m.G1
	Fn217(m, jM+1206, d+16, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aV | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aV | base.I64_extend_i32_u(d+8)
	jR = m.G1
	Fn217(m, jR+1881, d+16, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	jP = m.G2
	fa = base.I64_extend_i32_u(jP+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fa | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fa | base.I64_extend_i32_u(d+8)
	jQ = m.G1
	Fn217(m, jQ+1881, d+16, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	jN = m.G2
	e9 = base.I64_extend_i32_u(jN+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e9 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e9 | base.I64_extend_i32_u(d+8)
	jO = m.G1
	Fn217(m, jO+1824, d+16, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ak
	kd = m.G2
	fh = base.I64_extend_i32_u(kd+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fh | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fh | base.I64_extend_i32_u(i+8)
	ke = m.G1
	Fn217(m, ke+1881, i+16, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ak
	kb = m.G2
	fg = base.I64_extend_i32_u(kb+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fg | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fg | base.I64_extend_i32_u(i+8)
	kc = m.G1
	Fn217(m, kc+1824, i+16, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	eH = m.G1
	kj = m.G0
	al = kj - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(al))) = eH + 208405
	kk = m.G2
	eI = 8
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = base.I64_extend_i32_u(kk+eI)<<32 | base.I64_extend_i32_u(al)
	kl = m.G1
	Fn217(m, kl+3861, al+eI, eH+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	eG = bZ - e
	goto bL
}
func Fn3235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fH, v, Q, w, l, c, b3, aP, b4, b5, aQ, b6, R, b7, aR, b8 int32
	var aS, b9, aT, ca, ae, aU, cb, cc, aV, cd, aW, ce, aX, cf, aY, cg int32
	var af, fI, fJ, ch, W, X, K, ci, cj, j, aZ, ck, h, Y, ag, cl int32
	var ah, fK, Z, fL, fM, cm, a0, cn, ai, fN, aj, fO, d, fP, fQ, fR int32
	var fS, fT, fU, fV, ak, fW, al, fX, e, fY, fZ, f0, f1, f2, f3, f4 int32
	var co, cp, cq, a1, z, aa, am, an, f5, ao, a2, a3, f6, f7, cr, cs int32
	var ap, ct, aq, f8, ar, f9, f, ga, gb, gc, gd, ge, gf, gg, ab, cu int32
	var ac, a4, cv, a5, gh, as, gi, g, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, gt, cw, cx, cy, cz, cA, at, cB, gu, gv, cC, cD, cE, n, cF int32
	var gw, gx, cG, gy, gz, cH, gA, gB, cI, gC, gD, cJ, L, o, i, b int32
	var a6, a7, gE, cK, au, cL, cM, cN, a8, cO, a9, A, ba, cP, bb, cQ int32
	var bc, cR, bd, cS, cT, cU, av, cV, cW, gF, gG, cX, cY, cZ, p, c0 int32
	var gH, gI, c1, gJ, gK, c2, gL, gM, c3, gN, gO, c4, c5, c6, be, N int32
	var x, k, bf, bg, gP, gQ, ad, c7, c8, c9, da, db, dc, bh, dd, gR int32
	var gS, bi, B, bj, de, df, bk, dg, gT, gU, bl, dh, di, bm, dj, gV int32
	var gW, dk, dl, aw, dm, dn, gX, gY, do, dp, dq, q, dr, gZ, g0, ds int32
	var g1, g2, dt, g3, g4, du, g5, g6, dv, g7, ax, dw, bn, bo, dx, C int32
	var dy, dz, dA, dB, g8, bp, D, bq, dC, dD, dE, dF, g9, br, dG, dH int32
	var dI, ha, dJ, bs, dK, ay, dL, dM, hb, hc, dN, dO, dP, r, dQ, hd int32
	var he, dR, hf, hg, dS, hh, hi, dT, hj, hk, dU, hl, az, dV, bt, bu int32
	var dW, E, dX, dY, dZ, bv, d0, hm, hn, bw, F, bx, d1, d2, by, d3 int32
	var ho, hp, bz, d4, d5, bA, d6, hq, hr, d7, bB, d8, aA, d9, ea, hs int32
	var ht, eb, ec, ed, s, ee, hu, hv, ef, hw, hx, eg, hy, hz, eh, hA int32
	var hB, ei, hC, aB, ej, bC, bD, ek, G, el, em, en, eo, hD, bE, H int32
	var bF, ep, eq, er, hE, bG, es, et, eu, hF, ev, bH, ew, aC, ex, ey int32
	var hG, hH, ez, eA, eB, t, eC, hI, hJ, eD, hK, hL, eE, hM, hN, eF int32
	var hO, hP, eG, hQ, aD, eH, bI, bJ, eI, I, eJ, eK, eL, eM, hR, bK int32
	var J, bL, eN, eO, eP, hS, bM, eQ, eR, eS, hT, eT, bN, eU, aE, eV int32
	var eW, hU, hV, eX, eY, eZ, u, e0, hW, hX, e1, hY, hZ, e2, h0, h1 int32
	var e3, h2, h3, e4, h4, aF, e5, h5, S, O, bO, bP, e6, h6, h7, h8 int32
	var h9, ia, e7, aG, e8, ib, ic, e9, fa, y, fb, bQ, P, T, bR, fc int32
	var bS, fd, fe, bT, ff, U, fg, bU, fh, bV, fi, bW, fj, aH, bX, fk int32
	var fl, fm, bY, bZ, fn, b0, fo, fp, aI, fq, id, ie, fr, aJ, fs, ig int32
	var ih, ft, aK, fu, ii, ij, fv, fw, ik, V, b1, fx int32
	var aL, fy, fz, aM, fA, fB, aN, fC, fD, aO, fE, fF, il, b2, fG int64
	fH = m.G0
	v = fH - 16
	m.G0 = v
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == -1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto B
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if w == 1 {
		aY = c
		goto j
	}
	b3 = 268435455
	aP = w + b3
	b4 = 3
	b5 = aP & b4
	if uint32(aP&b3+-1) < uint32(b4) {
		cb = c
		cc = 0
		goto C
	}
	aQ = c
	b6 = 0
	R = l + 72
D:
	b7 = *(*int32)(unsafe.Add(a, uint32(R+-48)))
	if uint32(aQ) < uint32(b7) {
		goto E
	}
	aR = b7
F:
	b8 = *(*int32)(unsafe.Add(a, uint32(R+-32)))
	if uint32(aR) < uint32(b8) {
		goto G
	}
	aS = b8
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(R+-16)))
	if uint32(aS) < uint32(b9) {
		goto I
	}
	aT = b9
J:
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(aT) < uint32(ca) {
		goto K
	}
	ae = ca
L:
	aU = b6 + 4
	if aP&268435452 != aU {
		aQ = ae
		b6 = aU
		R = R + 64
		goto D
	}
	if b5 == 0 {
		aY = ae
		goto j
	}
	cb = ae
	cc = aU
C:
	aV = cb
	cd = b5
	aW = cc<<4 + l + 24
M:
	ce = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(aV) < uint32(ce) {
		goto N
	}
	aX = ce
O:
	cf = cd + -1
	if cf != 0 {
		aV = aX
		cd = cf
		aW = aW + 16
		goto M
	}
	aY = aX
j:
	if aY != 0 {
		goto P
	}
	cg = w
	af = l
Q:
	fI = *(*int32)(unsafe.Add(a, uint32(af)))
	if fI == 0 {
		goto R
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(af+4)))
	m.Env.Free(m, fJ)
	a = m.M
R:
	ch = cg + -1
	if ch != 0 {
		cg = ch
		af = af + 16
		goto Q
	}
	if Q == 0 {
		goto S
	}
	m.Env.Free(m, l)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = v + 16
	return
k:
	fw = 0
	ik = m.G0
	V = ik - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = v + 4
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = b1 + 211576
	fx = b1 + 521612
	Fn781(m, fw, V+8, fx, V+12, fx, fw, V, b1+535388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = k
	bg = x << 4
T:
	if bg == 0 {
		goto U
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bf+12))))
	if gP != 0 {
		bf = bf + 16
		bg = bg + -16
		goto T
	}
	ad = -2
	b2 = 0
V:
	if uint32(x) < 11 {
		aF = N
		goto l
	}
	c7 = x << 4
	c8 = c7 + -16
	c9 = k + c7
	if l1 != 0 {
		goto W
	}
	if c8&16 == 0 {
		goto X
	}
	bi = k
m:
	B = bi
Y:
	bj = B + 8
	de = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(de) < 6 {
		goto Z
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(bj))) = df
	*(*uint8)(unsafe.Add(a, uint32(B+12))) = uint8(df)
	bk = *(*int32)(unsafe.Add(a, uint32(B+4)))
	dg = bk + de + -5
	gT = *(*int32)(unsafe.Add(a, uint32(dg)))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+4)))
	*(*uint8)(unsafe.Add(a, uint32(bk)+4)) = uint8(gU)
	*(*int32)(unsafe.Add(a, uint32(bk))) = gT
	*(*int32)(unsafe.Add(a, uint32(bj))) = 5
Z:
	bl = B + 24
	dh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(dh) < 6 {
		goto aa
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(bl))) = di
	*(*uint8)(unsafe.Add(a, uint32(B+28))) = uint8(di)
	bm = *(*int32)(unsafe.Add(a, uint32(B+20)))
	dj = bm + dh + -5
	gV = *(*int32)(unsafe.Add(a, uint32(dj)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+4)))
	*(*uint8)(unsafe.Add(a, uint32(bm)+4)) = uint8(gW)
	*(*int32)(unsafe.Add(a, uint32(bm))) = gV
	*(*int32)(unsafe.Add(a, uint32(bl))) = 5
aa:
	dk = B + 32
	if dk != c9 {
		B = dk
		goto Y
	}
	ax = N
ab:
	dw = -1
	if ax == dw {
		y = dw
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bn) < 11 {
		S = ax
		O = bn
		goto e
	}
	bo = bn << 4
	dx = bo + -16
	if l1 != 0 {
		goto ac
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dx&16 != 0 {
		bp = C
		goto n
	}
	dy = C + 16
	dz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(dz) < 5 {
		bp = dy
		goto n
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dA
	*(*uint8)(unsafe.Add(a, uint32(C)+12)) = uint8(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(dB+dz+-4)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = g8
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	bp = dy
n:
	D = bp
ad:
	bq = D + 8
	dC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(dC) < 5 {
		goto ae
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = dD
	*(*uint8)(unsafe.Add(a, uint32(D+12))) = uint8(dD)
	dE = 4
	dF = *(*int32)(unsafe.Add(a, uint32(D+dE)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dF+dC+-4)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = g9
	*(*int32)(unsafe.Add(a, uint32(bq))) = dE
ae:
	br = D + 24
	dG = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(dG) < 5 {
		goto af
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(br))) = dH
	*(*uint8)(unsafe.Add(a, uint32(D+28))) = uint8(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(D+20)))
	ha = *(*int32)(unsafe.Add(a, uint32(dI+dG+-4)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = ha
	*(*int32)(unsafe.Add(a, uint32(br))) = 4
af:
	dJ = D + 32
	if dJ != C+bo {
		D = dJ
		goto ad
	}
	az = ax
ag:
	dV = -1
	if az == dV {
		y = dV
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bt) < 65 {
		S = az
		O = bt
		goto e
	}
	bu = bt << 4
	dW = bu + -16
	if l1 != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dW&16 != 0 {
		bw = E
		goto o
	}
	dX = E + 16
	dY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(dY) < 4 {
		bw = dX
		goto o
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dZ
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(dZ)
	bv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d0 = bv + dY + -3
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(d0))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bv)+2)) = uint8(hn)
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(hm)
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 3
	bw = dX
o:
	F = bw
ai:
	bx = F + 8
	d1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(d1) < 4 {
		goto aj
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(bx))) = d2
	*(*uint8)(unsafe.Add(a, uint32(F+12))) = uint8(d2)
	by = *(*int32)(unsafe.Add(a, uint32(F+4)))
	d3 = by + d1 + -3
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(d3))))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+2)))
	*(*uint8)(unsafe.Add(a, uint32(by)+2)) = uint8(hp)
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(ho)
	*(*int32)(unsafe.Add(a, uint32(bx))) = 3
aj:
	bz = F + 24
	d4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(d4) < 4 {
		goto ak
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(bz))) = d5
	*(*uint8)(unsafe.Add(a, uint32(F+28))) = uint8(d5)
	bA = *(*int32)(unsafe.Add(a, uint32(F+20)))
	d6 = bA + d4 + -3
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bA)+2)) = uint8(hr)
	*(*uint16)(unsafe.Add(a, uint32(bA))) = uint16(hq)
	*(*int32)(unsafe.Add(a, uint32(bz))) = 3
ak:
	d7 = F + 32
	if d7 != E+bu {
		F = d7
		goto ai
	}
	aB = az
al:
	ej = -1
	if aB == ej {
		y = ej
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bC) < 65 {
		S = aB
		O = bC
		goto e
	}
	bD = bC << 4
	ek = bD + -16
	if l1 != 0 {
		goto am
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ek&16 != 0 {
		bE = G
		goto p
	}
	el = G + 16
	em = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(em) < 3 {
		bE = el
		goto p
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = en
	*(*uint8)(unsafe.Add(a, uint32(G)+12)) = uint8(en)
	eo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(eo+em+-2))))
	*(*uint16)(unsafe.Add(a, uint32(eo))) = uint16(hD)
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 2
	bE = el
p:
	H = bE
an:
	bF = H + 8
	ep = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(ep) < 3 {
		goto ao
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(bF))) = eq
	*(*uint8)(unsafe.Add(a, uint32(H+12))) = uint8(eq)
	er = *(*int32)(unsafe.Add(a, uint32(H+4)))
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(er+ep+-2))))
	*(*uint16)(unsafe.Add(a, uint32(er))) = uint16(hE)
	*(*int32)(unsafe.Add(a, uint32(bF))) = 2
ao:
	bG = H + 24
	es = *(*int32)(unsafe.Add(a, uint32(bG)))
	if uint32(es) < 3 {
		goto ap
	}
	et = 0
	*(*int32)(unsafe.Add(a, uint32(bG))) = et
	*(*uint8)(unsafe.Add(a, uint32(H+28))) = uint8(et)
	eu = *(*int32)(unsafe.Add(a, uint32(H+20)))
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(eu+es+-2))))
	*(*uint16)(unsafe.Add(a, uint32(eu))) = uint16(hF)
	*(*int32)(unsafe.Add(a, uint32(bG))) = 2
ap:
	ev = H + 32
	if ev != G+bD {
		H = ev
		goto an
	}
	aD = aB
aq:
	eH = -1
	if aD == eH {
		y = eH
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bI) < 11 {
		S = aD
		O = bI
		goto e
	}
	bJ = bI << 4
	eI = bJ + -16
	if l1 != 0 {
		goto ar
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eI&16 != 0 {
		bK = I
		goto q
	}
	eJ = I + 16
	eK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(eK) < 2 {
		bK = eJ
		goto q
	}
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = eL
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(eL)
	eM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(eM+eK+-1))))
	*(*uint8)(unsafe.Add(a, uint32(eM))) = uint8(hR)
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 1
	bK = eJ
q:
	J = bK
as:
	bL = J + 8
	eN = *(*int32)(unsafe.Add(a, uint32(bL)))
	if uint32(eN) < 2 {
		goto at
	}
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(bL))) = eO
	*(*uint8)(unsafe.Add(a, uint32(J+12))) = uint8(eO)
	eP = *(*int32)(unsafe.Add(a, uint32(J+4)))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(eP+eN+-1))))
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(hS)
	*(*int32)(unsafe.Add(a, uint32(bL))) = 1
at:
	bM = J + 24
	eQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(eQ) < 2 {
		goto au
	}
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = eR
	*(*uint8)(unsafe.Add(a, uint32(J+28))) = uint8(eR)
	eS = *(*int32)(unsafe.Add(a, uint32(J+20)))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(eS+eQ+-1))))
	*(*uint8)(unsafe.Add(a, uint32(eS))) = uint8(hT)
	*(*int32)(unsafe.Add(a, uint32(bM))) = 1
au:
	eT = J + 32
	if eT != I+bJ {
		J = eT
		goto as
	}
	aF = aD
l:
	e5 = -1
	if aF == e5 {
		y = e5
		goto c
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = aF
	O = h5
e:
	if O == 0 {
		goto av
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = 0
aw:
	e6 = bO + bP
	h6 = *(*int32)(unsafe.Add(a, uint32(e6+8)))
	switch h6 {
	case 0:
		goto r
	case 1:
		goto ax
	default:
	}
ay:
	e7 = bP + 16
	if O<<4 != e7 {
		bP = e7
		goto aw
	}
av:
	y = S
c:
	if ad == -2 {
		goto a
	}
	fG = int64(uint64(b2) >> 32)
	fb = base.I32_wrap_i64(fG)
	bQ = base.I32_wrap_i64(b2)
	if y == -1 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if T == 1 {
		goto az
	}
	fc = 268435455
	bS = T + fc
	fd = 3
	fe = bS & fd
	if uint32(bS&fc+-1) < uint32(fd) {
		fk = bR
		fl = 0
		goto aA
	}
	bT = bR
	ff = 0
	U = P + 72
aB:
	fg = *(*int32)(unsafe.Add(a, uint32(U+-48)))
	if uint32(bT) < uint32(fg) {
		goto aC
	}
	bU = fg
aD:
	fh = *(*int32)(unsafe.Add(a, uint32(U+-32)))
	if uint32(bU) < uint32(fh) {
		goto aE
	}
	bV = fh
aF:
	fi = *(*int32)(unsafe.Add(a, uint32(U+-16)))
	if uint32(bV) < uint32(fi) {
		goto aG
	}
	bW = fi
aH:
	fj = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(bW) < uint32(fj) {
		goto aI
	}
	aH = fj
aJ:
	bX = ff + 4
	if bS&268435452 != bX {
		bT = aH
		ff = bX
		U = U + 64
		goto aB
	}
	if fe == 0 {
		fp = aH
		goto aK
	}
	fk = aH
	fl = bX
aA:
	fm = fe
	bY = fk
	bZ = fl<<4 + P + 24
aL:
	fn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if uint32(bY) < uint32(fn) {
		goto aM
	}
	b0 = fn
aN:
	fo = fm + -1
	if fo != 0 {
		fm = fo
		bY = b0
		bZ = bZ + 16
		goto aL
	}
	fp = b0
aK:
	if uint32(fp) <= 2 {
		goto t
	}
	if uint32(T) < 65 {
		goto u
	}
	aI = P
	fq = T
aO:
	id = *(*int32)(unsafe.Add(a, uint32(aI)))
	if id == 0 {
		goto aP
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	m.Env.Free(m, ie)
	a = m.M
aP:
	fr = fq + -1
	if fr != 0 {
		aI = aI + 16
		fq = fr
		goto aO
	}
	if y == 0 {
		goto f
	}
	m.Env.Free(m, P)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fb
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	goto a
d:
	a6 = o << 4
	a7 = i
aQ:
	if a6 == 0 {
		goto aR
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(a7+12))))
	if gE != 0 {
		a6 = a6 + -16
		a7 = a7 + 16
		goto aQ
	}
	if 1 < uint32(b) {
		goto h
	}
	N = L
	x = o
	goto b
g:
	L = cu
	o = a4
	i = ac
	b = a5
	goto d
aS:
	if uint32(w) < 2 {
		goto g
	}
	if 2 < uint32(a5+-1) {
		goto g
	}
	gr = m.G1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gr+211320+gs))))
	if 199 < uint32(gt) {
		goto g
	}
	cw = 4
	cx = a4 << (uint(cw) % 32)
	cy = cx + -16
	cz = (int32(uint32(cy)>>(uint(cw)%32)) + 1) & 3
	if cz == 0 {
		cE = ac
		goto aT
	}
	cA = cz << 4
	at = ac
aU:
	cB = at + 8
	gu = *(*int32)(unsafe.Add(a, uint32(cB)))
	if uint32(gu) < 2 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = 1
	gv = 0
	*(*uint8)(unsafe.Add(a, uint32(at+12))) = uint8(gv)
aV:
	cC = at + 16
	cD = cA + -16
	if cD != 0 {
		cA = cD
		at = cC
		goto aU
	}
	cE = cC
aT:
	if uint32(cy) < 48 {
		goto aW
	}
	n = cE
aX:
	cF = n + 8
	gw = *(*int32)(unsafe.Add(a, uint32(cF)))
	if uint32(gw) < 2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = 1
	gx = 0
	*(*uint8)(unsafe.Add(a, uint32(n+12))) = uint8(gx)
aY:
	cG = n + 24
	gy = *(*int32)(unsafe.Add(a, uint32(cG)))
	if uint32(gy) < 2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = 1
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(n+28))) = uint8(gz)
aZ:
	cH = n + 40
	gA = *(*int32)(unsafe.Add(a, uint32(cH)))
	if uint32(gA) < 2 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = 1
	gB = 0
	*(*uint8)(unsafe.Add(a, uint32(n+44))) = uint8(gB)
a0:
	cI = n + 56
	gC = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(gC) < 2 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = 1
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(n+60))) = uint8(gD)
a1:
	cJ = n + 64
	if cJ != ac+cx {
		n = cJ
		goto aX
	}
aW:
	Fn3237(m, l0)
	a = m.M
	goto a
a2:
	gh = m.G1
	as = gh + 535356
	gi = m.G0
	g = gi - 32
	m.G0 = g
	if uint32(c) < uint32(ab) {
		goto a3
	}
	if uint32(c) < uint32(c) {
		goto a4
	}
	gj = m.G2
	aO = base.I64_extend_i32_u(gj+32) << 32
	if uint32(ab) <= uint32(c) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aO | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aO | base.I64_extend_i32_u(g+8)
	gk = m.G1
	Fn217(m, gk+1206, g+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if l1 != 0 {
		goto aS
	}
	goto g
a6:
	co = l + w<<4
	cp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cq = 0
	a1 = 1
	z = c
	aa = l
a7:
	if cq&1 == 0 {
		goto a8
	}
	if aa != co {
		am = aa
		goto w
	}
a9:
	ab = c - z
	if uint32(c) < uint32(z) {
		goto a2
	}
	cu = Q
	ac = l
	a4 = w
	cv = cp + ab
	a5 = z
	goto v
x:
	Fn3812(m, l0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == -1 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X != 0 {
		goto ba
	}
	N = W
	x = 0
	goto b
P:
	if l1 == 0 {
		goto a6
	}
	goto x
B:
	if l1 != 0 {
		goto x
	}
	N = Q
	x = 0
	goto b
E:
	aR = aQ
	goto F
G:
	aS = aR
	goto H
I:
	aT = aS
	goto J
K:
	ae = aT
	goto L
N:
	aX = aV
	goto O
ba:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = K + X<<4
	cj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	j = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aZ = 1
	ck = 0
	h = j
	Y = K
bb:
	if ck&1 == 0 {
		goto bc
	}
	if Y != ci {
		ag = Y
		goto y
	}
bd:
	if uint32(h) <= uint32(j) {
		cu = W
		ac = K
		a4 = X
		cv = cj
		a5 = h
		goto v
	}
	ak = 0
	fW = m.G1
	al = fW + 535324
	fX = m.G0
	e = fX - 32
	m.G0 = e
	if uint32(j) < uint32(ak) {
		goto be
	}
	if uint32(j) < uint32(h) {
		goto bf
	}
	fY = m.G2
	aM = base.I64_extend_i32_u(fY+32) << 32
	if uint32(ak) <= uint32(h) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aM | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aM | base.I64_extend_i32_u(e+8)
	fZ = m.G1
	Fn217(m, fZ+1206, e+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	ai = 0
	fN = m.G1
	aj = fN + 535340
	fO = m.G0
	d = fO - 32
	m.G0 = d
	if uint32(j) < uint32(ai) {
		goto bi
	}
	if uint32(j) < uint32(h) {
		goto bj
	}
	fP = m.G2
	aL = base.I64_extend_i32_u(fP+32) << 32
	if uint32(ai) <= uint32(h) {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aL | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aL | base.I64_extend_i32_u(d+8)
	fQ = m.G1
	Fn217(m, fQ+1206, d+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	L = W
	o = X
	i = K
	b = cn
	goto d
y:
	if uint32(j) < uint32(h) {
		goto bh
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(cl) < uint32(h) {
		goto bm
	}
	ah = h
bn:
	if ah != 0 {
		goto bo
	}
	L = W
	o = X
	i = K
	b = 0
	goto d
bc:
	if uint32(int32(uint32(ci-Y)>>4)) <= uint32(aZ) {
		goto bd
	}
	ag = Y + aZ<<4
	goto y
bo:
	fK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Z = 0
bp:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK+Z))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cj+Z))))
	if fL != fM {
		a0 = Z
		goto bq
	}
	cm = Z + 1
	if ah != cm {
		Z = cm
		goto bp
	}
	a0 = ah
bq:
	cn = 0
	if a0 != 0 {
		aZ = cn
		ck = 1
		h = a0
		Y = ag + 16
		goto bb
	}
	goto bl
bm:
	ah = cl
	goto bn
bk:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aL | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aL | base.I64_extend_i32_u(d+8)
	fV = m.G1
	Fn217(m, fV+1881, d+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	fT = m.G2
	fz = base.I64_extend_i32_u(fT+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fz | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fz | base.I64_extend_i32_u(d+8)
	fU = m.G1
	Fn217(m, fU+1881, d+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	fR = m.G2
	fy = base.I64_extend_i32_u(fR+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fy | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fy | base.I64_extend_i32_u(d+8)
	fS = m.G1
	Fn217(m, fS+1824, d+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aM | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aM | base.I64_extend_i32_u(e+8)
	f4 = m.G1
	Fn217(m, f4+1881, e+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	f2 = m.G2
	fB = base.I64_extend_i32_u(f2+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fB | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fB | base.I64_extend_i32_u(e+8)
	f3 = m.G1
	Fn217(m, f3+1881, e+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	f0 = m.G2
	fA = base.I64_extend_i32_u(f0+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fA | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fA | base.I64_extend_i32_u(e+8)
	f1 = m.G1
	Fn217(m, f1+1824, e+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	aq = c - z
	f8 = m.G1
	ar = f8 + 535372
	f9 = m.G0
	f = f9 - 32
	m.G0 = f
	if uint32(c) < uint32(aq) {
		goto bs
	}
	if uint32(c) < uint32(c) {
		goto bt
	}
	ga = m.G2
	aN = base.I64_extend_i32_u(ga+32) << 32
	if uint32(aq) <= uint32(c) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aN | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aN | base.I64_extend_i32_u(f+8)
	gb = m.G1
	Fn217(m, gb+1206, f+16, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if uint32(c) < uint32(z) {
		goto br
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if an != 0 {
		goto bv
	}
	L = Q
	o = w
	i = l
	b = 0
	goto d
a8:
	if uint32(int32(uint32(co-aa)>>4)) <= uint32(a1) {
		goto a9
	}
	am = aa + a1<<4
	goto w
bv:
	f5 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ao = 0
	a2 = f5 + -1
	a3 = c + cp + -1
bw:
	if z == ao {
		ap = z
		goto z
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+an))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if f6 == f7 {
		goto bx
	}
	ap = ao
z:
	ct = 0
	if ap != 0 {
		cq = 1
		a1 = ct
		z = ap
		aa = am + 16
		goto a7
	}
	L = Q
	o = w
	i = l
	b = ct
	goto d
by:
	ap = an
	goto z
bx:
	cr = -1
	cs = ao + 1
	if an != cs {
		ao = cs
		a2 = a2 + cr
		a3 = a3 + cr
		goto bw
	}
	goto by
bu:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aN | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aN | base.I64_extend_i32_u(f+8)
	gg = m.G1
	Fn217(m, gg+1881, f+16, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	ge = m.G2
	fD = base.I64_extend_i32_u(ge+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fD | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fD | base.I64_extend_i32_u(f+8)
	gf = m.G1
	Fn217(m, gf+1881, f+16, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	gc = m.G2
	fC = base.I64_extend_i32_u(gc+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fC | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fC | base.I64_extend_i32_u(f+8)
	gd = m.G1
	Fn217(m, gd+1824, f+16, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aO | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aO | base.I64_extend_i32_u(g+8)
	gq = m.G1
	Fn217(m, gq+1881, g+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	gn = m.G2
	fF = base.I64_extend_i32_u(gn+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fF | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fF | base.I64_extend_i32_u(g+8)
	gp = m.G1
	Fn217(m, gp+1881, g+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	gl = m.G2
	fE = base.I64_extend_i32_u(gl+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fE | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fE | base.I64_extend_i32_u(g+8)
	gm = m.G1
	Fn217(m, gm+1824, g+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cK = o << 4
	au = cK + -16
	cL = i + cK
	if l1 != 0 {
		goto bz
	}
	if au&16 == 0 {
		goto bA
	}
	a9 = i
A:
	if au == 0 {
		goto i
	}
	A = a9
bB:
	ba = A + 8
	cP = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(cP) <= uint32(b) {
		goto bC
	}
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	*(*uint8)(unsafe.Add(a, uint32(A+12))) = uint8(bb)
	if b == bb {
		goto bD
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(A+4)))
	base.MemoryCopy(m, cQ, cQ+(cP-b), b)
bD:
	*(*int32)(unsafe.Add(a, uint32(ba))) = b
bC:
	bc = A + 24
	cR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(cR) <= uint32(b) {
		goto bE
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	*(*uint8)(unsafe.Add(a, uint32(A+28))) = uint8(bd)
	if b == bd {
		goto bF
	}
	cS = *(*int32)(unsafe.Add(a, uint32(A+20)))
	base.MemoryCopy(m, cS, cS+(cR-b), b)
bF:
	*(*int32)(unsafe.Add(a, uint32(bc))) = b
bE:
	cT = A + 32
	if cT != cL {
		A = cT
		goto bB
	}
i:
	Fn3237(m, l0)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c5 != -1 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	goto k
aR:
	if 4 < uint32(b) {
		goto h
	}
	if uint32(b) < 2 {
		N = L
		x = o
		goto b
	}
	if uint32(o) < 17 {
		N = L
		x = o
		goto b
	}
	goto h
bz:
	cU = (int32(uint32(au)>>4) + 1) & 3
	if cU == 0 {
		cZ = i
		goto bH
	}
	av = i
	cV = cU << 4
bI:
	cW = av + 8
	gF = *(*int32)(unsafe.Add(a, uint32(cW)))
	if uint32(gF) <= uint32(b) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = b
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(av+12))) = uint8(gG)
bJ:
	cX = av + 16
	cY = cV + -16
	if cY != 0 {
		av = cX
		cV = cY
		goto bI
	}
	cZ = cX
bH:
	if uint32(au) < 48 {
		goto i
	}
	p = cZ
bK:
	c0 = p + 8
	gH = *(*int32)(unsafe.Add(a, uint32(c0)))
	if uint32(gH) <= uint32(b) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = b
	gI = 0
	*(*uint8)(unsafe.Add(a, uint32(p+12))) = uint8(gI)
bL:
	c1 = p + 24
	gJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if uint32(gJ) <= uint32(b) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = b
	gK = 0
	*(*uint8)(unsafe.Add(a, uint32(p+28))) = uint8(gK)
bM:
	c2 = p + 40
	gL = *(*int32)(unsafe.Add(a, uint32(c2)))
	if uint32(gL) <= uint32(b) {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = b
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(p+44))) = uint8(gM)
bN:
	c3 = p + 56
	gN = *(*int32)(unsafe.Add(a, uint32(c3)))
	if uint32(gN) <= uint32(b) {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = b
	gO = 0
	*(*uint8)(unsafe.Add(a, uint32(p+60))) = uint8(gO)
bO:
	c4 = p + 64
	if c4 != cL {
		p = c4
		goto bK
	}
	goto i
bA:
	cM = i + 16
	cN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(cN) <= uint32(b) {
		a9 = cM
		goto A
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a8
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(a8)
	if b == a8 {
		goto bP
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	base.MemoryCopy(m, cO, cO+(cN-b), b)
bP:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	a9 = cM
	goto A
bG:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c6
	be = 1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = be
	if c6 != be {
		goto k
	}
	N = c5
	x = be
	goto b
U:
	Fn3693(m, v+4, k, x)
	a = m.M
	il = *(*int64)(unsafe.Add(a, uint32(v)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ad = gQ
	b2 = il
	goto V
W:
	dl = (int32(uint32(c8)>>4) + 1) & 3
	if dl == 0 {
		dq = k
		goto bQ
	}
	aw = k
	dm = dl << 4
bR:
	dn = aw + 8
	gX = *(*int32)(unsafe.Add(a, uint32(dn)))
	if uint32(gX) < 6 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = 5
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+12))) = uint8(gY)
bS:
	do = aw + 16
	dp = dm + -16
	if dp != 0 {
		aw = do
		dm = dp
		goto bR
	}
	dq = do
bQ:
	q = dq
bT:
	dr = q + 8
	gZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if uint32(gZ) < 6 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = 5
	g0 = 0
	*(*uint8)(unsafe.Add(a, uint32(q+12))) = uint8(g0)
bU:
	ds = q + 24
	g1 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if uint32(g1) < 6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = 5
	g2 = 0
	*(*uint8)(unsafe.Add(a, uint32(q+28))) = uint8(g2)
bV:
	dt = q + 40
	g3 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if uint32(g3) < 6 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = 5
	g4 = 0
	*(*uint8)(unsafe.Add(a, uint32(q+44))) = uint8(g4)
bW:
	du = q + 56
	g5 = *(*int32)(unsafe.Add(a, uint32(du)))
	if uint32(g5) < 6 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = 5
	g6 = 0
	*(*uint8)(unsafe.Add(a, uint32(q+60))) = uint8(g6)
bX:
	dv = q + 64
	if dv != c9 {
		q = dv
		goto bT
	}
	Fn3812(m, l0)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = g7
	goto ab
X:
	da = k + 16
	db = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(db) < 6 {
		bi = da
		goto m
	}
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dc
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(dc)
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dd = bh + db + -5
	gR = *(*int32)(unsafe.Add(a, uint32(dd)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+4)))
	*(*uint8)(unsafe.Add(a, uint32(bh)+4)) = uint8(gS)
	*(*int32)(unsafe.Add(a, uint32(bh))) = gR
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 5
	bi = da
	goto m
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = (int32(uint32(dx)>>4) + 1) & 3
	if dK == 0 {
		dP = bs
		goto bY
	}
	ay = bs
	dL = dK << 4
bZ:
	dM = ay + 8
	hb = *(*int32)(unsafe.Add(a, uint32(dM)))
	if uint32(hb) < 5 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = 4
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+12))) = uint8(hc)
b0:
	dN = ay + 16
	dO = dL + -16
	if dO != 0 {
		ay = dN
		dL = dO
		goto bZ
	}
	dP = dN
bY:
	r = dP
b1:
	dQ = r + 8
	hd = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if uint32(hd) < 5 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 4
	he = 0
	*(*uint8)(unsafe.Add(a, uint32(r+12))) = uint8(he)
b2:
	dR = r + 24
	hf = *(*int32)(unsafe.Add(a, uint32(dR)))
	if uint32(hf) < 5 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = 4
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(r+28))) = uint8(hg)
b3:
	dS = r + 40
	hh = *(*int32)(unsafe.Add(a, uint32(dS)))
	if uint32(hh) < 5 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = 4
	hi = 0
	*(*uint8)(unsafe.Add(a, uint32(r+44))) = uint8(hi)
b4:
	dT = r + 56
	hj = *(*int32)(unsafe.Add(a, uint32(dT)))
	if uint32(hj) < 5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = 4
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(r+60))) = uint8(hk)
b5:
	dU = r + 64
	if dU != bs+bo {
		r = dU
		goto b1
	}
	Fn3812(m, l0)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = hl
	goto ag
ah:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d8 = (int32(uint32(dW)>>4) + 1) & 3
	if d8 == 0 {
		ed = bB
		goto b6
	}
	aA = bB
	d9 = d8 << 4
b7:
	ea = aA + 8
	hs = *(*int32)(unsafe.Add(a, uint32(ea)))
	if uint32(hs) < 4 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = 3
	ht = 0
	*(*uint8)(unsafe.Add(a, uint32(aA+12))) = uint8(ht)
b8:
	eb = aA + 16
	ec = d9 + -16
	if ec != 0 {
		aA = eb
		d9 = ec
		goto b7
	}
	ed = eb
b6:
	s = ed
b9:
	ee = s + 8
	hu = *(*int32)(unsafe.Add(a, uint32(ee)))
	if uint32(hu) < 4 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = 3
	hv = 0
	*(*uint8)(unsafe.Add(a, uint32(s+12))) = uint8(hv)
ca:
	ef = s + 24
	hw = *(*int32)(unsafe.Add(a, uint32(ef)))
	if uint32(hw) < 4 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = 3
	hx = 0
	*(*uint8)(unsafe.Add(a, uint32(s+28))) = uint8(hx)
cb:
	eg = s + 40
	hy = *(*int32)(unsafe.Add(a, uint32(eg)))
	if uint32(hy) < 4 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = 3
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(s+44))) = uint8(hz)
cc:
	eh = s + 56
	hA = *(*int32)(unsafe.Add(a, uint32(eh)))
	if uint32(hA) < 4 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = 3
	hB = 0
	*(*uint8)(unsafe.Add(a, uint32(s+60))) = uint8(hB)
cd:
	ei = s + 64
	if ei != bB+bu {
		s = ei
		goto b9
	}
	Fn3812(m, l0)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = hC
	goto al
am:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ew = (int32(uint32(ek)>>4) + 1) & 3
	if ew == 0 {
		eB = bH
		goto ce
	}
	aC = bH
	ex = ew << 4
cf:
	ey = aC + 8
	hG = *(*int32)(unsafe.Add(a, uint32(ey)))
	if uint32(hG) < 3 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = 2
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+12))) = uint8(hH)
cg:
	ez = aC + 16
	eA = ex + -16
	if eA != 0 {
		aC = ez
		ex = eA
		goto cf
	}
	eB = ez
ce:
	t = eB
ch:
	eC = t + 8
	hI = *(*int32)(unsafe.Add(a, uint32(eC)))
	if uint32(hI) < 3 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = 2
	hJ = 0
	*(*uint8)(unsafe.Add(a, uint32(t+12))) = uint8(hJ)
ci:
	eD = t + 24
	hK = *(*int32)(unsafe.Add(a, uint32(eD)))
	if uint32(hK) < 3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = 2
	hL = 0
	*(*uint8)(unsafe.Add(a, uint32(t+28))) = uint8(hL)
cj:
	eE = t + 40
	hM = *(*int32)(unsafe.Add(a, uint32(eE)))
	if uint32(hM) < 3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = 2
	hN = 0
	*(*uint8)(unsafe.Add(a, uint32(t+44))) = uint8(hN)
ck:
	eF = t + 56
	hO = *(*int32)(unsafe.Add(a, uint32(eF)))
	if uint32(hO) < 3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = 2
	hP = 0
	*(*uint8)(unsafe.Add(a, uint32(t+60))) = uint8(hP)
cl:
	eG = t + 64
	if eG != bH+bD {
		t = eG
		goto ch
	}
	Fn3812(m, l0)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = hQ
	goto aq
ar:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eU = (int32(uint32(eI)>>4) + 1) & 3
	if eU == 0 {
		eZ = bN
		goto cm
	}
	aE = bN
	eV = eU << 4
cn:
	eW = aE + 8
	hU = *(*int32)(unsafe.Add(a, uint32(eW)))
	if uint32(hU) < 2 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = 1
	hV = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+12))) = uint8(hV)
co:
	eX = aE + 16
	eY = eV + -16
	if eY != 0 {
		aE = eX
		eV = eY
		goto cn
	}
	eZ = eX
cm:
	u = eZ
cp:
	e0 = u + 8
	hW = *(*int32)(unsafe.Add(a, uint32(e0)))
	if uint32(hW) < 2 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = 1
	hX = 0
	*(*uint8)(unsafe.Add(a, uint32(u+12))) = uint8(hX)
cq:
	e1 = u + 24
	hY = *(*int32)(unsafe.Add(a, uint32(e1)))
	if uint32(hY) < 2 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = 1
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(u+28))) = uint8(hZ)
cr:
	e2 = u + 40
	h0 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if uint32(h0) < 2 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = 1
	h1 = 0
	*(*uint8)(unsafe.Add(a, uint32(u+44))) = uint8(h1)
cs:
	e3 = u + 56
	h2 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if uint32(h2) < 2 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = 1
	h3 = 0
	*(*uint8)(unsafe.Add(a, uint32(u+60))) = uint8(h3)
ct:
	e4 = u + 64
	if e4 != bN+bJ {
		u = e4
		goto cp
	}
	Fn3812(m, l0)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = h4
	goto l
r:
	aG = bO
	e8 = O
cu:
	ib = *(*int32)(unsafe.Add(a, uint32(aG)))
	if ib == 0 {
		goto cv
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	m.Env.Free(m, ic)
	a = m.M
cv:
	e9 = e8 + -1
	if e9 != 0 {
		aG = aG + 16
		e8 = e9
		goto cu
	}
	if S == 0 {
		goto cw
	}
	m.Env.Free(m, bO)
	a = m.M
cw:
	fa = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fa
	y = fa
	goto c
ax:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(e6+4)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h7+211320+h9))))
	if 249 < uint32(ia) {
		goto r
	}
	goto ay
u:
	if ad == -1 {
		goto a
	}
	if fG == 0 {
		goto cx
	}
	aK = bQ
	fu = fb
cy:
	ii = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ii == 0 {
		goto cz
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	m.Env.Free(m, ij)
	a = m.M
cz:
	fv = fu + -1
	if fv != 0 {
		aK = aK + 16
		fu = fv
		goto cy
	}
cx:
	if ad == 0 {
		goto a
	}
	m.Env.Free(m, bQ)
	a = m.M
	goto a
s:
	if y == 0 {
		goto f
	}
	m.Env.Free(m, P)
	a = m.M
	goto f
t:
	aJ = P
	fs = T
cA:
	ig = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ig == 0 {
		goto cB
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	m.Env.Free(m, ih)
	a = m.M
cB:
	ft = fs + -1
	if ft != 0 {
		aJ = aJ + 16
		fs = ft
		goto cA
	}
	goto s
az:
	if 2 < uint32(bR) {
		goto u
	}
	goto t
aC:
	bU = bT
	goto aD
aE:
	bV = bU
	goto aF
aG:
	bW = bV
	goto aH
aI:
	aH = bW
	goto aJ
aM:
	b0 = bY
	goto aN
}
func Fn3309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fX, b, bl, an, c1, bm, fY, bn, c2, ao, c3, bo, c4, p, A, bp int32
	var bq, c5, B, br, c6, f, c7, c8, c9, da, fZ, f0, ap, f1, C, bs int32
	var db, f2, dc, bt, f3, f4, f5, f6, f7, bu, P, dd, f8, aq, f9, D int32
	var bv, de, bw, df, ga, dg, bx, by, gb, gc, gd, ge, gf, ar, bz, dh int32
	var bA, bB, di, bC, dj, dk, as, bD, bE, bF, bG, gg, U, dl, gh, dm int32
	var at, bH, bI, dn, bJ, do, bK, dp, dq, gi, dr, bL, V, bM, bN, W int32
	var bO, gj, g, ds, bP, gk, Q, gl, q, au, gm, gn, av, X, gp, dt int32
	var bQ, gq, du, gr, aw, gs, gt, gu, gv, gw, gx, gy, ax, dv, bR, gz int32
	var ay, gA, E, bS, dw, gB, dx, bT, dy, gC, gD, gE, gF, gG, bU, dz int32
	var R, dA, dB, gH, az, Y, bV, bW, dC, Z, bX, aa, bY, gI, gJ, dD int32
	var gK, gL, gM, aA, gN, F, dE, gO, dF, dG, bZ, gP, gQ, gR, gS, gT int32
	var b0, dH, G, dI, dJ, b1, aB, ab, i, b2, dK, aC, dL, dM, dN, dO int32
	var dP, dQ, dR, aD, dS, dT, aE, dU, b3, dV, dW, dX, b4, ac, b5, dY int32
	var aF, dZ, d0, S, j, d1, b6, d2, d3, d4, d5, d6, d7, d8, d9, aG int32
	var ea, b7, eb, b8, ec, aH, ed, ee, ef, eg, eh, gU, aI, gV, ei, gW int32
	var r, gX, gY, b9, h, gZ, aJ, ej, aK, ek, el, k, l, em, g0, ca int32
	var g1, g2, g3, en, g4, g5, g6, g7, cb, cc, aL, aM, eo, g8, g9, ep int32
	var eq, cd, u, ha, aN, hb, v, er, aO, hc, aP, aQ, es, hd, he, et int32
	var hf, hg, eu, ev, ew, hh, aR, hi, H, ce, ex, cf, ey, hj, ez, cg int32
	var ch, hk, hl, hm, hn, ho, ci, hp, hq, hr, eA, aS, aT, eB, hs, ht int32
	var eC, hu, hv, eD, eE, eF, hw, aU, hx, I, cj, eG, ck, eH, hy, eI int32
	var cl, cm, hz, hA, hB, hC, hD, cn, hE, hF, eJ, eK, hG, hH, hI, s int32
	var hJ, hK, w, eL, aV, hL, aW, aX, eM, hM, hN, eN, hO, eO, hP, eP int32
	var eQ, eR, hQ, aY, hR, J, co, eS, cp, eT, hS, eU, cq, cr, hT, hU int32
	var hV, hW, hX, cs, hY, hZ, h0, eV, K, eW, h1, eX, ct, aZ, a0, eY int32
	var eZ, e0, e1, e2, e3, cu, x, h2, a1, h3, a2, a3, e4, h4, h5, e5 int32
	var h6, e6, h7, e7, e8, e9, h8, a4, h9, L, cv, fa, cw, fb, ia, fc int32
	var cx, cy, ib, ic, id, ie, ig, cz, ih, ii, fd, fe, cA, ij, n, ff int32
	var fg, ik, cB, il, o, fh, fi, im, ad, cC, ae, fj, in, fk, io, ip int32
	var fl, y, iq, fm, ir, fn, a5, fo, d, cD, af, is, ag, it, cE, cF int32
	var iu, cG, t, cH, iv, fp, fq, cI, iw, a6, ix, a7, iy, c, iz, iA int32
	var iB, iC, iD, iE, iF, a8, fr, cJ, iG, ah, cK, cL, a9, T, fs, ai int32
	var aj, cM, ft, cN, ak, ba, fu, iH, fv, iI, fw, bb, fx, iJ, fy, cO int32
	var bc, fz, cP, iK, bd, iL, N, cQ, fA, iM, fB, cR, iN, iO, iP, iQ int32
	var iR, cS, be, iS, fC, al, fD, iT, fE, fF, fG, fH, fI, bf, bg, bh int32
	var iU, iV, fJ, z, iW, iX, cT, am, cU, bi, iY, O, cV, fK, iZ, fL int32
	var cW, i0, i1, i2, i3, i4, fM, bj, i5, i6, i7, fN, i8, i9, ja, fO int32
	var fP, cX, jb, jc, e, fQ, jd, cY, je int32
	var jf, jg, jh, ji, cZ, fR, jj, jk, jl, jm, jn, jo, jp, jq, jr, js int64
	var jt, fS, fT, ju, bk, fU, fV, jv, jw, jx, jy, jz, jA, fW, jB, jC int64
	var jD, jE, jF, jG, jH, jI, c0 int64
	fX = m.G0
	b = fX - 208
	m.G0 = b
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = bl * 28
	if bl != 0 {
		goto U
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 17179869184
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = bm
	bD = c1
	bE = bm
	bF = bm + an
	bG = fY
V:
	gg = base.I32_div_u_s(bF-as, int32(28))
	if bF == as {
		at = bD
		bH = bE
		bI = bG
		goto w
	}
	U = as
	dl = gg
W:
	Fn3227(m, U)
	a = m.M
	Fn3713(m, U)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(U+24)))
	m.Env.Free(m, gh)
	a = m.M
	dm = dl + -1
	if dm != 0 {
		U = U + 28
		dl = dm
		goto W
	}
	at = bD
	bH = bE
	bI = bG
w:
	if bI == 0 {
		goto X
	}
	m.Env.Free(m, bH)
	a = m.M
X:
	switch at {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 17179869184
	V = dr
	bM = bL
	bN = 1
	W = bL
	bO = 4
aa:
	gj = *(*int32)(unsafe.Add(a, uint32(V)))
	if gj != 1 {
		goto h
	}
	g = b + 112
	ds = *(*int32)(unsafe.Add(a, uint32(V+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(V+8)))
	gk = m.G0
	Q = gk - 16
	m.G0 = Q
	if bP != 0 {
		goto ab
	}
	gl = 2
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gl)
b:
	m.G0 = Q + 16
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if gy != 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if 128 <= uint32(ax) {
		goto ac
	}
	bR = 1
x:
	if bP != bR {
		goto h
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if W != gz {
		bU = bO
		goto y
	}
	ay = b + 152
	gA = m.G0
	E = gA - 16
	m.G0 = E
	bS = 4
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	gB = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dx = dw << 1
	if uint32(bS) < uint32(dx) {
		goto ad
	}
	bT = bS
ae:
	dy = 4
	Fn3691(m, E+bS, dw, gB, bT, dy, dy)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if gC != 1 {
		goto af
	}
	gD = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn257(m, gD, gE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bn = m.Env.Malloc(m, an)
	a = m.M
	if bn == 0 {
		goto ag
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c3 = ao + an
	bo = b + 156
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = c2
	A = ao
	bp = bn
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if bq == -1 {
		goto ai
	}
	jf = *(*int64)(unsafe.Add(a, uint32(A+20)))
	*(*int64)(unsafe.Add(a, uint32(bo)+16)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(A+12)))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(A+4)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = jh
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c5
	ji = *(*int64)(unsafe.Add(a, uint32(b)+168))
	B = *(*int32)(unsafe.Add(a, uint32(b)+164))
	br = *(*int32)(unsafe.Add(a, uint32(b)+160))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	f = m.Env.Malloc(m, int32(52))
	a = m.M
	if f == c5 {
		goto aj
	}
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = cZ
	c7 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c7
	fR = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fR
	*(*int64)(unsafe.Add(a, uint32(f))) = fR
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = cZ
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = cZ
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = c8
	*(*uint8)(unsafe.Add(a, uint32(f)+50)) = uint8(c8)
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(c7)
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f
	da = b + 152
	Fn3227(m, da)
	a = m.M
	Fn3713(m, da)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	m.Env.Free(m, fZ)
	a = m.M
	if bq == 7 {
		goto ak
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p != f0 {
		bu = bp
		goto z
	}
	ap = b + 32
	f1 = m.G0
	C = f1 - 16
	m.G0 = C
	bs = 4
	db = *(*int32)(unsafe.Add(a, uint32(ap)))
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dc = db << 1
	if uint32(bs) < uint32(dc) {
		goto al
	}
	bt = bs
am:
	Fn3691(m, C+bs, db, f2, bt, 4, 28)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if f3 != 1 {
		goto an
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, f4, f5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn194(m, 4, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dk = A + 28
	if dk != c3 {
		p = bC
		A = dk
		bp = dj
		goto ah
	}
	at = bC
	bH = ao
	bI = c4
	goto w
ak:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(B) <= uint32(f8-p) {
		goto ao
	}
	aq = b + 32
	f9 = m.G0
	D = f9 - 16
	m.G0 = D
	bv = B + p
	if uint32(B) <= uint32(bv) {
		goto ap
	}
	de = 0
	Fn257(m, de, de)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	as = A + 28
	bD = p
	bE = ao
	bF = c3
	bG = c4
	goto V
z:
	P = bu + p*28
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = c9
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = ji
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(P))) = bq
	dd = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dd
	bC = dd
	dj = bu
	goto A
aq:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bu = f7
	goto z
al:
	bt = dc
	goto am
an:
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = f6
	m.G0 = C + 16
	goto aq
i:
	di = bA + B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = di
	if c6 == 0 {
		goto ar
	}
	m.Env.Free(m, br)
	a = m.M
ar:
	m.Env.Free(m, c9)
	a = m.M
	bC = di
	dj = bB
	goto A
B:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dh = B * 28
	if dh == 0 {
		bA = ar
		bB = bz
		goto i
	}
	base.MemoryCopy(m, bz+ar*28, br, dh)
	bA = ar
	bB = bz
	goto i
ao:
	if B == 0 {
		bA = p
		bB = bp
		goto i
	}
	ar = p
	goto B
as:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ar = gf
	goto B
ap:
	bw = 4
	df = *(*int32)(unsafe.Add(a, uint32(aq)))
	ga = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dg = df << 1
	if uint32(bv) < uint32(dg) {
		goto at
	}
	bx = bv
au:
	if uint32(bx) < uint32(bw) {
		goto av
	}
	by = bx
aw:
	Fn3691(m, D+bw, df, ga, by, 4, 28)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if gb != 1 {
		goto ax
	}
	gc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn257(m, gc, gd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bx = dg
	goto au
av:
	by = bw
	goto aw
ax:
	ge = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = by
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ge
	m.G0 = D + 16
	goto as
e:
	m.G0 = b + 208
	return
j:
	je = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if je == 0 {
		goto e
	}
	m.Env.Free(m, cY)
	a = m.M
	goto e
C:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cY = jd
	goto j
D:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = m.Env.Malloc(m, int32(52))
	a = m.M
	if e != 0 {
		goto ay
	}
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fO = m.G1
	Fn217(m, fO+201954, 35, fO+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	io = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if io == 0 {
		goto az
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m.Env.Free(m, ip)
	a = m.M
az:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(fl) < 2 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	iq = *(*int32)(unsafe.Add(a, uint32(y)))
	if iq != 6 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if fm == 0 {
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fn = fl * 28
	a5 = y + fn
	fo = 0
	d = fm
	cD = 1
	af = y
aA:
	if fo&1 == 0 {
		goto aB
	}
	if af != a5 {
		ag = af
		goto E
	}
aC:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 17179869184
	fr = 4
	cJ = b + 116
	iG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ah = a8
	cK = fn + -28
	cL = y + 52
	a9 = a8
	T = y
	fs = fr
	ai = a8
	aj = fr
aD:
	cM = T + 28
	ft = *(*int32)(unsafe.Add(a, uint32(T)))
	if ft == -1 {
		goto aE
	}
	jv = *(*int64)(unsafe.Add(a, uint32(T)+20))
	*(*int64)(unsafe.Add(a, uint32(cJ)+16)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(T)+12))
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(T)+4))
	*(*int64)(unsafe.Add(a, uint32(cJ))) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fu = b + 112
	Fn3227(m, fu)
	a = m.M
	Fn3713(m, fu)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	m.Env.Free(m, iH)
	a = m.M
	if ft == 6 {
		goto aF
	}
	fv = m.G1
	Fn217(m, fv+211140, 81, fv+571812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ad == 0 {
		cY = cC
		goto j
	}
	ae = cC
	fj = ad
aG:
	Fn3227(m, ae)
	a = m.M
	Fn3713(m, ae)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(ae+24)))
	m.Env.Free(m, in)
	a = m.M
	fk = fj + -1
	if fk != 0 {
		ae = ae + 28
		fj = fk
		goto aG
	}
	cY = cC
	goto j
l:
	gW = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(gW)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 17179869184
	Fn3211(m, b+112)
	a = m.M
	r = az
aH:
	gX = *(*int32)(unsafe.Add(a, uint32(r)))
	if gX != 2 {
		goto m
	}
	gY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if gY != 1 {
		goto aI
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	h = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if h == 0 {
		goto aJ
	}
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(b9+h<<1+-1))))
	if gZ < 0 {
		goto m
	}
aJ:
	if 536870911 < uint32(h) {
		goto f
	}
	aJ = h << 3
	if 2147483645 <= uint32(aJ) {
		goto f
	}
	if aJ != 0 {
		goto aK
	}
	aK = 4
	ek = 0
aL:
	if h == 0 {
		goto F
	}
	el = h & 3
	if uint32(h) < 4 {
		cc = 0
		goto aM
	}
	k = aK
	l = b9
	em = 0
aN:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ca = 4
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	*(*int32)(unsafe.Add(a, uint32(k+ca))) = g1
	*(*int32)(unsafe.Add(a, uint32(k))) = g0
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = g3
	en = 8
	*(*int32)(unsafe.Add(a, uint32(k+en))) = g2
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l+ca))))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*int32)(unsafe.Add(a, uint32(k+20))) = g5
	*(*int32)(unsafe.Add(a, uint32(k+16))) = g4
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*int32)(unsafe.Add(a, uint32(k+28))) = g7
	*(*int32)(unsafe.Add(a, uint32(k+24))) = g6
	cb = em + ca
	if h&536870908 != cb {
		k = k + 32
		l = l + en
		em = cb
		goto aN
	}
	if el == 0 {
		goto F
	}
	cc = cb
aM:
	aL = b9 + cc<<1
	aM = aK + cc<<3
	eo = el
aO:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+1))))
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = g9
	*(*int32)(unsafe.Add(a, uint32(aM))) = g8
	ep = eo + -1
	if ep != 0 {
		aL = aL + 2
		aM = aM + 8
		eo = ep
		goto aO
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(base.B2i32(h == 0))
	Fn3211(m, b+80)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eq == -1 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto n
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aN != u {
		goto o
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aS = hb
	aT = cd
	eB = u
aP:
	hs = *(*int32)(unsafe.Add(a, uint32(aS)))
	ht = *(*int32)(unsafe.Add(a, uint32(aT)))
	if hs != ht {
		goto o
	}
	eC = 4
	hu = *(*int32)(unsafe.Add(a, uint32(aS+eC)))
	hv = *(*int32)(unsafe.Add(a, uint32(aT+eC)))
	if hu != hv {
		goto o
	}
	eD = 8
	eE = eB + -1
	if eE == 0 {
		goto n
	}
	aS = aS + eD
	aT = aT + eD
	eB = eE
	goto aP
G:
	if ei == 0 {
		goto l
	}
	m.Env.Free(m, bY)
	a = m.M
	goto l
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jn = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jp
	gV = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gV
	goto C
Y:
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(dn)
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 4294967296
	Fn3212(m, b+152)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bK == bJ {
		fP = dn
		cX = bJ
		goto D
	}
	dp = 1
	dq = -1
	gi = int32(*(*int8)(unsafe.Add(a, uint32(do+bK<<(uint(dp)%32)+dq))))
	fP = base.B2i32(dq < gi)
	cX = dp
	goto D
aQ:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dY = R << 3
	aF = m.Env.Malloc(m, dY)
	a = m.M
	if aF == 0 {
		goto aR
	}
	dZ = 3
	d0 = R & dZ
	if uint32(W) < uint32(dZ) {
		ea = b5
		b7 = 0
		goto aS
	}
	S = b5
	j = aF
	d1 = 0
aT:
	b6 = 4
	d2 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(j+b6))) = d2
	*(*int32)(unsafe.Add(a, uint32(j))) = d2
	d3 = 12
	d4 = *(*int32)(unsafe.Add(a, uint32(S+b6)))
	*(*int32)(unsafe.Add(a, uint32(j+d3))) = d4
	d5 = 8
	*(*int32)(unsafe.Add(a, uint32(j+d5))) = d4
	d6 = *(*int32)(unsafe.Add(a, uint32(S+d5)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = d6
	d7 = 16
	*(*int32)(unsafe.Add(a, uint32(j+d7))) = d6
	d8 = *(*int32)(unsafe.Add(a, uint32(S+d3)))
	*(*int32)(unsafe.Add(a, uint32(j+28))) = d8
	*(*int32)(unsafe.Add(a, uint32(j+24))) = d8
	d9 = S + d7
	aG = d1 + b6
	if R&536870908 != aG {
		S = d9
		j = j + 32
		d1 = aG
		goto aT
	}
	if d0 == 0 {
		eg = aG
		goto aU
	}
	ea = d9
	b7 = aG
aS:
	eb = 3
	b8 = ea
	ec = bN & eb
	aH = aF + b7<<(uint(eb)%32)
aV:
	ed = 4
	ee = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(aH+ed))) = ee
	*(*int32)(unsafe.Add(a, uint32(aH))) = ee
	ef = ec + -1
	if ef != 0 {
		b8 = b8 + ed
		ec = ef
		aH = aH + 8
		goto aV
	}
	eg = b7 + d0
aU:
	if dB == 0 {
		goto aW
	}
	m.Env.Free(m, b5)
	a = m.M
aW:
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(eh)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	Fn3211(m, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eh
	jl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = jm
	Fn3712(m, l0, b+152)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ad = gU
	goto g
p:
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 4294967296
	if Y == bV {
		goto aX
	}
	bW = az + Y*28
	dC = 1
	Z = az
	bX = dC
	aa = bV
	bY = dC
aY:
	gI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gI == 1 {
		goto aZ
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ei = gJ
	goto G
h:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gH == 0 {
		goto p
	}
	m.Env.Free(m, bO)
	a = m.M
	goto p
a0:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dB == -1 {
		goto p
	}
	if uint32(W) < 268435455 {
		goto aQ
	}
	goto f
ab:
	q = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	if -1 < q {
		goto a1
	}
	if uint32(q) < 4294967232 {
		goto H
	}
	if 4294967264 <= uint32(q) {
		goto a2
	}
	au = 2
I:
	if uint32(bP) < uint32(au) {
		goto a3
	}
	Fn459(m, Q+4, ds, au)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if gm != 0 {
		goto a4
	}
	gn = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if gn == 0 {
		goto a5
	}
	av = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	X = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if X <= -1 {
		goto a6
	}
	aw = X & 255
q:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	gs = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gs)
	goto b
H:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(q)
	gx = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gx)
	goto b
a3:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(q)
	gw = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gw)
	goto b
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q & 255
	gv = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gv)
	goto b
a2:
	if !(4294967280 <= uint32(q)) {
		au = 3
		goto I
	}
	if 4294967288 <= uint32(q) {
		goto H
	}
	au = 4
	goto I
a4:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(q)
	gu = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gu)
	goto b
a5:
	gt = m.G1
	Fn247(m, gt+571844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	dt = gp & 63
	bQ = X & 31
	if !(4294967263 < uint32(X)) {
		aw = bQ<<6 | dt
		goto q
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	du = dt<<6 | gq&63
	if !(4294967280 <= uint32(X)) {
		aw = du | bQ<<12
		goto q
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	aw = du<<6 | gr&63 | bQ<<18&1835008
	goto q
ac:
	if !(2048 <= uint32(ax)) {
		bR = 2
		goto x
	}
	if uint32(ax) < 65536 {
		goto a7
	}
	dv = 4
a8:
	bR = dv
	goto x
a7:
	dv = 3
	goto a8
y:
	*(*int32)(unsafe.Add(a, uint32(bU+bM))) = ax
	dz = 1
	R = W + dz
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = R
	dA = V + 28
	if dA != dr+at*28 {
		V = dA
		bM = bM + 4
		bN = bN + dz
		W = R
		bO = bU
		goto aa
	}
	goto a0
a9:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bU = gG
	goto y
ad:
	bT = dx
	goto ae
af:
	gF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bT
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = gF
	m.G0 = E + 16
	goto a9
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(base.B2i32(ac == 0))
	Fn3212(m, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	jj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = jk
	Fn3712(m, l0, b+152)
	a = m.M
	ad = Y
	goto g
ba:
	Fn194(m, 1, b1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	b4 = 1
	ac = 0
	goto r
bb:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dJ == -1 {
		goto l
	}
	b1 = G << 1
	if b1 <= -1 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ab = Fn252(m, b1, 1)
	a = m.M
	if ab == 0 {
		goto ba
	}
	if uint32(aa) < 3 {
		dS = aB
		dT = 0
		goto bc
	}
	i = ab
	b2 = 0
bd:
	dK = 1
	aC = aB + b2
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint8)(unsafe.Add(a, uint32(i+dK))) = uint8(dL)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(dL)
	dM = 3
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aC+dK))))
	*(*uint8)(unsafe.Add(a, uint32(i+dM))) = uint8(dN)
	dO = 2
	*(*uint8)(unsafe.Add(a, uint32(i+dO))) = uint8(dN)
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aC+dO))))
	*(*uint8)(unsafe.Add(a, uint32(i+5))) = uint8(dP)
	dQ = 4
	*(*uint8)(unsafe.Add(a, uint32(i+dQ))) = uint8(dP)
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aC+dM))))
	*(*uint8)(unsafe.Add(a, uint32(i+7))) = uint8(dR)
	*(*uint8)(unsafe.Add(a, uint32(i+6))) = uint8(dR)
	aD = b2 + dQ
	if G&-4 != aD {
		i = i + 8
		b2 = aD
		goto bd
	}
	if G&3 == 0 {
		goto be
	}
	dS = aB + aD
	dT = aD
bc:
	aE = ab + dT<<1
	dU = bX & 3
	b3 = dS
bf:
	dV = 1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	*(*uint8)(unsafe.Add(a, uint32(aE+dV))) = uint8(dW)
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(dW)
	dX = dU + -1
	if dX != 0 {
		aE = aE + 2
		dU = dX
		b3 = b3 + dV
		goto bf
	}
be:
	if dJ == 0 {
		b4 = ab
		ac = G
		goto r
	}
	m.Env.Free(m, aB)
	a = m.M
	b4 = ab
	ac = G
	goto r
aZ:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gK = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if gK != 1 {
		ei = dD
		goto G
	}
	gL = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if aa != dD {
		b0 = bY
		goto J
	}
	aA = b + 152
	gN = m.G0
	F = gN - 16
	m.G0 = F
	dE = *(*int32)(unsafe.Add(a, uint32(aA)))
	gO = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dF = dE << 1
	dG = 8
	if uint32(dG) < uint32(dF) {
		goto bg
	}
	bZ = dG
bh:
	Fn2748(m, F+4, dE, gO, bZ)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if gP != 1 {
		goto bi
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn257(m, gQ, gR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*uint8)(unsafe.Add(a, uint32(b0+aa))) = uint8(gM)
	dH = 1
	G = aa + dH
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	dI = Z + 28
	if dI != bW {
		Z = dI
		bX = bX + dH
		aa = G
		bY = b0
		goto aY
	}
	goto bb
bj:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b0 = gT
	goto J
bg:
	bZ = dF
	goto bh
bi:
	gS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = gS
	m.G0 = F + 16
	goto bj
aR:
	Fn194(m, 4, dY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hG == 0 {
		goto bk
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m.Env.Free(m, hH)
	a = m.M
bk:
	hI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(hI)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	Fn3212(m, b+112)
	a = m.M
	s = az
bl:
	hJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if hJ != 2 {
		goto k
	}
	hK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if hK != 1 {
		goto bm
	}
	w = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if w == 0 {
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aV != w {
		goto s
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aW = hL
	aX = eL
	eM = w
bn:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if hM != hN {
		goto s
	}
	eN = 1
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(aW+eN))))
	eO = 255
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aX+eN))))
	if hO&eO != hP&eO {
		goto s
	}
	eP = 2
	eQ = eM + -1
	if eQ == 0 {
		goto c
	}
	aW = aW + eP
	aX = aX + eP
	eM = eQ
	goto bn
bo:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	Fn3712(m, l0, b+152)
	a = m.M
	ad = Y
	goto g
d:
	eK = r + 28
	if eK != bW {
		r = eK
		goto aH
	}
	goto bo
bp:
	Fn194(m, 4, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if eq == 0 {
		goto d
	}
	m.Env.Free(m, cd)
	a = m.M
	goto d
o:
	eF = u << 3
	hw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(u) <= uint32(hw-aN) {
		cn = aN
		goto K
	}
	aU = b + 112
	hx = m.G0
	I = hx - 16
	m.G0 = I
	cj = u + aN
	if uint32(u) <= uint32(cj) {
		goto bq
	}
	eG = 0
	Fn257(m, eG, eG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	v = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if v == 0 {
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aO != v {
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aP = hc
	aQ = er
	es = v
br:
	hd = *(*int32)(unsafe.Add(a, uint32(aP)))
	he = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if hd != he {
		goto t
	}
	et = 4
	hf = *(*int32)(unsafe.Add(a, uint32(aP+et)))
	hg = *(*int32)(unsafe.Add(a, uint32(aQ+et)))
	if hf != hg {
		goto t
	}
	eu = 8
	ev = es + -1
	if ev == 0 {
		goto d
	}
	aP = aP + eu
	aQ = aQ + eu
	es = ev
	goto br
aK:
	ej = m.Env.Malloc(m, aJ)
	a = m.M
	if ej == 0 {
		goto bp
	}
	aK = ej
	ek = h
	goto aL
t:
	ew = v << 3
	hh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(v) <= uint32(hh-aO) {
		ci = aO
		goto L
	}
	aR = b + 112
	hi = m.G0
	H = hi - 16
	m.G0 = H
	ce = v + aO
	if uint32(v) <= uint32(ce) {
		goto bs
	}
	ex = 0
	Fn257(m, ex, ex)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if ew == 0 {
		goto bt
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	base.MemoryCopy(m, hp+ci<<3, er, ew)
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ci + v
	Fn3211(m, b+112)
	a = m.M
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if hr != 0 {
		goto bu
	}
	eA = 0
bv:
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(eA)
	goto d
bw:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ci = ho
	goto L
bs:
	cf = 4
	ey = *(*int32)(unsafe.Add(a, uint32(aR)))
	hj = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ez = ey << 1
	if uint32(ce) < uint32(ez) {
		goto bx
	}
	cg = ce
by:
	if uint32(cg) < uint32(cf) {
		goto bz
	}
	ch = cg
bA:
	Fn3691(m, H+cf, ey, hj, ch, 4, 8)
	a = m.M
	hk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if hk != 1 {
		goto bB
	}
	hl = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn257(m, hl, hm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	cg = ez
	goto by
bz:
	ch = cf
	goto bA
bB:
	hn = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ch
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = hn
	m.G0 = H + 16
	goto bw
bu:
	eA = hq
	goto bv
K:
	if eF == 0 {
		goto bC
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	base.MemoryCopy(m, hE+cn<<3, cd, eF)
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn + u
	Fn3211(m, b+112)
	a = m.M
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if hF != 0 {
		goto bD
	}
	eJ = 0
bE:
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(eJ)
	goto n
bF:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cn = hD
	goto K
bq:
	ck = 4
	eH = *(*int32)(unsafe.Add(a, uint32(aU)))
	hy = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eI = eH << 1
	if uint32(cj) < uint32(eI) {
		goto bG
	}
	cl = cj
bH:
	if uint32(cl) < uint32(ck) {
		goto bI
	}
	cm = cl
bJ:
	Fn3691(m, I+ck, eH, hy, cm, 4, 8)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if hz != 1 {
		goto bK
	}
	hA = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn257(m, hA, hB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	cl = eI
	goto bH
bI:
	cm = ck
	goto bJ
bK:
	hC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cm
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = hC
	m.G0 = I + 16
	goto bF
bD:
	eJ = ha
	goto bE
bL:
	cB = m.G1
	il = m.G0
	o = il - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(o))) = cB + 475794
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cB + 534364
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 207
	fh = m.G2
	fT = 32
	fi = 8
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(fh+28)<<(uint(fT)%64) | base.I64_extend_i32_u(o+fi)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(fh+fi)<<(uint(fT)%64) | base.I64_extend_i32_u(o)
	im = m.G1
	Fn217(m, im+3518, o+16, cB+534380)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	cA = m.G1
	ij = m.G0
	n = ij - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(n))) = cA + 475794
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cA + 534364
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 207
	ff = m.G2
	fS = 32
	fg = 8
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(ff+28)<<(uint(fS)%64) | base.I64_extend_i32_u(n+fg)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(ff+fg)<<(uint(fS)%64) | base.I64_extend_i32_u(n)
	ik = m.G1
	Fn217(m, ik+3518, n+16, cA+534396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn194(m, 1, eX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	js = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	Fn3712(m, l0, b+152)
	a = m.M
	ad = Y
	goto g
c:
	fe = s + 28
	if fe != bW {
		s = fe
		goto bl
	}
	goto bO
bm:
	K = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if K != 0 {
		goto bP
	}
	e2 = 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(base.B2i32(K == 0))
	Fn3212(m, b+96)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if e3 == -1 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto u
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a1 != x {
		goto v
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a2 = h3
	a3 = cu
	e4 = x
bR:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if h4 != h5 {
		goto v
	}
	e5 = 1
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+e5))))
	e6 = 255
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+e5))))
	if h6&e6 != h7&e6 {
		goto v
	}
	e7 = 2
	e8 = e4 + -1
	if e8 == 0 {
		goto u
	}
	a2 = a2 + e7
	a3 = a3 + e7
	e4 = e8
	goto bR
s:
	eR = w << 1
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(w) <= uint32(hQ-aV) {
		cs = aV
		goto M
	}
	aY = b + 112
	hR = m.G0
	J = hR - 16
	m.G0 = J
	co = w + aV
	if uint32(w) <= uint32(co) {
		goto bS
	}
	eS = 0
	Fn257(m, eS, eS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if eR == 0 {
		goto bT
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	base.MemoryCopy(m, hY+cs<<1, eL, eR)
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs + w
	Fn3212(m, b+112)
	a = m.M
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+20)))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if h0 != 0 {
		goto bU
	}
	eV = 0
bV:
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(eV)
	goto c
bW:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cs = hX
	goto M
bS:
	cp = 4
	eT = *(*int32)(unsafe.Add(a, uint32(aY)))
	hS = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	eU = eT << 1
	if uint32(co) < uint32(eU) {
		goto bX
	}
	cq = co
bY:
	if uint32(cq) < uint32(cp) {
		goto bZ
	}
	cr = cq
b0:
	Fn3691(m, J+cp, eT, hS, cr, 1, 2)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if hT != 1 {
		goto b1
	}
	hU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn257(m, hU, hV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	cq = eU
	goto bY
bZ:
	cr = cp
	goto b0
b1:
	hW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cr
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = hW
	m.G0 = J + 16
	goto bW
bU:
	eV = hZ
	goto bV
bP:
	eW = *(*int32)(unsafe.Add(a, uint32(s+12)))
	h1 = *(*int32)(unsafe.Add(a, uint32(eW+K<<3+-4)))
	if 127 < uint32(h1) {
		goto k
	}
	eX = K << 1
	ct = m.Env.Malloc(m, eX)
	a = m.M
	if ct == 0 {
		goto bN
	}
	aZ = eW
	a0 = ct
	eY = K
b2:
	eZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 255 < uint32(eZ) {
		goto bM
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if 255 < uint32(e0) {
		goto bL
	}
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(eZ)
	*(*uint8)(unsafe.Add(a, uint32(a0+1))) = uint8(e0)
	e1 = eY + -1
	if e1 != 0 {
		aZ = aZ + 8
		a0 = a0 + 2
		eY = e1
		goto b2
	}
	e2 = ct
	goto bQ
u:
	if e3 == 0 {
		goto c
	}
	m.Env.Free(m, cu)
	a = m.M
	goto c
v:
	e9 = x << 1
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(x) <= uint32(h8-a1) {
		cz = a1
		goto N
	}
	a4 = b + 112
	h9 = m.G0
	L = h9 - 16
	m.G0 = L
	cv = x + a1
	if uint32(x) <= uint32(cv) {
		goto b3
	}
	fa = 0
	Fn257(m, fa, fa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if e9 == 0 {
		goto b4
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+116))
	base.MemoryCopy(m, ih+cz<<1, cu, e9)
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz + x
	Fn3212(m, b+112)
	a = m.M
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if ii != 0 {
		goto b5
	}
	fd = 0
b6:
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(fd)
	goto u
b7:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cz = ig
	goto N
b3:
	cw = 4
	fb = *(*int32)(unsafe.Add(a, uint32(a4)))
	ia = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	fc = fb << 1
	if uint32(cv) < uint32(fc) {
		goto b8
	}
	cx = cv
b9:
	if uint32(cx) < uint32(cw) {
		goto ca
	}
	cy = cx
cb:
	Fn3691(m, L+cw, fb, ia, cy, 1, 2)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ib != 1 {
		goto cc
	}
	ic = *(*int32)(unsafe.Add(a, uint32(L)+8))
	id = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn257(m, ic, id)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	cx = fc
	goto b9
ca:
	cy = cw
	goto cb
cc:
	ie = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cy
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ie
	m.G0 = L + 16
	goto b7
b5:
	fd = h2
	goto b6
O:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fN
	jH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jH
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i9 = Fn3760(m, i8, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	ja = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ja
	jI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jI
	goto e
cd:
	a6 = 0
	ix = m.G1
	a7 = ix + 571828
	iy = m.G0
	c = iy - 32
	m.G0 = c
	if uint32(d) < uint32(a6) {
		goto ce
	}
	if uint32(d) < uint32(t) {
		goto cf
	}
	iz = m.G2
	bk = base.I64_extend_i32_u(iz+32) << 32
	if uint32(a6) <= uint32(t) {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bk | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bk | base.I64_extend_i32_u(c+8)
	iA = m.G1
	Fn217(m, iA+1206, c+16, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iw
	ju = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ju
	goto O
E:
	it = *(*int32)(unsafe.Add(a, uint32(ag)))
	if it != 6 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cE == 0 {
		goto a
	}
	if uint32(d) < uint32(cE) {
		goto ch
	}
	cF = cE
ci:
	iu = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cG = iu
	t = 0
	cH = ir
cj:
	iv = Fn3759(m, cH, cG)
	a = m.M
	if iv == 0 {
		goto ck
	}
	fp = 28
	fq = t + 1
	if cF != fq {
		cG = cG + fp
		t = fq
		cH = cH + fp
		goto cj
	}
	cI = cF
cl:
	if cI != 0 {
		fo = 1
		d = cI
		cD = 0
		af = ag + 28
		goto aA
	}
	goto a
aB:
	is = base.I32_div_u_s(a5-af, int32(28))
	if uint32(is) <= uint32(cD) {
		goto aC
	}
	ag = af + cD*28
	goto E
ch:
	cF = d
	goto ci
ck:
	if uint32(d) < uint32(t) {
		goto cd
	}
	cI = t
	goto cl
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bk | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bk | base.I64_extend_i32_u(c+8)
	iF = m.G1
	Fn217(m, iF+1881, c+16, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	iD = m.G2
	fV = base.I64_extend_i32_u(iD+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fV | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fV | base.I64_extend_i32_u(c+8)
	iE = m.G1
	Fn217(m, iE+1881, c+16, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	iB = m.G2
	fU = base.I64_extend_i32_u(iB+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fU | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fU | base.I64_extend_i32_u(c+8)
	iC = m.G1
	Fn217(m, iC+1824, c+16, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if iG == 0 {
		goto cm
	}
	m.Env.Free(m, y)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = am
	Fn3309(m, b+152, b+180)
	a = m.M
	if am != cT {
		fM = cU
		goto Q
	}
	bi = b + 192
	iY = m.G0
	O = iY - 16
	m.G0 = O
	cV = 4
	fK = *(*int32)(unsafe.Add(a, uint32(bi)))
	iZ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	fL = fK << 1
	if uint32(cV) < uint32(fL) {
		goto cn
	}
	cW = cV
co:
	Fn3691(m, O+cV, fK, iZ, cW, 4, 28)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if i0 != 1 {
		goto cp
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, i1, i2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	Fn194(m, 4, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	iU = m.G1
	iV = m.G0
	fJ = 32
	z = iV - fJ
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = d
	iW = m.G2
	fW = base.I64_extend_i32_u(iW+fJ) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = fW | base.I64_extend_i32_u(z+12)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = fW | base.I64_extend_i32_u(z+8)
	iX = m.G1
	Fn217(m, iX+33020, z+16, iU+571796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if uint32(ba) < uint32(d) {
		goto cr
	}
	cO = ba - d
	bc = cO * 28
	if ba == d {
		cP = 4
		goto cs
	}
	fz = Fn252(m, bc, 4)
	a = m.M
	if fz == 0 {
		goto cq
	}
	cP = fz
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cO
	if bc == 0 {
		goto ct
	}
	base.MemoryCopy(m, cP, ak+d*28, bc)
ct:
	Fn3270(m, b+152, b+140)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a9 != iK {
		cS = fs
		goto R
	}
	bd = b + 180
	iL = m.G0
	N = iL - 16
	m.G0 = N
	cQ = 4
	fA = *(*int32)(unsafe.Add(a, uint32(bd)))
	iM = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	fB = fA << 1
	if uint32(cQ) < uint32(fB) {
		goto cu
	}
	cR = cQ
cv:
	Fn3691(m, N+cQ, fA, iM, cR, 4, 28)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if iN != 1 {
		goto cw
	}
	iO = *(*int32)(unsafe.Add(a, uint32(N)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, iO, iP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if a5 == cM {
		goto cx
	}
	iI = base.I32_div_u_s(cK, int32(28))
	fw = iI
	bb = cL
cy:
	fx = bb + -24
	Fn3227(m, fx)
	a = m.M
	Fn3713(m, fx)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.Free(m, iJ)
	a = m.M
	fy = fw + -1
	if fy != 0 {
		fw = fy
		bb = bb + 28
		goto cy
	}
cx:
	cT = ah
	am = ai
	cU = aj
	goto P
R:
	be = cS + a9*28
	jy = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(be))) = jy
	iS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = iS
	jz = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = jA
	fC = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fC
	if ai == 0 {
		goto cz
	}
	al = ak
	fD = d
cA:
	Fn3227(m, al)
	a = m.M
	Fn3713(m, al)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(al+24)))
	m.Env.Free(m, iT)
	a = m.M
	fE = fD + -1
	if fE != 0 {
		al = al + 28
		fD = fE
		goto cA
	}
	if cN != 0 {
		fF = ah
		fG = ak
		fH = ai
		fI = aj
		goto S
	}
	bf = ah
	bg = ai
	bh = aj
T:
	if cM != a5 {
		ah = bf
		cK = cK + -28
		cL = cL + 28
		a9 = fC
		T = cM
		fs = cS
		ai = bg
		aj = bh
		goto aD
	}
	cT = bf
	am = bg
	cU = bh
	goto P
cB:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cS = iR
	goto R
cu:
	cR = fB
	goto cv
cw:
	iQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cR
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = iQ
	m.G0 = N + 16
	goto cB
S:
	m.Env.Free(m, fG)
	a = m.M
	bf = fF
	bg = fH
	bh = fI
	goto T
cz:
	if ah == 0 {
		bf = cN
		bg = d
		bh = ak
		goto T
	}
	fF = cN
	fG = aj
	fH = d
	fI = ak
	goto S
Q:
	bj = fM + am*28
	jB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(bj))) = jB
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(bj)+24)) = i5
	jC = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = jD
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = am + 1
	Fn3270(m, b+4, b+192)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i6 == -1 {
		goto O
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i7
	jE = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jG
	goto e
cC:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	fM = i4
	goto Q
cn:
	cW = fL
	goto co
cp:
	i3 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cW
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = i3
	m.G0 = O + 16
	goto cC
ay:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = c0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = c0
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = c0
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = fQ
	*(*uint16)(unsafe.Add(a, uint32(e)+49)) = uint16(fQ)
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(fP)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jb
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jc
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto C
}
func Fn3845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, n, o, Y, Z, f, p, aa, h, ab, ac, q, ad, r, s int32
	var ae, d, af, t, ag, ah, ai, i, u, v, w, aj, ak, x, al, y int32
	var am, an, z, ao, ap, aq, ar, e, A, as, at, au, j, B, C, av int32
	var D, E, aw, ax, F, G, H, ay, g, I, J, az, k, K, aA, L int32
	var aB, aC, N, aD, O, aE, P, aF, aG, Q, aH, l, R, S, aI, aJ int32
	var aK, aL, T, aM, U, aN, c, aO int32
	var V, W, aP, aQ, aR, aS int64
	X = m.G0
	b = X - 80
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54]))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if o < 0 {
		goto e
	}
	Y = m.G1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[55]))))
	if Z != 0 {
		goto f
	}
	f = m.G1
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))) = uint8(p)
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))) = aa + p
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	if -1 < h {
		goto g
	}
	ab = m.G1
	Fn3846(m, b+48, b+79, ab+474571, 115)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ac != 3 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.T0[ad].(func(*base.Module, int32))(m, q)
	a = m.M
a:
	Fn3854(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[57]))) = r
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.T0[aq].(func(*base.Module, int32, int32))(m, b+8, l0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l4 != 0 {
		j = 255
		goto c
	}
	A = 1
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[56])))
	if uint32(A) < uint32(at) {
		j = A
		goto c
	}
	au = Fn3848(m)
	a = m.M
	j = au
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	B = 12
	C = *(*int32)(unsafe.Add(a, uint32(ar+B)))
	m.T0[C].(func(*base.Module, int32, int32))(m, b+48, e)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if aP^-5046843186896832932|(aQ^2648505749699871217) == 0 {
		D = e
		E = 4
		goto d
	}
	m.T0[C].(func(*base.Module, int32, int32))(m, b+48, e)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	av = m.G1
	if aS^2375203474875045480|(aR^3458144129655688005) == 0 {
		goto i
	}
	F = av + 474886
	G = B
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	H = m.G1
	ay = m.G0
	g = ay - 16
	m.G0 = g
	I = m.G1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[58]))))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[58]))) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(J)
	if J == 0 {
		goto k
	}
	k = m.G1
	Fn1825(m, g+15, k+38903, k+474670, k+595448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	y = m.G2
	W = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(y+28)<<(uint(W)%64) | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(y+429)<<(uint(W)%64) | base.I64_extend_i32_u(b+24)
	am = m.G1
	Fn3846(m, b+40, b+79, am+38870, b+48)
	a = m.M
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if an != 3 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ao = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.T0[ao].(func(*base.Module, int32))(m, z)
	a = m.M
	goto a
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.T0[ah].(func(*base.Module, int32, int32))(m, b, l0)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto l
	}
	u = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if i != 0 {
		goto n
	}
	v = 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = m.G2
	V = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(w+8)<<(uint(V)%64) | base.I64_extend_i32_u(b+28)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(w+429)<<(uint(V)%64) | base.I64_extend_i32_u(b+24)
	aj = m.G1
	Fn3846(m, b+40, b+79, aj+34555, b+48)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ak != 3 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.T0[al].(func(*base.Module, int32))(m, x)
	a = m.M
	goto a
g:
	r = h + 1
	if h <= r {
		goto h
	}
	s = m.G1
	ae = m.G0
	d = ae - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 28
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 474628
	af = m.G2
	t = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(af+t)<<32 | base.I64_extend_i32_u(d)
	ag = m.G1
	Fn217(m, ag+3861, d+t, s+595432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	u = ai
	goto m
n:
	v = i
	goto o
d:
	aw = *(*int32)(unsafe.Add(a, uint32(e+E)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	F = ax
	G = aw
	goto j
i:
	D = e + 4
	E = 8
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H + 595532
	K = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 79
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 36
	if 2 < uint32(K) {
		goto q
	}
	Fn3850(m, b+48, 0)
	a = m.M
r:
	switch j & 255 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
b:
	l = m.G1
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[58]))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57]))) = S + -1
	if S <= R {
		goto v
	}
	aI = m.G1
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[55]))) = uint8(aJ)
	if l3 != 0 {
		goto w
	}
	aK = m.G1
	Fn3846(m, b+48, b+79, aK+474898, 91)
	a = m.M
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aL != 3 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(T)+12))
	m.T0[aM].(func(*base.Module, int32))(m, T)
	a = m.M
	goto a
k:
	m.G0 = g + 16
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + -8
	Fn3850(m, b+48, b+28)
	a = m.M
	goto r
u:
	O = m.G1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[60]))))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[60]))) = uint8(P)
	if aE == P {
		goto b
	}
	aF = m.G1
	Fn3846(m, b+48, b+79, aF+474279, 157)
	a = m.M
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aG != 3 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.T0[aH].(func(*base.Module, int32))(m, Q)
	a = m.M
	goto b
t:
	Fn3851(m, b+48, b+79, 1)
	a = m.M
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aC != 3 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aD = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.T0[aD].(func(*base.Module, int32))(m, N)
	a = m.M
	goto b
s:
	Fn3851(m, b+48, b+79, 0)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aA != 3 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.T0[aB].(func(*base.Module, int32))(m, L)
	a = m.M
	goto b
v:
	U = m.G1
	aN = m.G0
	c = aN - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 77
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U + 475614
	aO = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U + 595784
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn3020(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, c, l, d, g, e, n, z, A, o, p, j, B, C, D, E int32
	var F, G, q, k, r, H, I, J, K, s, t, u, L, f, N, v int32
	var O, P, h, Q, b, R, S, T, U, V, W, X int32
	var Y, Z, aa, i, w, x int64
	y = m.G0
	c = y - 16
	m.G0 = c
	if l3&1 == 0 {
		goto d
	}
	l = int32(uint32(l3) >> 1)
	if l == 0 {
		goto b
	}
	d = l
	g = l2
e:
	e = m.Env.Write(m, int32(2), g, d)
	a = m.M
	if e != -1 {
		goto f
	}
	n = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	A = m.G45
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	if z == n+595316 {
		goto g
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61]))) = p + 595316
g:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[61])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if E != 0 {
		k = d
		r = g
		goto c
	}
	q = c
h:
	Y = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
a:
	m.G0 = c + 16
	return
i:
	P = m.G1
	h = P + 595816
	Q = m.G0
	b = Q - 32
	m.G0 = b
	if uint32(d) < uint32(e) {
		goto j
	}
	if uint32(d) < uint32(d) {
		goto k
	}
	R = m.G2
	i = base.I64_extend_i32_u(R+32) << 32
	if uint32(e) <= uint32(d) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	S = m.G1
	Fn217(m, S+1206, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	J = m.G1
	K = Fn421(m, c, J+595160, l2, l3)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if K == 0 {
		goto m
	}
	t = 255
	if s&t != t {
		goto n
	}
	u = m.G1
	L = m.G0
	f = L - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u + 474184
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u + 595120
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	goto a
c:
	if k != 0 {
		d = k
		g = r
		goto e
	}
	goto b
o:
	if uint32(d) < uint32(e) {
		goto i
	}
	k = d - e
	r = g + e
	goto c
f:
	F = 255
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	G = m.G1
	if e != 0 {
		goto o
	}
	q = G + 595616
	goto h
n:
	aa = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto a
m:
	if s&255 != 3 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.T0[O].(func(*base.Module, int32))(m, v)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	X = m.G1
	Fn217(m, X+1881, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	V = m.G2
	x = base.I64_extend_i32_u(V+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+8)
	W = m.G1
	Fn217(m, W+1881, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	T = m.G2
	w = base.I64_extend_i32_u(T+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+8)
	U = m.G1
	Fn217(m, U+1824, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3848(m *base.Module) int32 {
	a := m.M
	var z, b, l, A, B, n, C, f, D, o, E, p, q, r, F, s int32
	var t, u, g, G, h, i, j, c, d, v, e, w, x, y, k int32
	z = m.G0
	b = z - 16
	m.G0 = b
	l = 3
	A = m.G1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[62]))))
	n = B + -1
	if uint32(n&255) < uint32(l) {
		k = n
		goto b
	}
	C = m.G1
	Fn1022(m, b+4, C+474656, 14)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != -1 {
		goto e
	}
	c = l
	d = 2
a:
	v = m.G1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[62]))))
	if e != 0 {
		goto f
	}
	w = c
g:
	*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[62]))) = uint8(w)
	if e == 0 {
		k = d
		goto b
	}
	x = -1
	if uint32(e) < 4 {
		goto h
	}
	y = x
i:
	k = y
b:
	m.G0 = b + 16
	return k
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch D + -1 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	}
c:
	u = 1
	g = 0
	if f == g {
		c = u
		d = g
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = u
	i = g
	j = G
d:
	m.Env.Free(m, j)
	a = m.M
	c = h
	d = i
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if F != 1819047270 {
		goto c
	}
	s = 2
	t = 1
	if f != 0 {
		h = s
		i = t
		j = r
		goto d
	}
	c = s
	d = t
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if E != 48 {
		goto c
	}
	p = 3
	q = 2
	if f != 0 {
		h = p
		i = q
		j = o
		goto d
	}
	c = p
	d = q
	goto a
f:
	w = e
	goto g
h:
	y = e + x
	goto i
}
func Fn3849(m *base.Module) {
	a := m.M
	var h, c, e, f, i, d, j, b, k, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = m.G1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(f)
	if f == 0 {
		m.G0 = c + 16
		return
	}
	d = m.G1
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 38903
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 15
	k = m.G1
	g = k + 595032
	Fn781(m, 0, b+8, g, b+12, g, d+474670, 65, d+595448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, W, b, j, s, X, k, f, t, u, v, Y, w, Z, aa, x int32
	var y, z, l, A, B, ab, C, D, E, ac, d, ad, F, ae, G, H int32
	var af, ag, ah, ai, aj, ak, I, al, J, e, am, an, ao, ap, K, aq int32
	var L, n, ar, o, as, c, at, au, av, aw, ax int32
	var N, ay, g, p, h, O, P, az, aA, q, Q, R, S, T, U, i int64
	var V int64
	r = 0
	W = m.G0
	b = W - 592
	m.G0 = b
	if l1 != 0 {
		goto d
	}
	k = l1
	f = r
c:
	if f != 0 {
		goto e
	}
	t = 9
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G1
	if f != 0 {
		goto g
	}
	v = u + 474270
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	N = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[63])))
	if N != 0 {
		P = N
		goto i
	}
	Y = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[64])))
	g = ay
j:
	if g == -1 {
		goto k
	}
	w = m.G1
	p = g + 1
	h = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	Z = base.B2i32(h == g)
	if h == g {
		goto l
	}
	O = h
m:
	*(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[64]))) = O
	if Z == 0 {
		g = h
		goto j
	}
	aa = m.G1
	*(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[63]))) = p
	P = p
i:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	x = b + 16
	y = 0
	z = 512
	base.MemoryFill(m, x, y, z)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = z
	l = m.G2
	az = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = x
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	A = 8
	q = 32
	Q = base.I64_extend_i32_u(l+A) << (uint(q) % 64)
	R = az | Q
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	S = aA | base.I64_extend_i32_u(l+429)<<(uint(q)%64)
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	T = base.I64_extend_i32_u(l+430)<<(uint(q)%64) | base.I64_extend_i32_u(b+A)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = T
	U = Q | base.I64_extend_i32_u(b)
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 255
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = b + 528
	ab = Fn421(m, b+576, B+595096, B+38831, b+544)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+576)))
	if ab == y {
		goto n
	}
	D = 255
	if C&D != D {
		goto o
	}
	E = m.G1
	ac = m.G0
	d = ac - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E + 474184
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E + 595120
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if s == 0 {
		k = j
		f = r
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(j+20)))
	k = X + -1
	f = s
	goto c
e:
	t = k
	goto f
g:
	v = f
	goto h
p:
	L = 0
	n = 512
	ar = m.G1
	o = ar + 595212
	as = m.G0
	c = as - 32
	m.G0 = c
	if uint32(n) < uint32(e) {
		goto q
	}
	at = m.G2
	i = base.I64_extend_i32_u(at+32) << 32
	if uint32(L) <= uint32(e) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i | base.I64_extend_i32_u(c+8)
	au = m.G1
	Fn217(m, au+1206, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 592
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if 513 <= uint32(e) {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+28))
	m.T0[ao].(func(*base.Module, int32, int32, int32, int32))(m, b+544, am, b+16, e)
	a = m.M
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+544)))
	if ap != 3 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+548))
	aq = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.T0[aq].(func(*base.Module, int32))(m, K)
	a = m.M
	goto a
k:
	J = m.G1
	Fn217(m, J+475559, 111, J+595728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	O = p
	goto m
o:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+576)))
	if G == 255 {
		goto b
	}
	if G != 3 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+580))
	af = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.T0[af].(func(*base.Module, int32))(m, H)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+36)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = U
	aj = m.G1
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32))(m, b+576, ai, aj+38831, b+544)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+576)))
	if ak != 3 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+580))
	al = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.T0[al].(func(*base.Module, int32))(m, I)
	a = m.M
	goto a
n:
	if C&255 != 3 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+580))
	ae = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.T0[ae].(func(*base.Module, int32))(m, F)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i | base.I64_extend_i32_u(c+8)
	ax = m.G1
	Fn217(m, ax+1881, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	av = m.G2
	V = base.I64_extend_i32_u(av+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V | base.I64_extend_i32_u(c+8)
	aw = m.G1
	Fn217(m, aw+1881, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, l, d, n, e, f, g, o, c, p, h, q int32
	var r, s int64
	i = l2
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(i)
	k = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(k+431)<<32 | base.I64_extend_i32_u(b+7)
	l = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	d = m.G1
	n = Fn421(m, b+16, d+595160, d+3861, b+8)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if n == 0 {
		goto b
	}
	f = 255
	if e&f != f {
		goto c
	}
	g = m.G1
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 474184
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g + 595120
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto a
b:
	if e&255 != 3 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.T0[q].(func(*base.Module, int32))(m, h)
	a = m.M
	goto a
}
func Fn3857(m *base.Module) {
	b := m.M
	var c, d, a, e int32
	c = m.G1
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 111
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 475559
	e = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 595728
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn2771(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3884(m *base.Module, l0 int32, l1 int32) {
	Fn3886(m, l0, l1)
	Fn3853(m)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3885(m *base.Module, l0 int32, l1 int32) {
	Fn3886(m, l0, l1)
	Fn3854(m)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, e, b, f, q, r, s, t, u, g, v, w, c, h, i, x int32
	var d, y, z, A, j, B, C, k, D, E, l, F, G, H, n, I int32
	var J, K int32
	var o int64
	p = m.G0
	e = 32
	b = p - e
	m.G0 = b
	f = m.G1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[65]))))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[65]))) = uint8(r)
	s = m.G2
	o = base.I64_extend_i32_u(s+e) << 32
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+12)
	t = m.G1
	Fn3846(m, b+4, b+31, t+34280, b+16)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if u != 3 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.T0[v].(func(*base.Module, int32))(m, g)
	a = m.M
d:
	w = m.G0
	c = w - 16
	m.G0 = c
	h = m.G1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == 0 {
		goto e
	}
	d = m.G1
	Fn1825(m, c+15, d+38903, d+474670, d+595448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	return
a:
	J = m.G1
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[58]))) = uint8(K)
	goto b
f:
	G = m.G1
	Fn3846(m, b+16, b+31, G+474279, 157)
	a = m.M
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if H != 3 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.T0[I].(func(*base.Module, int32))(m, n)
	a = m.M
	goto a
g:
	Fn3851(m, b+16, b+31, 1)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if E != 3 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.T0[F].(func(*base.Module, int32))(m, l)
	a = m.M
	goto a
h:
	Fn3851(m, b+16, b+31, 0)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C != 3 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.T0[D].(func(*base.Module, int32))(m, k)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+12)
	z = m.G1
	Fn3846(m, b+4, b+31, z+34184, b+16)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A != 3 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.T0[B].(func(*base.Module, int32))(m, j)
	a = m.M
	goto b
i:
	y = Fn3848(m)
	a = m.M
	switch y & 255 {
	case 0:
		goto h
	case 1:
		goto g
	case 2:
		goto f
	default:
		goto a
	}
e:
	m.G0 = c + 16
	goto i
}
func Fn3887(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, h, i, j, e, k, l, n, o, f, p, q int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = -1
		n = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
		Fn3845(m, b, n+595256, o, p, q)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(d) >> 1)
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		i = m.G1
		j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
		l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
		Fn3845(m, b, i+595228, j, k, l)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3888(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, h, i, j, e, k, l, n, o, f, p, q int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = -1
		n = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
		Fn3845(m, b, n+595256, o, p, q)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(d) >> 1)
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		i = m.G1
		j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
		l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
		Fn3845(m, b, i+595228, j, k, l)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3901(m *base.Module, l0 int32, l1 int32) {
	Fn3885(m, l0, l1)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dw, gc, b, p, aC, gd, dx, bV, ge, dy, gf, f, h, gg, N, gh int32
	var dz, gi, gj, q, dA, dB, aD, gk, bW, ap, gl, bh, gm, c, aq, aE int32
	var aF, dC, gn, gp, gq, bX, dD, dE, gr, O, bY, dF, dG, gs, dH, dI int32
	var bZ, b0, gt, gu, gv, gw, gx, b1, gy, dJ, dK, gz, gA, bi, b2, r int32
	var bj, bk, aG, aH, gB, dL, b3, gC, dM, gD, aI, z, bl, dN, dO, b4 int32
	var b5, b6, b7, dP, gE, b8, dQ, dR, gF, P, b9, dS, dT, gG, dU, dV int32
	var ca, cb, gH, gI, gJ, gK, gL, cc, dW, gM, cd, dX, gN, gO, dY, gP int32
	var s, aJ, gQ, dZ, ce, gR, d0, gS, A, Q, d1, aK, bm, t, aL, gT int32
	var d2, cf, gU, d3, gV, B, R, aM, C, u, aN, gW, d4, cg, gX, d5 int32
	var gY, aO, S, aP, ar, d6, d7, D, gZ, bn, ch, g0, g1, g2, ci, i int32
	var g3, bo, d8, g4, T, cj, d9, ea, g5, eb, ec, ck, cl, g6, g7, g8 int32
	var g9, ha, ed, hb, hc, hd, he, hf, ee, U, hg, bp, cm, hh, hi, hj int32
	var cn, ef, eg, hk, V, co, eh, ei, hl, ej, ek, cp, cq, hm, hn, ho int32
	var hp, hq, cr, hr, cs, el, hs, ht, em, hu, hv, hw, hx, hy, en, hz int32
	var hA, eo, hB, j, ct, hC, bq, ep, hD, W, cu, eq, er, hE, es, et int32
	var cv, cw, hF, hG, hH, hI, hJ, eu, br, hK, cx, cy, ev, ew, hL, hM int32
	var hN, hO, hP, bs, hQ, cz, cA, ex, hR, hS, hT, hU, ey, X, hV, bt int32
	var cB, hW, hX, k, cC, cD, hY, bu, ez, hZ, Y, cE, eA, eB, h0, eC int32
	var eD, cF, cG, h1, h2, h3, h4, h5, eE, eF, bv, h6, cH, cI, cJ, as int32
	var d, cK, h7, eG, h8, h9, ia, aQ, g, Z, ib, eH, eI, eJ, ic, bw int32
	var id, l, ie, eK, ig, ih, ii, ij, ik, il, eL, im, eM, eN, in, io int32
	var ip, iq, ir, is, it, iu, iv, iw, E, aR, e, aa, ix, iy, iz, cL int32
	var bx, cM, by, eO, v, aS, iA, eP, at, iB, eQ, iC, ab, F, aT, cN int32
	var cO, cP, bz, bA, iD, au, G, av, aw, bB, iE, eR, eS, eT, eU, eV int32
	var iF, iG, iH, bC, aU, aV, eW, cQ, eX, aW, bD, bE, bF, ax, cR, cS int32
	var cT, cU, cV, cW, cX, aX, aY, aZ, a0, a1, a2, ay, eY, iI, bG, iJ int32
	var ac, cY, eZ, e0, iK, e1, e2, cZ, c0, iL, iM, iN, iO, iP, iQ, iR int32
	var iS, iT, e3, iU, c1, iV, n, e4, e5, iW, e6, iX, iY, e7, e8, iZ int32
	var i0, i1, i2, i3, e9, i4, i5, a3, bH, bI, i6, fa, i7, i8, fb, fc int32
	var fd, o, fe, ff, fg, fh, i9, a4, fi, fj, c2, ja, fk, fl, jb, jc int32
	var bJ, jd, fm, je, fn, c3, c4, a5, ad, bK, bL, c5, fo, fp, c6, fq int32
	var jf, jg, jh, ji, jj, jk, jl, c7, fr, fs, jm, ae, c8, ft, fu, jn int32
	var fv, fw, c9, da, jo, jp, jq, jr, js, db, a6, jt, fx, fy, ju, jv int32
	var fz, w, a7, jw, fA, dc, jx, fB, jy, H, af, fC, a8, bM, x, a9 int32
	var jz, fD, dd, jA, fE, jB, I, ag, ba, J, y, bb, jC, fF, de, jD int32
	var fG, jE, bc, ah, bd, az, fH, fI, K, fJ, jF, jG, be, df, ai, jH int32
	var jI, fK, bN, bO, aA, aj, jJ, jK, fL, fM, jL, fN, fO, jM, dg, dh int32
	var fP, di, bP, jN, jO, jP, fQ, jQ, jR, jS, jT, bQ, bR, ak, L, jU int32
	var bf, bS, jV, al, dj, fR, fS, jW, fT, fU, dk, dl, jX, jY, jZ, j0 int32
	var j1, j2, fV, dm, j3, fW, j4, am, dn, fX, fY, j5, fZ, f0, do, dp int32
	var j6, j7, j8, j9, ka, dq, kb, kc, kd, ke, kf, aB, kg, bT, f1, kh int32
	var an, dr, f2, f3, ki, f4, f5, ds, dt, kj, kk, kl, km, kn, bU, ko int32
	var du, f6, ao, bg, f7, f8, dv, f9, kp, kq, ga, kr, ks, kt, ku, kv int32
	var kw int32
	var kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM int64
	var kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, gb, kX, kY, kZ, k0, k1 int64
	var k2, k3, k4 int64
	dw = 0
	gc = m.G0
	b = gc - 144
	m.G0 = b
	if l2 == l3 {
		goto P
	}
	p = l2
aF:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if aC <= -1 {
		goto aG
	}
	f = p + 1
	h = aC & 255
l:
	switch h + -9 {
	case 0, 1, 4:
		goto aH
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto Q
	case 38:
		goto aI
	default:
	}
	if h != 92 {
		goto Q
	}
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if dz == 0 {
		goto R
	}
	if h != 92 {
		goto R
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+20))
	m.T0[gj].(func(*base.Module, int32, int32))(m, dz, 0)
	a = m.M
R:
	if f == l3 {
		goto f
	}
	q = f
	dA = dw
	dB = dw
aJ:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if aD <= -1 {
		goto aK
	}
	c = q + 1
	aq = aD & 255
	aE = dA
	aF = dB
m:
	switch aq + -9 {
	case 0, 1, 4:
		goto aL
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto f
	case 38:
		goto aM
	default:
	}
	if aq != 92 {
		goto f
	}
aM:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if dC == 0 {
		goto S
	}
	if aq != 92 {
		goto S
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+20))
	m.T0[gp].(func(*base.Module, int32, int32))(m, dC, 0)
	a = m.M
S:
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 6 < uint32(gq-bX) {
		b1 = bX
		goto T
	}
	dD = 7
	dE = 1
	gr = m.G0
	O = gr - 16
	m.G0 = O
	bY = dD + bX
	if uint32(dD) <= uint32(bY) {
		goto aN
	}
	dF = 0
	Fn257(m, dF, dF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 144
	return
d:
	kv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if kv == 0 {
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, kw)
	a = m.M
	goto a
f:
	jl = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 6 < uint32(jl-c7) {
		db = c7
		goto U
	}
	fr = 7
	fs = 1
	jm = m.G0
	ae = jm - 16
	m.G0 = ae
	c8 = fr + c7
	if uint32(fr) <= uint32(c8) {
		goto aO
	}
	ft = 0
	Fn257(m, ft, ft)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if i9 == 0 {
		goto aP
	}
	fp = fe
	c6 = o
aQ:
	Fn3930(m, b+72, l1, 0, 4, ff, fc)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fq != 2 {
		goto aR
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(jf)
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	*(*uint16)(unsafe.Add(a, uint32(b)+74)) = uint16(ax)
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(eW)
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(cQ)
	iT = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(iT+433)<<32 | base.I64_extend_i32_u(b+72)
	e3 = m.G1
	iU = Fn421(m, l1, e3+596872, e3+3861, b+128)
	a = m.M
	if iU == 0 {
		goto aS
	}
	c1 = m.G1
	iV = m.G0
	n = iV - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(n))) = c1 + 475794
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c1 + 596232
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 143
	e4 = m.G2
	gb = 32
	e5 = 8
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(e4+28)<<(uint(gb)%64) | base.I64_extend_i32_u(n+e5)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(e4+e5)<<(uint(gb)%64) | base.I64_extend_i32_u(n)
	iW = m.G1
	Fn217(m, iW+3518, n+16, c1+596248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(eY)
	iI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ay != iI {
		goto W
	}
	bG = 1
	iJ = m.G0
	ac = iJ - 16
	m.G0 = ac
	cY = bG + ay
	if uint32(bG) <= uint32(cY) {
		goto aT
	}
	eZ = 0
	Fn257(m, eZ, eZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.Env.Free(m, cU)
	a = m.M
	aX = cR
	aY = cS
	aZ = cT
	a0 = cV
	a1 = cW
	a2 = cX
	goto e
p:
	if av == -2 {
		eX = G
		goto aU
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bC == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = av
	Fn3923(m, b+72, b+128)
	a = m.M
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if cQ != 255 {
		goto aW
	}
	eX = eW
aU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(eX)
	goto d
X:
	iH = m.G1
	Fn2784(m, c, bi, 0, e, iH+596520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aX = eS
	aY = iF
	aZ = eT
	a0 = iG
	a1 = eU
	a2 = eV
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	if E&1 == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 4294967296
	Fn3921(m, b+72, b+128, aa)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	au = aR
	G = iy
	av = iz
	aw = aa
	bB = ix
Z:
	if bB != 2 {
		bC = bB
		goto p
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if uint32((iE&223+-65)&255) <= 25 {
		goto aY
	}
	bC = 2
	goto p
r:
	as = cI + cH
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as
	d = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if as == d {
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto aZ
	}
	if uint32(as) <= uint32(d) {
		goto aa
	}
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(cK+d))))
	if h7 < -64 {
		goto aa
	}
aZ:
	if as-d != 2 {
		goto ab
	}
	eG = cK + d
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if 25 < uint32((h8&223+-65)&255) {
		goto ab
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+1)))
	if h9 == 58 {
		goto s
	}
ab:
	ia = m.G0
	aQ = ia - 16
	m.G0 = aQ
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(g) <= uint32(d) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto a0
	}
	ib = int32(*(*int8)(unsafe.Add(a, uint32(Z+d))))
	if ib <= -65 {
		goto a1
	}
a0:
	eH = Z + d
	eI = g - d
	eJ = eI
a2:
	Fn2797(m, aQ+8, 47, eH, eJ)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if ic != 1 {
		goto ac
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(eH+bw))))
	if id == 47 {
		goto a3
	}
	if uint32(eI) < uint32(bw) {
		goto ac
	}
	eJ = bw
	goto a2
ad:
	if k == 0 {
		cH = k
		cI = bv
		cJ = cD
		goto r
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, h6+bv, cC, k)
	cH = k
	cI = bv
	cJ = cD
	goto r
ae:
	cH = 0
	cI = eE
	cJ = eF
	goto r
t:
	cD = l1 + 8
	hY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(k) <= uint32(hY-bu) {
		goto a4
	}
	ez = 1
	hZ = m.G0
	Y = hZ - 16
	m.G0 = Y
	cE = k + bu
	if uint32(k) <= uint32(cE) {
		goto a5
	}
	eA = 0
	Fn257(m, eA, eA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	X = *(*int32)(unsafe.Add(a, uint32(ey)))
	if X != 0 {
		goto a6
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eE = hV
	eF = l1 + 8
	goto ae
ag:
	hU = m.G1
	Fn2784(m, bn, ch, 0, N, hU+596040)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	ex = cA + cz
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ex
	kL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kL
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ex
	kM = *(*int64)(unsafe.Add(a, uint32(l4)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l4)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = kN
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+68)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(hR)
	hS = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hS
	kO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l4)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l4)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = kQ
	hT = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = hT
	goto a
ah:
	if i == 0 {
		cz = i
		cA = bs
		goto u
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, hQ+bs, ci, i)
	cz = i
	cA = bs
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cy + cx
	ev = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	Fn3930(m, b+72, l1, 0, ev, l2, l3)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ew != 2 {
		goto a7
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(hL)
	goto d
ai:
	if j == 0 {
		cx = j
		cy = br
		goto v
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, hK+br, ct, j)
	cx = j
	cy = br
	goto v
aj:
	cx = 0
	cy = eu
	goto v
w:
	hC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(j) <= uint32(hC-bq) {
		goto a8
	}
	ep = 1
	hD = m.G0
	W = hD - 16
	m.G0 = W
	cu = j + bq
	if uint32(j) <= uint32(cu) {
		goto a9
	}
	eq = 0
	Fn257(m, eq, eq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	kD = *(*int64)(unsafe.Add(a, uint32(b)+76))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 30064771079
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 30064771076
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(eo)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hA
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kD
	*(*int32)(unsafe.Add(a, uint32(l0))) = dY
	hB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = hB
	kE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kE
	goto a
bb:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+76))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(en)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 30064771079
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 30064771076
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(en)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hy
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kB
	*(*int32)(unsafe.Add(a, uint32(l0))) = em
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = hz
	kC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kC
	goto a
bc:
	hv = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hv == 0 {
		goto bd
	}
	ey = l4 + 12
	goto af
be:
	hj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 7 < uint32(hj-cn) {
		cr = cn
		goto ak
	}
	ef = 8
	eg = 1
	hk = m.G0
	V = hk - 16
	m.G0 = V
	co = ef + cn
	if uint32(ef) <= uint32(co) {
		goto bf
	}
	eh = 0
	Fn257(m, eh, eh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	hc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if hc != 0 {
		goto bh
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hd == 0 {
		goto bi
	}
	ee = l4 + 12
bj:
	U = *(*int32)(unsafe.Add(a, uint32(ee)))
	if U != 0 {
		goto bk
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eu = hg
	goto aj
bl:
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hb
	kx = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kA
	Fn3911(m, l0, b+72, l4, l2, l3)
	a = m.M
	goto a
al:
	cz = 0
	cA = ed
	goto u
x:
	g3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) <= uint32(g3-bo) {
		goto bm
	}
	d8 = 1
	g4 = m.G0
	T = g4 - 16
	m.G0 = T
	cj = i + bo
	if uint32(i) <= uint32(cj) {
		goto bn
	}
	d9 = 0
	Fn257(m, d9, d9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	g1 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	g2 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ci = g2
	i = g1
	goto x
bp:
	bn = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if uint32(N) < uint32(ch) {
		goto bq
	}
	if N == ch {
		ci = bn
		i = N
		goto x
	}
	goto ag
br:
	if h == 35 {
		goto bl
	}
	if h == 63 {
		goto bg
	}
	if l2 == l3 {
		d1 = l2
		goto bs
	}
	s = l2
bt:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if aJ <= -1 {
		goto bu
	}
	A = s + 1
	Q = aJ & 255
y:
	if 13 < uint32(Q) {
		aK = A
		bm = Q
		goto am
	}
	if int32(1)<<(uint(Q)%32)&9728 == 0 {
		aK = A
		bm = Q
		goto am
	}
	if A != l3 {
		s = A
		goto bt
	}
	d1 = A
bs:
	aK = d1
	bm = -1
am:
	if aK == l3 {
		aM = aK
		C = -1
		goto z
	}
	t = aK
bv:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if aL <= -1 {
		goto bw
	}
	B = t + 1
	R = aL & 255
A:
	if 13 < uint32(R) {
		aM = B
		C = R
		goto z
	}
	if int32(1)<<(uint(R)%32)&9728 == 0 {
		aM = B
		C = R
		goto z
	}
	if B != l3 {
		t = B
		goto bv
	}
	aM = B
	C = -1
z:
	if aM == l3 {
		aP = -1
		goto B
	}
	u = aM
bx:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if aN <= -1 {
		goto by
	}
	aO = u + 1
	S = aN & 255
C:
	if 13 < uint32(S) {
		aP = S
		goto B
	}
	if int32(1)<<(uint(S)%32)&9728 == 0 {
		aP = S
		goto B
	}
	if aO != l3 {
		u = aO
		goto bx
	}
	aP = -1
B:
	ar = 0
	if bm == -1 {
		D = ar
		goto b
	}
	if C == -1 {
		D = ar
		goto b
	}
	d6 = bm&-33 + -65
	if aP == -1 {
		goto bz
	}
	if 26 <= uint32(d6) {
		D = ar
		goto b
	}
	if C == 124 {
		goto bA
	}
	if C != 58 {
		D = ar
		goto b
	}
bA:
	d7 = aP + -35
	if 58 <= uint32(d7) {
		D = ar
		goto b
	}
	D = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(d7)) % 64)))
b:
	if D&1 != 0 {
		goto be
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if gZ == 0 {
		goto bc
	}
	ey = l4 + 4
	goto af
an:
	gE = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 7 < uint32(gE-b8) {
		cc = b8
		goto ao
	}
	dQ = 8
	dR = 1
	gF = m.G0
	P = gF - 16
	m.G0 = P
	b9 = dQ + b8
	if uint32(dQ) <= uint32(b9) {
		goto bB
	}
	dS = 0
	Fn257(m, dS, dS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if l4 != 0 {
		goto br
	}
	goto an
P:
	if l4 == 0 {
		goto an
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gg != 1 {
		goto bo
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if N != 0 {
		goto bp
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ed = gh
	goto al
aG:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	dx = gd & 63
	bV = aC & 31
	if !(4294967263 < uint32(aC)) {
		f = p + 2
		h = bV<<6 | dx
		goto l
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	dy = dx<<6 | ge&63
	if !(4294967280 <= uint32(aC)) {
		f = p + 3
		h = dy | bV<<12
		goto l
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	f = p + 4
	h = dy<<6 | gf&63 | bV<<18&1835008
	goto l
aH:
	if f != l3 {
		p = f
		goto aF
	}
	goto P
aK:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	bW = gk & 63
	ap = aD & 31
	if !(4294967263 < uint32(aD)) {
		c = q + 2
		aq = ap<<6 | bW
		aE = bW
		aF = ap
		goto m
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	bh = bW<<6 | gl&63
	if !(4294967280 <= uint32(aD)) {
		c = q + 3
		aq = bh | ap<<12
		aE = bh
		aF = ap
		goto m
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	c = q + 4
	aq = bh<<6 | gm&63 | ap<<18&1835008
	aE = bh
	aF = ap
	goto m
aL:
	if c != l3 {
		q = c
		dA = aE
		dB = aF
		goto aJ
	}
	goto f
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b1 + 7
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = gy + b1
	dK = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(dJ)+3)) = gA
	if l3 == c {
		goto bC
	}
	bi = l3 - c
	b2 = 0
	r = c
	bj = b2
	bk = b2
	aG = b2
bD:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if aH <= -1 {
		goto bE
	}
	aI = r + 1
	z = aH & 255
D:
	bl = 1
	switch z + -9 {
	case 0, 1, 4:
		b5 = bl
		b6 = bl
		b7 = aG
		goto bF
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53:
		goto bG
	case 26, 38, 54:
		E = bj
		aR = bl
		e = bk
		aa = aG
		goto q
	default:
	}
	if z == 92 {
		E = bj
		aR = bl
		e = bk
		aa = aG
		goto q
	}
bG:
	dN = 1
	if uint32(z) < 128 {
		b4 = dN
		goto ap
	}
	if uint32(z) < 2048 {
		b4 = 2
		goto ap
	}
	if uint32(z) < 65536 {
		goto bH
	}
	dO = 4
bI:
	b4 = dO
ap:
	b5 = b4
	b6 = bj
	b7 = aG + dN
bF:
	dP = b5 + bk
	if aI != l3 {
		r = aI
		bj = b6
		bk = dP
		aG = b7
		goto bD
	}
	E = b6
	aR = b5
	e = dP
	aa = b7
	goto q
bJ:
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = gx
	goto T
aN:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)))
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = 8
	dI = dG << 1
	if uint32(bY) < uint32(dI) {
		goto bK
	}
	bZ = bY
bL:
	if uint32(bZ) < uint32(dH) {
		goto bM
	}
	b0 = bZ
bN:
	Fn3910(m, O+4, dG, gs, b0, dE, dE)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if gt != 1 {
		goto bO
	}
	gu = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, gu, gv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	bZ = dI
	goto bL
bM:
	b0 = dH
	goto bN
bO:
	gw = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = gw
	m.G0 = O + 16
	goto bJ
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	eS = l2
	eT = l4
	eU = aE
	eV = aF
	goto Y
bE:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	dL = gB & 63
	b3 = aH & 31
	if !(4294967263 < uint32(aH)) {
		aI = r + 2
		z = b3<<6 | dL
		goto D
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	dM = dL<<6 | gC&63
	if !(4294967280 <= uint32(aH)) {
		aI = r + 3
		z = dM | b3<<12
		goto D
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	aI = r + 4
	z = dM<<6 | gD&63 | b3<<18&1835008
	goto D
bH:
	dO = 3
	goto bI
ao:
	dW = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cc + dW
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(gM+cc))) = 3399988171544226150
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(cd)
	dX = b + 72
	Fn3927(m, b+dW, l1, cd, dX, 7, l2, l3)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn3930(m, dX, l1, cd, 4, gN, gO)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dY != 2 {
		goto ba
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(gP)
	goto d
bP:
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cc = gL
	goto ao
bB:
	dT = *(*int32)(unsafe.Add(a, uint32(l1)))
	gG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dU = 8
	dV = dT << 1
	if uint32(b9) < uint32(dV) {
		goto bQ
	}
	ca = b9
bR:
	if uint32(ca) < uint32(dU) {
		goto bS
	}
	cb = ca
bT:
	Fn3910(m, P+4, dT, gG, cb, dR, dR)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if gH != 1 {
		goto bU
	}
	gI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn257(m, gI, gJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	ca = dV
	goto bR
bS:
	cb = dU
	goto bT
bU:
	gK = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cb
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = gK
	m.G0 = P + 16
	goto bP
bu:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	dZ = gQ & 63
	ce = aJ & 31
	if !(4294967263 < uint32(aJ)) {
		A = s + 2
		Q = ce<<6 | dZ
		goto y
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	d0 = dZ<<6 | gR&63
	if !(4294967280 <= uint32(aJ)) {
		A = s + 3
		Q = d0 | ce<<12
		goto y
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	A = s + 4
	Q = d0<<6 | gS&63 | ce<<18&1835008
	goto y
bw:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	d2 = gT & 63
	cf = aL & 31
	if !(4294967263 < uint32(aL)) {
		B = t + 2
		R = cf<<6 | d2
		goto A
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	d3 = d2<<6 | gU&63
	if !(4294967280 <= uint32(aL)) {
		B = t + 3
		R = d3 | cf<<12
		goto A
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	B = t + 4
	R = d3<<6 | gV&63 | cf<<18&1835008
	goto A
by:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	d4 = gW & 63
	cg = aN & 31
	if !(4294967263 < uint32(aN)) {
		aO = u + 2
		S = cg<<6 | d4
		goto C
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	d5 = d4<<6 | gX&63
	if !(4294967280 <= uint32(aN)) {
		aO = u + 3
		S = d5 | cg<<12
		goto C
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	aO = u + 4
	S = d5<<6 | gY&63 | cg<<18&1835008
	goto C
bz:
	if 25 < uint32(d6) {
		D = ar
		goto b
	}
	D = base.B2i32(C == 58) | base.B2i32(C == 124)
	goto b
bq:
	g0 = int32(*(*int8)(unsafe.Add(a, uint32(bn+N))))
	if g0 <= -65 {
		goto ag
	}
	ci = bn
	i = N
	goto x
bm:
	if i != 0 {
		bs = bo
		goto ah
	}
	ed = bo
	goto al
bV:
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = ha
	goto ah
bn:
	ea = *(*int32)(unsafe.Add(a, uint32(l1)))
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eb = 8
	ec = ea << 1
	if uint32(cj) < uint32(ec) {
		goto bW
	}
	ck = cj
bX:
	if uint32(ck) < uint32(eb) {
		goto bY
	}
	cl = ck
bZ:
	Fn3910(m, T+4, ea, g5, cl, d8, d8)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if g6 != 1 {
		goto b0
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn257(m, g7, g8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	ck = ec
	goto bX
bY:
	cl = eb
	goto bZ
b0:
	g9 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cl
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g9
	m.G0 = T + 16
	goto bV
bh:
	ee = l4 + 4
	goto bj
bi:
	he = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	hf = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	j = he
	ct = hf
	goto w
bk:
	bp = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if uint32(U) < uint32(cm) {
		goto b1
	}
	if U == cm {
		j = U
		ct = bp
		goto w
	}
b2:
	hi = m.G1
	Fn2784(m, bp, cm, 0, U, hi+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	hh = int32(*(*int8)(unsafe.Add(a, uint32(bp+U))))
	if -65 < hh {
		j = U
		ct = bp
		goto w
	}
	goto b2
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cr + 8
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(hr+cr))) = 3399988171544226150
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(cs)
	el = b + 72
	Fn3927(m, b+16, l1, cs, el, 7, l2, l3)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn3930(m, el, l1, cs, 4, hs, ht)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if em != 2 {
		goto bb
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(hu)
	goto d
b3:
	hq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cr = hq
	goto ak
bf:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)))
	hl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ej = 8
	ek = ei << 1
	if uint32(co) < uint32(ek) {
		goto b4
	}
	cp = co
b5:
	if uint32(cp) < uint32(ej) {
		goto b6
	}
	cq = cp
b7:
	Fn3910(m, V+4, ei, hl, cq, eg, eg)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if hm != 1 {
		goto b8
	}
	hn = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn257(m, hn, ho)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	cp = ek
	goto b5
b6:
	cq = ej
	goto b7
b8:
	hp = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cq
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = hp
	m.G0 = V + 16
	goto b3
bd:
	hw = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	hx = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	k = hw
	cC = hx
	goto t
a8:
	if j != 0 {
		br = bq
		goto ai
	}
	eu = bq
	goto aj
b9:
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = hJ
	goto ai
a9:
	er = *(*int32)(unsafe.Add(a, uint32(l1)))
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	es = 8
	et = er << 1
	if uint32(cu) < uint32(et) {
		goto ca
	}
	cv = cu
cb:
	if uint32(cv) < uint32(es) {
		goto cc
	}
	cw = cv
cd:
	Fn3910(m, W+4, er, hE, cw, ep, ep)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if hF != 1 {
		goto ce
	}
	hG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn257(m, hG, hH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	cv = et
	goto cb
cc:
	cw = es
	goto cd
ce:
	hI = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cw
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = hI
	m.G0 = W + 16
	goto b9
a7:
	kF = *(*int64)(unsafe.Add(a, uint32(b)+76))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ew
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hM
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ev
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kF
	hN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = hN
	kG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l4)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l4)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = kI
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+68)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(hO)
	hP = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = hP
	kJ = *(*int64)(unsafe.Add(a, uint32(l4)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l4)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = kK
	goto a
a6:
	bt = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if uint32(X) < uint32(cB) {
		goto cf
	}
	if X == cB {
		k = X
		cC = bt
		goto t
	}
cg:
	hX = m.G1
	Fn2784(m, bt, cB, 0, X, hX+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	hW = int32(*(*int8)(unsafe.Add(a, uint32(bt+X))))
	if -65 < hW {
		k = X
		cC = bt
		goto t
	}
	goto cg
a4:
	if k != 0 {
		bv = bu
		goto ad
	}
	eE = bu
	eF = cD
	goto ae
ch:
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = h5
	goto ad
a5:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	h0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eC = 8
	eD = eB << 1
	if uint32(cE) < uint32(eD) {
		goto ci
	}
	cF = cE
cj:
	if uint32(cF) < uint32(eC) {
		goto ck
	}
	cG = cF
cl:
	Fn3910(m, Y+4, eB, h0, cG, ez, ez)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if h1 != 1 {
		goto cm
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn257(m, h2, h3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	cF = eD
	goto cj
ck:
	cG = eC
	goto cl
cm:
	h4 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cG
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h4
	m.G0 = Y + 16
	goto ch
aa:
	iw = m.G1
	Fn2784(m, cK, as, d, as, iw+596184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	im = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(im)
	eM = 0
	eN = b + 72
	Fn3927(m, b+24, l1, eM, eN, d, l2, l3)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(b)+28))
	io = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ip = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ip
	kR = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kU
	iq = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	ir = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	is = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	it = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+28)))
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+30)))
	Fn3915(m, l0, eN, eM, iq, ir, is, it, l4+52, iu, iv, d, io, in)
	a = m.M
	goto a
g:
	m.G0 = aQ + 16
	goto s
E:
	if uint32(g) < uint32(l) {
		goto g
	}
	if uint32(g) <= uint32(l) {
		goto aq
	}
	il = int32(*(*int8)(unsafe.Add(a, uint32(Z+l))))
	if -65 < il {
		goto aq
	}
	eL = m.G1
	Fn296(m, eL+475900, 48, eL+596504)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ik = m.G1
	Fn258(m, Z, g, l, g, ik+596488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ij = m.G1
	Fn247(m, ij+596472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	ii = m.G1
	Fn258(m, Z, g, d, g, ii+596456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	l = d + bw + 1
	if uint32(l) < uint32(g) {
		goto cn
	}
	if g != l {
		goto ar
	}
co:
	if g-l != 2 {
		goto E
	}
	eK = Z + l
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if 25 < uint32((ig&223+-65)&255) {
		goto E
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+1)))
	if ih != 58 {
		goto E
	}
	goto g
cn:
	ie = int32(*(*int8)(unsafe.Add(a, uint32(Z+l))))
	if ie < -64 {
		goto ar
	}
	goto co
aq:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto g
aX:
	if aa == 0 {
		bz = aR
		bA = aa
		goto cp
	}
	cL = aR
	bx = c
	cM = aa
cq:
	if bx == l3 {
		cN = cL
		cO = bx
		cP = cM
		goto as
	}
	by = cM + -1
	eO = cL
	v = bx
cr:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if aS <= -1 {
		goto cs
	}
	ab = eO
	F = v + 1
	aT = aS & 255
F:
	if 13 < uint32(aT) {
		goto at
	}
	if int32(1)<<(uint(aT)%32)&9728 == 0 {
		goto at
	}
	if F != l3 {
		eO = ab
		v = F
		goto cr
	}
	cN = ab
	cO = F
	cP = by
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cO
	bz = cN
	bA = cP
cp:
	if e == 0 {
		eS = E
		eT = bz
		eU = e
		eV = bA
		goto Y
	}
	if uint32(e) < uint32(bi) {
		goto ct
	}
	if e != bi {
		goto X
	}
	au = bz
	G = c
	av = -1
	aw = bA
	bB = bi
	goto Z
cu:
	cN = ab
	cO = F
	cP = by
	goto as
cv:
	if by != 0 {
		cL = ab
		bx = F
		cM = by
		goto cq
	}
	goto cu
cs:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	eP = iA & 63
	at = aS & 31
	if !(4294967263 < uint32(aS)) {
		ab = at
		F = v + 2
		aT = at<<6 | eP
		goto F
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	eQ = eP<<6 | iB&63
	if !(4294967280 <= uint32(aS)) {
		ab = at
		F = v + 3
		aT = eQ | at<<12
		goto F
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	ab = at
	F = v + 4
	aT = eQ<<6 | iC&63 | at<<18&1835008
	goto F
at:
	goto cv
ct:
	iD = int32(*(*int8)(unsafe.Add(a, uint32(c+e))))
	if iD <= -65 {
		goto X
	}
	au = bz
	G = c
	av = -1
	aw = bA
	bB = e
	goto Z
aY:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if eR == 124 {
		goto cw
	}
	if eR != 58 {
		bC = 2
		goto p
	}
cw:
	if uint32(av+-1) <= 4294967293 {
		cR = E
		cS = l3
		cT = au
		cU = G
		cV = c
		cW = e
		cX = aw
		goto o
	}
	aX = E
	aY = l3
	aZ = au
	a0 = c
	a1 = e
	a2 = aw
	goto e
aW:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b)+74)))
	if cQ != 0 {
		goto n
	}
	if bD != 9 {
		goto n
	}
	kV = *(*int64)(unsafe.Add(a, uint32(bE)))
	kW = int64(*(*uint8)(unsafe.Add(a, uint32(bE+8))))
	if kV^8317981851476258668|(kW^116) != 0 {
		goto n
	}
	if bF <= 0 {
		aX = bF
		aY = aU
		aZ = bD
		a0 = aV
		a1 = aW
		a2 = ax
		goto e
	}
	cR = bF
	cS = aU
	cT = bD
	cU = bE
	cV = aV
	cW = aW
	cX = ax
	goto o
aV:
	if 0 < av {
		cR = E
		cS = aU
		cT = au
		cU = G
		cV = aV
		cW = e
		cX = aw
		goto o
	}
	aX = E
	aY = aU
	aZ = au
	a0 = aV
	a1 = e
	a2 = aw
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ay + 1
	iP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iQ = 47
	*(*uint8)(unsafe.Add(a, uint32(iP+ay))) = uint8(iQ)
	Fn3927(m, b+56, l1, 0, b+128, ay, a0, aY)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fb = aX
	fc = iR
	fd = aZ
	o = ay
	fe = eY
	ff = iS
	fg = a1
	fh = a2
	goto V
aT:
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e1 = 8
	e2 = e0 << 1
	if uint32(cY) < uint32(e2) {
		goto cx
	}
	cZ = cY
cy:
	if uint32(cZ) < uint32(e1) {
		goto cz
	}
	c0 = cZ
cA:
	Fn3910(m, ac+4, e0, iK, c0, bG, bG)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if iL != 1 {
		goto cB
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn257(m, iM, iN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	cZ = e2
	goto cy
cz:
	c0 = e1
	goto cA
cB:
	iO = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = iO
	m.G0 = ac + 16
	goto W
aS:
	e6 = b + 72 | 1
	iX = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(e6)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+131)) = iY
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	switch iZ {
	default:
	case 1:
		goto cC
	case 2:
		goto cD
	}
	e9 = base.B2i32(e7 != 0)
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+131))
	if 1 <= i4 {
		goto cE
	}
	a3 = e9
	bH = aW
	bI = ax
G:
	i6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(base.B2i32(a3 != fa))
	Fn3926(m, b+64, l1, fa, b+128, aV, aU)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fb = e8
	fc = i7
	fd = e7
	o = i6
	fe = a3
	ff = i8
	fg = bH
	fh = bI
	goto V
cC:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a3 = 2
	bH = i5
	bI = ax
	goto G
cD:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+77)))
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(i1)
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	*(*uint8)(unsafe.Add(a, uint32(b)+142)) = uint8(i2)
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a3 = 3
	bH = i3
	bI = i0
	goto G
cE:
	m.Env.Free(m, e8)
	a = m.M
	a3 = e9
	bH = aW
	bI = ax
	goto G
aP:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(o) <= uint32(a4) {
		goto cF
	}
	fi = o
	fj = 0
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fj
	c2 = b + 72
	ja = m.G1
	fk = ja + 595992
	fl = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if jb != 1 {
		goto cH
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	Fn241(m, fl, jc, a4, fk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a4) <= 7 {
		goto au
	}
	jd = int32(*(*int8)(unsafe.Add(a, uint32(bJ)+7)))
	if -65 < jd {
		goto au
	}
	fm = m.G1
	Fn217(m, fm+475697, 93, fm+595992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	if 6 < uint32(o) {
		goto cI
	}
	fi = 7
	fj = 1
	goto cG
cH:
	Fn241(m, 0, fl, a4, fk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if uint32(a4) <= uint32(o) {
		goto av
	}
	je = int32(*(*int8)(unsafe.Add(a, uint32(bJ+o))))
	if -65 < je {
		goto av
	}
	fn = m.G1
	Fn217(m, fn+475743, 89, fn+595992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	c3 = 7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ + c3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ + o
	c4 = b + 72
	a5 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	if uint32(ad) < uint32(a5) {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if uint32(bL) < uint32(ad) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = a5
	c5 = bL - ad
	if ad != a5 {
		goto cJ
	}
	if bL == ad {
		goto h
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = c5 + a5
h:
	fp = 0
	c6 = c3
	goto aQ
cJ:
	if bL == ad {
		goto h
	}
	if c5 == 0 {
		goto aw
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	base.MemoryCopy(m, fo+a5, fo+ad, c5)
	goto aw
aR:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+76))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+140)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+57)) = uint16(jh)
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(b)+142)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+59)) = uint8(ji)
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = fd
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = fb
	*(*int32)(unsafe.Add(a, uint32(l0)+53)) = fg
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(fp)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c6
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c6
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 30064771076
	jj = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(jj)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jg
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kX
	*(*int32)(unsafe.Add(a, uint32(l0))) = fq
	jk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = jk
	kY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kY
	goto a
U:
	a6 = 7
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = db + a6
	jt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fx = jt + db
	fy = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(fx))) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(fx)+3)) = jv
	fz = 0
	if f == l3 {
		fC = f
		goto cK
	}
	w = f
cL:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if a7 <= -1 {
		goto cM
	}
	H = w + 1
	af = a7 & 255
H:
	if 13 < uint32(af) {
		a8 = H
		bM = af
		goto ax
	}
	if int32(1)<<(uint(af)%32)&9728 == 0 {
		a8 = H
		bM = af
		goto ax
	}
	if H != l3 {
		w = H
		goto cL
	}
	fC = H
cK:
	a8 = fC
	bM = -1
ax:
	if a8 == l3 {
		ba = a8
		J = -1
		goto I
	}
	x = a8
cN:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if a9 <= -1 {
		goto cO
	}
	I = x + 1
	ag = a9 & 255
J:
	if 13 < uint32(ag) {
		ba = I
		J = ag
		goto I
	}
	if int32(1)<<(uint(ag)%32)&9728 == 0 {
		ba = I
		J = ag
		goto I
	}
	if I != l3 {
		x = I
		goto cN
	}
	ba = I
	J = -1
I:
	if ba == l3 {
		bd = -1
		goto K
	}
	y = ba
cP:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if bb <= -1 {
		goto cQ
	}
	bc = y + 1
	ah = bb & 255
L:
	if 13 < uint32(ah) {
		bd = ah
		goto K
	}
	if int32(1)<<(uint(ah)%32)&9728 == 0 {
		bd = ah
		goto K
	}
	if bc != l3 {
		y = bc
		goto cP
	}
	bd = -1
K:
	az = 0
	if bM == -1 {
		K = az
		goto c
	}
	if J == -1 {
		K = az
		goto c
	}
	fH = bM&-33 + -65
	if bd == -1 {
		goto cR
	}
	if 26 <= uint32(fH) {
		K = az
		goto c
	}
	if J == 124 {
		goto cS
	}
	if J != 58 {
		K = az
		goto c
	}
cS:
	fI = bd + -35
	if 58 <= uint32(fI) {
		K = az
		goto c
	}
	K = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(fI)) % 64)))
c:
	if l4 == 0 {
		ao = a6
		bg = fz
		goto i
	}
	if K&1 != 0 {
		ao = a6
		bg = fz
		goto i
	}
	fJ = b + 48
	jF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if jF != 1 {
		goto cT
	}
	fK = l4 + 4
cU:
	bN = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(fK)))
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if uint32(aA) < uint32(aj) {
		goto j
	}
	if uint32(bN) < uint32(aA) {
		goto j
	}
	if aj == bN {
		goto ay
	}
	if aj == 0 {
		goto cV
	}
	jJ = int32(*(*int8)(unsafe.Add(a, uint32(bO+aj))))
	if jJ <= -65 {
		goto j
	}
cV:
	if aA == bN {
		goto ay
	}
	jK = int32(*(*int8)(unsafe.Add(a, uint32(bO+aA))))
	if jK <= -65 {
		goto j
	}
ay:
	fL = aA - aj
	fM = bO + aj
cW:
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = fL
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fN == 0 {
		goto az
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	if jM != 47 {
		goto az
	}
	dg = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(dg)
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dh
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(dg)
	fP = 47
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fP
	di = fN + -1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fO + dg
	Fn994(m, b+40, b+72)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bP == dh {
		goto cX
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if jN != 2 {
		goto aA
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if 25 < uint32((jO&223+-65)&255) {
		goto aA
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+1)))
	if jP == 58 {
		goto cY
	}
aA:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+52)))
	if fQ != 0 {
		goto cZ
	}
	ao = a6
	bg = 0
i:
	f7 = h + -35
	if 28 < uint32(f7) {
		goto c0
	}
	if int32(1)<<(uint(f7)%32)&268439553 != 0 {
		goto c1
	}
c0:
	if h != 92 {
		f8 = f
		goto c2
	}
c1:
	f8 = l2
c2:
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(dv)
	f9 = b + 72
	Fn3927(m, b+32, l1, dv, f9, ao, f8, l3)
	a = m.M
	kp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3930(m, f9, l1, dv, 4, kp, kq)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ga != 2 {
		goto c3
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(kr)
	goto d
c4:
	js = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	db = js
	goto U
aO:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)))
	jn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fv = 8
	fw = fu << 1
	if uint32(c8) < uint32(fw) {
		goto c5
	}
	c9 = c8
c6:
	if uint32(c9) < uint32(fv) {
		goto c7
	}
	da = c9
c8:
	Fn3910(m, ae+4, fu, jn, da, fs, fs)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if jo != 1 {
		goto c9
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	Fn257(m, jp, jq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	c9 = fw
	goto c6
c7:
	da = fv
	goto c8
c9:
	jr = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = da
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = jr
	m.G0 = ae + 16
	goto c4
cM:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	fA = jw & 63
	dc = a7 & 31
	if !(4294967263 < uint32(a7)) {
		H = w + 2
		af = dc<<6 | fA
		goto H
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	fB = fA<<6 | jx&63
	if !(4294967280 <= uint32(a7)) {
		H = w + 3
		af = fB | dc<<12
		goto H
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	H = w + 4
	af = fB<<6 | jy&63 | dc<<18&1835008
	goto H
cO:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	fD = jz & 63
	dd = a9 & 31
	if !(4294967263 < uint32(a9)) {
		I = x + 2
		ag = dd<<6 | fD
		goto J
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	fE = fD<<6 | jA&63
	if !(4294967280 <= uint32(a9)) {
		I = x + 3
		ag = fE | dd<<12
		goto J
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	I = x + 4
	ag = fE<<6 | jB&63 | dd<<18&1835008
	goto J
cQ:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	fF = jC & 63
	de = bb & 31
	if !(4294967263 < uint32(bb)) {
		bc = y + 2
		ah = de<<6 | fF
		goto L
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	fG = fF<<6 | jD&63
	if !(4294967280 <= uint32(bb)) {
		bc = y + 3
		ah = fG | de<<12
		goto L
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	bc = y + 4
	ah = fG<<6 | jE&63 | de<<18&1835008
	goto L
cR:
	if 25 < uint32(fH) {
		K = az
		goto c
	}
	K = base.B2i32(J == 58) | base.B2i32(J == 124)
	goto c
j:
	jL = m.G1
	Fn258(m, bO, bN, aj, aA, jL+596536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	jG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if jG != 0 {
		fK = l4 + 12
		goto cU
	}
	be = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	df = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if ai == 0 {
		goto M
	}
	if uint32(ai) < uint32(be) {
		goto da
	}
	if be == ai {
		goto M
	}
db:
	jI = m.G1
	Fn258(m, df, be, ai, be, jI+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	fL = be - ai
	fM = df + ai
	goto cW
da:
	jH = int32(*(*int8)(unsafe.Add(a, uint32(df+ai))))
	if jH < -64 {
		goto db
	}
	goto M
N:
	aB = ak - L
	kg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aB) <= uint32(kg-bT) {
		goto dc
	}
	f1 = 1
	kh = m.G0
	an = kh - 16
	m.G0 = an
	dr = aB + bT
	if uint32(aB) <= uint32(dr) {
		goto dd
	}
	f2 = 0
	Fn257(m, f2, f2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kf = m.G1
	Fn2784(m, bR, bQ, L, ak, kf+596536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	if ak == bQ {
		goto N
	}
	ke = int32(*(*int8)(unsafe.Add(a, uint32(bR+ak))))
	if -65 < ke {
		goto N
	}
	goto k
de:
	kd = int32(*(*int8)(unsafe.Add(a, uint32(bR+L))))
	if kd <= -65 {
		goto k
	}
	goto aB
cY:
	jU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if jU != bf {
		goto aC
	}
	bS = 1
	jV = m.G0
	al = jV - 16
	m.G0 = al
	dj = bS + bf
	if uint32(bS) <= uint32(dj) {
		goto df
	}
	fR = 0
	Fn257(m, fR, fR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	if uint32(ak) < uint32(L) {
		goto k
	}
	if uint32(bQ) < uint32(ak) {
		goto k
	}
	if L == bQ {
		goto N
	}
	if L != 0 {
		goto de
	}
	goto aB
cX:
	jS = m.G1
	jT = m.G1
	Fn296(m, jT+76155, 43, jS+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	jQ = m.G1
	jR = m.G1
	Fn296(m, jR+76155, 43, jQ+596008)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	j1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j2 = 47
	*(*uint8)(unsafe.Add(a, uint32(j1+bf))) = uint8(j2)
	fV = 1
	dm = bf + fV
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dm
	j3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(fV) < uint32(j3-dm) {
		dq = dm
		goto aD
	}
	fW = 1
	j4 = m.G0
	am = j4 - 16
	m.G0 = am
	dn = bf + 3
	if 2 <= uint32(dn) {
		goto dg
	}
	fX = 0
	Fn257(m, fX, fX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	goto aC
df:
	fS = *(*int32)(unsafe.Add(a, uint32(l1)))
	jW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fT = 8
	fU = fS << 1
	if uint32(dj) < uint32(fU) {
		goto di
	}
	dk = dj
dj:
	if uint32(dk) < uint32(fT) {
		goto dk
	}
	dl = dk
dl:
	Fn3910(m, al+4, fS, jW, dl, bS, bS)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if jX != 1 {
		goto dm
	}
	jY = *(*int32)(unsafe.Add(a, uint32(al)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	Fn257(m, jY, jZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	dk = fU
	goto dj
dk:
	dl = fT
	goto dl
dm:
	j0 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dl
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j0
	m.G0 = al + 16
	goto dh
aD:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dq + 2
	kb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	*(*uint16)(unsafe.Add(a, uint32(kb+dq))) = uint16(kc)
	ao = a6
	bg = 0
	goto i
dn:
	ka = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dq = ka
	goto aD
dg:
	fY = *(*int32)(unsafe.Add(a, uint32(l1)))
	j5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fZ = 8
	f0 = fY << 1
	if uint32(dn) < uint32(f0) {
		goto do
	}
	do = dn
dp:
	if uint32(do) < uint32(fZ) {
		goto dq
	}
	dp = do
dr:
	Fn3910(m, am+4, fY, j5, dp, fW, fW)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if j6 != 1 {
		goto ds
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	Fn257(m, j7, j8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	do = f0
	goto dp
dq:
	dp = fZ
	goto dr
ds:
	j9 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dp
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j9
	m.G0 = am + 16
	goto dn
O:
	f6 = du + aB
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f6
	kZ = *(*int64)(unsafe.Add(a, uint32(l4)+53))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l4)+61))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k0
	ao = f6
	bg = fQ
	goto i
aE:
	if aB == 0 {
		du = bU
		goto O
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, ko+bU, bR+L, aB)
	du = bU
	goto O
dc:
	if ak == L {
		du = bT
		goto O
	}
	bU = bT
	goto aE
dt:
	kn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = kn
	goto aE
dd:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f4 = 8
	f5 = f3 << 1
	if uint32(dr) < uint32(f5) {
		goto du
	}
	ds = dr
dv:
	if uint32(ds) < uint32(f4) {
		goto dw
	}
	dt = ds
dx:
	Fn3910(m, an+4, f3, ki, dt, f1, f1)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if kj != 1 {
		goto dy
	}
	kk = *(*int32)(unsafe.Add(a, uint32(an)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(an)+12))
	Fn257(m, kk, kl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	ds = f5
	goto dv
dw:
	dt = f4
	goto dx
dy:
	km = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dt
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = km
	m.G0 = an + 16
	goto dt
c3:
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+76))
	ks = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+53)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+61)) = k3
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 30064771076
	kt = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(kt)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ks
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = k1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ga
	ku = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ku
	k4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k4
	goto a
}
