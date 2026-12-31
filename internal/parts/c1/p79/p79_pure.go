//go:build !arm64 && !amd64

package p79

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p78"
	"unsafe"
)

func Fn2027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, d7, b, aS, aT, ax, ay, aU, az, aV, d8, d9, aW, ea, aX, eb int32
	var aY, aA, aZ, U, a0, aB, ec, V, ed, ee, ef, W, a1, a2, X, a3 int32
	var aC, aD, a4, eg, a5, eh, a6, a7, Y, a8, j, g, c, Z, ei, a9 int32
	var ej, ba, ek, G, el, bb, bc, bd, em, en, eo, aa, be, bf, ab, bg int32
	var bh, bi, ep, bj, bk, eq, bl, er, bm, es, et, eu, ev, bn, bo, ew int32
	var ex, bp, ey, bq, ez, eA, y, br, bs, bt, eB, bu, eC, eD, z, eE int32
	var eF, n, K, bv, bw, bx, eG, by, eH, bz, eI, eJ, bA, eK, bB, eL int32
	var bC, eM, eN, r, eO, bD, eP, bE, eQ, eR, bF, bG, bH, bI, bJ, eS int32
	var bK, eT, bL, eU, eV, bM, bN, L, eW, aE, A, eX, bO, aF, bP, aG int32
	var bQ, eY, h, B, i, bR, eZ, bS, e0, bT, e1, e2, k, e3, e4, ac int32
	var aH, bU, bV, bW, bX, N, l, bY, bZ, e5, C, b0, O, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ad, ch, ci int32
	var aI, cj, ck, aJ, s, ae, cl, cm, cn, co, cp, cq, e6, af, D, t int32
	var e7, cr, e8, e9, fa, fb, fc, aK, cs, aL, ct, fd, cu, aM, cv, fe int32
	var ff, aN, aO, cw, fg, cx, fh, fi, fj, fk, cy, u, cz, ag, cA, cB int32
	var cC, cD, P, cE, cF, ah, cG, cH, cI, ai, cJ, cK, cL, aj, cM, cN int32
	var cO, ak, cP, cQ, cR, cS, cT, al, cU, cV, aP, d, cW, cX, fl, aQ int32
	var fm, Q, cY, cZ, fn, fo, fp, aR, v, fq, fr, am, an, c0, c1, c2 int32
	var c3, c4, H, R, c5, c6, E, c7, c8, c9, da, db, fs, dc, ft, dd int32
	var fu, fv, de, df, dg, dh, F, di, fw, dj, fx, dk, fy, fz, dl, dm int32
	var dn, do, dp, fA, fB, w, dq, dr, ds, dt, fC, du, fD, dv, fE, fF int32
	var x, dw, dx, dy, fG, dz, fH, dA, fI, fJ, dB, dC, dD, dE, fK, dF int32
	var fL, dG, fM, fN, fO, fP, dH, fQ, dI, fR, dJ, fS, fT, fU, fV, dK int32
	var fW, dL, fX, dM, fY, fZ, f0, f1, dN, dO, dP, dQ, e, f, dR, ao int32
	var ap, aq, dS, dT, o, p, ar, dU, dV, as, dW, dX, dY, I, J, q int32
	var dZ, d0, at, d1, d2, au, d3, d4, av, d5, d6, S, T int32
	var f2, f3 int64
	_, _, _ = ef, el, eo
	aw = 0
	d7 = m.G0
	b = d7 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aS = m.G1
	f2 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f3
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aw {
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto i
	}
	if ax == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 87399
	el = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ah
	}
	bb = G + 7868
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	if l2 < 1 {
		goto aj
	}
	bc = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	if l2 < 1 {
		goto al
	}
	bd = G + 29282
am:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	em = m.G16
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, G+106922, b)
	a = m.M
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bh
	if bh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	bi = m.G1
	Fn1914(m, bi+84697, 139, bi+2217)
	a = m.M
	S = 0
	T = b
f:
	m.G0 = T + 112
	return S
L:
	bk = 0
	if bk <= bj {
		goto an
	}
	e = bk
	f = 147
a:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dR == 0 {
		o = e
		p = f
		goto c
	}
	ao = dR
	ap = e
	aq = f
ao:
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		o = ap
		p = aq
		goto c
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		o = ap
		p = aq
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	o = ap
	p = aq
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dU {
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dV
	if dV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	dY = m.G1
	Fn1914(m, dY+84697, p, dY+2217)
	a = m.M
	I = o
	J = 0
	q = b
M:
	if I == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(q)+88))
	if at == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	au = *(*int32)(unsafe.Add(a, uint32(q)+92))
	if au == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if av == 0 {
		S = J
		T = q
		goto f
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		S = J
		T = q
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		S = J
		T = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	S = J
	T = q
	goto f
ap:
	ep = m.Env.PyObject_SetAttr(m, c, a9, j)
	a = m.M
	bj = ep
	goto L
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	ei = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[2])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if ba == Z {
		goto ap
	}
	ek = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, a9, j)
	a = m.M
	bj = ek
	goto L
I:
	switch l2 + -1 {
	case 0:
		aC = aw
		goto N
	case 1:
		goto aq
	default:
		goto ag
	}
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto e
J:
	d8 = m.G1
	d9 = Fn2001(m, l3, l1+l2<<2, b+64, b+88, l2, ax, d8+87399)
	a = m.M
	if d9 < 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aW != 0 {
		aA = aW
		goto ar
	}
	ea = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < aX {
		goto as
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	aA = aY
ar:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aZ != 0 {
		aB = aZ
		goto at
	}
	U = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	aB = U
at:
	if l2 != 0 {
		j = aB
		g = aA
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ec != 0 {
		j = aB
		g = aA
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 107542
	ed = m.G16
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, V+106922, b+32)
	a = m.M
	goto i
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aV + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	goto J
af:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aU + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	goto K
N:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a4 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	if aC != 0 {
		a7 = aC
		goto ay
	}
	eg = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < a5 {
		goto az
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = a5 + 1
az:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	a7 = a6
ay:
	Y = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	j = Y
	g = a7
	goto q
aq:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a3 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	aC = X
	goto N
ah:
	bb = G + 8549
	goto ai
aj:
	bc = 1
	goto ak
al:
	bd = G + 107542
	goto am
an:
	eq = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[3])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(er)+76))
	if bm == 0 {
		goto aC
	}
	es = m.G14
	et = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, c, bl, es)
	a = m.M
	bn = et
aD:
	bo = 0
	if bo <= bn {
		goto aE
	}
	e = bo
	f = 148
	goto a
aC:
	eu = m.G14
	ev = m.Env.PyObject_SetAttr(m, c, bl, eu)
	a = m.M
	bn = ev
	goto aD
aE:
	ew = m.G5
	if g != ew {
		goto aF
	}
	ex = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[4])))
	ey = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bq == 0 {
		goto aG
	}
	ez = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, j, bp)
	a = m.M
	y = ez
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if y != 0 {
		goto aI
	}
	o = 0
	p = 150
	goto c
b:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[5])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[6])))
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fl, aQ, fm)
	a = m.M
	if Q == cW {
		goto aJ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	v = Q
aL:
	fq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fr = m.G32
	if fq == fr {
		goto aM
	}
	c4 = b + 68
	H = 0
	R = v
	c5 = -2147483648
aN:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	E = Fn1906(m, R, c4, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	if H == c6 {
		goto r
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c7 {
		goto r
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c8
	if c8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c9 {
		goto O
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = da
	if da != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	if E == db {
		goto s
	}
	fs = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[7])))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(ft)+76))
	if dd == 0 {
		goto aO
	}
	fu = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, c, dc, E)
	a = m.M
	de = fu
aP:
	if 0 <= de {
		goto aQ
	}
	e = d
	f = 162
	goto a
t:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	d = 0
	goto b
aF:
	eS = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[8])))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eT)+76))
	if bL == 0 {
		goto aR
	}
	eU = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, g)
	a = m.M
	bM = eU
aS:
	bN = 0
	if bN <= bM {
		goto aT
	}
	e = bN
	f = 156
	goto a
aG:
	eA = m.Env.PyObject_GetAttr(m, j, bp)
	a = m.M
	y = eA
	goto aH
aI:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	eB = m.G5
	if y != eB {
		goto aU
	}
	bu = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[10])))
	z = Fn1903(m, eD, b+64, 1)
	a = m.M
	if z != 0 {
		goto aV
	}
	e = bt
	f = 151
	goto a
aU:
	eK = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[4])))
	eL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bC == 0 {
		goto aW
	}
	eM = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, j, bB)
	a = m.M
	r = eM
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	if r != 0 {
		goto aY
	}
	o = 0
	p = 154
	goto c
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[9])))
	n = Fn1904(m, z, eF)
	a = m.M
	if n == 0 {
		ao = z
		ap = 0
		aq = 151
		goto ao
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
	if K == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		goto Q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	eG = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[8])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(eH)+76))
	if bz == bx {
		goto aZ
	}
	eI = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, by, n)
	a = m.M
	bA = eI
a0:
	if 0 <= bA {
		d = n
		goto b
	}
	e = n
	f = 152
	goto a
aZ:
	eJ = m.Env.PyObject_SetAttr(m, c, by, n)
	a = m.M
	bA = eJ
	goto a0
aW:
	eN = m.Env.PyObject_GetAttr(m, j, bB)
	a = m.M
	r = eN
	goto aX
aY:
	eO = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[8])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if bE == 0 {
		goto a1
	}
	eQ = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, c, bD, r)
	a = m.M
	bF = eQ
a2:
	bG = 0
	if bG <= bF {
		goto a3
	}
	e = bG
	f = 154
	goto a
a1:
	eR = m.Env.PyObject_SetAttr(m, c, bD, r)
	a = m.M
	bF = eR
	goto a2
a3:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		d = bH
		goto b
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ == 0 {
		aP = r
		goto t
	}
	d = bH
	goto b
aR:
	eV = m.Env.PyObject_SetAttr(m, c, bK, g)
	a = m.M
	bM = eV
	goto aS
aT:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(L)+92))
	aE = eW
a4:
	A = *(*int32)(unsafe.Add(a, uint32(aE)))
	if A == 0 {
		goto a5
	}
	eX = m.G5
	if A != eX {
		goto a6
	}
a5:
	bO = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bO != 0 {
		aE = bO
		goto a4
	}
	aF = 0
	h = aF
	B = aF
	i = aF
a7:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bR + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	eZ = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[2])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if bT == 0 {
		goto a9
	}
	e1 = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	k = e1
ba:
	if k == 0 {
		goto R
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = m.G32
	if e3 == e4 {
		goto bb
	}
	N = g
	l = 0
	bY = b + 68
	bZ = -2147483648
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	e5 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[11])))
	if C == 0 {
		goto bd
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
be:
	O = m.Env.PyObject_Vectorcall(m, N, bY, bZ, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	if l == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto S
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	if b4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	if O == b9 {
		goto R
	}
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	if i == cc {
		goto w
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cd {
		goto w
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ce
	if ce != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if B == 0 {
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cf {
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	ad = 0
	if h == ad {
		d = ad
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		d = ad
		goto b
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci == 0 {
		aP = h
		goto t
	}
	d = ad
	goto b
a6:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bP + 1
bf:
	aG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bQ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bQ + 1
bg:
	eY = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	h = eY
	B = A
	i = aG
	goto a7
a9:
	e2 = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	k = e2
	goto ba
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae == 0 {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	if s == cn {
		goto z
	}
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	cq = *(*int32)(unsafe.Add(a, uint32(L)+88))
	e6 = m.G16
	af = 158
	if cq == 0 {
		u = af
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e6)))
	if D == t {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e7)+84))
	if cr&67108864 == 0 {
		goto bh
	}
	e8 = Fn2028(m, D, t)
	a = m.M
	aN = e8
W:
	if aN == 0 {
		u = af
		goto g
	}
A:
	aO = m.G1
	Fn1914(m, aO+84697, 158, aO+2217)
	a = m.M
	Fn2029(m, L, b+108, b+104, b+100)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fg)+76))
	if cx == 0 {
		goto bi
	}
	fh = m.G26
	fi = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, c, cw, fh)
	a = m.M
	cy = fi
bj:
	if 0 <= cy {
		goto bk
	}
	u = 161
g:
	cz = *(*int32)(unsafe.Add(a, uint32(L)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = B
	if ag == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	if i == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	P = 0
	if h == P {
		e = P
		f = u
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		e = P
		f = u
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		e = P
		f = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = P
	f = u
	goto a
R:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	s = aJ
	goto d
bb:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bU + 1
bl:
	bV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto X
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	N = ac
	l = aH
	bY = b + 64
	bZ = 1
	goto bc
bd:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	if l == aI {
		s = k
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		s = k
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		s = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = k
	goto d
bk:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == cI {
		goto E
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cJ {
		goto E
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cK
	if cK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cL
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aj == cL {
		goto F
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	cO = *(*int32)(unsafe.Add(a, uint32(L)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = B
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP
	if ak == cP {
		goto G
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cS {
		goto H
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cT
	if cT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	al = 0
	if h == al {
		d = al
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cU {
		d = al
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	if cV != 0 {
		d = al
		goto b
	}
	aP = h
	goto t
bh:
	e9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+84))
	if -1 < fa {
		goto h
	}
	if -1 < cr {
		goto h
	}
	fb = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if fb&1073741824 == 0 {
		goto h
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if fc&64 == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if aK == 0 {
		goto bn
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if cs < 1 {
		u = af
		goto g
	}
	aL = aK + 16
	ct = cs
bo:
	fd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fd == t {
		goto A
	}
	cu = ct + -1
	if cu == 0 {
		u = af
		goto g
	}
	aL = aL + 4
	ct = cu
	goto bo
h:
	ff = m.Env.PyErr_GivenExceptionMatches(m, D, t)
	a = m.M
	aN = ff
	goto W
bn:
	aM = D
bp:
	if aM == 0 {
		goto bq
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if cv != t {
		aM = cv
		goto bp
	}
	goto A
bq:
	fe = m.G23
	aN = base.B2i32(t == fe)
	goto W
bi:
	fj = m.G26
	fk = m.Env.PyObject_SetAttr(m, c, cw, fj)
	a = m.M
	cy = fk
	goto bj
s:
	o = d
	p = 162
	goto c
aJ:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto Y
	}
	fn = m.G20
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cZ, fo)
	a = m.M
	if fp != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto s
Y:
	aR = Fn1917(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	if aR == 0 {
		goto s
	}
	v = aR
	goto aL
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aM:
	am = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c0 + 1
bs:
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c1 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		goto Z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	c4 = b + 64
	H = am
	R = an
	c5 = 1
	goto aN
aO:
	fv = m.Env.PyObject_SetAttr(m, c, dc, E)
	a = m.M
	de = fv
	goto aP
aQ:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto aa
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dg
	if dg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aa:
	dh = 0
	F = m.Env.PyList_New(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	di = 163
	if F == dh {
		e = d
		f = di
		goto a
	}
	fw = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[12])))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fx)+76))
	if dk == 0 {
		goto bu
	}
	fy = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, c, dj, F)
	a = m.M
	dl = fy
bv:
	if dl < 0 {
		e = d
		f = di
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dm {
		goto ab
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dn
	if dn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = do + 1
bw:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, fB, b+64, int32(-2147483647), dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto ac
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	dt = 164
	if w == ds {
		o = d
		p = dt
		goto c
	}
	fC = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[14])))
	fD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if dv == 0 {
		goto bx
	}
	fE = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, w, du)
	a = m.M
	x = fE
by:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	if x == 0 {
		o = d
		p = dt
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dw {
		goto ad
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dx
	if dx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dy
	fG = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[15])))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(fH)+76))
	if dA == dy {
		goto bz
	}
	fI = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, c, dz, x)
	a = m.M
	dB = fI
bA:
	if 0 <= dB {
		goto bB
	}
	e = d
	f = 164
	goto a
bu:
	fz = m.Env.PyObject_SetAttr(m, c, dj, F)
	a = m.M
	dl = fz
	goto bv
bx:
	fF = m.Env.PyObject_GetAttr(m, w, du)
	a = m.M
	x = fF
	goto by
bz:
	fJ = m.Env.PyObject_SetAttr(m, c, dz, x)
	a = m.M
	dB = fJ
	goto bA
bB:
	dC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dC {
		goto ae
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dD
	if dD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dE
	fK = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[16])))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(fL)+76))
	if dG == dE {
		goto bC
	}
	fM = m.G5
	fN = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, c, dF, fM)
	a = m.M
	dH = fN
bD:
	if 0 <= dH {
		goto bE
	}
	e = d
	f = 165
	goto a
bC:
	fO = m.G5
	fP = m.Env.PyObject_SetAttr(m, c, dF, fO)
	a = m.M
	dH = fP
	goto bD
bE:
	fQ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[17])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(fR)+76))
	if dJ == 0 {
		goto bF
	}
	fS = m.G5
	fT = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, c, dI, fS)
	a = m.M
	dK = fT
bG:
	if 0 <= dK {
		goto bH
	}
	e = d
	f = 166
	goto a
bF:
	fU = m.G5
	fV = m.Env.PyObject_SetAttr(m, c, dI, fU)
	a = m.M
	dK = fV
	goto bG
bH:
	fW = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[18])))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(fX)+76))
	if dM == 0 {
		goto bI
	}
	fY = m.G14
	fZ = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, c, dL, fY)
	a = m.M
	dN = fZ
bJ:
	if 0 <= dN {
		goto bK
	}
	e = d
	f = 167
	goto a
bI:
	f0 = m.G14
	f1 = m.Env.PyObject_SetAttr(m, c, dL, f0)
	a = m.M
	dN = f1
	goto bJ
bK:
	dO = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < dP {
		I = d
		J = dO
		q = b
		goto M
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dP + 1
	I = d
	J = dQ
	q = b
	goto M
}
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, b, bg, eA, ay, bK, bh, bL, bi, bM, bj, bN, bk, bO, eB, eC int32
	var bl, bP, bm, bQ, bn, bR, bo, bS, az, eD, eE, eF, eG, eH, bT, bU int32
	var bp, bV, bq, eI, bW, bX, br, S, T, eJ, eK, eL, eM, bY, bZ, eN int32
	var b0, b1, b2, c, q, eO, b3, eP, eQ, U, b4, b5, eR, b6, eS, b7 int32
	var eT, b8, eU, eV, V, W, eW, eX, aA, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, bs, eY, eZ, af, ck, cl, aB, e0, e1, d, cm, cn int32
	var co, cp, bt, bu, bv, bw, X, e2, bx, w, e3, cq, by, cr, bz, cs int32
	var e4, x, y, z, e5, e6, e7, bA, e8, e9, fa, fb, fc, fd, fe, e int32
	var ff, fg, fh, aC, ct, cu, cv, fi, cw, fj, fk, cx, cy, cz, cA, cB int32
	var cC, fl, cD, fm, fn, cE, aD, cF, cG, cH, cI, cJ, Y, fo, bB, A int32
	var fp, cK, bC, cL, bD, cM, fq, B, C, D, fr, fs, cN, ft, cO, fu int32
	var fv, fw, fx, h, fy, fz, fA, aE, cP, cQ, cR, fB, cS, fC, fD, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, aF, fE, fF, aG, c3, c4, c5 int32
	var c6, fG, c7, fH, c8, fI, fJ, i, c9, fK, da, fL, db, fM, fN, Z int32
	var dc, fO, fP, aH, dd, de, df, dg, dh, di, dj, dk, dl, dm, fQ, fR int32
	var dn, do, dp, aI, fS, dq, bE, f, aJ, r, t, fT, fU, dr, fV, bF int32
	var ds, bG, dt, du, bH, bI, dv, dw, fW, fX, fY, dx, dy, dz, dA, dB int32
	var u, aK, dC, dD, fZ, dE, f0, dF, f1, f2, g, aL, dG, dH, f3, dI int32
	var f4, dJ, f5, f6, E, s, dK, dL, f7, f8, dM, aM, dN, f9, dO, ga int32
	var gb, gc, dP, aN, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, bJ, aa int32
	var ab, ac, ad, ae, F, d0, d1, ag, ah, ai, aj, ak, al, am, an, d2 int32
	var d3, ao, ap, aq, ar, as, at, au, aO, aP, aQ, aR, aS, aT, aU, d4 int32
	var d5, G, H, I, J, K, L, d6, d7, k, l, n, o, p, d8, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, d9, ea, N, O, P int32
	var Q, R, eb, ec, ed, ee, ef, eg, j, v, a7, eh, ei, a8, ej, ek int32
	var a9, el, em, ba, en, eo, av, bb, gd, ge, gf, bc, ep, eq, bd, er int32
	var es, be, et, eu, bf, ev, ew, ex, aw, ax int32
	var ey, gg, gh int64
	_, _ = eF, gf
	ez = m.G0
	b = ez - 112
	m.G0 = b
	ey = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ey
	bg = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eA
	gg = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gh
	if l3 == 0 {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto e
	}
	if ay == 0 {
		goto H
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 79095
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 29282
	eD = m.G16
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, az+106922, b)
	a = m.M
f:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd == 0 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < er {
		goto n
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = es
	if es != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
n:
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if be == 0 {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < et {
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eu
	if eu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bf == 0 {
		goto p
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ev {
		goto p
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ew
	if ew != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
p:
	ex = m.G1
	Fn2071(m, ex+78995, 447, ex+2406)
	a = m.M
	aw = b
	ax = 0
g:
	m.G0 = aw + 112
	return ax
e:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bc == 0 {
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ep {
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eq
	if eq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb + 79095
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb + 29282
	gd = m.G16
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, bb+106922, b+32)
	a = m.M
	goto e
as:
	av = T + 2
	goto b
at:
	av = T + 3
	goto b
h:
	eN = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[22])))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b3 == 0 {
		goto au
	}
	eP = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, q, b0)
	a = m.M
	U = eP
av:
	if U != 0 {
		goto aw
	}
	bu = 0
	bv = 453
L:
	bw = 0
	k = bu
	l = bv
	n = bw
	o = bw
	p = bw
a:
	d8 = m.G1
	Fn2071(m, d8+78995, l, d8+2406)
	a = m.M
	aV = k
	aW = b
	aX = 0
	aY = n
	aZ = o
	a0 = p
M:
	if a0 == 0 {
		N = aV
		O = aW
		P = aX
		Q = aY
		R = aZ
		goto q
	}
	a1 = aV
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
	a6 = a0
ax:
	d9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d9 {
		N = a1
		O = a2
		P = a3
		Q = a4
		R = a5
		goto q
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ea
	if ea != 0 {
		N = a1
		O = a2
		P = a3
		Q = a4
		R = a5
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	N = a1
	O = a2
	P = a3
	Q = a4
	R = a5
q:
	if R == 0 {
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eb {
		goto r
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ec
	if ec != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if Q == 0 {
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ed {
		goto s
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ee
	if ee != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	if N == 0 {
		j = O
		v = P
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ef {
		j = O
		v = P
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eg
	if eg != 0 {
		j = O
		v = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	j = O
	v = P
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if a7 == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if a8 == 0 {
		goto u
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ej {
		goto u
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ek
	if ek != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+104))
	if a9 == 0 {
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < el {
		goto v
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = em
	if em != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
v:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if ba == 0 {
		aw = j
		ax = v
		goto g
	}
	en = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < en {
		aw = j
		ax = v
		goto g
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eo
	if eo != 0 {
		aw = j
		ax = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aw = j
	ax = v
	goto g
N:
	bT = 0
	bU = (bT - l2) & 3
	if bU == bT {
		br = l2
		goto ay
	}
	bp = b + 96 + l2<<2
	bV = bU
	bq = l2
az:
	eI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if eI == 0 {
		av = bq
		goto b
	}
	bW = bq + 1
	bX = bV + -1
	if bX != 0 {
		bp = bp + 4
		bV = bX
		bq = bW
		goto az
	}
	br = bW
ay:
	if uint32(l2+-1) < 3 {
		goto h
	}
	S = b + 96 + br<<2
	T = br
aA:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if eJ == 0 {
		av = T
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if eK != 0 {
		goto aB
	}
	av = T + 1
	goto b
ap:
	eG = m.G1
	eH = Fn2161(m, l3, bK, b+64, b+96, l2, ay, eG+79095)
	a = m.M
	if eH < 0 {
		goto e
	}
	goto N
H:
	if l2 != 4 {
		goto ar
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bQ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bR + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bS + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	goto h
I:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bO + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	eB = m.G1
	eC = Fn2161(m, l3, bK, b+64, b+96, l2, ay, eB+79095)
	a = m.M
	if eC < 0 {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto N
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bN {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bN + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	goto I
K:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bM {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bM + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	goto J
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bL + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	goto K
aB:
	eL = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if eL == 0 {
		goto as
	}
	eM = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if eM == 0 {
		goto at
	}
	bY = 4
	bZ = T + bY
	if bZ != bY {
		S = S + 16
		T = bZ
		goto aA
	}
	goto h
au:
	eQ = m.Env.PyObject_GetAttr(m, q, b0)
	a = m.M
	U = eQ
	goto av
i:
	if I == 0 {
		k = G
		l = H
		n = J
		o = K
		p = L
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		k = G
		l = H
		n = J
		o = K
		p = L
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		k = G
		l = H
		n = J
		o = K
		p = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = G
	l = H
	n = J
	o = K
	p = L
	goto a
O:
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d4 {
		G = aP
		H = aQ
		I = aR
		J = aS
		K = aT
		L = aU
		goto i
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d5
	if d5 != 0 {
		G = aP
		H = aQ
		I = aR
		J = aS
		K = aT
		L = aU
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	G = aP
	H = aQ
	I = aR
	J = aS
	K = aT
	L = aU
	goto i
j:
	if ao == 0 {
		G = ap
		H = aq
		I = ar
		J = as
		K = at
		L = au
		goto i
	}
	aO = ao
	aP = ap
	aQ = aq
	aR = ar
	aS = as
	aT = at
	aU = au
	goto O
w:
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		ao = ag
		ap = ah
		aq = aj
		ar = ak
		as = al
		at = am
		au = an
		goto j
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		ao = ag
		ap = ah
		aq = aj
		ar = ak
		as = al
		at = am
		au = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	ao = ag
	ap = ah
	aq = aj
	ar = ak
	as = al
	at = am
	au = an
	goto j
aK:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+92))
	bx = e2
aL:
	w = *(*int32)(unsafe.Add(a, uint32(bx)))
	if w == 0 {
		goto aM
	}
	e3 = m.G5
	if w != e3 {
		goto aN
	}
aM:
	cq = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if cq != 0 {
		bx = cq
		goto aL
	}
	by = 0
	x = by
	y = by
	z = by
aO:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = m.G11
	e7 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[23])))
	if e5 != e6 {
		goto aP
	}
	e8 = Fn2183(m, d, bA)
	a = m.M
	e = e8
P:
	if e != 0 {
		goto aQ
	}
	ff = m.G19
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = Fn2206(m, X, fg)
	a = m.M
	if fh == 0 {
		goto aR
	}
	aC = *(*int32)(unsafe.Add(a, uint32(X)+88))
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = ct
	if aC == ct {
		goto x
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cu {
		goto x
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cv
	if cv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
x:
	fi = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < cw {
		goto aS
	}
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(fj))) = cw + 1
aS:
	Fn2180(m, X, x, y, z)
	a = m.M
	fk = m.G5
	cT = fk
	cU = 0
aT:
	cV = 0
	a1 = cV
	a2 = b
	a3 = cT
	a4 = cV
	a5 = cU
	a6 = d
	goto ax
aw:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	eR = m.G5
	if U != eR {
		goto aU
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
aV:
	eS = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[24])))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if b8 == 0 {
		goto aW
	}
	eU = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	V = eU
aX:
	if V != 0 {
		goto aY
	}
	W = 0
	ag = W
	ah = W
	ai = c
	aj = 454
	ak = W
	al = W
	am = W
	an = W
	goto w
aU:
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ci {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ci + 1
aZ:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
a0:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = m.Env.PyObject_VectorcallMethod(m, eZ, b+64, int32(-2147483647), bs)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if af != 0 {
		goto a1
	}
	aB = 0
	aO = q
	aP = aB
	aQ = 463
	aR = aB
	aS = aB
	aT = aB
	aU = bs
	goto O
aW:
	eV = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	V = eV
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, eX, b+64, int32(-2147483644), int32(0))
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	if aA == 0 {
		bu = 0
		bv = 454
		goto L
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cg {
		j = b
		v = cf
		goto c
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg + 1
	j = b
	v = ch
	goto c
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	d = m.Env.PyObject_VectorcallMethod(m, e1, b+64, int32(-2147483645), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	bt = 0
	if d != 0 {
		goto aK
	}
	bu = bt
	bv = 463
	goto L
aN:
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cr + 1
a2:
	bz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cs {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cs + 1
a3:
	e4 = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = bz
	y = w
	z = e4
	goto aO
aP:
	e9 = m.G5
	if bA == e9 {
		fa = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		fb = Fn2184(m, d, fa)
		a = m.M
		e = fb
		goto P
	}
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fe = m.Env.PyObject_VectorcallMethod(m, fd, b+64, int32(-2147483646), int32(0))
	a = m.M
	e = fe
	goto P
a4:
	c5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c5 {
		goto X
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c6
	if c6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
X:
	fG = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[29])))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if c8 == 0 {
		goto a5
	}
	fI = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, c, c7)
	a = m.M
	i = fI
a6:
	if i != 0 {
		goto a7
	}
	k = aF
	l = 479
	n = h
	o = e
	p = d
	goto a
a8:
	Fn2180(m, Y, B, C, D)
	a = m.M
	k = bt
	l = 474
	n = 0
	o = e
	p = d
	goto a
a9:
	if B == 0 {
		goto y
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		goto y
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cY {
		goto z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cZ
	if cZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if D == 0 {
		goto A
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto A
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
ba:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, fF, b+64, int32(-2147483647), aF)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto Y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	if c4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if aG != 0 {
		goto a4
	}
	k = aF
	l = 478
	n = h
	o = e
	p = d
	goto a
k:
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	bB = fo
bb:
	A = *(*int32)(unsafe.Add(a, uint32(bB)))
	if A == 0 {
		goto bc
	}
	fp = m.G5
	if A != fp {
		goto bd
	}
bc:
	cK = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if cK != 0 {
		bB = cK
		goto bb
	}
	bC = 0
	B = bC
	C = bC
	D = bC
be:
	fr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fs = m.G11
	if fr != fs {
		goto bf
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cN <= ft>>1 {
		goto bg
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cO
	fu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+cO<<2)))
	h = fv
Z:
	if h != 0 {
		goto a9
	}
	fy = m.G19
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = Fn2206(m, Y, fz)
	a = m.M
	if fA == 0 {
		goto a8
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+88)) = cP
	if aE == cP {
		goto B
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	fB = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < cS {
		goto bh
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = cS + 1
bh:
	Fn2180(m, Y, B, C, D)
	a = m.M
	fD = m.G5
	cT = fD
	cU = e
	goto aT
bi:
	cI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cI {
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cJ
	if cJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto k
aR:
	Fn2180(m, X, x, y, z)
	a = m.M
	cH = 0
	k = bt
	l = 467
	n = cH
	o = cH
	p = d
	goto a
aQ:
	if x == 0 {
		goto C
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if y == 0 {
		goto D
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cz {
		goto D
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cA
	if cA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if z == 0 {
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	fl = m.G5
	if e == fl {
		goto k
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cE = 0
	aD = m.Env.PyObject_VectorcallMethod(m, fn, b+64, int32(-2147483645), cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aD != 0 {
		goto bi
	}
	k = 0
	l = 472
	n = cE
	o = e
	p = d
	goto a
bd:
	cL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cL + 1
bk:
	bD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cM {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cM + 1
bl:
	fq = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	B = bD
	C = A
	D = fq
	goto be
bf:
	fx = Fn2215(m, d)
	a = m.M
	h = fx
	goto Z
bg:
	fw = Fn2214(m, d)
	a = m.M
	h = fw
	goto Z
a5:
	fJ = m.Env.PyObject_GetAttr(m, c, c7)
	a = m.M
	i = fJ
	goto a6
a7:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c9 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c9 + 1
bm:
	fK = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[32])))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if db == 0 {
		goto bn
	}
	fM = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c, da)
	a = m.M
	Z = fM
bo:
	if Z != 0 {
		goto bp
	}
	dc = 0
	ag = i
	ah = dc
	ai = i
	aj = 479
	ak = dc
	al = h
	am = e
	an = d
	goto w
bn:
	fN = m.Env.PyObject_GetAttr(m, c, da)
	a = m.M
	Z = fN
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aH = m.Env.PyObject_VectorcallMethod(m, fP, b+64, int32(-2147483645), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dd {
		goto ab
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = de
	if de != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dh {
		goto ad
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	dj = 0
	if aH == 0 {
		k = dj
		l = 479
		n = h
		o = e
		p = d
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dk {
		goto ae
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dl
	if dl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ae:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fQ = m.G11
	if dm == fQ {
		goto bq
	}
	fR = m.G13
	if dm != fR {
		goto br
	}
bq:
	dn = 0
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		bE = dn
		f = d
		aJ = dn
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = do + 1
	dp = 0
	bE = dp
	f = d
	aJ = dp
af:
	r = 0
	t = bE
F:
	if aJ != 0 {
		goto bs
	}
	fT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fU = m.G11
	dr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fT != fU {
		goto bt
	}
	if dr <= t {
		goto l
	}
	fV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(fV+t<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ds < 1073741824 {
		du = ds
		bH = bF
		goto ag
	}
	bI = bF
ah:
	u = bI
	aK = t + 1
bu:
	if r == 0 {
		goto G
	}
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	fZ = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[34])))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if dF == 0 {
		goto bv
	}
	f1 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	g = f1
bw:
	aL = 482
	dG = 0
	if g != 0 {
		goto bx
	}
	dH = 0
	aa = dH
	ab = u
	ac = dH
	ad = aL
	ae = dG
	F = f
m:
	d0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d0 {
		goto ai
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d1
	if d1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	if ac == 0 {
		ao = aa
		ap = ab
		aq = ad
		ar = ae
		as = h
		at = e
		au = d
		goto j
	}
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	al = h
	am = e
	an = d
	goto w
aj:
	bJ = 0
	aa = bJ
	ab = dX
	ac = bJ
	ad = dY
	ae = bJ
	F = dZ
	goto m
br:
	aI = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aI == 0 {
		k = dj
		l = 481
		n = h
		o = e
		p = d
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(fS)+112))
	if dq != 0 {
		bE = -1
		f = aI
		aJ = dq
		goto af
	}
	dX = 0
	dY = 481
	dZ = aI
	goto aj
l:
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		goto ak
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dy
	if dy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	dz = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < dA {
		aV = r
		aW = b
		aX = dz
		aY = h
		aZ = e
		a0 = d
		goto M
	}
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(dB))) = dA + 1
	aV = r
	aW = b
	aX = dB
	aY = h
	aZ = e
	a0 = d
	goto M
bs:
	dv = m.T0[aJ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if dv != 0 {
		u = dv
		aK = t
		goto bu
	}
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto l
	}
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = Fn2093(m, dw, fX)
	a = m.M
	if fY != 0 {
		goto by
	}
	dX = r
	dY = 481
	dZ = f
	goto aj
ag:
	*(*int32)(unsafe.Add(a, uint32(bH))) = du + 1
	bI = bH
	goto ah
bt:
	if dr <= t {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f+16+t<<2)))
	dt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dt {
		bI = bG
		goto ah
	}
	du = dt
	bH = bG
	goto ag
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bv:
	f2 = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	g = f2
	goto bw
bx:
	f3 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[32])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if dJ == 0 {
		goto bz
	}
	f5 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, dI)
	a = m.M
	E = f5
bA:
	if E != 0 {
		goto bB
	}
	aa = g
	ab = u
	ac = 0
	ad = aL
	ae = dG
	F = f
	goto m
bz:
	f6 = m.Env.PyObject_GetAttr(m, c, dI)
	a = m.M
	E = f6
	goto bA
bB:
	s = Fn2182(m, E, u, 0)
	a = m.M
	if s == 0 {
		aa = g
		ab = u
		ac = 0
		ad = aL
		ae = E
		F = f
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		goto al
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	if dL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f8 = m.G11
	if f7 != f8 {
		goto bC
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dM <= aM {
		goto am
	}
	if aM <= dM>>1 {
		goto am
	}
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dN + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aM + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(f9+aM<<2))) = s
d:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		goto an
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dU
	if dU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dV {
		r = u
		t = aK
		goto F
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dW
	if dW != 0 {
		r = u
		t = aK
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	r = u
	t = aK
	goto F
bE:
	dR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dR {
		goto d
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dS
	if dS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto d
ao:
	aa = g
	ab = u
	ac = s
	ad = aL
	ae = dQ
	F = f
	goto m
bC:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	dP = 0
	aN = m.Env.PyObject_VectorcallMethod(m, gc, b+64, int32(-2147483646), dP)
	a = m.M
	if aN != 0 {
		goto bE
	}
	dQ = dP
	goto ao
am:
	dO = 0
	ga = m.Env.PyList_Append(m, g, s)
	a = m.M
	if ga < dO {
		dQ = dO
		goto ao
	}
	goto d
	goto d
}
func Fn3870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn4035(m *base.Module, l0 int32) int32 {
	a := m.M
	var eg, b, eh, bc, ei, ej, ek, bd, be, al, aE, bf, bg, bh, bi, bj int32
	var bk, aF, el, em, en, eo, aG, bl, aH, bm, ep, bn, aI, eq, bo, er int32
	var bp, bq, br, bs, bt, bu, bv, aJ, s, ab, bw, bx, aK, es, et, Q int32
	var am, y, eu, ev, by, bz, ew, bA, bB, aL, ac, ex, ey, aM, an, aN int32
	var aO, ao, ap, aP, aq, aQ, aR, ez, eA, bC, bD, ar, eB, as, bE, bF int32
	var eC, bG, bH, eD, bI, bJ, eE, bK, bL, bM, aS, eF, eG, eH, bN, eI int32
	var bO, ad, bP, bQ, bR, bS, eJ, eK, aT, eL, eM, eN, bT, bU, bV, bW int32
	var bX, bY, bZ, eO, eP, eQ, eR, eS, aU, eT, eU, eV, eW, aV, eX, eY int32
	var b0, eZ, e0, e1, e2, e3, e4, e5, b1, e6, b2, e7, z, b3, e8, b4 int32
	var R, b5, e9, fa, fb, b6, b7, b8, b9, ca, cb, fc, t, cc, cd, at int32
	var ce, S, cf, fd, fe, ff, cg, ch, T, ci, fg, fh, fi, cj, ck, cl int32
	var cm, cn, fj, co, fk, A, cp, fl, cq, U, cr, fm, fn, fo, cs, ct int32
	var cu, cv, cw, fp, cx, fq, B, cy, fr, cz, V, cA, fs, ft, fu, cB int32
	var cC, cD, cE, cF, fv, cG, fw, C, cH, fx, fy, W, cI, cJ, fz, fA int32
	var fB, cK, cL, cM, cN, cO, fC, ae, fD, D, cP, fE, cQ, X, cR, fF int32
	var fG, fH, cS, cT, cU, cV, cW, fI, fJ, af, fK, fL, Y, cX, cY, au int32
	var cZ, fM, fN, fO, c0, c1, fP, fQ, Z, c2, q, c3, c4, c5, f, aW int32
	var c6, c7, g, ag, aX, c8, fR, fS, e, aY, c9, fT, fU, da, db, aZ int32
	var p, dc, r, dd, de, fV, fW, fX, df, dg, fY, fZ, f0, dh, di, f1 int32
	var f2, f3, dj, dk, f4, f5, f6, dl, ah, f7, f8, f9, ga, u, gb, gc int32
	var ai, gd, ge, gf, dm, gg, gh, dn, do, dp, dq, v, dr, a0, ds, gi int32
	var gj, gk, aj, gl, gm, gn, gp, w, gq, ak, gr, gs, gt, dt, gu, gv int32
	var du, dv, dw, dx, gw, gx, x, dy, gy, dz, dA, dB, dC, gz, gA, gB int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, aa, dL, dM, gC, gD, gE, dN, dO int32
	var dP, dQ, dR, a1, E, F, G, H, a2, I, J, a3, a4, a5, av, i int32
	var j, h, k, l, n, o, dS, dT, aw, ax, ay, az, aA, aB, dU, dV int32
	var K, L, N, O, P, dW, dX, dY, dZ, d0, d1, aC, d2, d3, d4, a6 int32
	var a7, d5, d6, gF, gG, gH, a8, a9, d7, d8, d9, ea, c, d, gI, eb int32
	var gJ, gK, ba, ec, aD, gL, ed, ee, gM, gN, gO, gP, gQ, gR, ef, bb int32
	var gS int64
	_, _, _, _, _ = ep, gb, gc, gq, gy
	eg = m.G0
	b = eg - 256
	m.G0 = b
	eh = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[36])))
	if bc == 0 {
		goto W
	}
	if bc != l0 {
		goto X
	}
	bb = 0
o:
	m.G0 = b + 256
	return bb
W:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bd {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bd + 1
Y:
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[36]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[37]))) = al
	aE = 0
	if al != 0 {
		goto Z
	}
	c = aE
	d = 1
a:
	gI = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[36])))
	if eb == 0 {
		goto aa
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[37])))
	if c^1|base.B2i32(gK == 0) != 0 {
		aD = eb
		goto ab
	}
	ba = m.G1
	Fn4052(m, ba+75335, d, ba+2928)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[36])))
	if ec == 0 {
		goto d
	}
	aD = ec
ab:
	gL = m.G1
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[36]))) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ed {
		goto d
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ee
	if ee != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
d:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[36])))
	if gR != 0 {
		goto ac
	}
	ef = -1
ad:
	bb = ef
	goto o
X:
	ei = m.G1
	ej = m.G6
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	m.Env.PyErr_SetString(m, ek, ei+105890)
	a = m.M
	bb = -1
	goto o
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bf {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bf + 1
ae:
	bg = m.G1
	bh = m.Env.PyImport_AddModuleRef(m, bg+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[38]))) = bh
	if bh == 0 {
		c = aE
		d = 1
		goto a
	}
	bi = m.G1
	bj = m.Env.PyImport_AddModuleRef(m, bi+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[39]))) = bj
	if bj == 0 {
		c = aE
		d = 1
		goto a
	}
	bk = 0
	aF = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[36])))
	em = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[38])))
	en = m.Env.PyObject_SetAttrString(m, el, aF+88690, em)
	a = m.M
	if !(bk <= en) {
		c = bk
		d = 1
		goto a
	}
	eo = m.G7
	aG = *(*int32)(unsafe.Add(a, uint32(eo)))
	if aG&-65536 == 51314688 {
		goto af
	}
	bl = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aG) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aG)>>(uint(bl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH + 75340
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH + 58180
	bm = b + 48
	ep = m.Env.PyOS_snprintf(m, bm, int32(200), aH+79676, b+bl)
	a = m.M
	bn = 1
	aI = 0
	eq = m.Env.PyErr_WarnEx(m, aI, bm, bn)
	a = m.M
	if eq < aI {
		c = aI
		d = bn
		goto a
	}
af:
	bo = 0
	er = m.G1
	bp = m.Env.PyTuple_New(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[40]))) = bp
	if bp == 0 {
		c = bo
		d = 1
		goto a
	}
	bq = 0
	br = m.G1
	bs = m.Env.PyBytes_FromStringAndSize(m, br+107542, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[41]))) = bs
	if bs == 0 {
		c = bq
		d = 1
		goto a
	}
	bt = 0
	bu = m.G1
	bv = m.Env.PyUnicode_FromStringAndSize(m, bu+107542, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[42]))) = bv
	if bv == 0 {
		c = bt
		d = 1
		goto a
	}
	aJ = 0
	s = m.Env.PyBytes_FromStringAndSize(m, aJ, int32(1723))
	a = m.M
	if s == aJ {
		c = aJ
		d = 1
		goto a
	}
	ab = s + 16
	bw = 0
	bx = bw
	aK = bw
ag:
	es = m.G1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es+312048+aK))))
	Q = bx
	am = et | 65280
	y = aK + 1
ah:
	if am&1 == 0 {
		goto ai
	}
	eu = m.G1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+312048+y))))
	*(*uint8)(unsafe.Add(a, uint32(ab+Q))) = uint8(ev)
	by = 1
	ao = Q + by
	ap = y + by
aj:
	if 1723 <= uint32(ao) {
		goto ak
	}
	if am&512 == 0 {
		bx = ao
		aK = ap
		goto ag
	}
	Q = ao
	am = int32(uint32(am) >> 1)
	y = ap
	goto ah
ak:
	if ap != 1150 {
		goto al
	}
	aP = 0
	aq = aP
	aQ = aP
	aR = aP
am:
	ez = m.G1
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez+311760+aq))))
	bC = eA & 1023
	bD = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, ab+aQ, bC, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	if ar == bD {
		as = ar
		goto p
	}
	if uint32(aR) < 11 {
		as = ar
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	as = eB
p:
	if as != 0 {
		goto an
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto h
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	c = 0
	d = 1
	goto a
ai:
	bz = y + 2
	ew = m.G1
	bA = ew + 312048 + y
	bB = int32(*(*int8)(unsafe.Add(a, uint32(bA))))
	aL = bB & 255
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bA+1))))
	if bB <= -1 {
		goto ao
	}
	aM = bz
	an = ac
	aN = aL
q:
	aO = an + 3
	if aO == 0 {
		goto ap
	}
	base.MemoryCopy(m, ab+Q, ab+(Q-(aN+an))+-3, aO)
ap:
	ao = aO + Q
	ap = aM
	goto aj
ao:
	if !(base.I32_extend8_s(ac) < 0) {
		aM = bz
		an = ac & 31
		aN = ac<<2&384 + aL
		goto q
	}
	ex = m.G1
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+312048+y+2))))
	aM = y + 3
	an = ey
	aN = ac<<7&16256 + aL
	goto q
r:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = d9
	d = ea
	goto a
al:
	gF = m.G1
	gG = m.G6
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	m.Env.PyErr_SetString(m, gH, gF+78180)
	a = m.M
	a8 = 0
	a9 = 1
	d7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d7 {
		c = a8
		d = a9
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d8
	if d8 != 0 {
		c = a8
		d = a9
		goto a
	}
	d9 = a8
	ea = a9
	goto r
aq:
	eD = m.G1
	bI = ab + bG
	bJ = m.Env.PyBytes_FromStringAndSize(m, bI, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[43]))) = bJ
	if bJ == 0 {
		goto s
	}
	eE = m.G1
	bK = m.Env.PyBytes_FromStringAndSize(m, bI+29, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[44]))) = bK
	if bK == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto t
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	aS = 108
ar:
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF+942788+aS)))
	eH = m.Env.PyObject_Hash(m, eG)
	a = m.M
	if eH == -1 {
		goto h
	}
	bN = aS + 4
	if bN != 396 {
		aS = bN
		goto ar
	}
	eI = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = eI
	bO = 1
	ad = m.Env.PyTuple_Pack(m, bO, b)
	a = m.M
	if ad == 0 {
		goto as
	}
	bP = m.G1
	bQ = Fn4036(m, 0, bP+765152, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[45]))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bR {
		aT = bQ
		goto at
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bS
	if bS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
au:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[45])))
	aT = eK
at:
	if aT != 0 {
		bT = aT
		goto u
	}
as:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto av
	}
	c = 1
	d = bO
	goto a
an:
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(eC+942788+aq+108))) = as
	bG = aQ + bC
	bH = aR + 1
	if bH != 70 {
		aq = aq + 4
		aQ = bG
		aR = bH
		goto am
	}
	goto aq
s:
	a6 = 0
	a7 = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		c = a6
		d = a7
		goto a
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 == 0 {
		d9 = a6
		ea = a7
		goto r
	}
	c = a6
	d = a7
	goto a
u:
	bU = m.G1
	bV = 0
	bW = Fn4036(m, bT, bU+765240, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[46]))) = bW
	if bW == bV {
		goto aw
	}
	bX = m.G1
	bY = 0
	bZ = Fn4036(m, bY, bX+765260, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[47]))) = bZ
	if bZ != 0 {
		goto ax
	}
aw:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO != 0 {
		goto c
	}
ax:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP != 0 {
		goto c
	}
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ != 0 {
		goto c
	}
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[48])))
	if eS == 0 {
		goto ay
	}
	aU = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[36])))
	eU = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[49])))
	eV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[50])))
	eW = m.Env.PyObject_SetAttr(m, eT, eU, eV)
	a = m.M
	if eW < 0 {
		goto c
	}
ay:
	aV = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aV == 0 {
		goto c
	}
	eX = m.G1
	eY = m.Env.PyDict_GetItemString(m, aV, eX+75340)
	a = m.M
	if eY != 0 {
		goto az
	}
	b0 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[36])))
	e0 = m.Env.PyDict_SetItemString(m, aV, b0+75340, eZ)
	a = m.M
	if e0 < 0 {
		goto c
	}
az:
	e1 = Fn4037(m)
	a = m.M
	if e1 < 0 {
		goto c
	}
	e2 = Fn4038(m)
	a = m.M
	if e2 < 0 {
		goto c
	}
	e3 = Fn4039(m)
	a = m.M
	if e3 < 0 {
		goto c
	}
	e4 = Fn4040(m)
	a = m.M
	if e4 < 0 {
		goto c
	}
	e5 = Fn4041(m)
	a = m.M
	if e5 < 0 {
		goto c
	}
	b1 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	b2 = 1
	e7 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[52])))
	z = Fn4042(m, e7, b+48, b2)
	a = m.M
	if z != 0 {
		goto aA
	}
	c = 1
	d = b2
	goto a
av:
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[45])))
	bT = eN
	goto u
c:
	d4 = 1
	c = d4
	d = d4
	goto a
aA:
	b3 = 1
	e8 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[51])))
	R = Fn4043(m, z, b4)
	a = m.M
	if R == 0 {
		I = b3
		J = z
		goto e
	}
	b5 = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[37])))
	fb = m.Env.PyDict_SetItem(m, fa, b4, R)
	a = m.M
	if fb < b5 {
		E = b3
		F = z
		G = b5
		H = R
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	ca = m.G1
	gS = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gS
	cb = 2
	fc = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[54])))
	t = Fn4042(m, fc, b+48, cb)
	a = m.M
	if t != 0 {
		goto aB
	}
	c = 1
	d = cb
	goto a
g:
	if K == 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dW {
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dX
	if dX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	if P == 0 {
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dY {
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	if dZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	if O == 0 {
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d0 {
		goto k
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d1
	if d1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	aC = 1
	if N == 0 {
		c = aC
		d = L
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d2 {
		c = aC
		d = L
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d3
	if d3 != 0 {
		c = aC
		d = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = aC
	d = L
	goto a
x:
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		K = aw
		L = ax
		N = ay
		O = aA
		P = aB
		goto g
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		K = aw
		L = ax
		N = ay
		O = aA
		P = aB
		goto g
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	K = aw
	L = ax
	N = ay
	O = aA
	P = aB
	goto g
b:
	dS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dS {
		goto y
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dT
	if dT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if l == 0 {
		K = i
		L = j
		N = k
		O = n
		P = o
		goto g
	}
	aw = i
	ax = j
	ay = k
	az = l
	aA = n
	aB = o
	goto x
l:
	av = 0
	i = av
	j = a3
	h = a4
	k = a5
	l = av
	n = av
	o = av
	goto b
e:
	a3 = I
	a4 = J
	a5 = 0
	goto l
f:
	a2 = 0
	i = a2
	j = E
	h = F
	k = G
	l = H
	n = a2
	o = a2
	goto b
aB:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[55])))
	at = 2
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[53])))
	S = Fn4043(m, t, ce)
	a = m.M
	if S == 0 {
		I = at
		J = t
		goto e
	}
	cf = 0
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[37])))
	ff = m.Env.PyDict_SetItem(m, fe, ce, S)
	a = m.M
	if ff < cf {
		E = at
		F = t
		G = cf
		H = S
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	T = Fn4043(m, t, cd)
	a = m.M
	if T == 0 {
		I = at
		J = t
		goto e
	}
	ci = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[37])))
	fi = m.Env.PyDict_SetItem(m, fh, cd, T)
	a = m.M
	if fi < ci {
		E = at
		F = t
		G = ci
		H = T
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto A
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto B
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	cn = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fj
	co = 1
	fk = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[57])))
	A = Fn4042(m, fk, b+48, co)
	a = m.M
	if A == 0 {
		c = co
		d = 4
		goto a
	}
	cp = 4
	fl = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[56])))
	U = Fn4043(m, A, cq)
	a = m.M
	if U == 0 {
		I = cp
		J = A
		goto e
	}
	cr = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[37])))
	fo = m.Env.PyDict_SetItem(m, fn, cq, U)
	a = m.M
	if fo < cr {
		E = cp
		F = A
		G = cr
		H = U
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cs {
		goto C
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	if ct != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	cu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cu {
		goto D
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cv
	if cv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	cw = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fp
	cx = 1
	fq = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[59])))
	B = Fn4042(m, fq, b+48, cx)
	a = m.M
	if B == 0 {
		c = cx
		d = 5
		goto a
	}
	cy = 5
	fr = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[58])))
	V = Fn4043(m, B, cz)
	a = m.M
	if V == 0 {
		I = cy
		J = B
		goto e
	}
	cA = 0
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[37])))
	fu = m.Env.PyDict_SetItem(m, ft, cz, V)
	a = m.M
	if fu < cA {
		E = cy
		F = B
		G = cA
		H = V
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	cF = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fv
	cG = 1
	fw = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[61])))
	C = Fn4042(m, fw, b+48, cG)
	a = m.M
	if C == 0 {
		c = cG
		d = 6
		goto a
	}
	cH = 6
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[60])))
	W = Fn4043(m, C, fy)
	a = m.M
	if W == 0 {
		I = cH
		J = C
		goto e
	}
	cI = 0
	cJ = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[37])))
	fA = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[62])))
	fB = m.Env.PyDict_SetItem(m, fz, fA, W)
	a = m.M
	if fB < cI {
		E = cH
		F = C
		G = cI
		H = W
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		goto H
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	cO = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	ae = 1
	fD = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[64])))
	D = Fn4042(m, fD, b+48, ae)
	a = m.M
	if D == 0 {
		c = ae
		d = 7
		goto a
	}
	cP = 7
	fE = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[63])))
	X = Fn4043(m, D, cQ)
	a = m.M
	if X == 0 {
		I = cP
		J = D
		goto e
	}
	cR = 0
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[37])))
	fH = m.Env.PyDict_SetItem(m, fG, cQ, X)
	a = m.M
	if fH < cR {
		E = cP
		F = D
		G = cR
		H = X
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cS {
		goto I
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cT
	if cT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto J
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	cW = 9
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[63])))
	af = Fn4044(m, fJ)
	a = m.M
	if af == 0 {
		c = ae
		d = cW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fL
	Y = Fn4045(m, af, b+52, -2147483647)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cX {
		goto K
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cY
	if cY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	if Y == 0 {
		c = ae
		d = cW
		goto a
	}
	au = 0
	cZ = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[37])))
	fN = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[65])))
	fO = m.Env.PyDict_SetItem(m, fM, fN, Y)
	a = m.M
	if !(au <= fO) {
		a3 = 9
		a4 = Y
		a5 = au
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c0 {
		goto L
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c1
	if c1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
L:
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[62])))
	Z = Fn4044(m, fQ)
	a = m.M
	if Z == 0 {
		c = ae
		d = 12
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	c2 = 12
	q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if q == 0 {
		a3 = c2
		a4 = Z
		a5 = au
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c5 + 1
aC:
	f = Fn4046(m, q)
	a = m.M
	if f == 0 {
		aW = 0
		i = q
		j = c2
		h = q
		k = au
		l = aW
		n = aW
		o = aW
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto N
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	g = Fn4047(m, f)
	a = m.M
	if g != 0 {
		goto aD
	}
	dP = q
	dQ = 12
	dR = f
aE:
	a1 = 0
	aw = dP
	ax = dQ
	ay = a1
	az = dR
	aA = a1
	aB = a1
	goto x
aD:
	ag = 12
	aX = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[60])))
	fR = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[66])))
	fS = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[67])))
	e = Fn4048(m, g, f, c8, c8, fR, fS)
	a = m.M
	if e == 0 {
		aY = 0
		i = q
		j = ag
		h = g
		k = aY
		l = f
		n = aY
		o = aY
		goto b
	}
	if f == q {
		goto aF
	}
	c9 = 0
	fT = m.G1
	fU = m.Env.PyDict_SetItemString(m, e, fT+89022, q)
	a = m.M
	if !(c9 <= fU) {
		i = q
		j = ag
		h = g
		k = c9
		l = f
		n = 0
		o = e
		goto b
	}
aF:
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < da {
		goto O
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	if db != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	aZ = 0
	p = m.Env.PyList_New(m, aZ)
	a = m.M
	if p == 0 {
		dc = 0
		i = dc
		j = ag
		h = g
		k = aZ
		l = f
		n = dc
		o = e
		goto b
	}
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		i = p
		j = 41
		h = g
		k = aZ
		l = f
		n = 0
		o = e
		goto b
	}
	dd = 0
	de = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[68])))
	fW = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[69])))
	fX = m.Env.PyDict_SetItem(m, r, fV, fW)
	a = m.M
	if !(dd <= fX) {
		i = p
		j = 41
		h = g
		k = dd
		l = f
		n = r
		o = e
		goto b
	}
	df = 0
	dg = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[70])))
	fZ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[71])))
	f0 = m.Env.PyDict_SetItem(m, r, fY, fZ)
	a = m.M
	if !(df <= f0) {
		i = p
		j = 41
		h = g
		k = df
		l = f
		n = r
		o = e
		goto b
	}
	dh = 0
	di = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[72])))
	f2 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[73])))
	f3 = m.Env.PyDict_SetItem(m, r, f1, f2)
	a = m.M
	if !(dh <= f3) {
		i = p
		j = 41
		h = g
		k = dh
		l = f
		n = r
		o = e
		goto b
	}
	dj = 0
	dk = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[74])))
	f5 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[75])))
	f6 = m.Env.PyDict_SetItem(m, r, f4, f5)
	a = m.M
	if !(dj <= f6) {
		i = p
		j = 41
		h = g
		k = dj
		l = f
		n = r
		o = e
		goto b
	}
	dl = 0
	ah = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[76])))
	f8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[66])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[37])))
	ga = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[77])))
	u = Fn4049(m, ah+765120, dl, f7, f8, f9, ga)
	a = m.M
	if u == 0 {
		i = p
		j = 41
		h = g
		k = dl
		l = f
		n = r
		o = e
		goto b
	}
	gb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	gc = m.Env.PyList_Append(m, p, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = r
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ai + 1
	if ai == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	gd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ge = m.G9
	gf = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[78])))
	if gd != ge {
		goto aG
	}
	gg = m.Env.PyDict_SetItem(m, e, dm, u)
	a = m.M
	dn = gg
aH:
	do = 0
	if do <= dn {
		goto aI
	}
	i = p
	j = 41
	h = g
	k = u
	l = f
	n = do
	o = e
	goto b
aG:
	gh = m.Env.PyObject_SetItem(m, e, dm, u)
	a = m.M
	dn = gh
	goto aH
aI:
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dp {
		goto P
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dq
	if dq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		dr = 0
		i = p
		j = 64
		h = g
		k = dr
		l = f
		n = dr
		o = e
		goto b
	}
	a0 = 0
	ds = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[74])))
	gj = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[75])))
	gk = m.Env.PyDict_SetItem(m, v, gi, gj)
	a = m.M
	if !(a0 <= gk) {
		i = p
		j = 64
		h = g
		k = v
		l = f
		n = a0
		o = e
		goto b
	}
	aj = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[79])))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[66])))
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[37])))
	gp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[80])))
	w = Fn4049(m, aj+765136, 8, gl, gm, gn, gp)
	a = m.M
	if w == 0 {
		i = p
		j = 64
		h = g
		k = v
		l = f
		n = a0
		o = e
		goto b
	}
	gq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = v
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak + 1
	if ak == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	gr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gs = m.G9
	gt = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[81])))
	if gr != gs {
		goto aJ
	}
	gu = m.Env.PyDict_SetItem(m, e, dt, w)
	a = m.M
	du = gu
aK:
	dv = 0
	if dv <= du {
		goto aL
	}
	i = p
	j = 64
	h = g
	k = dv
	l = f
	n = w
	o = e
	goto b
aJ:
	gv = m.Env.PyObject_SetItem(m, e, dt, w)
	a = m.M
	du = gv
	goto aK
aL:
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dw {
		goto Q
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dx
	if dx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[60])))
	x = Fn4050(m, g, gx, f, e)
	a = m.M
	if x == 0 {
		dy = 0
		i = p
		j = ag
		h = g
		k = dy
		l = f
		n = dy
		o = e
		goto b
	}
	gy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	Fn4051(m, p, x)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dz {
		goto R
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dA
	if dA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	dB = 0
	dC = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[37])))
	gA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[60])))
	gB = m.Env.PyDict_SetItem(m, gz, gA, x)
	a = m.M
	if !(dB <= gB) {
		i = 0
		j = ag
		h = g
		k = dB
		l = f
		n = x
		o = e
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dD {
		goto S
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dE
	if dE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto T
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dH {
		goto U
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	if dI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto V
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		goto c
	}
	dL = 0
	dM = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[37])))
	gD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[82])))
	gE = m.Env.PyDict_SetItem(m, gC, gD, aa)
	a = m.M
	if !(dL <= gE) {
		dP = dL
		dQ = 1
		dR = aa
		goto aE
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		goto d
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dO
	if dO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto d
aa:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM != 0 {
		goto d
	}
	gN = m.G1
	gO = m.G3
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	m.Env.PyErr_SetString(m, gP, gN+75335)
	a = m.M
	goto d
ac:
	ef = 0
	goto ad
}
func Fn4956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, fh, b, fi, bn, bo, bQ, fj, fk, F, aK, fl, fm, fn, aL, bR int32
	var aM, bS, bT, fo, bp, fp, ap, bU, aN, fq, fr, fs, bV, bW, bX, ft int32
	var fu, fv, bY, n, fw, fx, aO, bq, bZ, b0, b1, b2, b3, b4, aq, b5 int32
	var b6, d, aP, b7, b8, aQ, b9, ca, cb, fy, br, fz, ar, cc, cd, fA int32
	var fB, fC, ce, bs, G, fD, cf, fE, cg, fF, fG, o, ch, ci, cj, fH int32
	var fI, bt, bu, ck, cl, cm, cn, co, X, as, cp, cq, g, cr, cs, ct int32
	var cu, aR, D, cv, cw, fJ, fK, fL, cx, cy, aS, h, cz, cA, cB, e int32
	var cC, fM, cD, fN, cE, fO, fP, f, aT, bv, cF, fQ, cG, fR, fS, fT int32
	var fU, cH, fV, fW, cI, fX, cJ, cK, cL, cM, H, cN, cO, fY, fZ, bw int32
	var bx, cP, cQ, f0, aU, aV, at, by, bz, p, cR, cS, cT, cU, cV, bA int32
	var I, cW, f1, c, cX, cY, cZ, c0, f2, bB, f3, au, c1, c2, f4, f5 int32
	var f6, c3, q, f7, c4, f8, c5, f9, ga, i, c6, c7, gb, c8, gc, c9 int32
	var gd, ge, j, aW, gf, da, gg, db, gh, gi, k, gj, dc, gk, dd, gl int32
	var gm, r, bC, de, gn, bD, gp, av, df, dg, gq, gr, gs, dh, l, gt int32
	var di, gu, dj, gv, gw, Y, dk, gx, gy, bE, bF, dl, dm, dn, do, Z int32
	var aw, dp, dq, dr, aa, ds, dt, du, dv, dw, dx, gz, gA, bG, bH, dy int32
	var dz, dA, dB, J, ab, dC, dD, gB, K, dE, gC, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, ac, ad, dT, dU, dV, dW, dX int32
	var dY, gD, bI, gE, bJ, dZ, d0, aX, L, d1, d2, gF, gG, E, d3, d4 int32
	var gH, d5, gI, d6, gJ, gK, s, d7, d8, gL, gM, ax, ay, d9, ea, bK int32
	var bL, eb, ec, aY, N, az, aZ, a0, ed, ee, ef, eg, eh, ei, ej, ek int32
	var a1, el, em, bM, bN, bO, O, en, eo, ep, eq, er, es, aA, t, u int32
	var v, w, x, y, z, A, B, et, eu, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ev, ew, ex, aB, aC, aD, ey, ez, eA, eB, eC, eD int32
	var a2, a3, a4, a5, a6, a7, eE, eF, eG, eH, eI, eJ, eK, a8, a9, ba int32
	var bb, bc, bd, be, bf, aE, bg, bh, P, Q, R, S, T, bi, U, bj int32
	var bk, V, W, bl, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, aF, aG, C, aH, aI, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, bm, fe, ff, fg, aJ int32
	var gN int64
	_, _, _ = fn, fs, fT
	bP = 0
	fh = m.G0
	b = fh - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	fi = m.G1
	gN = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gN
	if l3 == bP {
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto b
	}
	if bn == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 66301
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN + 107542
	fq = m.G16
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aN+106922, b+16)
	a = m.M
b:
	fg = m.G1
	Fn4659(m, fg+66274, 281, fg+1823)
	a = m.M
	aJ = 0
d:
	m.G0 = b + 112
	return aJ
I:
	if aG == 0 {
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e4 {
		goto j
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e5
	if e5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	if aF == 0 {
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e6 {
		goto k
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e7
	if e7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	if aI == 0 {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e8 {
		goto l
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e9
	if e9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	if aH == 0 {
		goto m
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fa {
		goto m
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fb
	if fb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	if C == 0 {
		goto n
	}
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto n
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bm == 0 {
		aJ = C
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fe {
		aJ = C
		goto d
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ff
	if ff != 0 {
		aJ = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aJ = C
	goto d
e:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bl == 0 {
		goto o
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eL {
		goto o
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eM
	if eM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
o:
	if P == 0 {
		goto p
	}
	eN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eN {
		goto p
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eO
	if eO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eP {
		goto q
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eQ
	if eQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	if V == 0 {
		goto r
	}
	eR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eR {
		goto r
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eS
	if eS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if R == 0 {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eT {
		goto s
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eU
	if eU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if U == 0 {
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eV {
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eW
	if eW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	eX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eX {
		goto u
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eY
	if eY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if T == 0 {
		goto v
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eZ {
		goto v
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e0
	if e0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e1 {
		goto w
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e2
	if e2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	e3 = m.G1
	Fn4659(m, e3+66274, bi, e3+1823)
	a = m.M
	aF = bg
	aG = bh
	C = 0
	aH = bj
	aI = bk
	goto I
f:
	aE = 0
	bg = a8
	bh = a9
	P = ba
	Q = aE
	R = aE
	S = bb
	T = aE
	bi = bc
	U = aE
	bj = bd
	bk = be
	V = bf
	W = aE
	goto e
J:
	a8 = eE
	a9 = eF
	ba = eG
	bb = eH
	bc = eI
	bd = eJ
	be = eK
	bf = 0
	goto f
g:
	eE = a2
	eF = a3
	eG = a4
	eH = 0
	eI = a5
	eJ = a6
	eK = a7
	goto J
K:
	a2 = ez
	a3 = eA
	a4 = 0
	a5 = eB
	a6 = eC
	a7 = eD
	goto g
c:
	ey = 0
	ez = aB
	eA = aC
	eB = aD
	eC = ey
	eD = ey
	goto K
L:
	ex = 0
	aB = ex
	aC = ex
	aD = 282
	goto c
x:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fx = m.G32
	if fw == fx {
		goto av
	}
	b3 = b + 84
	b4 = 0
	aq = n
	b5 = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b6 = 0
	d = Fn4655(m, aq, b3, b5, b6)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP == b6 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b7 {
		goto y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
y:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	b9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b9 {
		goto M
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ca
	if ca != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
M:
	if d != 0 {
		goto ax
	}
	aB = aQ
	aC = 0
	aD = 282
	goto c
ay:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto az
	}
	ft = m.G20
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, bX, fu)
	a = m.M
	if fv == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bY = Fn4666(m, bp)
	a = m.M
	if bY == 0 {
		goto L
	}
	n = bY
	goto x
aA:
	if F == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
z:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	bT = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[84])))
	bp = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[85])))
	fp = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fo, bp, fp)
	a = m.M
	if ap == bS {
		goto ay
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bU {
		n = ap
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bU + 1
	n = ap
	goto x
G:
	if l2 != 1 {
		goto au
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bR + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = aL
	goto z
H:
	fj = m.G1
	fk = Fn4926(m, l3, l1+l2<<2, b+80, b+76, l2, bn, fj+66301)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fk < 0 {
		goto aA
	}
	if l2 != 0 {
		aM = F
		goto z
	}
	if F != 0 {
		aM = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 66301
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK + 107542
	fl = m.G16
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aK+106922, b+48)
	a = m.M
	goto b
at:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bQ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	goto H
av:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bZ + 1
aD:
	b0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b0 + 1
aE:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	b3 = b + 80
	b4 = aO
	aq = bq
	b5 = 2
	goto aw
ax:
	cb = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[84])))
	br = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[86])))
	fz = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, fy, br, fz)
	a = m.M
	if ar == 0 {
		goto aF
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	G = ar
aH:
	fD = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[87])))
	fE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cg == 0 {
		goto aI
	}
	fF = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, G, cf)
	a = m.M
	o = fF
aJ:
	ch = 283
	if o == 0 {
		aB = aQ
		aC = d
		aD = ch
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ci {
		goto O
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cj
	if cj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fI = m.G32
	if fH == fI {
		goto aK
	}
	co = b + 84
	X = 0
	as = o
	cp = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	cq = 0
	g = Fn4655(m, as, co, cp, cq)
	a = m.M
	if X == cq {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto A
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	ct = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ct {
		goto P
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cu
	if cu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
P:
	aR = 0
	if g != 0 {
		goto aM
	}
	cv = 0
	cw = ch
aN:
	ez = cv
	eA = d
	eB = cw
	eC = aR
	eD = 0
	goto K
aF:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto Q
	}
	fA = m.G20
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, cd, fB)
	a = m.M
	if fC != 0 {
		goto aO
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	aB = ce
	aC = d
	aD = 283
	goto c
Q:
	bs = Fn4666(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	if bs != 0 {
		G = bs
		goto aH
	}
	aB = aQ
	aC = d
	aD = 283
	goto c
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aI:
	fG = m.Env.PyObject_GetAttr(m, G, cf)
	a = m.M
	o = fG
	goto aJ
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ck {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ck + 1
aP:
	cl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cl {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cl + 1
aQ:
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	co = b + 80
	X = bu
	as = bt
	cp = 2
	goto aL
aR:
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[88])))
	fL = m.Env.PyObject_GetOptionalAttr(m, g, fK, b+80)
	a = m.M
	if fL != 0 {
		goto aS
	}
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cx + 1
aT:
	h = D
aU:
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto S
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	cB = 0
	e = m.Env.PyList_New(m, cB)
	a = m.M
	if e != 0 {
		goto aV
	}
	a2 = g
	a3 = d
	a4 = cB
	a5 = 285
	a6 = 0
	a7 = h
	goto g
aM:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D != 0 {
		goto aR
	}
	cv = g
	cw = 284
	goto aN
h:
	ev = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ev {
		bg = g
		bh = d
		P = ae
		Q = af
		R = ag
		S = ah
		T = ai
		bi = aj
		U = ak
		bj = aR
		bk = am
		V = an
		W = ao
		goto e
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ew
	if ew != 0 {
		bg = g
		bh = d
		P = ae
		Q = af
		R = ag
		S = ah
		T = ai
		bi = aj
		U = ak
		bj = aR
		bk = am
		V = an
		W = ao
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bg = g
	bh = d
	P = ae
	Q = af
	R = ag
	S = ah
	T = ai
	bi = aj
	U = ak
	bj = aR
	bk = am
	V = an
	W = ao
	goto e
a:
	et = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < et {
		ae = t
		af = u
		ag = v
		ah = e
		ai = w
		aj = x
		ak = y
		al = p
		am = h
		an = z
		ao = B
		goto h
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eu
	if eu != 0 {
		ae = t
		af = u
		ag = v
		ah = e
		ai = w
		aj = x
		ak = y
		al = p
		am = h
		an = z
		ao = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ae = t
	af = u
	ag = v
	ah = e
	ai = w
	aj = x
	ak = y
	al = p
	am = h
	an = z
	ao = B
	goto h
T:
	aA = 0
	ae = en
	af = aA
	ag = aA
	ah = eo
	ai = aA
	aj = ep
	ak = aA
	al = eq
	am = er
	an = es
	ao = aA
	goto h
aS:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cy != 0 {
		h = cy
		goto aU
	}
	aS = 0
	en = aS
	eo = aS
	ep = 284
	eq = D
	er = aS
	es = aS
	goto T
aV:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	fM = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[89])))
	fN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cE == cC {
		goto aW
	}
	fO = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, d, cD)
	a = m.M
	f = fO
aX:
	aT = 292
	bv = 0
	if f != 0 {
		goto aY
	}
	cF = 0
	a8 = g
	a9 = d
	ba = cF
	bb = e
	bc = aT
	bd = cF
	be = h
	bf = bv
	goto f
aW:
	fP = m.Env.PyObject_GetAttr(m, d, cD)
	a = m.M
	f = fP
	goto aX
aY:
	fQ = m.G5
	if f == fQ {
		cG = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = cG + 24194
		fR = m.G4
		fS = *(*int32)(unsafe.Add(a, uint32(fR)))
		fT = m.Env.PyErr_Format(m, fS, cG+107182, b)
		a = m.M
		fU = m.G5
		a8 = g
		a9 = d
		ba = fU
		bb = e
		bc = aT
		bd = 0
		be = h
		bf = bv
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fV = m.G9
	fW = m.G1
	if cH == fV {
		goto aZ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[90])))
	fX = m.G10
	if cH != fX {
		goto a0
	}
aZ:
	cJ = m.Env.PyDict_Size(m, f)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if cK <= 1073741823 {
		goto a1
	}
	at = f
	by = cJ
	bz = 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	if at != 0 {
		p = at
		cR = by
		cS = bz
		goto V
	}
	a8 = g
	a9 = d
	ba = f
	bb = e
	bc = aT
	bd = 0
	be = h
	bf = bv
	goto f
V:
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	cV = b + 84
	bA = 0
	I = bA
a2:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	f1 = Fn4957(m, p, cR, b+104, cW, b+108, cS)
	a = m.M
	switch f1 + 1 {
	case 0:
		bM = 292
		bN = bA
		bO = I
		goto a3
	case 1:
		goto a4
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cZ
	c0 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[84])))
	bB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[86])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bB, f3)
	a = m.M
	if au == cZ {
		goto a5
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		q = au
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c1 + 1
	q = au
X:
	f7 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[91])))
	f8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if c5 == 0 {
		goto a6
	}
	f9 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, q, c4)
	a = m.M
	i = f9
a7:
	if i != 0 {
		goto a8
	}
	el = 286
	em = q
a9:
	bM = el
	bN = em
	bO = c
a3:
	O = 0
	if bO != 0 {
		t = O
		u = O
		v = O
		w = O
		x = bM
		y = O
		z = bN
		A = bO
		B = O
		goto a
	}
	en = O
	eo = e
	ep = bM
	eq = p
	er = h
	es = bN
	goto T
Y:
	p = H
	cR = 0
	cS = cM
	goto V
a0:
	if cI == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	cM = 0
	H = m.Env.PyObject_VectorcallMethod(m, cI, b+80, int32(-2147483647), cM)
	a = m.M
	if H != 0 {
		goto bb
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	eE = g
	eF = d
	eG = f
	eH = e
	eI = aT
	eJ = cN
	eK = h
	goto J
a1:
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK + cL
	at = f
	by = cJ
	bz = cL
	goto U
i:
	at = aU
	by = aV
	bz = 0
	goto U
ba:
	f0 = m.Env.PyObject_GetIter(m, f)
	a = m.M
	aU = f0
	aV = 0
	goto i
bb:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fY = m.G13
	if cO == fY {
		goto Y
	}
	fZ = m.G11
	if cO == fZ {
		goto Y
	}
	bw = m.Env.PyObject_GetIter(m, H)
	a = m.M
	bx = 0
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		aU = bw
		aV = bx
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		aU = bw
		aV = bx
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aU = bw
	aV = bx
	goto i
Z:
	el = 286
	em = bA
	goto a9
aa:
	a1 = 0
	t = aW
	u = a1
	v = i
	w = a1
	x = ej
	y = a1
	z = ek
	A = c
	B = a1
	goto a
ab:
	ei = 0
	t = eg
	u = ei
	v = i
	w = ei
	x = eh
	y = k
	z = j
	A = c
	B = r
	goto a
ac:
	eg = aW
	eh = 290
	goto ab
a4:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto ad
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	Fn4616(m, I)
	a = m.M
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[86])))
	E = Fn4654(m, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	d3 = 294
	d4 = 0
	if E == d4 {
		goto ae
	}
	gH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[92])))
	gI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if d6 == 0 {
		goto bc
	}
	gJ = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, E, d5)
	a = m.M
	s = gJ
bd:
	if s == 0 {
		goto ae
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto af
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gM = m.G32
	if gL == gM {
		goto be
	}
	aY = -2147483647
	N = s
	az = 0
	aZ = cV
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	a0 = Fn4655(m, N, aZ, aY, 0)
	a = m.M
	Fn4616(m, az)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ed {
		goto ag
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ee
	if ee != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	if a0 != 0 {
		goto bf
	}
	a2 = g
	a3 = d
	a4 = 0
	a5 = d3
	a6 = e
	a7 = h
	goto g
bg:
	L = 0
	t = L
	u = L
	v = L
	w = L
	x = 285
	y = L
	z = L
	A = c
	B = L
	goto a
a5:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bh
	}
	f4 = m.G20
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, c2, f5)
	a = m.M
	if f6 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	c3 = Fn4666(m, bB)
	a = m.M
	if c3 == 0 {
		goto Z
	}
	q = c3
	goto X
a6:
	ga = m.Env.PyObject_GetAttr(m, q, c4)
	a = m.M
	i = ga
	goto a7
a8:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto ah
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	gb = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[93])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if c9 == 0 {
		goto bi
	}
	gd = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	j = gd
bj:
	aW = 0
	if j != 0 {
		goto bk
	}
	ej = 287
	ek = 0
	goto aa
bi:
	ge = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	j = ge
	goto bj
bk:
	gf = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[94])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if db == 0 {
		goto bl
	}
	gh = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c, da)
	a = m.M
	k = gh
bm:
	if k != 0 {
		goto bn
	}
	ej = 288
	ek = j
	goto aa
bl:
	gi = m.Env.PyObject_GetAttr(m, c, da)
	a = m.M
	k = gi
	goto bm
bn:
	gj = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[95])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if dd == 0 {
		goto bo
	}
	gl = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	r = gl
bp:
	if r != 0 {
		goto bq
	}
	bC = 0
	t = aW
	u = bC
	v = i
	w = bC
	x = 289
	y = k
	z = j
	A = c
	B = bC
	goto a
bo:
	gm = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	r = gm
	goto bp
bq:
	de = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[84])))
	bD = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[96])))
	gp = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gn, bD, gp)
	a = m.M
	if av == 0 {
		goto br
	}
	df = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < df {
		l = av
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = df + 1
	l = av
ai:
	gt = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[97])))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if dj == 0 {
		goto bs
	}
	gv = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, c, di)
	a = m.M
	Y = gv
bt:
	dk = 290
	if Y != 0 {
		goto bu
	}
	t = aW
	u = l
	v = i
	w = 0
	x = dk
	y = k
	z = j
	A = c
	B = r
	goto a
br:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bv
	}
	gq = m.G20
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, dg, gr)
	a = m.M
	if gs == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	dh = Fn4666(m, bD)
	a = m.M
	if dh == 0 {
		goto ac
	}
	l = dh
	goto ai
bs:
	gw = m.Env.PyObject_GetAttr(m, c, di)
	a = m.M
	Y = gw
	goto bt
bu:
	gx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gy = m.G32
	if gx == gy {
		goto bw
	}
	Z = 0
	aw = l
	dp = -2147483646
	dq = cV
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	dr = 0
	aa = Fn4655(m, aw, dq, dp, dr)
	a = m.M
	if Z == dr {
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ds {
		goto D
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dt
	if dt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	du = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aj:
	dw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ak:
	if aa != 0 {
		goto by
	}
	eg = 0
	eh = dk
	goto ab
bw:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dl {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dl + 1
bz:
	dm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dm {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dm + 1
bA:
	dn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dn {
		goto al
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = do
	if do != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	Z = bF
	aw = bE
	dp = 3
	dq = b + 80
	goto bx
by:
	gz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gA = m.G32
	if gz == gA {
		goto bB
	}
	J = 0
	ab = i
	dC = -2147483648
	dD = b + 80 | 4
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	gB = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[98])))
	if K != 0 {
		goto bD
	}
	dT = J
	dU = ab
	dV = aa
	dW = k
	dX = j
	dY = r
bE:
	t = dT
	u = 0
	v = dU
	w = dV
	x = 286
	y = dW
	z = dX
	A = c
	B = dY
	goto a
bB:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dy {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dy + 1
bF:
	dz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dz + 1
bG:
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto am
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
am:
	J = bH
	ab = bG
	dC = 1
	dD = b + 80
	goto bC
bH:
	gD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gD <= bI {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bI + 1
	gE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gE+bI<<2))) = ac
	aX = 0
E:
	if aX == 0 {
		I = c
		goto a2
	}
	goto bg
bD:
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dE {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dE + 1
bJ:
	gC = m.Env.PyObject_Vectorcall(m, ab, dD, dC, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gC
	if J == 0 {
		goto F
	}
	dF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dF {
		goto F
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dG
	if dG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		goto an
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dJ {
		goto ao
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dK
	if dK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dL {
		goto ap
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dM
	if dM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	dP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dP {
		goto ar
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dQ
	if dQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dR {
		goto as
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dS
	if dS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		goto bH
	}
	ad = 0
	dT = ad
	dU = ad
	dV = ad
	dW = ad
	dX = ad
	dY = ad
	goto bE
bI:
	bJ = m.Env.PyList_Append(m, e, ac)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dZ {
		aX = bJ
		goto E
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d0
	if d0 != 0 {
		aX = bJ
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aX = bJ
	goto E
ae:
	a2 = g
	a3 = d
	a4 = d4
	a5 = d3
	a6 = e
	a7 = h
	goto g
bc:
	gK = m.Env.PyObject_GetAttr(m, E, d5)
	a = m.M
	s = gK
	goto bd
be:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d9 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d9 + 1
bK:
	ea = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ea {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ea + 1
bL:
	bK = 2
	bL = b + 80
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		aY = bK
		N = ax
		az = ay
		aZ = bL
		goto C
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		aY = bK
		N = ax
		az = ay
		aZ = bL
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	aY = bK
	N = ax
	az = ay
	aZ = bL
	goto C
bf:
	ef = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ef {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ef + 1
bM:
	aF = g
	aG = d
	C = a0
	aH = e
	aI = h
	goto I
}
func Fn6899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aW, ec, b, d, ed, ee, aX, ef, eg, eh, E, aY, ei, ej, ek, N int32
	var aZ, a0, a1, a2, a3, a4, el, ai, a5, a6, a7, e, a8, em, en, a9 int32
	var ba, aj, bb, eo, bc, au, bd, be, O, ep, eq, er, es, bf, bg, bh int32
	var et, eu, ev, ak, bi, av, bj, bk, bl, aw, P, Q, bm, bn, i, bo int32
	var bp, ew, ax, v, R, ex, ey, bq, br, bs, bt, bu, S, F, ez, bv int32
	var bw, eA, bx, eB, ay, eC, T, by, bz, eD, eE, eF, bA, bB, s, eG int32
	var bC, eH, bD, eI, eJ, l, bE, bF, bG, eK, bH, az, eL, bI, eM, eN int32
	var G, eO, eP, aA, aB, bJ, bK, bL, bM, bN, bO, U, H, bP, n, bQ int32
	var bR, bS, bT, bU, bV, eQ, eR, eS, eT, bW, bX, bY, bZ, V, aC, b0 int32
	var eU, b1, aD, b2, eV, b3, eW, b4, eX, eY, al, b5, b6, eZ, e0, w int32
	var e1, b7, e2, b8, e3, e4, o, b9, ca, cb, e5, cc, aE, e6, cd, e7 int32
	var e8, I, e9, fa, aF, aG, ce, cf, cg, ch, ci, cj, aH, W, p, ck int32
	var cl, cm, cn, fb, fc, fd, fe, co, cp, cq, cr, ff, fg, x, fh, cs int32
	var fi, ct, fj, fk, k, cu, cv, cw, cx, fl, cy, fm, fn, aI, cz, aJ int32
	var cA, cB, cC, am, cD, fo, cE, fp, fq, cF, X, cG, cH, cI, cJ, fr int32
	var f, cK, fs, ft, cL, cM, an, cN, fu, cO, aK, cP, cQ, Y, fv, fw int32
	var fx, fy, cR, cS, cT, fz, fA, fB, ao, cU, aL, cV, cW, cX, aM, Z int32
	var aa, cY, cZ, j, c0, c1, fC, aN, y, ab, fD, fE, c2, c3, c4, c5 int32
	var c6, ac, J, aO, c7, c8, aP, c9, da, fF, db, fG, dc, fH, aQ, fI int32
	var ad, dd, de, fJ, fK, fL, df, t, fM, dg, fN, dh, fO, fP, q, di int32
	var dj, fQ, dk, aR, fR, dl, fS, fT, K, dm, fU, fV, aS, aT, dn, do int32
	var dp, dq, dr, ae, ds, L, dt, r, du, dv, dw, dx, dy, dz, fW, fX int32
	var fY, fZ, dA, dB, dC, dD, af, aU, dE, f0, dF, aV, dG, f1, dH, f2 int32
	var dI, f3, f4, ap, dJ, dK, aq, dL, dM, f5, dN, dO, dP, dQ, dR, dS int32
	var f6, dT, dU, f7, f8, f9, dV, dW, dX, ga, dY, dZ, gb, gc, gd, d0 int32
	var d1, u, z, A, B, d2, d3, ar, as, at, d4, d5, C, D, ag, ah int32
	var d6, d7, g, h, d8, d9, c, ge, ea, gf, eb int32
	_, _, _, _, _, _ = es, ev, fy, fB, f9, gd
	aW = 0
	ec = m.G0
	b = ec - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ed {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
		eb = aW
	}
ak:
	m.G0 = b + 112
	return eb
h:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eb = gf
	goto ak
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto h
a:
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ge == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	ea = m.G1
	Fn6255(m, ea+74117, c, ea+2714)
	a = m.M
	goto b
c:
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		c = h
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d9
	if d9 != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
i:
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d6 {
		c = ag
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d7
	if d7 != 0 {
		c = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	c = ag
	goto a
e:
	if D == 0 {
		c = C
		goto a
	}
	ag = C
	ah = D
	goto i
r:
	d4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d4 {
		C = ar
		D = as
		goto e
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d5
	if d5 != 0 {
		C = ar
		D = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	C = ar
	D = as
	goto e
d:
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto s
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d3
	if d3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if B == 0 {
		C = z
		D = A
		goto e
	}
	ar = z
	as = A
	at = B
	goto r
t:
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		goto u
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	if dX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	ga = Fn6738(m)
	a = m.M
	if ga != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dV
	dY = m.G1
	if v != 0 {
		goto am
	}
	dZ = 29282
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dY + dZ
	gb = m.G34
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, dY+55781, b+80)
	a = m.M
al:
	d0 = 2365
	if v == 0 {
		c = d0
		goto a
	}
	d1 = 0
	u = v
	z = d0
	A = d1
	B = d1
	goto d
v:
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		goto w
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	dS = 2372
	f6 = Fn6738(m)
	a = m.M
	if f6 != 0 {
		C = dS
		D = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dP
	dT = m.G1
	if y != 0 {
		goto ao
	}
	dU = 29282
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT + dU
	f7 = m.G34
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, dT+55781, b+32)
	a = m.M
	C = dS
	D = y
	goto e
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < dM {
		goto aq
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = dM + 1
aq:
	if aq == 0 {
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		goto b
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO
	if dO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto b
k:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fs = m.G13
	if cK == fs {
		goto ar
	}
	ft = m.G11
	if cK != ft {
		goto as
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cL != 2 {
		Y = cL
		goto x
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	an = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cN {
		cO = cM
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cN + 1
	fu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = fu
at:
	aK = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cP <= 1073741823 {
		cW = cP
		cX = an
		aM = aK
		goto y
	}
	Z = an
	aa = aK
z:
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		ac = Z
		J = aa
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ == 0 {
		c4 = f
		c5 = Z
		c6 = aa
		goto A
	}
	ac = Z
	J = aa
f:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	c7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c7 {
		goto B
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = c8
	if c8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	c9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c9 {
		db = J
		goto au
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = da
	if da != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
av:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	db = fF
au:
	fG = m.G5
	if db == fG {
		goto j
	}
	dc = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[100])))
	aQ = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[101])))
	fI = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fH, aQ, fI)
	a = m.M
	if ad == 0 {
		goto aw
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dd {
		t = ad
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd + 1
	t = ad
C:
	fM = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[102])))
	fN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if dh == 0 {
		goto ax
	}
	fO = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, t, dg)
	a = m.M
	q = fO
ay:
	if q != 0 {
		goto az
	}
	ag = 2373
	ah = t
	goto i
l:
	eG = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[102])))
	eH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if bD == 0 {
		goto aA
	}
	eI = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, s, bC)
	a = m.M
	l = eI
aB:
	if l != 0 {
		goto aC
	}
	bE = 0
	u = s
	z = 2368
	A = bE
	B = bE
	goto d
aj:
	if l2 != 0 {
		goto aD
	}
	c = 2372
	goto a
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	em = m.G13
	if a8 == em {
		goto aE
	}
	en = m.G11
	if a8 != en {
		goto aF
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a9 != 2 {
		O = a9
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bb {
		bc = ba
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bb + 1
	eo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = eo
aG:
	au = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(au)))
	if bd <= 1073741823 {
		bk = aj
		bl = bd
		aw = au
		goto E
	}
	P = aj
	Q = au
F:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		S = P
		F = Q
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn == 0 {
		bs = e
		bt = P
		bu = Q
		goto G
	}
	S = P
	F = Q
g:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	ez = m.G5
	if F != ez {
		goto aH
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		goto b
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = bw + 1
	goto b
ai:
	if l2 != 0 {
		goto aI
	}
	c = 2365
	goto a
ah:
	ee = m.G5
	if l2 == ee {
		goto aJ
	}
	aX = 2362
	if l2 == 0 {
		c = aX
		goto a
	}
	ef = m.G1
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+68508)
	a = m.M
	c = aX
	goto a
aJ:
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aY + 1
aK:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ei
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	N = m.Env.PyObject_VectorcallMethod(m, ek, b+96, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	a1 = 2365
	if N == 0 {
		c = a1
		goto a
	}
	a2 = Fn6701(m, l0, N, b+108)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	if a2 == 1 {
		goto aL
	}
	if a2 != 0 {
		c = a1
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e = el
	goto m
aL:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
aI:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a7 {
		e = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a7 + 1
	e = l2
	goto m
G:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	S = bt
	F = bu
	goto g
aF:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto aM
	}
	g = e
	h = 2365
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bl + 1
	P = bk
	Q = aw
	goto F
aN:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bi {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bi + 1
aO:
	av = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= bj {
		P = ak
		Q = av
		goto F
	}
	bk = ak
	bl = bj
	aw = av
	goto E
D:
	if O < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ep = m.G1
	eq = m.G34
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ep+107006, b+48)
	a = m.M
	g = e
	h = 2365
	goto c
aE:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be == 2 {
		goto aN
	}
	O = be
	goto D
aP:
	bf = 2365
	if O < 0 {
		g = e
		h = bf
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bg = m.G1
	if O == 1 {
		goto aQ
	}
	bh = 29282
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg + bh
	et = m.G34
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, bg+55781, b+64)
	a = m.M
	g = e
	h = bf
	goto c
aQ:
	bh = 107542
	goto aR
aM:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	ew = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ew)+112))
	v = m.T0[ax].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if v == 0 {
		dV = 0
		goto t
	}
	R = m.T0[ax].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if R == 0 {
		dV = 1
		goto t
	}
	ex = m.T0[ax].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ey = Fn6741(m, ex, 2)
	a = m.M
	if !(0 <= ey) {
		u = v
		z = 2365
		A = i
		B = R
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		S = v
		F = R
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		S = v
		F = R
		goto g
	}
	bs = i
	bt = v
	bu = R
	goto G
aH:
	bx = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[100])))
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[101])))
	eC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eB, ay, eC)
	a = m.M
	if T == 0 {
		goto aS
	}
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		s = T
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = by + 1
	s = T
	goto l
aS:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto K
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bz, eE)
	a = m.M
	if eF != 0 {
		goto aT
	}
	c = 2368
	goto a
K:
	bA = Fn6258(m, ay)
	a = m.M
	if bA != 0 {
		s = bA
		goto l
	}
	c = 2368
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aD:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bB {
		f = l2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bB + 1
	f = l2
	goto k
aA:
	eJ = m.Env.PyObject_GetAttr(m, s, bC)
	a = m.M
	l = eJ
	goto aB
aC:
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	eK = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[103])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eL = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bI == 0 {
		goto aU
	}
	eM = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, az, bH)
	a = m.M
	G = eM
aV:
	if G != 0 {
		goto aW
	}
	ag = 2368
	ah = l
	goto i
aU:
	eN = m.Env.PyObject_GetAttr(m, az, bH)
	a = m.M
	G = eN
	goto aV
aW:
	eO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eP = m.G32
	if eO == eP {
		goto aX
	}
	bN = b + 100
	bO = -2147483647
	U = l
	H = 0
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	bP = 0
	n = Fn6235(m, U, bN, bO, bP)
	a = m.M
	if H == bP {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	if n != 0 {
		goto aZ
	}
	c = 2368
	goto a
aX:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
a0:
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bK {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bK + 1
a1:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bN = b + 96
	bO = 2
	U = aA
	H = aB
	goto aY
aZ:
	eQ = m.G26
	if n == eQ {
		goto P
	}
	eR = m.G14
	if n == eR {
		goto P
	}
	eS = m.G5
	if n != eS {
		goto a2
	}
P:
	eT = m.G26
	bX = base.B2i32(n == eT)
a3:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if bX == 0 {
		goto a4
	}
	V = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if V != 0 {
		goto a5
	}
	c = 2369
	goto a
a2:
	bW = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bW {
		bX = bW
		goto a3
	}
	g = n
	h = 2368
	goto c
a4:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[101])))
	w = Fn6228(m, e0)
	a = m.M
	if w != 0 {
		goto a6
	}
	c = 2370
	goto a
a5:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b0 {
		b1 = aC
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b0 + 1
	eU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b1 = eU
a7:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = b1
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		b3 = aD
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
	eV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b3 = eV
a8:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = b3
	eW = m.G14
	b4 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < b4 {
		goto a9
	}
	eX = m.G14
	*(*int32)(unsafe.Add(a, uint32(eX))) = b4 + 1
a9:
	eY = m.G14
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = eY
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	if al == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b5 {
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b6
	if b6 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto b
a6:
	e1 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[104])))
	e2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if b8 == 0 {
		goto ba
	}
	e3 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, w, b7)
	a = m.M
	o = e3
bb:
	if o != 0 {
		goto bc
	}
	b9 = 0
	u = w
	z = 2370
	A = b9
	B = b9
	goto d
ba:
	e4 = m.Env.PyObject_GetAttr(m, w, b7)
	a = m.M
	o = e4
	goto bb
bc:
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	e5 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[103])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cd == 0 {
		goto bd
	}
	e7 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, aE, cc)
	a = m.M
	I = e7
be:
	if I != 0 {
		goto bf
	}
	ar = 2370
	as = 0
	at = o
	goto r
bd:
	e8 = m.Env.PyObject_GetAttr(m, aE, cc)
	a = m.M
	I = e8
	goto be
bf:
	e9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fa = m.G32
	if e9 == fa {
		goto bg
	}
	ci = b + 100
	cj = -2147483647
	aH = 0
	W = o
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	p = Fn6235(m, W, ci, cj, 0)
	a = m.M
	Fn6160(m, aH)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	cm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	if p != 0 {
		goto bi
	}
	c = 2370
	goto a
bg:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ce {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ce + 1
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cf {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cf + 1
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	ci = b + 96
	cj = 2
	aH = aG
	W = aF
	goto bh
bi:
	fb = m.G26
	if p == fb {
		goto V
	}
	fc = m.G14
	if p == fc {
		goto V
	}
	fd = m.G5
	if p != fd {
		goto bl
	}
V:
	fe = m.G26
	cp = base.B2i32(p == fe)
bm:
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	if cp == 0 {
		goto j
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[105])))
	x = Fn6228(m, fg)
	a = m.M
	if x != 0 {
		goto bn
	}
	c = 2371
	goto a
bl:
	co = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= co {
		cp = co
		goto bm
	}
	g = p
	h = 2370
	goto c
bn:
	fh = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[106])))
	fi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if ct == 0 {
		goto bo
	}
	fj = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, x, cs)
	a = m.M
	k = fj
bp:
	if k != 0 {
		goto bq
	}
	cu = 0
	u = x
	z = 2371
	A = cu
	B = cu
	goto d
bo:
	fk = m.Env.PyObject_GetAttr(m, x, cs)
	a = m.M
	k = fk
	goto bp
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cx + 1
br:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fl
	cy = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	aI = m.Env.PyObject_VectorcallMethod(m, fn, b+96, int32(-2147483645), int32(0))
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto p
	}
	aJ = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		cB = aJ
		goto bs
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA
bs:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	if cC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aI == 0 {
		c = 2371
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cD {
		cE = aI
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cD + 1
	fo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cE = fo
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[99])))
	cF = 0
	X = m.Env.PyObject_VectorcallMethod(m, fq, b+96, int32(-2147483646), cF)
	a = m.M
	Fn6160(m, am)
	a = m.M
	cG = 2372
	if X == cF {
		c = cG
		goto a
	}
	cH = Fn6701(m, l0, X, b+108)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		goto Y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	if cH == 1 {
		goto bu
	}
	if cH != 0 {
		c = cG
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f = fr
	goto k
bu:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
A:
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	ac = c5
	J = c6
	goto f
as:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j != 0 {
		goto bv
	}
	g = f
	h = 2372
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(aM))) = cW + 1
	Z = cX
	aa = aM
	goto z
bw:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU + 1
bx:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= cV {
		Z = ao
		aa = aL
		goto z
	}
	cW = cV
	cX = ao
	aM = aL
	goto y
x:
	if Y < 3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fv = m.G1
	fw = m.G34
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, fv+107006, b)
	a = m.M
	g = f
	h = 2372
	goto c
ar:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cQ == 2 {
		goto bw
	}
	Y = cQ
	goto x
by:
	cR = 2372
	if Y < 0 {
		g = f
		h = cR
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	cS = m.G1
	if Y == 1 {
		goto bz
	}
	cT = 29282
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS + cT
	fz = m.G34
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, cS+55781, b+16)
	a = m.M
	g = f
	h = cR
	goto c
bz:
	cT = 107542
	goto bA
bv:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto Z
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	fC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(fC)+112))
	y = m.T0[aN].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if y == 0 {
		dP = 0
		goto v
	}
	ab = m.T0[aN].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ab == 0 {
		dP = 1
		goto v
	}
	fD = m.T0[aN].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	fE = Fn6741(m, fD, 2)
	a = m.M
	if !(0 <= fE) {
		u = j
		z = 2372
		A = y
		B = ab
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c2 {
		ac = y
		J = ab
		goto f
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c3
	if c3 != 0 {
		ac = y
		J = ab
		goto f
	}
	c4 = j
	c5 = y
	c6 = ab
	goto A
aw:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto aa
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, de, fK)
	a = m.M
	if fL != 0 {
		goto bB
	}
	c = 2373
	goto a
aa:
	df = Fn6258(m, aQ)
	a = m.M
	if df != 0 {
		t = df
		goto C
	}
	c = 2373
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
ax:
	fP = m.Env.PyObject_GetAttr(m, t, dg)
	a = m.M
	q = fP
	goto ay
az:
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < di {
		goto ab
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dj
	if dj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	fQ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[103])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if dl == 0 {
		goto bC
	}
	fS = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, aR, dk)
	a = m.M
	K = fS
bD:
	if K != 0 {
		goto bE
	}
	dm = 0
	u = q
	z = 2373
	A = dm
	B = dm
	goto d
bC:
	fT = m.Env.PyObject_GetAttr(m, aR, dk)
	a = m.M
	K = fT
	goto bD
bE:
	fU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fV = m.G32
	if fU == fV {
		goto bF
	}
	dr = b + 100
	ae = q
	ds = -2147483647
	L = 0
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	dt = 0
	r = Fn6235(m, ae, dr, ds, dt)
	a = m.M
	if L == dt {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < du {
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dv
	if dv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	dw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dw {
		goto ac
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dx
	if dx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	dy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	if r != 0 {
		goto bH
	}
	c = 2373
	goto a
bF:
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dn {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dn + 1
bI:
	do = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < do {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = do + 1
bJ:
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dp {
		goto ae
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dq
	if dq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	dr = b + 96
	ae = aS
	ds = 2
	L = aT
	goto bG
bH:
	fW = m.G26
	if r == fW {
		goto af
	}
	fX = m.G14
	if r == fX {
		goto af
	}
	fY = m.G5
	if r != fY {
		goto bK
	}
af:
	fZ = m.G26
	dB = base.B2i32(r == fZ)
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto ag
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	if dB == 0 {
		goto j
	}
	af = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if af != 0 {
		goto bM
	}
	c = 2374
	goto a
bK:
	dA = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= dA {
		dB = dA
		goto bL
	}
	g = r
	h = 2373
	goto c
bM:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dE {
		dF = aU
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dE + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = f0
bN:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = dF
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dG {
		dH = aV
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dG + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dH = f1
bO:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = dH
	f2 = m.G26
	dI = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < dI {
		goto bP
	}
	f3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(f3))) = dI + 1
bP:
	f4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = f4
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	if ap == 0 {
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto b
ao:
	dU = 107542
	goto ap
am:
	dZ = 107542
	goto an
}
func Fn6940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, eP, b, aT, aU, aV, bt, aW, bu, aX, eQ, eR, bv, eS, ad, bw int32
	var bx, by, eT, ae, bz, k, eU, aY, eV, aZ, eW, eX, eY, eZ, af, e0 int32
	var e1, e2, bA, ag, e3, e4, e5, a0, bB, e6, e7, e8, e9, fa, ah, bC int32
	var bD, ai, bE, bF, aj, bG, bH, ak, bI, bJ, al, bK, bL, bM, bN, fb int32
	var c, bO, fc, a1, fd, U, bP, bQ, fe, ff, fg, bR, l, fh, fi, a2 int32
	var a3, bS, bT, bU, bV, q, J, bW, bX, fj, r, bY, d, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, a4, b8, b9, ca, fk, a5, fl, V, cb, cc int32
	var fm, fn, fo, cd, n, fp, fq, a6, a7, ce, cf, cg, ch, ci, W, K int32
	var cj, ck, g, cl, cm, cn, co, fr, cp, fs, cq, ft, fu, L, cr, cs int32
	var fv, ct, fw, a8, fx, X, cu, cv, fy, fz, fA, cw, h, fB, cx, fC int32
	var cy, fD, fE, o, a9, fF, cz, fG, cA, fH, fI, s, cB, fJ, fK, ba int32
	var bb, cC, cD, cE, cF, N, t, cG, cH, fL, u, cI, v, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, am, cT, cU, cV, cW, bc, bd, be, bf int32
	var bg, bh, bi, fM, cX, fN, cY, fO, fP, cZ, c0, c1, c2, fQ, c3, fR int32
	var c4, fS, fT, e, fU, c5, fV, c6, fW, fX, i, c7, c8, c9, fY, fZ int32
	var da, an, db, f0, dc, f1, f2, f3, dd, ao, de, df, dg, dh, di, dj int32
	var dk, f4, dl, f5, dm, f6, f7, f, dn, do, dp, f8, bj, f9, Y, dq int32
	var dr, ga, gb, gc, ds, j, gd, dt, ge, du, gf, gg, O, dv, dw, gh int32
	var gi, bk, bl, dx, dy, dz, dA, P, Z, dB, dC, dD, Q, dE, dF, dG int32
	var dH, dI, dJ, bm, gj, w, dK, gk, gl, ap, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, gm, gn, aq, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, bn, bo, bp, bq, d7, d8, d9, ea, eb, ar, as, at, au int32
	var av, aw, ec, ed, ax, ay, az, aA, aB, aC, aD, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, x, y, z, A, B, C, D, aE, aF, aG int32
	var aH, aI, aJ, aK, ep, eq, E, F, aa, ab, G, aL, er, es, et, eu int32
	var ev, ew, ex, br, H, ey, R, S, T, ez, eA, aM, aN, eB, p, I int32
	var eC, eD, aO, eE, eF, aP, eG, eH, aQ, eI, eJ, aR, eK, eL, aS, eM int32
	var eN, ac int32
	var eO, gp, gq, gr int64
	_, _, _, _ = eZ, e2, e5, fa
	bs = 0
	eP = m.G0
	b = eP - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	eO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eO
	aT = m.G1
	gp = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gr
	if l3 == bs {
		goto C
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto b
	}
	if aU == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af + 75423
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af + 29282
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, af+106922, b+16)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ai == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aj == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ak == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if al == 0 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	bM = m.G1
	Fn6255(m, bM+75359, 3089, bM+2714)
	a = m.M
	ac = 0
e:
	m.G0 = b + 160
	return ac
av:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
aw:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bO = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[100])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[113])))
	fd = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fc, a1, fd)
	a = m.M
	if U == 0 {
		goto ax
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		l = U
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bP + 1
	l = U
F:
	fh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fi = m.G32
	if fh == fi {
		goto ay
	}
	q = 0
	J = l
	bW = b + 100
	bX = -2147483648
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	fj = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[114])))
	if r == 0 {
		b6 = q
		b7 = J
		goto aA
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bY + 1
aB:
	d = m.Env.PyObject_Vectorcall(m, J, bW, bX, r)
	a = m.M
	if q == 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto n
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto G
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto H
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if d != 0 {
		goto aC
	}
	b5 = 0
	b6 = b5
	b7 = b5
aA:
	a4 = 0
	bc = k
	bd = b6
	be = b7
	bf = a4
	bg = a4
	bh = a4
	bi = 3160
aD:
	if bd == 0 {
		goto aE
	}
	ax = bd
	ay = be
	az = bf
	aA = bc
	aB = bg
	aC = bh
	aD = bi
aF:
	ee = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ee <= 1073741823 {
		goto aG
	}
	x = ay
	y = 0
	z = az
	A = aA
	B = aB
	C = aC
	D = aD
c:
	if x == 0 {
		E = y
		F = z
		aa = A
		ab = B
		G = C
		aL = D
		goto o
	}
	aE = x
	aF = y
	aG = z
	aH = A
	aI = B
	aJ = C
	aK = D
aH:
	ep = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ep {
		E = aF
		F = aG
		aa = aH
		ab = aI
		G = aJ
		aL = aK
		goto o
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eq
	if eq != 0 {
		E = aF
		F = aG
		aa = aH
		ab = aI
		G = aJ
		aL = aK
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	E = aF
	F = aG
	aa = aH
	ab = aI
	G = aJ
	aL = aK
o:
	if F == 0 {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < er {
		goto p
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = es
	if es != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if G == 0 {
		goto q
	}
	et = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < et {
		goto q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eu
	if eu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	if E == 0 {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	ex = m.G1
	Fn6255(m, ex+75359, aL, ex+2714)
	a = m.M
	br = 0
	if ab == br {
		p = br
		I = aa
		goto f
	}
	R = br
	S = aa
	T = ab
s:
	ez = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ez {
		p = R
		I = S
		goto f
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eA
	if eA != 0 {
		p = R
		I = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	p = R
	I = S
f:
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eC {
		goto I
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eD
	if eD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aO == 0 {
		goto t
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eE {
		goto t
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eF
	if eF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto u
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eG {
		goto u
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eH
	if eH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aQ == 0 {
		goto v
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eI {
		goto v
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eJ
	if eJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aR == 0 {
		goto w
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eK {
		goto w
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eL
	if eL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aS == 0 {
		ac = p
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eM {
		ac = p
		goto e
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eN
	if eN != 0 {
		ac = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ac = p
	goto e
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ah == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD
	if bD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto d
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a0 != 0 {
		goto av
	}
	bB = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB + 75423
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	e8 = m.G16
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, bB+97034, b+48)
	a = m.M
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag + 75423
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag + 29282
	e3 = m.G16
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, ag+106922, b+64)
	a = m.M
	goto b
C:
	if l2 != 2 {
		goto au
	}
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 75423
	eW = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eW
	eX = m.G16
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, aZ+97034, b)
	a = m.M
	goto b
D:
	aX = 0
	eQ = m.G1
	eR = Fn6687(m, l3, l1+l2<<2, b+96, aX, b+128, l2, aU, eQ+75423, aX)
	a = m.M
	if eR < aX {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bv != 0 {
		bx = bv
		goto aI
	}
	eS = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[115])))
	bw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bw + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	bx = ad
aI:
	by = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if by != 0 {
		k = by
		goto aK
	}
	eT = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[115])))
	bz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bz + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	k = ae
aK:
	if 2 <= uint32(l2) {
		goto x
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if eU == 0 {
		bA = l2
		goto J
	}
	aY = l2 + 1
	if aY == 2 {
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b+128+aY<<2)))
	if eV != 0 {
		goto x
	}
	bA = aY
	goto J
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bu + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	goto D
at:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bt + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	goto E
g:
	eB = m.G1
	Fn6255(m, eB+75359, aM, eB+2714)
	a = m.M
	p = 0
	I = aN
	goto f
K:
	aM = 3160
	aN = k
	goto g
ax:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aO
	}
	fe = m.G20
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, bQ, ff)
	a = m.M
	if fg == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bR = Fn6258(m, a1)
	a = m.M
	if bR == 0 {
		goto K
	}
	l = bR
	goto F
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bS + 1
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bT + 1
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto L
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	q = a3
	J = a2
	bW = b + 96
	bX = 1
	goto az
a:
	ey = m.G1
	Fn6255(m, ey+75359, H, ey+2714)
	a = m.M
	R = 0
	S = d
	T = g
	goto s
M:
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	x = ei
	y = ej
	z = ek
	A = el
	B = em
	C = en
	D = eo
	goto c
N:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		x = as
		y = at
		z = au
		A = d
		B = g
		C = av
		D = aw
		goto c
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed == 0 {
		eh = ar
		ei = as
		ej = at
		ek = au
		el = d
		em = g
		en = av
		eo = aw
		goto M
	}
	x = as
	y = at
	z = au
	A = d
	B = g
	C = av
	D = aw
	goto c
O:
	eb = 0
	ar = d7
	as = d8
	at = eb
	au = d9
	av = eb
	aw = ea
	goto N
y:
	ar = f
	as = bn
	at = f
	au = bo
	av = bp
	aw = bq
	goto N
P:
	d6 = 0
	bn = d4
	bo = d6
	bp = d6
	bq = d5
	goto y
Q:
	d4 = 0
	d5 = 3171
	goto P
aE:
	x = be
	y = 0
	z = bf
	A = bc
	B = bg
	C = bh
	D = bi
	goto c
h:
	f4 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[116])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if dm == 0 {
		goto aR
	}
	f6 = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, c, dl)
	a = m.M
	f = f6
aS:
	dn = 3170
	if f == 0 {
		H = dn
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = do + 1
aT:
	dp = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[100])))
	bj = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[117])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bj, f9)
	a = m.M
	if Y == 0 {
		goto aU
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dq {
		j = Y
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dq + 1
	j = Y
R:
	gd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[118])))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if du == 0 {
		goto aV
	}
	gf = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	O = gf
aW:
	dv = 3171
	if O != 0 {
		goto aX
	}
	dw = 0
	bn = dw
	bo = j
	bp = dw
	bq = dv
	goto y
aY:
	fM = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[116])))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fN)+76))
	if cY == 0 {
		goto aZ
	}
	fO = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, c, cX, v)
	a = m.M
	cZ = fO
a0:
	c0 = 0
	if c0 <= cZ {
		goto a1
	}
	c8 = v
	c9 = 3165
a2:
	d7 = c8
	d8 = c0
	d9 = 0
	ea = c9
	goto O
aC:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto S
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	ca = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[100])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[119])))
	fl = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fk, a5, fl)
	a = m.M
	if V == 0 {
		goto a3
	}
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		n = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cb + 1
	n = V
T:
	fp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fq = m.G32
	if fp == fq {
		goto a4
	}
	ci = b + 100
	W = n
	K = 0
	cj = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	ck = 0
	g = Fn6235(m, W, ci, cj, ck)
	a = m.M
	if K == ck {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto U
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	if g != 0 {
		goto a6
	}
	aM = 3163
	aN = d
	goto g
a3:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto V
	}
	fm = m.G20
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, cc, fn)
	a = m.M
	if fo != 0 {
		goto a7
	}
	aM = 3163
	aN = d
	goto g
V:
	cd = Fn6258(m, a5)
	a = m.M
	if cd != 0 {
		n = cd
		goto T
	}
	aM = 3163
	aN = d
	goto g
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
a4:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ce {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ce + 1
a8:
	cf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cf + 1
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	ci = b + 96
	W = a6
	K = a7
	cj = 2
	goto a5
a6:
	fr = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[116])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cq == 0 {
		goto ba
	}
	ft = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	L = ft
bb:
	if L != 0 {
		goto bc
	}
	H = 3164
	goto a
ba:
	fu = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	L = fu
	goto bb
bc:
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto X
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	fv = m.G5
	if L != fv {
		goto h
	}
	ct = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[100])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[120])))
	fx = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fw, a8, fx)
	a = m.M
	if X == 0 {
		goto bd
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		h = X
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cu + 1
	h = X
Y:
	fB = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[121])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if cy == 0 {
		goto be
	}
	fD = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	o = fD
bf:
	if o != 0 {
		goto bg
	}
	a9 = 0
	aE = h
	aF = a9
	aG = a9
	aH = d
	aI = g
	aJ = a9
	aK = 3166
	goto aH
bd:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto Z
	}
	fy = m.G20
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cv, fz)
	a = m.M
	if fA != 0 {
		goto bh
	}
	H = 3165
	goto a
Z:
	cw = Fn6258(m, a8)
	a = m.M
	if cw != 0 {
		h = cw
		goto Y
	}
	H = 3165
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
be:
	fE = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	o = fE
	goto bf
bg:
	fF = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[122])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cA == 0 {
		goto bi
	}
	fH = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	s = fH
bj:
	if s != 0 {
		goto bk
	}
	cB = 0
	ax = o
	ay = h
	az = cB
	aA = d
	aB = g
	aC = cB
	aD = 3167
	goto aF
bi:
	fI = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	s = fI
	goto bj
bk:
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fK = m.G32
	if fJ == fK {
		goto bl
	}
	N = h
	t = 0
	cG = b + 100
	cH = -2147483648
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	fL = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[123])))
	if u == 0 {
		cT = o
		cU = N
		cV = t
		cW = s
		goto bn
	}
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cI + 1
bo:
	v = m.Env.PyObject_Vectorcall(m, N, cG, cH, u)
	a = m.M
	if t == 0 {
		goto A
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto A
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cK
	if cK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	cL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cL {
		goto aa
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cM
	if cM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cN {
		goto ab
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cO
	if cO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	cP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cP {
		goto ac
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cQ
	if cQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cR {
		goto ad
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cS
	if cS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	if v != 0 {
		goto aY
	}
	am = 0
	cT = am
	cU = am
	cV = am
	cW = am
bn:
	bc = d
	bd = cT
	be = cU
	bf = cV
	bg = g
	bh = cW
	bi = 3165
	goto aD
bl:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cC {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cC + 1
bp:
	cD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cD {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cD + 1
bq:
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	N = ba
	t = bb
	cG = b + 96
	cH = 1
	goto bm
aZ:
	fP = m.Env.PyObject_SetAttr(m, c, cX, v)
	a = m.M
	cZ = fP
	goto a0
br:
	fY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fZ = m.G11
	if fY != fZ {
		goto bs
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if da <= an {
		goto af
	}
	if an <= da>>1 {
		goto af
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = db + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(f0+an<<2))) = i
i:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto h
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto h
a1:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c1 {
		goto ah
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c2
	if c2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	fQ = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[124])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if c4 == 0 {
		goto bu
	}
	fS = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	e = fS
bv:
	if e != 0 {
		goto bw
	}
	H = 3169
	goto a
bu:
	fT = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	e = fT
	goto bv
bw:
	fU = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[116])))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if c6 == 0 {
		goto bx
	}
	fW = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	i = fW
by:
	c7 = 3169
	if i != 0 {
		goto br
	}
	c8 = e
	c9 = c7
	goto a2
bx:
	fX = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	i = fX
	goto by
bz:
	df = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < df {
		goto i
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dg
	if dg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto i
ai:
	d7 = e
	d8 = i
	d9 = de
	ea = c7
	goto O
bs:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	dd = 0
	ao = m.Env.PyObject_VectorcallMethod(m, f3, b+96, int32(-2147483646), dd)
	a = m.M
	if ao != 0 {
		goto bz
	}
	de = dd
	goto ai
af:
	dc = 0
	f1 = m.Env.PyList_Append(m, e, i)
	a = m.M
	if f1 < dc {
		de = dc
		goto ai
	}
	goto i
aR:
	f7 = m.Env.PyObject_GetAttr(m, c, dl)
	a = m.M
	f = f7
	goto aS
aU:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bA
	}
	ga = m.G20
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, dr, gb)
	a = m.M
	if gc == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	ds = Fn6258(m, bj)
	a = m.M
	if ds == 0 {
		goto Q
	}
	j = ds
	goto R
aV:
	gg = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	O = gg
	goto aW
aX:
	gh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gi = m.G32
	if gh == gi {
		goto bB
	}
	P = 0
	Z = j
	dB = b + 100
	dC = -2147483646
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	dD = 0
	Q = Fn6235(m, Z, dB, dC, dD)
	a = m.M
	if P == dD {
		goto B
	}
	dE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dE {
		goto B
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dF
	if dF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	dG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dG {
		goto aj
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dH
	if dH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	dI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dI {
		goto ak
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dJ
	if dJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	bm = 0
	if Q == bm {
		d4 = bm
		d5 = dv
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	gj = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[126])))
	if w == 0 {
		goto bD
	}
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dK {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dK + 1
bE:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[127])))
	ap = m.Env.PyObject_VectorcallMethod(m, gl, b+96, int32(-2147483646), w)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto al
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dN {
		goto am
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dO
	if dO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dP {
		goto an
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dQ
	if dQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto ao
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	if ap == 0 {
		H = dn
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dV + 1
bF:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dW
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, gn, b+96, int32(-2147483647), dW)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto aq
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	if dY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if aq != 0 {
		goto bG
	}
	H = 3176
	goto a
bB:
	bk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dx + 1
bH:
	dy = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dy {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dy + 1
bI:
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dz {
		goto ar
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dA
	if dA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	P = bl
	Z = bk
	dB = b + 96
	dC = 3
	goto bC
bD:
	bn = bm
	bo = 0
	bp = Q
	bq = 3170
	goto y
bG:
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d0
	if d0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	d1 = m.G5
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < d2 {
		R = d1
		S = d
		T = g
		goto s
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = d2 + 1
	R = d3
	S = d
	T = g
	goto s
aG:
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef
	eg = 0
	if ef != 0 {
		x = ay
		y = eg
		z = az
		A = aA
		B = aB
		C = aC
		D = aD
		goto c
	}
	eh = ax
	ei = ay
	ej = eg
	ek = az
	el = aA
	em = aB
	en = aC
	eo = aD
	goto M
}
func Fn8464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, er, b, es, et, f, a7, O, eu, ev, ah, a8, a9, ba, bb, bc int32
	var ew, aH, ex, P, bd, be, ey, ez, eA, bf, bg, g, bh, eB, aI, eC int32
	var Q, bi, bj, eD, eE, eF, bk, n, eG, bl, eH, bm, eI, eJ, A, bn int32
	var bo, eK, eL, aJ, aK, bp, bq, br, bs, B, bt, R, bu, bv, c, bw int32
	var bx, by, bz, bA, bB, bC, eM, aL, eN, S, bD, bE, eO, eP, eQ, bF int32
	var l, eR, bG, eS, bH, eT, eU, o, ai, bI, eV, eW, aM, aN, bJ, bK int32
	var bL, bM, C, T, bN, bO, bP, aj, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var eX, aO, eY, U, bY, bZ, eZ, e0, e1, b0, p, e2, b1, e3, b2, e4 int32
	var e5, q, b3, b4, e6, e7, aP, aQ, b5, b6, b7, b8, D, V, b9, ca int32
	var aR, W, cb, cc, cd, ce, e8, e9, ak, cf, cg, ch, ci, cj, ck, cl int32
	var cm, fa, aS, fb, X, cn, co, fc, fd, fe, cp, cq, cr, r, ff, cs int32
	var fg, ct, fh, fi, h, cu, cv, cw, cx, fj, fk, al, cy, aT, cz, cA int32
	var cB, cC, cD, cE, fl, aU, fm, Y, cF, cG, fn, fo, fp, cH, s, fq int32
	var cI, fr, cJ, fs, ft, i, cK, cL, cM, cN, fu, fv, am, cO, aV, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, Z, aa, E, an, cY, cZ, c0, c1 int32
	var c2, t, aW, fw, c3, c4, aX, c5, ab, c6, aY, c7, u, v, aZ, c8 int32
	var fx, a0, fy, ac, c9, da, fz, fA, fB, db, w, fC, dc, fD, dd, fE int32
	var fF, j, de, df, dg, dh, ad, fG, fH, ao, di, a1, dj, dk, dl, dm int32
	var dn, do, fI, a2, fJ, ae, dp, dq, fK, fL, fM, dr, x, fN, ds, fO int32
	var dt, fP, fQ, k, du, dv, dw, dx, a3, fR, fS, ap, dy, a4, dz, dA int32
	var dB, dC, dD, dE, dF, aq, dG, dH, dI, dJ, dK, dL, F, ar, as, fT int32
	var fU, at, dM, dN, dO, dP, dQ, dR, a5, d, e, dS, au, av, aw, ax int32
	var ay, dT, az, dU, dV, dW, dX, dY, dZ, aA, d0, d1, d2, aB, d3, d4 int32
	var d5, aC, d6, d7, d8, aD, aE, aF, d9, ea, y, aG, eb, ec, ed, ee int32
	var G, H, af, I, ef, eg, eh, ei, ej, ek, el, J, K, em, a6, L int32
	var N, en, eo, ep, eq, ag int32
	_ = fU
	z = 0
	er = m.G0
	b = er - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[129])))
	f = Fn8154(m, et, z, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == z {
		goto aC
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a7 + 1
aD:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ah = m.Env.PyObject_VectorcallMethod(m, ev, b+12, int32(-2147483647), O)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if ah != 0 {
		goto aE
	}
	d = O
	e = 533
a:
	dS = m.G1
	Fn8164(m, dS+60161, e, dS+1010)
	a = m.M
	a6 = d
I:
	L = 0
	N = a6
J:
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto K
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if N == 0 {
		ag = L
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ep {
		ag = L
		goto c
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eq
	if eq != 0 {
		ag = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ag = L
c:
	m.G0 = b + 32
	return ag
b:
	em = m.G1
	Fn8164(m, em+60161, K, em+1010)
	a = m.M
	a6 = J
	goto I
L:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	J = ek
	K = el
	goto b
f:
	ef = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ef {
		goto M
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eg
	if eg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	if G == 0 {
		J = H
		K = I
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eh {
		J = H
		K = I
		goto b
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ei
	if ei != 0 {
		J = H
		K = I
		goto b
	}
	ej = G
	ek = H
	el = I
	goto L
N:
	ee = 0
	G = ee
	H = ee
	af = g
	I = 534
	goto f
d:
	if y == 0 {
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eb {
		goto g
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ec
	if ec != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	ed = m.G1
	Fn8164(m, ed+60161, aG, ed+1010)
	a = m.M
	a6 = c
	goto I
O:
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d9 {
		y = aE
		aG = aF
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ea
	if ea != 0 {
		y = aE
		aG = aF
		goto d
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	y = aE
	aG = aF
	goto d
h:
	dT = *(*int32)(unsafe.Add(a, uint32(E)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aZ
	if az == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto i
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aA == 0 {
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d0 {
		goto l
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d1
	if d1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d2
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aB == d2 {
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d3 {
		goto m
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d4
	if d4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
m:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d5
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC == d5 {
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d6 {
		goto n
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d7
	if d7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d8
	if aw == d8 {
		y = ax
		aG = ay
		goto d
	}
	aD = aw
	aE = ax
	aF = ay
	goto O
e:
	aw = 0
	ax = au
	ay = av
	goto h
P:
	au = 0
	av = 539
	goto e
Q:
	au = ad
	av = 540
	goto e
o:
	bh = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[131])))
	aI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[133])))
	eC = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aI, eC)
	a = m.M
	if Q == 0 {
		goto aF
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bi {
		n = Q
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi + 1
	n = Q
R:
	eG = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[134])))
	eH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if bm == 0 {
		goto aG
	}
	eI = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, n, bl)
	a = m.M
	A = eI
aH:
	if A != 0 {
		goto aI
	}
	G = n
	H = 0
	af = g
	I = 534
	goto f
aC:
	bg = m.G1
	Fn8164(m, bg+60161, 531, bg+1010)
	a = m.M
	ag = z
	goto c
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ba {
		goto S
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb
	if bb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
S:
	bc = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[131])))
	aH = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[132])))
	ex = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aH, ex)
	a = m.M
	if P == 0 {
		goto aJ
	}
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bd {
		g = P
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bd + 1
	g = P
	goto o
aJ:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto T
	}
	ey = m.G20
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, be, ez)
	a = m.M
	if eA != 0 {
		goto aK
	}
	d = O
	e = 534
	goto a
T:
	bf = Fn8167(m, aH)
	a = m.M
	if bf != 0 {
		g = bf
		goto o
	}
	d = O
	e = 534
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aF:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aL
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bj, eE)
	a = m.M
	if eF == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bk = Fn8167(m, aI)
	a = m.M
	if bk == 0 {
		goto N
	}
	n = bk
	goto R
aG:
	eJ = m.Env.PyObject_GetAttr(m, n, bl)
	a = m.M
	A = eJ
	goto aH
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto U
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	eK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eL = m.G32
	if eK == eL {
		goto aM
	}
	B = 0
	bt = b + 16
	R = g
	bu = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	bv = 0
	c = Fn8157(m, R, bt, bu, bv)
	a = m.M
	if B == bv {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto V
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		goto W
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bB
	if bB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	if c != 0 {
		goto aO
	}
	d = 0
	e = 534
	goto a
aM:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bq {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bq + 1
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto X
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	B = aK
	bt = b + 12
	R = aJ
	bu = 2
	goto aN
aO:
	bC = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[131])))
	aL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[135])))
	eN = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aL, eN)
	a = m.M
	if S == 0 {
		goto aR
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		l = S
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bD + 1
	l = S
Y:
	eR = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[136])))
	eS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bH == 0 {
		goto aS
	}
	eT = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, l, bG)
	a = m.M
	o = eT
aT:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto aU
	}
	if 1073741823 < ai {
		goto Z
	}
	bI = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	eV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eW = m.G32
	if eV == eW {
		goto aV
	}
	C = 0
	T = o
	bN = b + 16
	bO = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	bP = 0
	aj = Fn8157(m, T, bN, bO, bP)
	a = m.M
	if C == bP {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bS {
		goto aa
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bT
	if bT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	if aj != 0 {
		goto aX
	}
	d = c
	e = 535
	goto a
aR:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto ab
	}
	eO = m.G20
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bE, eP)
	a = m.M
	if eQ != 0 {
		goto aY
	}
	d = c
	e = 535
	goto a
ab:
	bF = Fn8167(m, aL)
	a = m.M
	if bF != 0 {
		l = bF
		goto Y
	}
	d = c
	e = 535
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
aS:
	eU = m.Env.PyObject_GetAttr(m, l, bG)
	a = m.M
	o = eU
	goto aT
ac:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	if aa == an {
		goto r
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cY {
		goto r
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ
	if cZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	if Z == 0 {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1
	if c1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	t = *(*int32)(unsafe.Add(a, uint32(c2)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c2))) = aW
	if t == aW {
		goto aZ
	}
	fw = m.G5
	if t != fw {
		goto a0
	}
aZ:
	if t == 0 {
		goto t
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto t
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	c7 = 0
	u = c7
	v = c7
	aZ = aW
a1:
	Fn8368(m, E, b+28, b+24, b+20)
	a = m.M
	c8 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[131])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[137])))
	fy = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fx, a0, fy)
	a = m.M
	if ac == 0 {
		goto a2
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c9 {
		w = ac
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9 + 1
	w = ac
ad:
	fC = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[138])))
	fD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if dd == 0 {
		goto a3
	}
	fE = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, w, dc)
	a = m.M
	j = fE
a4:
	de = 539
	if j == 0 {
		au = w
		av = de
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
a5:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	ao = m.Env.PyObject_VectorcallMethod(m, fH, b+12, int32(-2147483647), ad)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		goto u
	}
	a1 = di + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		dk = a1
		goto a6
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dj {
		goto u
	}
	dk = dj
a6:
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dl
	if dl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if ao == 0 {
		au = ad
		av = de
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dm {
		goto af
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dn
	if dn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
af:
	do = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[131])))
	a2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[137])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fI, a2, fJ)
	a = m.M
	if ae == 0 {
		goto a7
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dp {
		x = ae
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp + 1
	x = ae
ag:
	fN = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[140])))
	fO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if dt == 0 {
		goto a8
	}
	fP = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, x, ds)
	a = m.M
	k = fP
a9:
	du = 540
	if k == 0 {
		aw = x
		ax = ad
		ay = du
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		goto ah
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dx + 1
ba:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	ap = m.Env.PyObject_VectorcallMethod(m, fS, b+12, int32(-2147483647), a3)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dy {
		goto v
	}
	a4 = dy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		dA = a4
		goto bb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz
bb:
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dB
	if dB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	dC = 0
	if ap == dC {
		aw = dC
		ax = a3
		ay = du
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dD {
		goto ai
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dE
	if dE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ai:
	dF = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aZ
	if aq == 0 {
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dH
	if dH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if u == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if as == 0 {
		goto aj
	}
	fT = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if fT == F {
		goto aj
	}
	fU = m.Env.PyException_SetTraceback(m, as, F)
	a = m.M
aj:
	at = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = as
	if at == 0 {
		goto z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dM {
		goto z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dN
	if dN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	if ar == 0 {
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dO {
		goto A
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dP
	if dP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	if F == 0 {
		goto B
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto B
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dR
	if dR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	d = c
	e = 537
	goto a
ak:
	Z = cX
	aa = c
	goto ac
C:
	cX = 0
	goto ak
D:
	ff = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[138])))
	fg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if ct == 0 {
		goto bc
	}
	fh = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, r, cs)
	a = m.M
	h = fh
bd:
	if h != 0 {
		goto be
	}
	aD = r
	aE = 0
	aF = 539
	goto O
aU:
	if 1073741823 < ai {
		J = c
		K = 535
		goto b
	}
	cq = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	cr = 535
	if cq != 0 {
		J = c
		K = cr
		goto b
	}
	ej = l
	ek = c
	el = cr
	goto L
aV:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bJ + 1
bf:
	bK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bK {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bK + 1
bg:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto al
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	C = aN
	T = aM
	bN = b + 12
	bO = 2
	goto aW
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bU {
		goto am
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bV
	if bV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
bh:
	bX = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[131])))
	aO = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[133])))
	eY = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aO, eY)
	a = m.M
	if U == 0 {
		goto bi
	}
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		p = U
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bY + 1
	p = U
an:
	e2 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[141])))
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if b2 == 0 {
		goto bj
	}
	e4 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, p, b1)
	a = m.M
	q = e4
bk:
	if q == 0 {
		cX = p
		goto ak
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto ao
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e7 = m.G32
	if e6 == e7 {
		goto bl
	}
	D = 0
	V = q
	b9 = b + 16
	ca = -2147483648
bm:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	W = Fn8157(m, V, b9, ca, aR)
	a = m.M
	if D == aR {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cb {
		goto E
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cc
	if cc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cd {
		goto ap
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	if W == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, e9, b+12, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto aq
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto ar
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	if ak != 0 {
		goto bn
	}
	cj = 0
	Z = cj
	aa = cj
	goto ac
bi:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto bo
	}
	eZ = m.G20
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bZ, e0)
	a = m.M
	if e1 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	b0 = Fn8167(m, aO)
	a = m.M
	if b0 == 0 {
		goto C
	}
	p = b0
	goto an
bj:
	e5 = m.Env.PyObject_GetAttr(m, p, b1)
	a = m.M
	q = e5
	goto bk
bl:
	aP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b5 + 1
bp:
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b6 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b6 + 1
bq:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		goto as
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	D = aQ
	V = aP
	b9 = b + 12
	ca = 1
	goto bm
bn:
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ck {
		goto at
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cl
	if cl != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
at:
	cm = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[131])))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[137])))
	fb = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fa, aS, fb)
	a = m.M
	if X == 0 {
		goto br
	}
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		r = X
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cn + 1
	r = X
	goto D
br:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto au
	}
	fc = m.G20
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, co, fd)
	a = m.M
	if fe != 0 {
		goto bs
	}
	d = c
	e = 539
	goto a
au:
	cp = Fn8167(m, aS)
	a = m.M
	if cp != 0 {
		r = cp
		goto D
	}
	d = c
	e = 539
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bc:
	fi = m.Env.PyObject_GetAttr(m, r, cs)
	a = m.M
	h = fi
	goto bd
be:
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cu {
		goto av
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cv
	if cv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cw + 1
bt:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	al = m.Env.PyObject_VectorcallMethod(m, fk, b+12, int32(-2147483647), cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto F
	}
	aT = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		cA = aT
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz
bu:
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cB
	if cB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if al == 0 {
		d = c
		e = 539
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cC {
		goto aw
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cD
	if cD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aw:
	cE = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[131])))
	aU = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[137])))
	fm = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fl, aU, fm)
	a = m.M
	if Y == 0 {
		goto bv
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cF {
		s = Y
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF + 1
	s = Y
ax:
	fq = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[140])))
	fr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cJ == 0 {
		goto bw
	}
	fs = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, s, cI)
	a = m.M
	i = fs
bx:
	if i != 0 {
		goto by
	}
	G = 0
	H = c
	af = s
	I = 540
	goto f
bv:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto ay
	}
	fn = m.G20
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cG, fo)
	a = m.M
	if fp != 0 {
		goto bz
	}
	d = c
	e = 540
	goto a
ay:
	cH = Fn8167(m, aU)
	a = m.M
	if cH != 0 {
		s = cH
		goto ax
	}
	d = c
	e = 540
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bw:
	ft = m.Env.PyObject_GetAttr(m, s, cI)
	a = m.M
	i = ft
	goto bx
by:
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cK {
		goto az
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cM {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cM + 1
bA:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cN
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	am = m.Env.PyObject_VectorcallMethod(m, fv, b+12, int32(-2147483647), cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cO {
		goto G
	}
	aV = cO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		cQ = aV
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP
bB:
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if am == 0 {
		d = c
		e = 540
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cS {
		goto aA
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cT
	if cT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	cU = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < cV {
		L = cU
		N = c
		goto J
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV + 1
	L = cW
	N = c
	goto J
a0:
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c5 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = c5 + 1
bC:
	ab = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if ab != 0 {
		goto bD
	}
	aY = 0
aB:
	u = aY
	v = aX
	aZ = t
	goto a1
bD:
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		aY = ab
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c6 + 1
	aY = ab
	goto aB
a2:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bE
	}
	fz = m.G20
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, da, fA)
	a = m.M
	if fB == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	db = Fn8167(m, a0)
	a = m.M
	if db == 0 {
		goto P
	}
	w = db
	goto ad
a3:
	fF = m.Env.PyObject_GetAttr(m, w, dc)
	a = m.M
	j = fF
	goto a4
a7:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto bF
	}
	fK = m.G20
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, dq, fL)
	a = m.M
	if fM == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dr = Fn8167(m, a2)
	a = m.M
	if dr == 0 {
		goto Q
	}
	x = dr
	goto ag
a8:
	fQ = m.Env.PyObject_GetAttr(m, x, ds)
	a = m.M
	k = fQ
	goto a9
}
func Fn10231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, b, bz, eA, aV, aW, bA, aX, bB, aY, eB, eC, bC, eD, bD, eE int32
	var bE, aZ, eF, av, eG, eH, eI, aw, bF, bG, ax, bH, a0, a1, bI, eJ int32
	var bJ, eK, bK, i, c, L, bL, eL, eM, N, eN, bM, bN, bO, eO, eP int32
	var eQ, ay, bP, bQ, bR, eR, bS, eS, bT, eT, eU, x, bU, eV, eW, O int32
	var a2, bV, bW, bX, bY, bZ, b0, X, eX, eY, b1, b2, eZ, e0, b3, e1 int32
	var b4, e2, b5, e3, b6, e4, e5, P, b7, e, s, e6, a3, y, e7, b8 int32
	var a4, b9, a5, ca, e8, a6, l, n, d, Q, cb, cc, e9, fa, f, cd int32
	var ce, cf, cg, ch, ci, cj, fb, fc, fd, ck, a7, fe, ff, o, cl, cm int32
	var cn, az, co, fg, fh, cp, cq, a8, z, cr, fi, cs, fj, ct, fk, fl int32
	var cu, cv, cw, fm, fn, R, cx, aA, cy, cz, cA, cB, cC, cD, cE, a9 int32
	var fo, fp, p, cF, cG, cH, aB, cI, fq, fr, cJ, cK, cL, ba, cM, cN int32
	var bb, cO, cP, cQ, fs, cR, ft, fu, cS, t, u, aC, cT, cU, A, B int32
	var Y, aD, cV, cW, v, bc, cX, S, cY, T, cZ, q, g, c0, fv, bd int32
	var fw, Z, c1, c2, fx, fy, fz, c3, h, fA, fB, fC, fD, c4, fE, c5 int32
	var be, c6, bf, bg, c7, c8, bh, c9, fF, aa, da, bi, bj, db, fG, dc int32
	var bk, U, fH, fI, fJ, aE, bl, dd, bm, de, fK, df, bn, dg, fL, dh int32
	var ab, bo, fM, aF, di, dj, fN, fO, aG, dk, dl, dm, dn, do, dp, aH int32
	var dq, V, dr, ds, fP, bp, fQ, ac, dt, du, fR, fS, fT, dv, j, fU int32
	var fV, ad, fW, fX, ae, af, dw, dx, bq, br, dy, dz, w, aI, C, aJ int32
	var dA, ag, dB, dC, dD, dE, dF, dG, ah, dH, dI, dJ, k, ai, aK, dK int32
	var dL, dM, r, dN, fY, dO, dP, dQ, bs, dR, aj, dS, bt, dT, ak, al int32
	var dU, dV, dW, dX, aL, dY, dZ, d0, d1, d2, d3, W, aM, aN, fZ, f0 int32
	var aO, d4, d5, d6, d7, d8, d9, bu, D, ea, aP, eb, ec, ed, ee, ef int32
	var eg, am, an, ao, ap, aq, ar, as, at, aQ, eh, ei, bv, bw, bx, ej int32
	var aR, ek, el, aS, em, en, eo, by, E, F, G, H, ep, eq, I, J int32
	var K, er, es, et, eu, aT, ev, ew, aU, ex, ey, au int32
	var f1 int64
	_, _, _, _, _ = eI, eN, eQ, fO, f0
	ez = m.G0
	b = ez - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bz = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eA
	f1 = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f1
	if l3 == 0 {
		goto V
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto o
	}
	if aV == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 78373
	eN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aC
	}
	bM = N + 7868
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	if l2 < 1 {
		goto aE
	}
	bN = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bN
	if l2 < 1 {
		goto aG
	}
	bO = N + 29282
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, N+106922, b)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
p:
	bR = m.G1
	Fn10062(m, bR+78348, 626, bR+1036)
	a = m.M
	au = 0
j:
	m.G0 = b + 112
	return au
k:
	if J == 0 {
		goto q
	}
	er = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < er {
		goto q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = es
	if es != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if K == 0 {
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto r
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT == 0 {
		goto s
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ev {
		goto s
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ew
	if ew != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aU == 0 {
		au = I
		goto j
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ex {
		au = I
		goto j
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ey
	if ey != 0 {
		au = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	au = I
	goto j
c:
	ep = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ep {
		I = E
		J = F
		K = G
		goto k
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eq
	if eq != 0 {
		I = E
		J = F
		K = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	I = E
	J = F
	K = G
	goto k
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	eo = m.G1
	Fn10062(m, eo+78348, ej, eo+1036)
	a = m.M
	by = 0
	if bx == by {
		I = by
		J = bv
		K = bw
		goto k
	}
	E = by
	F = bv
	G = bw
	H = bx
	goto c
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eh {
		goto v
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ei
	if ei != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	bv = aq
	bw = ar
	bx = as
	ej = at
	goto Y
Z:
	b1 = m.G5
	if i == b1 {
		P = b1
		goto e
	}
	b2 = 0
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[145])))
	b3 = Fn10194(m, i, e0)
	a = m.M
	if b2 <= b3 {
		goto aI
	}
	aq = b2
	ar = i
	as = 0
	at = 628
	goto d
aJ:
	eR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[146])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bT == 0 {
		goto aK
	}
	eT = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	x = eT
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	if x != 0 {
		goto aM
	}
	bU = 0
	bv = bU
	bw = i
	bx = bU
	ej = 627
	goto Y
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bL + 1
aN:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[147])))
	if eM != 0 {
		goto aJ
	}
	goto Z
V:
	switch l2 + -1 {
	case 0:
		a0 = 0
		goto aa
	case 1:
		goto aO
	default:
		goto aB
	}
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto i
W:
	aY = 0
	eB = m.G1
	eC = Fn10163(m, l3, l1+l2<<2, b+64, aY, b+80, l2, aV, eB+78373, aY)
	a = m.M
	if eC < aY {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		aZ = bC
		goto aP
	}
	eD = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < bD {
		goto aQ
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = bD + 1
aQ:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	aZ = bE
aP:
	if l2 != 0 {
		i = aZ
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eF != 0 {
		i = aZ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 78373
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 107542
	eG = m.G16
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, av+106922, b+32)
	a = m.M
	goto o
X:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bB {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bB + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	goto W
aA:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bA {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	goto X
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bI + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	if a0 != 0 {
		i = a0
		goto l
	}
	eJ = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < bJ {
		goto aU
	}
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(eK))) = bJ + 1
aU:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	i = bK
	goto l
aO:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bH {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bH + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	a0 = ax
	goto aa
aC:
	bM = N + 8549
	goto aD
aE:
	bN = 1
	goto aF
aG:
	bO = N + 107542
	goto aH
aK:
	eU = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	x = eU
	goto aL
aM:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[148])))
	O = Fn10043(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	a2 = 627
	bV = 0
	if O == 0 {
		aq = bV
		ar = i
		as = 0
		at = a2
		goto d
	}
	bW = Fn10199(m, x, O)
	a = m.M
	if !(0 <= bW) {
		aq = bV
		ar = i
		as = 0
		at = a2
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto ab
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto ac
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bW != 0 {
		goto Z
	}
	X = 0
	eX = m.G12
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	Fn10099(m, eY, X, X, X)
	a = m.M
	aq = X
	ar = i
	as = X
	at = a2
	goto d
e:
	b7 = 0
	e = m.Env.PyList_New(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	if e != 0 {
		goto aW
	}
	am = P
	an = b7
	ao = 0
	ap = 630
m:
	aq = an
	ar = am
	as = ao
	at = ap
	goto d
aI:
	if b3 == 0 {
		P = i
		goto e
	}
	e1 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < b4 {
		goto aX
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = b4 + 1
aX:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	e3 = m.G5
	if 1073741823 < b5 {
		P = e3
		goto e
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	e4 = m.G5
	if b6 != 0 {
		P = e4
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e5 = m.G5
	P = e5
	goto e
aW:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	a3 = e6
aY:
	y = *(*int32)(unsafe.Add(a, uint32(a3)))
	if y == 0 {
		goto aZ
	}
	e7 = m.G5
	if y != e7 {
		goto a0
	}
aZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if b8 != 0 {
		a3 = b8
		goto aY
	}
	a4 = 0
	a6 = a4
	l = a4
	n = a4
a1:
	d = P
	Q = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
a3:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, fa, b+64, int32(-2147483647), cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto ad
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f != 0 {
		goto a4
	}
	A = d
	B = Q
	Y = 632
w:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cV {
		goto x
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cW
	if cW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
x:
	v = *(*int32)(unsafe.Add(a, uint32(s)+88))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if v != 0 {
		goto a5
	}
	cX = 0
	q = cX
	g = cX
y:
	c0 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[150])))
	bd = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[151])))
	fw = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fv, bd, fw)
	a = m.M
	if Z == 0 {
		goto a6
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c1 {
		h = Z
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1 + 1
	h = Z
ae:
	if g == h {
		aF = 1
		goto z
	}
	fA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+84))
	if -1 < fB {
		goto A
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fC&64 == 0 {
		goto A
	}
	fD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fD)+84))
	if -1 < c4 {
		goto af
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if fE&64 == 0 {
		goto af
	}
	c5 = 1
	if g == h {
		aa = c5
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if be == 0 {
		goto a7
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 1 <= c6 {
		goto a8
	}
	da = 0
a9:
	aF = da
z:
	di = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < di {
		goto ag
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	if dj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	if v == 0 {
		goto ah
	}
	fN = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if fN == q {
		goto ah
	}
	fO = m.Env.PyException_SetTraceback(m, v, q)
	a = m.M
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = v
	if aG == 0 {
		goto B
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dk {
		goto B
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dl
	if dl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	if g == 0 {
		goto C
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto C
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dn
	if dn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if q == 0 {
		goto D
	}
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto D
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	if aF == aH {
		D = Y
		goto E
	}
	dq = m.G1
	Fn10062(m, dq+78348, Y, dq+1036)
	a = m.M
	Fn10164(m, s, b+100, b+108, b+104)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dr {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dr + 1
ba:
	ds = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[150])))
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[151])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bp, fQ)
	a = m.M
	if ac == 0 {
		goto bb
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		j = ac
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dt + 1
	j = ac
ai:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[152])))
	ad = m.Env.PyBytes_Join(m, fV, e)
	a = m.M
	if ad == 0 {
		k = j
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fX = m.G32
	if fW == fX {
		goto bc
	}
	w = 0
	aI = b + 68
	C = j
	aJ = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	dA = 0
	ag = Fn10046(m, C, aI, aJ, dA)
	a = m.M
	if w == dA {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	dD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	ah = 0
	if ag == ah {
		k = ah
		goto b
	}
	dH = 0
	Fn10099(m, ag, dH, dH, V)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dI {
		k = ah
		goto b
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dJ
	if dJ != 0 {
		k = ah
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k = ah
b:
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	if k == aK {
		goto H
	}
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dK {
		goto H
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dL
	if dL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	dM = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	r = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if r == dN {
		goto bd
	}
	fY = m.G5
	if r != fY {
		goto be
	}
bd:
	dO = 0
	if r == dO {
		goto I
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		goto I
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dQ
	if dQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	dT = 0
	ak = dT
	al = dT
	dU = dO
bf:
	Fn10164(m, ai, b+96, b+92, b+88)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dV {
		goto al
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dW
	if dW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	dX = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dU
	if aL == 0 {
		goto J
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dY {
		goto J
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dZ
	if dZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	if ak == 0 {
		goto K
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d0 {
		goto K
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d1
	if d1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	if al == 0 {
		goto L
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d2 {
		goto L
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d3
	if d3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aN == 0 {
		goto am
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if fZ == W {
		goto am
	}
	f0 = m.Env.PyException_SetTraceback(m, aN, W)
	a = m.M
am:
	aO = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = aN
	if aO == 0 {
		goto M
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d4 {
		goto M
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d5
	if d5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
M:
	if aM == 0 {
		goto N
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d6 {
		goto N
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d7
	if d7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if W == 0 {
		goto O
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d8 {
		goto O
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d9
	if d9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	D = 644
E:
	ea = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = a6
	if aP == 0 {
		goto P
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eb {
		goto P
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ec
	if ec != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
P:
	if l == 0 {
		goto Q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ed {
		goto Q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ee
	if ee != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if n == 0 {
		am = A
		an = B
		ao = e
		ap = D
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ef {
		am = A
		an = B
		ao = e
		ap = D
		goto m
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eg
	if eg != 0 {
		am = A
		an = B
		ao = e
		ap = D
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	am = A
	an = B
	ao = e
	ap = D
	goto m
a0:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b9 + 1
bg:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ca {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ca + 1
bh:
	e8 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	a6 = y
	l = a5
	n = e8
	goto a1
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aC == 0 {
		goto R
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cT {
		goto R
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cU
	if cU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
R:
	A = t
	B = f
	Y = u
	goto w
bi:
	t = bb
	u = 641
	goto a
a4:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
bj:
	if Q == 0 {
		goto S
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ci {
		goto an
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fb = m.G5
	if f == fb {
		goto n
	}
	fc = m.G5
	if d != fc {
		goto bk
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = fd
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	if 1073741823 < a9 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, fp, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto ao
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if p != 0 {
		goto bn
	}
	A = d
	B = f
	Y = 638
	goto w
n:
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[152])))
	R = m.Env.PyBytes_Join(m, fn, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	if R != 0 {
		goto bo
	}
	t = d
	u = 642
	goto a
bk:
	ck = Fn10232(m, d, f)
	a = m.M
	if !(0 <= ck) {
		t = d
		u = 633
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ck == 0 {
		a9 = a7
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	if 1073741823 < a7 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto ap
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if o == 0 {
		A = d
		B = f
		Y = 634
		goto w
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cn <= az {
		goto aq
	}
	if az <= cn>>1 {
		goto aq
	}
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = co + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az + 1
	fg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fg+az<<2))) = o
br:
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto ar
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	z = Fn10226(m, f, d, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	cr = 635
	if z == a8 {
		t = d
		u = cr
		goto a
	}
	fi = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[154])))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fj)+76))
	if ct == 0 {
		goto bs
	}
	fk = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, c, cs, z)
	a = m.M
	cu = fk
bt:
	if cu < 0 {
		t = d
		u = cr
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto n
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto n
aq:
	fh = m.Env.PyList_Append(m, e, o)
	a = m.M
	if fh != -1 {
		goto br
	}
	t = d
	u = 634
	goto a
bs:
	fl = m.Env.PyObject_SetAttr(m, c, cs, z)
	a = m.M
	cu = fl
	goto bt
bo:
	cx = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = a6
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cy
	if aA == cy {
		goto T
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cz {
		goto T
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cA
	if cA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
T:
	if l == 0 {
		goto U
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto U
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	if n == 0 {
		E = R
		F = f
		G = d
		H = e
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(cD <= 1073741823) {
		E = R
		F = f
		G = d
		H = e
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		E = R
		F = f
		G = d
		H = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	E = R
	F = f
	G = d
	H = e
	goto c
bn:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cH <= aB {
		goto as
	}
	if aB <= cH>>1 {
		goto as
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cI + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB + 1
	fq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fq+aB<<2))) = p
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cJ {
		goto at
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cK
	if cK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cL = m.G5
	if d == cL {
		bb = cL
		goto au
	}
	ba = Fn10226(m, d, f, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	if ba != 0 {
		goto bw
	}
	t = d
	u = 640
	goto a
as:
	fr = m.Env.PyList_Append(m, e, p)
	a = m.M
	if fr != -1 {
		goto bv
	}
	t = d
	u = 638
	goto a
au:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[145])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[154])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fs)+76))
	if cR == 0 {
		goto bx
	}
	ft = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, c, cQ, cP)
	a = m.M
	cS = ft
by:
	if 0 <= cS {
		d = bb
		Q = f
		goto a2
	}
	goto bi
bw:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto av
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bb = ba
	goto au
bx:
	fu = m.Env.PyObject_SetAttr(m, c, cQ, cP)
	a = m.M
	cS = fu
	goto by
a5:
	S = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cY + 1
bz:
	T = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	if T == 0 {
		q = 0
		g = S
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		q = T
		g = S
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cZ + 1
	q = T
	g = S
	goto y
a6:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto aw
	}
	fx = m.G20
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, c2, fy)
	a = m.M
	if fz != 0 {
		goto bA
	}
	D = 643
	goto E
aw:
	c3 = Fn10065(m, bd)
	a = m.M
	if c3 != 0 {
		h = c3
		goto ae
	}
	D = 643
	goto E
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
A:
	fM = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	aF = fM
	goto z
af:
	if c4&67108864 == 0 {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bi {
		goto bB
	}
	bo = 0
ax:
	aF = bo
	goto z
f:
	da = aa
	goto a9
a7:
	bh = g
bC:
	if bh == 0 {
		goto bD
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if c9 != h {
		bh = c9
		goto bC
	}
	aa = c5
	goto f
a8:
	bf = be + 16
	bg = c6 + -1
bE:
	c7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	c8 = base.B2i32(c7 == h)
	if c7 == h {
		aa = c8
		goto f
	}
	if bg != 0 {
		bf = bf + 4
		bg = bg + -1
		goto bE
	}
	aa = c8
	goto f
bD:
	fF = m.G23
	aa = base.B2i32(h == fF)
	goto f
bB:
	bj = h + 16
	db = bi
bF:
	fG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if g == fG {
		goto bG
	}
	dc = db + -1
	if dc != 0 {
		bj = bj + 4
		db = dc
		goto bF
	}
	bk = 0
bH:
	U = *(*int32)(unsafe.Add(a, uint32(h+16+bk<<2)))
	fH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < fI {
		goto g
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(U)+87)))
	if fJ&64 == 0 {
		goto g
	}
	aE = 1
	if g == U {
		ab = aE
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bl == 0 {
		goto bI
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if dd < 1 {
		goto g
	}
	bm = bl + 16
	de = dd
bJ:
	fK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fK == U {
		ab = aE
		goto h
	}
	df = de + -1
	if df == 0 {
		goto g
	}
	bm = bm + 4
	de = df
	goto bJ
bG:
	bo = 1
	goto ax
h:
	bo = ab
	goto ax
bK:
	ab = 0
	goto h
g:
	dh = bk + 1
	if dh != bi {
		bk = dh
		goto bH
	}
	goto bK
bI:
	bn = g
bL:
	if bn == 0 {
		goto bM
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if dg != U {
		bn = dg
		goto bL
	}
	ab = aE
	goto h
bM:
	fL = m.G23
	if U == fL {
		ab = aE
		goto h
	}
	goto g
bb:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto ay
	}
	fR = m.G20
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, du, fS)
	a = m.M
	if fT != 0 {
		goto bN
	}
	k = 0
	goto b
ay:
	dv = Fn10065(m, bp)
	a = m.M
	if dv != 0 {
		j = dv
		goto ai
	}
	k = 0
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bc:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dw {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dw + 1
bO:
	dx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dx {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx + 1
bP:
	bq = 2
	br = b + 64
	dy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dy {
		w = af
		aI = br
		C = ae
		aJ = bq
		goto F
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dz
	if dz != 0 {
		w = af
		aI = br
		C = ae
		aJ = bq
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = af
	aI = br
	C = ae
	aJ = bq
	goto F
be:
	bs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dR {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dR + 1
bQ:
	aj = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aj != 0 {
		goto bR
	}
	bt = 0
az:
	ak = bs
	al = bt
	dU = r
	goto bf
bR:
	dS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dS {
		bt = aj
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dS + 1
	bt = aj
	goto az
}
func Fn10237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eT, b, bJ, eU, aA, bK, a1, bL, a2, bM, a3, eV, eW, a4, bN, a5 int32
	var bO, aB, eX, eY, eZ, a6, e0, e1, bP, a7, a8, bQ, e2, bR, bS, a9 int32
	var J, K, e3, e4, e5, e6, bT, ba, d, aC, e7, e8, e9, bU, fa, bV int32
	var fb, fc, F, aD, bb, fd, fe, L, bW, bX, bY, bZ, b0, b1, aE, ff int32
	var fg, fh, bc, b2, fi, fj, bd, be, U, V, W, z, fk, bf, G, fl int32
	var b3, bg, b4, bh, b5, fm, bi, w, x, bj, f, e, h, p, N, b6 int32
	var b7, fn, fo, c, b8, b9, ca, cb, fp, cc, cd, ce, cf, O, cg, ch int32
	var ci, cj, fq, fr, v, ck, cl, cm, cn, A, fs, co, ft, cp, fu, fv int32
	var cq, cr, cs, bk, ct, cu, cv, cw, aF, cx, cy, cz, cA, cB, cC, cD int32
	var fw, fx, cE, cF, cG, cH, fy, X, bl, cI, cJ, P, fz, bm, cK, cL int32
	var H, cM, cN, cO, fA, fB, i, cP, cQ, cR, cS, cT, fC, fD, fE, cU int32
	var cV, cW, cX, fF, Y, bn, cY, cZ, Q, fG, aG, c0, c1, bo, c2, c3 int32
	var bp, c4, c5, c6, c7, c8, fH, c9, fI, fJ, da, db, aH, dc, dd, de int32
	var df, dg, dh, di, bq, dj, dk, dl, aI, aJ, aK, aL, dm, dn, do, dp int32
	var dq, dr, j, k, g, l, r, n, B, br, ds, R, dt, S, du, o int32
	var y, dv, fK, bs, fL, Z, dw, dx, fM, fN, fO, dy, q, fP, fQ, fR int32
	var fS, dz, fT, dA, bt, dB, bu, bv, dC, dD, bw, dE, fU, aa, dF, bx int32
	var by, dG, fV, dH, bz, T, fW, fX, fY, aM, bA, dI, bB, dJ, fZ, dK int32
	var bC, dL, f0, dM, ab, bD, f1, aN, dN, dO, f2, f3, aO, dP, dQ, dR int32
	var dS, dT, dU, ac, aP, f4, bE, f5, ad, dV, dW, f6, f7, f8, dX, u int32
	var dY, bF, f9, C, dZ, ae, ga, af, d0, d1, gb, ag, d2, d3, d4, gc int32
	var ah, d5, d6, gd, ge, ai, aj, d7, d8, bG, bH, d9, ea, D, aQ, I int32
	var aR, eb, ak, ec, ed, ee, ef, eg, eh, al, bI, ei, ej, gf, gg, gh int32
	var gi, gj, s, t, ek, aS, el, em, en, eo, ep, eq, am, an, E, ao int32
	var ap, aq, ar, aT, er, es, aU, et, eu, aV, ev, ew, ex, ey, ez, as int32
	var at, au, av, aw, ax, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aW int32
	var eK, eL, aX, eM, eN, ay, aY, gk, gl, gm, aZ, eO, eP, a0, eQ, eR int32
	var eS, az int32
	var gn int64
	_, _, _, _ = eZ, f3, gj, gm
	eT = m.G0
	b = eT - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bJ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eU
	gn = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gn
	if l3 == 0 {
		goto S
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto g
	}
	if aA == 0 {
		goto S
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto T
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB + 78291
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB + 29282
	eX = m.G16
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, aB+106922, b+16)
	a = m.M
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a0 == 0 {
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eQ {
		goto o
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eR
	if eR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	eS = m.G1
	Fn10062(m, eS+78266, 646, eS+1036)
	a = m.M
	az = 0
i:
	m.G0 = b + 112
	return az
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ == 0 {
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eO {
		goto h
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eP
	if eP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 78291
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY + 29282
	gk = m.G16
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, aY+106922, b+48)
	a = m.M
	goto g
aD:
	ay = J + 2
	goto c
aE:
	ay = J + 3
	goto c
j:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[147])))
	if e8 == aC {
		goto U
	}
	e9 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[146])))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if bV == 0 {
		goto aF
	}
	fb = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	F = fb
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	aD = 647
	bb = 0
	if F == bb {
		U = bb
		V = aD
		goto k
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[148])))
	L = Fn10043(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	if L == 0 {
		U = bb
		V = aD
		goto k
	}
	bW = 0
	bX = Fn10199(m, F, L)
	a = m.M
	if bX < bW {
		U = bW
		V = aD
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		goto V
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	if bZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b0 {
		goto W
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b1
	if b1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bX != 0 {
		goto U
	}
	aE = 0
	ff = m.G12
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	Fn10099(m, fg, aE, aE, aE)
	a = m.M
	U = aE
	V = aD
k:
	W = 0
	am = W
	an = W
	E = W
	ao = U
	ap = W
	aq = V
	ar = W
l:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		goto p
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aU == 0 {
		goto q
	}
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		goto q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu
	if eu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aV == 0 {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
r:
	if E == 0 {
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ex {
		goto s
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ey
	if ey != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	ez = m.G1
	Fn10062(m, ez+78266, aq, ez+1036)
	a = m.M
	as = am
	at = an
	au = 0
	av = ao
	aw = ap
	ax = ar
aH:
	if av == 0 {
		goto t
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eA {
		goto t
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eB
	if eB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	if at == 0 {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eC {
		goto u
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eD
	if eD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	eE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eE {
		goto v
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eF
	if eF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if ax == 0 {
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eG {
		goto w
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eH
	if eH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
w:
	if aw == 0 {
		goto x
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eI {
		goto x
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eJ
	if eJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aW == 0 {
		goto y
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eK {
		goto y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eL
	if eL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
y:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aX == 0 {
		az = au
		goto i
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eM {
		az = au
		goto i
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eN
	if eN != 0 {
		az = au
		goto i
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	az = au
	goto i
X:
	bP = (2 - l2) & 3
	if bP == 0 {
		a9 = l2
		goto aI
	}
	a7 = l2
	a8 = b + 88 + l2<<2
	bQ = bP
aJ:
	e2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if e2 == 0 {
		ay = a7
		goto c
	}
	bR = a7 + 1
	bS = bQ + -1
	if bS != 0 {
		a7 = bR
		a8 = a8 + 4
		bQ = bS
		goto aJ
	}
	a9 = bR
aI:
	if uint32(l2+1) < 3 {
		goto j
	}
	J = a9
	K = b + 88 + a9<<2
aK:
	e3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if e3 == 0 {
		ay = J
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if e4 != 0 {
		goto aL
	}
	ay = J + 1
	goto c
aA:
	a6 = 0
	e0 = m.G1
	e1 = Fn10163(m, l3, bK, b+72, a6, b+88, l2, aA, e0+78291, a6)
	a = m.M
	if e1 < a6 {
		goto g
	}
	goto X
S:
	if l2 != 2 {
		goto aC
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bN {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a5
	goto j
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bM {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bM + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = 0
	eV = m.G1
	eW = Fn10163(m, l3, bK, b+72, a3, b+88, l2, aA, eV+78291, a3)
	a = m.M
	if eW < a3 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto X
aB:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bL + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	goto T
aL:
	e5 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if e5 == 0 {
		goto aD
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if e6 == 0 {
		goto aE
	}
	bT = J + 4
	if bT != 2 {
		J = bT
		K = K + 16
		goto aK
	}
	goto j
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(z)+92))
	bf = fk
aR:
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	if G == 0 {
		goto aS
	}
	fl = m.G5
	if G != fl {
		goto aT
	}
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if b3 != 0 {
		bf = b3
		goto aR
	}
	bg = 0
	bi = bg
	w = bg
	x = bg
aU:
	bj = 0
	f = be
	e = bd
	h = bj
	p = bj
	N = bj
aV:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
aW:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, fo, b+72, int32(-2147483647), b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	if c != 0 {
		goto aX
	}
	j = N
	k = f
	g = e
	l = h
	r = 652
	n = p
a:
	B = *(*int32)(unsafe.Add(a, uint32(z)+88))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	if B != 0 {
		goto aY
	}
	ds = 0
	o = ds
	y = ds
z:
	dv = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[150])))
	bs = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[151])))
	fL = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fK, bs, fL)
	a = m.M
	if Z == 0 {
		goto aZ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dw {
		q = Z
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dw + 1
	q = Z
Z:
	if o == q {
		aN = 1
		goto A
	}
	fP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+84))
	if -1 < fQ {
		goto B
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if fR&64 == 0 {
		goto B
	}
	fS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(fS)+84))
	if -1 < dz {
		goto aa
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if fT&64 == 0 {
		goto aa
	}
	dA = 1
	if o == q {
		aa = dA
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bt == 0 {
		goto a0
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if 1 <= dB {
		goto a1
	}
	dF = 0
a2:
	aN = dF
A:
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dN {
		goto ab
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	if B == 0 {
		goto ac
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if f2 == y {
		goto ac
	}
	f3 = m.Env.PyException_SetTraceback(m, B, y)
	a = m.M
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = B
	if aO == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
C:
	if o == 0 {
		goto D
	}
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dR {
		goto D
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dS
	if dS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if y == 0 {
		goto E
	}
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto E
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dU
	if dU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	if aN == ac {
		s = ac
		t = r
		goto b
	}
	aP = m.G1
	Fn10062(m, aP+78266, r, aP+1036)
	a = m.M
	Fn10164(m, z, b+100, b+108, b+104)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[150])))
	bE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[151])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bE, f5)
	a = m.M
	if ad == 0 {
		goto a3
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dV {
		u = ad
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dV + 1
	u = ad
ad:
	dY = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	if bF == 0 {
		goto ae
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if f9 == 0 {
		goto ae
	}
	C = 668
	dZ = 0
	ae = m.Env.PyLong_FromSsize_t(m, dZ)
	a = m.M
	if ae == dZ {
		s = u
		t = C
		goto b
	}
	ga = m.G5
	af = m.Env.PySlice_New(m, ae, g, ga)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d0 {
		goto af
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d1
	if d1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
af:
	if af == 0 {
		s = u
		t = C
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ag = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, ba, af)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d2 {
		goto ag
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d3
	if d3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	if ag == 0 {
		s = u
		t = C
		goto b
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	gc = m.G42
	ah = Fn10046(m, gc, b+76, -2147483647, d4)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d5 {
		goto ah
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d6
	if d6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	if ah == 0 {
		s = u
		t = C
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ge = m.G32
	if gd == ge {
		goto a4
	}
	D = 0
	aQ = b + 76
	I = u
	aR = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	eb = 0
	ak = Fn10046(m, I, aQ, aR, eb)
	a = m.M
	if D == eb {
		goto G
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ec {
		goto G
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ed
	if ed != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	ee = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ee {
		goto ai
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ef
	if ef != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ai:
	eg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eg {
		goto aj
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eh
	if eh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	al = 0
	if ak == al {
		s = al
		t = C
		goto b
	}
	bI = 0
	Fn10099(m, ak, bI, bI, bI)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ei {
		s = al
		t = C
		goto b
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ej
	if ej != 0 {
		s = al
		t = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	s = al
	t = C
b:
	ek = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bi
	if aS == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	if w == 0 {
		goto I
	}
	en = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < en {
		goto I
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eo
	if eo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if x == 0 {
		am = j
		an = k
		E = s
		ao = g
		ap = l
		aq = t
		ar = n
		goto l
	}
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		am = j
		an = k
		E = s
		ao = g
		ap = l
		aq = t
		ar = n
		goto l
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		am = j
		an = k
		E = s
		ao = g
		ap = l
		aq = t
		ar = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	am = j
	an = k
	E = s
	ao = g
	ap = l
	aq = t
	ar = n
	goto l
U:
	fh = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[145])))
	b2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b2 {
		bd = bc
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b2 + 1
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[145])))
	bd = fj
a5:
	be = m.Env.PyMemoryView_FromObject(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	if be != 0 {
		goto aQ
	}
	U = bd
	V = 649
	goto k
aF:
	fc = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	F = fc
	goto aG
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b4 + 1
a6:
	bh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b5 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b5 + 1
a7:
	fm = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	bi = G
	w = bh
	x = fm
	goto aU
ak:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	j = c
	k = f
	g = e
	l = dp
	r = dq
	n = dr
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dm {
		j = c
		k = f
		g = e
		l = aJ
		r = aK
		n = aL
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dn
	if dn != 0 {
		j = c
		k = f
		g = e
		l = aJ
		r = aK
		n = aL
		goto a
	}
	do = aI
	dp = aJ
	dq = aK
	dr = aL
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	aI = bq
	aJ = dj
	aK = dk
	aL = dl
	goto al
an:
	bq = dh
	dj = h
	dk = di
	dl = p
	goto am
ao:
	j = c
	k = bo
	g = df
	l = H
	r = dg
	n = i
	goto a
a8:
	db = 659
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH == 0 {
		j = c
		k = f
		g = e
		l = h
		r = db
		n = v
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dc {
		j = c
		k = f
		g = e
		l = h
		r = db
		n = v
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dd
	de = 659
	if dd != 0 {
		j = c
		k = f
		g = e
		l = h
		r = de
		n = v
		goto a
	}
	do = aH
	dp = h
	dq = de
	dr = v
	goto ak
a9:
	df = bp
	dg = 665
	goto ao
aX:
	if N == 0 {
		goto J
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	fp = m.G5
	if c != fp {
		goto ba
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
bb:
	cu = e
	cv = p
bc:
	cw = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bi
	if aF == 0 {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cx {
		goto K
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cy
	if cy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	if w == 0 {
		goto L
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto L
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	if cA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if x == 0 {
		goto M
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	as = c
	at = f
	au = cu
	av = e
	aw = h
	ax = cv
	goto aH
bd:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
be:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+87)))
	if fx&1 == 0 {
		goto bf
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cF = int32(uint32(cE) >> 3)
	switch cF {
	case 0:
		bm = cF
		goto N
	case 1:
		goto bg
	default:
	}
	fy = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	P = fy
m:
	if P != -1 {
		bm = P
		goto N
	}
bh:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		bm = -1
		goto N
	}
	dh = c
	di = 661
	goto an
ba:
	ce = 656
	cf = m.Env.PyObject_Size(m, f)
	a = m.M
	if cf == -1 {
		j = c
		k = f
		g = e
		l = h
		r = ce
		n = p
		goto a
	}
	O = m.Env.PyLong_FromSsize_t(m, cf)
	a = m.M
	if O == 0 {
		j = c
		k = f
		g = e
		l = h
		r = ce
		n = p
		goto a
	}
	cg = Fn10201(m, O, c)
	a = m.M
	if !(0 <= cg) {
		dh = O
		di = 656
		goto an
	}
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ch {
		goto ap
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ci
	if ci != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	if cg == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	v = m.Env.PyObject_VectorcallMethod(m, fr, b+72, int32(-2147483646), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aq
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if v == 0 {
		j = c
		k = f
		g = e
		l = h
		r = 657
		n = p
		goto a
	}
	if p == 0 {
		goto O
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto O
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	A = Fn10226(m, c, v, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	if A == 0 {
		j = c
		k = f
		g = e
		l = h
		r = 658
		n = v
		goto a
	}
	fs = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[154])))
	ft = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ft)+76))
	if cp == 0 {
		goto bj
	}
	fu = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, d, co, A)
	a = m.M
	cq = fu
bk:
	if 0 <= cq {
		goto bl
	}
	aI = A
	aJ = h
	aK = 658
	aL = v
	goto al
bj:
	fv = m.Env.PyObject_SetAttr(m, d, co, A)
	a = m.M
	cq = fv
	goto bk
bl:
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto ar
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	ct = Fn10238(m, e, v, bk)
	a = m.M
	if ct == bk {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cu = ct
	cv = v
	goto bc
N:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto as
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	H = m.Env.PySequence_GetSlice(m, f, int32(0), bm)
	a = m.M
	if H != 0 {
		goto bm
	}
	j = c
	k = f
	g = e
	l = h
	r = 661
	n = p
	goto a
bf:
	X = m.Env.PyNumber_Index(m, c)
	a = m.M
	if X == 0 {
		goto bh
	}
	bl = Fn10225(m, X)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		P = bl
		goto m
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		P = bl
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	P = bl
	goto m
bg:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cE&2 != 0 {
		goto bn
	}
	cH = cG
bo:
	P = cH
	goto m
bn:
	cH = 0 - cG
	goto bo
bm:
	if h == 0 {
		goto P
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto P
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cO + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	i = m.Env.PyObject_VectorcallMethod(m, fB, b+72, int32(-2147483646), int32(0))
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto at
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	if i == 0 {
		j = c
		k = f
		g = e
		l = H
		r = 662
		n = p
		goto a
	}
	if p == 0 {
		goto Q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		goto Q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cT + 1
bq:
	fC = m.G5
	if i != fC {
		goto br
	}
	aG = 0
R:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		goto au
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	if c1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
au:
	bo = m.Env.PySequence_GetSlice(m, f, aG, int32(2147483647))
	a = m.M
	if bo != 0 {
		goto bs
	}
	j = c
	k = f
	g = e
	l = H
	r = 663
	n = i
	goto a
br:
	fD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+87)))
	if fE&1 == 0 {
		goto bt
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cV = int32(uint32(cU) >> 3)
	switch cV {
	case 0:
		aG = cV
		goto R
	case 1:
		goto bu
	default:
	}
	fF = m.Env.PyLong_AsSsize_t(m, i)
	a = m.M
	Q = fF
n:
	if Q != -1 {
		aG = Q
		goto R
	}
bv:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto bw
	}
	bq = i
	dj = H
	dk = 663
	dl = i
	goto am
bt:
	Y = m.Env.PyNumber_Index(m, i)
	a = m.M
	if Y == 0 {
		goto bv
	}
	bn = Fn10225(m, Y)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		Q = bn
		goto n
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cZ
	if cZ != 0 {
		Q = bn
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Q = bn
	goto n
bu:
	cW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cU&2 != 0 {
		goto bx
	}
	cX = cW
by:
	Q = cX
	goto n
bx:
	cX = 0 - cW
	goto by
bw:
	aG = -1
	goto R
bs:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		goto av
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	if c3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	bp = Fn10238(m, e, i, 1)
	a = m.M
	if bp == 0 {
		df = e
		dg = 664
		goto ao
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto aw
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[145])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[154])))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(fH)+76))
	if c9 == 0 {
		goto bz
	}
	fI = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, d, c8, c7)
	a = m.M
	da = fI
bA:
	if 0 <= da {
		f = bo
		e = bp
		h = H
		p = i
		N = c
		goto aV
	}
	goto a9
bz:
	fJ = m.Env.PyObject_SetAttr(m, d, c8, c7)
	a = m.M
	da = fJ
	goto bA
aY:
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dt + 1
bB:
	S = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	if S == 0 {
		o = R
		y = 0
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < du {
		o = R
		y = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = du + 1
	o = R
	y = S
	goto z
ax:
	s = 0
	t = 667
	goto b
aZ:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bC
	}
	fM = m.G20
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_GivenExceptionMatches(m, dx, fN)
	a = m.M
	if fO == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dy = Fn10065(m, bs)
	a = m.M
	if dy == 0 {
		goto ax
	}
	q = dy
	goto Z
B:
	f1 = m.Env.PyErr_GivenExceptionMatches(m, o, q)
	a = m.M
	aN = f1
	goto A
aa:
	if dz&67108864 == 0 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= bx {
		goto bD
	}
	bD = 0
ay:
	aN = bD
	goto A
d:
	dF = aa
	goto a2
a0:
	bw = o
bE:
	if bw == 0 {
		goto bF
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if dE != q {
		bw = dE
		goto bE
	}
	aa = dA
	goto d
a1:
	bu = bt + 16
	bv = dB + -1
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(bu)))
	dD = base.B2i32(dC == q)
	if dC == q {
		aa = dD
		goto d
	}
	if bv != 0 {
		bu = bu + 4
		bv = bv + -1
		goto bG
	}
	aa = dD
	goto d
bF:
	fU = m.G23
	aa = base.B2i32(q == fU)
	goto d
bD:
	by = q + 16
	dG = bx
bH:
	fV = *(*int32)(unsafe.Add(a, uint32(by)))
	if o == fV {
		goto bI
	}
	dH = dG + -1
	if dH != 0 {
		by = by + 4
		dG = dH
		goto bH
	}
	bz = 0
bJ:
	T = *(*int32)(unsafe.Add(a, uint32(q+16+bz<<2)))
	fW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+84))
	if -1 < fX {
		goto e
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if fY&64 == 0 {
		goto e
	}
	aM = 1
	if o == T {
		ab = aM
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bA == 0 {
		goto bK
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if dI < 1 {
		goto e
	}
	bB = bA + 16
	dJ = dI
bL:
	fZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if fZ == T {
		ab = aM
		goto f
	}
	dK = dJ + -1
	if dK == 0 {
		goto e
	}
	bB = bB + 4
	dJ = dK
	goto bL
bI:
	bD = 1
	goto ay
f:
	bD = ab
	goto ay
bM:
	ab = 0
	goto f
e:
	dM = bz + 1
	if dM != bx {
		bz = dM
		goto bJ
	}
	goto bM
bK:
	bC = o
bN:
	if bC == 0 {
		goto bO
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if dL != T {
		bC = dL
		goto bN
	}
	ab = aM
	goto f
bO:
	f0 = m.G23
	if T == f0 {
		ab = aM
		goto f
	}
	goto e
az:
	s = 0
	t = 668
	goto b
a3:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bP
	}
	f6 = m.G20
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, dW, f7)
	a = m.M
	if f8 == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dX = Fn10065(m, bE)
	a = m.M
	if dX == 0 {
		goto az
	}
	u = dX
	goto ad
ae:
	gf = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gf
	gg = m.G1
	gh = m.G16
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, gg+71878, b)
	a = m.M
	s = u
	t = 668
	goto b
a4:
	ai = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d7 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d7 + 1
bQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d8 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = d8 + 1
bR:
	bG = 2
	bH = b + 72
	d9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d9 {
		D = aj
		aQ = bH
		I = ai
		aR = bG
		goto F
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ea
	if ea != 0 {
		D = aj
		aQ = bH
		I = ai
		aR = bG
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	D = aj
	aQ = bH
	I = ai
	aR = bG
	goto F
}
func Fn12338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, cX, b, g, B, S, as, at, aP, au, aQ, cY, cZ, aR, c0, aS int32
	var c1, aT, T, aU, c2, aV, c3, aW, U, aX, c4, aY, c5, aZ, V, a0 int32
	var c6, a1, c7, a2, W, a3, c8, a4, c9, a5, X, a6, da, a7, db, a8 int32
	var Y, a9, dc, ba, dd, bb, Z, bc, de, bd, df, be, aa, bf, dg, bg int32
	var dh, bh, ab, di, av, dj, aw, bi, ax, bj, dk, bk, dl, dm, dn, C int32
	var do, bl, dp, bm, dq, dr, ds, D, dt, bn, bo, du, bp, dv, dw, bq int32
	var ay, dx, dy, dz, dA, br, dB, az, aA, ac, ad, dC, dD, dE, o, h int32
	var p, q, r, I, s, J, K, E, bs, bt, dF, dG, dH, dI, bu, bv int32
	var dJ, dK, dL, dM, bw, bx, dN, dO, dP, dQ, by, bz, dR, dS, dT, dU int32
	var bA, bB, dV, dW, dX, dY, dZ, d0, d1, d2, bC, d3, d4, bD, d5, d6 int32
	var d7, d8, x, d9, bE, ea, bF, eb, ec, t, ed, bG, bH, ee, ef, aB int32
	var aC, bI, bJ, bK, bL, L, bM, bN, aD, bO, bP, bQ, bR, bS, eg, aE int32
	var eh, N, bT, bU, ei, ej, ek, el, em, bV, aF, en, bW, eo, bX, ep int32
	var d, c, y, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aG, eO, eP, eQ, eR int32
	var eS, eT, bY, eU, eV, k, bZ, b0, b1, eW, eX, b2, b3, aH, b4, b5 int32
	var b6, O, l, b7, eY, eZ, b8, b9, ca, ae, e0, cb, aI, i, af, u int32
	var n, e1, e2, cc, e3, aJ, cd, aK, ce, cf, aL, aM, cg, ch, e4, e5 int32
	var e6, ci, cj, ck, cl, cm, ag, F, cn, co, cp, e7, e8, ah, cq, cr int32
	var cs, ct, cu, cv, ai, aj, ak, cw, cx, al, am, cy, G, H, cz, cA int32
	var cB, cC, an, cD, cE, e, f, cF, v, w, j, cG, cH, cI, z, A int32
	var cJ, cK, aN, ao, cL, cM, cN, cO, cP, cQ, ap, e9, fa, fb, aq, aO int32
	var ar, cR, cS, cT, cU, cV, cW, P int32
	var Q, fc, fd, fe, ff, fg, fh int64
	_, _ = dE, fb
	R = 0
	cX = m.G0
	b = cX - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == R {
		P = R
		goto e
	}
	B = m.G1
	fc = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fh
	if l3 == 0 {
		goto p
	}
	S = 0
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < S {
		aq = S
		goto h
	}
	if as == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 46242
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 29282
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ad+106922, b)
	a = m.M
	aq = 0
h:
	aO = aq
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(b+112+aO)))
	if ar == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cR {
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cS
	if cS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	cT = aO + 4
	if cT != 44 {
		aO = cT
		goto Y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		goto s
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	cW = m.G1
	Fn12299(m, cW+46237, 119, cW+3254)
	a = m.M
	P = R
e:
	m.G0 = b + 160
	return P
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 46242
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 29282
	e9 = m.G16
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, ap+106922, b+32)
	a = m.M
	aq = S
	goto h
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bt + 1
Z:
	dF = m.G26
	if o == dF {
		goto u
	}
	dG = m.G14
	if o == dG {
		goto u
	}
	dH = m.G5
	if o != dH {
		goto aa
	}
u:
	dI = m.G26
	bv = base.B2i32(o == dI)
ab:
	if bv != 0 {
		goto c
	}
	dJ = m.G26
	if q == dJ {
		goto v
	}
	dK = m.G14
	if q == dK {
		goto v
	}
	dL = m.G5
	if q != dL {
		goto ac
	}
v:
	dM = m.G26
	bx = base.B2i32(q == dM)
ad:
	if bx == 0 {
		goto c
	}
	dN = m.G26
	if r == dN {
		goto w
	}
	dO = m.G14
	if r == dO {
		goto w
	}
	dP = m.G5
	if r != dP {
		goto ae
	}
w:
	dQ = m.G26
	bz = base.B2i32(r == dQ)
af:
	if bz == 0 {
		goto c
	}
	dR = m.G26
	if p == dR {
		goto x
	}
	dS = m.G14
	if p == dS {
		goto x
	}
	dT = m.G5
	if p != dT {
		goto ag
	}
x:
	dU = m.G26
	bB = base.B2i32(p == dU)
ah:
	dV = m.G5
	if K != dV {
		goto c
	}
	dW = m.G5
	if J != dW {
		goto c
	}
	dX = m.G5
	if I != dX {
		goto c
	}
	dY = m.G5
	if h != dY {
		goto c
	}
	if bB == 0 {
		goto c
	}
	dZ = m.G26
	if s == dZ {
		goto y
	}
	d0 = m.G14
	if s == d0 {
		goto y
	}
	d1 = m.G5
	if s != d1 {
		goto ai
	}
y:
	d2 = m.G26
	bD = base.B2i32(s == d2)
aj:
	if bD != 0 {
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d5 != 0 {
		goto j
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[164])))
	d8 = m.G5
	x = Fn12296(m, d7)
	a = m.M
	if x != 0 {
		goto ak
	}
	e = 170
	f = d8
a:
	cF = m.G1
	Fn12299(m, cF+46237, e, cF+3254)
	a = m.M
	z = f
	A = 0
d:
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cJ {
		goto z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	aN = 0
al:
	ao = *(*int32)(unsafe.Add(a, uint32(b+112+aN)))
	if ao == 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cL {
		goto k
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cM
	if cM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	cN = aN + 4
	if cN != 44 {
		aN = cN
		goto al
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		P = A
		goto e
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		P = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	P = A
	goto e
p:
	if l2 != 2 {
		goto X
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bi {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bi + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bj {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bj + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	dk = m.G14
	bk = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < bk {
		goto ao
	}
	dl = m.G14
	*(*int32)(unsafe.Add(a, uint32(dl))) = bk + 1
ao:
	dm = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dm
	dn = m.G26
	C = *(*int32)(unsafe.Add(a, uint32(dn)))
	if C < 1073741824 {
		goto ap
	}
	do = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = do
aq:
	dp = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp
A:
	dr = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dr
	ds = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(ds)))
	if D < 1073741824 {
		goto ar
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dt
as:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bo
	du = *(*int32)(unsafe.Add(a, uint32(bo)))
	ay = du
at:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dx
	if 1073741823 < ay {
		goto B
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = ay + 1
B:
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dz
	dA = m.G14
	br = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < br {
		goto au
	}
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(dB))) = br + 1
au:
	az = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	aA = m.G26
	ac = m.G5
	o = az
	h = ac
	p = aA
	q = aA
	r = aA
	I = ac
	s = az
	J = ac
	K = ac
	goto f
q:
	cY = m.G1
	cZ = Fn12339(m, l3, l1+l2<<2, b+64, g, b+112, l2, as, cY+46242, 1)
	a = m.M
	if cZ < 0 {
		aq = S
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR != 0 {
		T = aR
		goto av
	}
	c0 = m.G14
	aS = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aS {
		goto aw
	}
	c1 = m.G14
	*(*int32)(unsafe.Add(a, uint32(c1))) = aS + 1
aw:
	aT = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	T = aT
av:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aU != 0 {
		U = aU
		goto ax
	}
	c2 = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aV {
		goto ay
	}
	c3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(c3))) = aV + 1
ay:
	aW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	U = aW
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aX != 0 {
		V = aX
		goto az
	}
	c4 = m.G26
	aY = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aY {
		goto aA
	}
	c5 = m.G26
	*(*int32)(unsafe.Add(a, uint32(c5))) = aY + 1
aA:
	aZ = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	V = aZ
az:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a0 != 0 {
		W = a0
		goto aB
	}
	c6 = m.G26
	a1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < a1 {
		goto aC
	}
	c7 = m.G26
	*(*int32)(unsafe.Add(a, uint32(c7))) = a1 + 1
aC:
	a2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
	W = a2
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a3 != 0 {
		X = a3
		goto aD
	}
	c8 = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < a4 {
		goto aE
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = a4 + 1
aE:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	X = a5
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a6 != 0 {
		Y = a6
		goto aF
	}
	da = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < a7 {
		goto aG
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = a7 + 1
aG:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a8
	Y = a8
aF:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a9 != 0 {
		Z = a9
		goto aH
	}
	dc = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ba {
		goto aI
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = ba + 1
aI:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	Z = bb
aH:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bc != 0 {
		aa = bc
		goto aJ
	}
	de = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < bd {
		goto aK
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = bd + 1
aK:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	aa = be
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bf != 0 {
		ab = bf
		goto aL
	}
	dg = m.G14
	bg = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < bg {
		goto aM
	}
	dh = m.G14
	*(*int32)(unsafe.Add(a, uint32(dh))) = bg + 1
aM:
	bh = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bh
	ab = bh
aL:
	if 1 < uint32(l2) {
		o = T
		h = X
		p = W
		q = U
		r = V
		I = Y
		s = ab
		J = Z
		K = aa
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if di == 0 {
		cQ = l2
		goto t
	}
	av = l2 + 1
	if av == 2 {
		o = T
		h = X
		p = W
		q = U
		r = V
		I = Y
		s = ab
		J = Z
		K = aa
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b+112+av<<2)))
	if dj == 0 {
		cQ = av
		goto t
	}
	o = T
	h = X
	p = W
	q = U
	r = V
	I = Y
	s = ab
	J = Z
	K = aa
	goto f
r:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aQ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aQ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	goto q
W:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aP + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	goto r
aP:
	bm = m.G26
	*(*int32)(unsafe.Add(a, uint32(bm))) = C + 2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	if 1073741821 < C {
		goto A
	}
	dq = m.G26
	*(*int32)(unsafe.Add(a, uint32(dq))) = C + 3
	goto A
ap:
	bl = m.G26
	*(*int32)(unsafe.Add(a, uint32(bl))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	if C != 1073741823 {
		goto aP
	}
	goto aq
aQ:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = D + 2
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	if D < 1073741822 {
		goto aR
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dv
	goto B
ar:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	if D != 1073741823 {
		goto aQ
	}
	goto as
aR:
	dw = m.G5
	bq = D + 3
	*(*int32)(unsafe.Add(a, uint32(dw))) = bq
	ay = bq
	goto at
b:
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	cI = m.G1
	Fn12299(m, cI+46237, w, cI+3254)
	a = m.M
	z = v
	A = 0
	goto d
aa:
	bu = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto ab
	}
	e = 166
	f = h
	goto a
D:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		e = an
		f = d
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		e = an
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = an
	f = d
	goto a
E:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eY = m.G11
	if b7 == eY {
		goto aS
	}
	eZ = m.G13
	if b7 != eZ {
		goto aT
	}
aS:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		aI = b8
		i = l
		af = b8
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b9 + 1
	ca = 0
	aI = ca
	i = l
	af = ca
F:
	u = aI
	n = 0
l:
	if af != 0 {
		goto aU
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e2 = m.G11
	cc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e1 != e2 {
		goto aV
	}
	if cc <= u {
		goto g
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e3+u<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if cd < 1073741824 {
		cf = cd
		aL = aJ
		goto G
	}
	aM = aJ
H:
	ag = u + 1
	F = aM
aW:
	if n == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cp + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	ah = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483646), int32(0))
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto I
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if ah != 0 {
		goto aY
	}
	ai = 181
	aj = F
	ak = i
aZ:
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		al = ai
		am = aj
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		al = ai
		am = aj
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	al = ai
	am = aj
n:
	cy = m.G1
	Fn12299(m, cy+46237, al, cy+3254)
	a = m.M
	G = 0
	H = am
J:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto K
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if H == 0 {
		z = O
		A = G
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cB {
		z = O
		A = G
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cC
	if cC != 0 {
		z = O
		A = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = O
	A = G
	goto d
L:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto a0
	}
	e = 174
	f = d
	goto a
j:
	bS = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[166])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[167])))
	eh = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aE, eh)
	a = m.M
	if N == 0 {
		goto a1
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		aF = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bT + 1
	aF = N
M:
	en = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < bW {
		goto N
	}
	eo = m.G5
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = bX
	if bX != 0 {
		goto N
	}
	ep = m.G5
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
N:
	d = aF
	goto L
c:
	d4 = m.G5
	if h != d4 {
		d = h
		goto L
	}
	goto j
ac:
	bw = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto ad
	}
	e = 166
	f = h
	goto a
ae:
	by = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= by {
		bz = by
		goto af
	}
	e = 167
	f = h
	goto a
ag:
	bA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bA {
		bB = bA
		goto ah
	}
	e = 167
	f = h
	goto a
ai:
	bC = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	d3 = m.G5
	if 0 <= bC {
		bD = bC
		goto aj
	}
	e = 169
	f = d3
	goto a
ak:
	d9 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[168])))
	ea = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bF == 0 {
		goto a2
	}
	eb = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, x, bE)
	a = m.M
	t = eb
a3:
	ed = m.G5
	if t != 0 {
		goto a4
	}
	v = ed
	w = 170
	j = x
	goto b
a2:
	ec = m.Env.PyObject_GetAttr(m, x, bE)
	a = m.M
	t = ec
	goto a3
a4:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	ee = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ef = m.G32
	if ee == ef {
		goto a5
	}
	L = t
	bM = b + 68
	bN = -2147483647
	aD = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	bO = Fn12298(m, L, bM, bN, 0)
	a = m.M
	Fn12287(m, aD)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	bR = m.G5
	if bO != 0 {
		O = bR
		l = bO
		goto E
	}
	e = 170
	f = bR
	goto a
a5:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bI {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bI + 1
a7:
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bJ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
a8:
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto Q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	L = aB
	bM = b + 64
	bN = 2
	aD = aC
	goto a6
a1:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto R
	}
	ei = m.G20
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.G5
	el = m.Env.PyErr_GivenExceptionMatches(m, bU, ej)
	a = m.M
	if el != 0 {
		goto a9
	}
	e = 173
	f = ek
	goto a
R:
	em = m.G5
	bV = Fn12301(m, aE)
	a = m.M
	if bV != 0 {
		aF = bV
		goto M
	}
	e = 173
	f = em
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
a0:
	y = 174
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[169])))
	es = m.Env.PyDict_SetItem(m, c, er, o)
	a = m.M
	if es < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[170])))
	ev = m.Env.PyDict_SetItem(m, c, eu, q)
	a = m.M
	if ev < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[171])))
	ey = m.Env.PyDict_SetItem(m, c, ex, r)
	a = m.M
	if ey < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[172])))
	eB = m.Env.PyDict_SetItem(m, c, eA, p)
	a = m.M
	if eB < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[173])))
	eE = m.Env.PyDict_SetItem(m, c, eD, I)
	a = m.M
	if eE < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[174])))
	eH = m.Env.PyDict_SetItem(m, c, eG, J)
	a = m.M
	if eH < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[175])))
	eK = m.Env.PyDict_SetItem(m, c, eJ, K)
	a = m.M
	if eK < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[176])))
	eN = m.Env.PyDict_SetItem(m, c, eM, s)
	a = m.M
	if eN < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	eP = m.G10
	if aG == eP {
		goto S
	}
	if eO&536870912 != 0 {
		goto S
	}
	eQ = m.G10
	eR = m.Env.PyType_IsSubtype(m, aG, eQ)
	a = m.M
	if eR == 0 {
		goto ba
	}
S:
	eS = Fn12340(m, c, g)
	a = m.M
	bY = eS
bb:
	if 0 <= bY {
		goto bc
	}
	an = 177
	goto D
ba:
	eT = Fn12341(m, c, g)
	a = m.M
	bY = eT
	goto bb
bc:
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[177])))
	k = Fn12342(m, d, eV, c)
	a = m.M
	if k == 0 {
		an = 174
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto T
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b1 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	b2 = m.Env.PyObject_VectorcallMethod(m, eX, b+64, int32(-2147483646), int32(0))
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto o
	}
	aH = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		b5 = aH
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4
be:
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if b2 != 0 {
		O = d
		l = b2
		goto E
	}
	e = 177
	f = d
	goto a
U:
	ai = 180
	aj = cu
	ak = cv
	goto aZ
aT:
	ae = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if ae == 0 {
		al = 180
		am = 0
		goto n
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(e0)+112))
	if cb != 0 {
		aI = -1
		i = ae
		af = cb
		goto F
	}
	cu = 0
	cv = ae
	goto U
g:
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		G = ck
		H = n
		goto J
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	G = cm
	H = n
	goto J
aU:
	cg = m.T0[af].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cg != 0 {
		ag = u
		F = cg
		goto aW
	}
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto g
	}
	e4 = m.G15
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = Fn12343(m, ch, e5)
	a = m.M
	if e6 == 0 {
		cu = n
		cv = i
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(aL))) = cf + 1
	aM = aL
	goto H
aV:
	if cc <= u {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+16+u<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ce {
		aM = aK
		goto H
	}
	cf = ce
	aL = aK
	goto G
aY:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		u = ag
		n = F
		goto l
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		u = ag
		n = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	u = ag
	n = F
	goto l
}
func Fn12456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, d7, d8, d9, ea, bl, bm int64
	var eb, b, aV, ec, as, bn, aW, bo, aX, bp, aY, bq, aZ, br, ed, ee int32
	var a0, bs, a1, bt, a2, bu, a3, bv, at, ef, eg, eh, ei, ej, bw, bx int32
	var a4, by, a5, ek, bz, bA, a6, S, T, el, em, en, eo, bB, bC, c int32
	var j, bD, a7, i, a8, ep, eq, er, k, bE, bF, bG, bH, es, et, U int32
	var a9, bI, bJ, bK, eu, ev, ew, ex, ey, ez, eA, eB, bL, bM, eC, V int32
	var ba, e, bN, bO, bP, bb, eD, eE, eF, au, f, bQ, bR, bS, eG, av int32
	var eH, eI, eJ, bT, eK, bU, bV, eL, eM, eN, eO, bW, bX, eP, bY, bZ int32
	var eQ, b0, eR, b1, eS, b2, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var bc, e3, b3, b4, e4, b5, b6, e5, e6, e7, b7, e8, b8, b9, e9, fa int32
	var ca, fb, fc, fd, cb, cc, fe, cd, ff, ce, fg, cf, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, p, bd, d, cg, ch, fr, ci, aw, fs, ft int32
	var fu, cj, g, ck, fv, cl, cm, cn, ax, fw, fx, co, cp, cq, fy, fz int32
	var fA, fB, D, fC, fD, l, cr, cs, E, F, ct, fE, cu, ad, ae, af int32
	var ag, ah, cv, cw, cx, ay, fF, fG, cy, fH, fI, fJ, fK, G, fL, fM int32
	var n, cz, cA, cB, fN, cC, cD, cE, az, fO, fP, cF, fQ, fR, fS, fT int32
	var H, fU, fV, u, cG, cH, ai, fW, fX, fY, fZ, cI, cJ, cK, f0, f1 int32
	var f2, f3, cL, aA, aB, aC, aD, cM, cN, cO, be, f4, h, aE, cP, cQ int32
	var f5, cR, cS, cT, bf, W, aj, ak, bg, cU, f6, cV, cW, cX, f7, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, f8, X, c8, f9, ga, aF, c9 int32
	var da, gb, gc, gd, db, dc, v, q, w, x, y, z, A, dd, de, df int32
	var dg, ge, dh, gf, di, gg, gh, dj, gi, dk, gj, dl, gk, gl, dm, gm int32
	var dn, gn, do, gp, gq, dp, gr, dq, gs, dr, gt, gu, ds, gv, dt, gw int32
	var du, gx, gy, dv, dw, dx, dy, bh, aG, aH, aI, aJ, aK, aL, dz, dA int32
	var I, J, K, L, N, dB, dC, al, dD, dE, r, B, s, t, dF, dG int32
	var am, an, ao, dH, Y, Z, aa, ab, ac, dI, dJ, O, P, Q, R, dK int32
	var dL, dM, dN, C, o, aM, dO, dP, aN, dQ, dR, aO, dS, dT, aP, dU int32
	var dV, ap, aQ, gz, gA, gB, aR, dW, dX, aS, dY, dZ, aT, d0, d1, aU int32
	var d2, d3, d4, aq, ar int32
	var gC, gD, gE, d5, bi, gF, d6, bj, gG float64
	_, _, _, _ = eh, e1, fp, gB
	bk = 0
	eb = m.G0
	b = eb - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	aV = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ec
	d7 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d8
	if l3 == 0 {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto h
	}
	if as == 0 {
		goto N
	}
	bn = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 29282
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, at+106922, b+32)
	a = m.M
i:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto v
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dY {
		goto v
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dZ
	if dZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
v:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto w
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d0 {
		goto w
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d1
	if d1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
w:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d2 {
		goto x
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d3
	if d3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
x:
	d4 = m.G1
	Fn12379(m, d4+84472, 31, d4+2383)
	a = m.M
	aq = 0
	ar = b
j:
	m.G0 = ar + 160
	return aq
h:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dW {
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dX
	if dX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ + 29282
	gz = m.G16
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aQ+106922, b+64)
	a = m.M
	goto h
aq:
	ap = T + 2
	goto d
ar:
	ap = T + 3
	goto d
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bD + 1
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	a8 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	k = m.Env.PyObject_VectorcallMethod(m, er, b+128, int32(-2147483644), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto R
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	if k != 0 {
		goto at
	}
	bG = m.G1
	Fn12379(m, bG+84472, 32, bG+2383)
	a = m.M
	C = 0
	o = b
l:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if aM == 0 {
		goto y
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dO {
		goto y
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dP
	if dP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if aN == 0 {
		goto z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dQ {
		goto z
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dR
	if dR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if aO == 0 {
		goto A
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dS {
		goto A
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dT
	if dT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if aP == 0 {
		aq = C
		ar = o
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dU {
		aq = C
		ar = o
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dV
	if dV != 0 {
		aq = C
		ar = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aq = C
	ar = o
	goto j
S:
	bw = 0
	bx = (bw - l2) & 3
	if bx == bw {
		a6 = l2
		goto au
	}
	a4 = b + 96 + l2<<2
	by = bx
	a5 = l2
av:
	ek = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ek == 0 {
		ap = a5
		goto d
	}
	bz = a5 + 1
	bA = by + -1
	if bA != 0 {
		a4 = a4 + 4
		by = bA
		a5 = bz
		goto av
	}
	a6 = bz
au:
	if uint32(l2+-1) < 3 {
		goto k
	}
	S = b + 96 + a6<<2
	T = a6
aw:
	el = *(*int32)(unsafe.Add(a, uint32(S)))
	if el == 0 {
		ap = T
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if em != 0 {
		goto ax
	}
	ap = T + 1
	goto d
an:
	ei = m.G1
	ej = Fn12457(m, l3, bn, b+128, b+96, l2, as, ei+87399)
	a = m.M
	if ej < 0 {
		goto h
	}
	goto S
N:
	if l2 != 4 {
		goto ap
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bs {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bs + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bt + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bu + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bv {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bv + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto k
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < br {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = br + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	ed = m.G1
	ee = Fn12457(m, l3, bn, b+128, b+96, l2, as, ed+87399)
	a = m.M
	if ee < 0 {
		goto h
	}
	if 3 < uint32(l2) {
		goto k
	}
	goto S
P:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	goto O
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bp + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	goto P
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bo {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bo + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	goto Q
ax:
	en = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if en == 0 {
		goto aq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if eo == 0 {
		goto ar
	}
	bB = 4
	bC = T + bB
	if bC != bB {
		S = S + 16
		T = bC
		goto aw
	}
	goto k
at:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	es = m.G27
	et = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[184])))
	if bH != es {
		goto aG
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a9&1 == 0 {
		goto aH
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		e = U
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bI + 1
	e = U
T:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bP + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	bb = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	au = 0
	f = m.Env.PyObject_VectorcallMethod(m, eF, b+128, int32(-2147483644), au)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto V
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if f != 0 {
		goto aJ
	}
	am = 33
	an = 0
	ao = au
m:
	dH = m.G1
	Fn12379(m, dH+84472, am, dH+2383)
	a = m.M
	Y = 0
	Z = b
	aa = e
	ab = an
	ac = ao
B:
	dI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dI {
		O = Y
		P = Z
		Q = ab
		R = ac
		goto C
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dJ
	if dJ != 0 {
		O = Y
		P = Z
		Q = ab
		R = ac
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	O = Y
	P = Z
	Q = ab
	R = ac
C:
	if Q == 0 {
		goto D
	}
	dK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dK {
		goto D
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dL
	if dL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	if R == 0 {
		C = O
		o = P
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		C = O
		o = P
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		C = O
		o = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	C = O
	o = P
	goto l
a:
	dF = m.G1
	Fn12379(m, dF+84472, B, dF+2383)
	a = m.M
	dG = 0
	if r != 0 {
		Y = dG
		Z = b
		aa = r
		ab = s
		ac = t
		goto B
	}
	O = dG
	P = b
	Q = s
	R = t
	goto C
n:
	if N == 0 {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dB {
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	al = 0
	if I == al {
		r = J
		B = K
		s = L
		t = al
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dD {
		r = J
		B = K
		s = L
		t = al
		goto a
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dE
	if dE != 0 {
		r = J
		B = K
		s = L
		t = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = J
	B = K
	s = L
	t = al
	goto a
W:
	dz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dz {
		I = aG
		J = aH
		K = aI
		L = aJ
		N = aL
		goto n
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dA
	if dA != 0 {
		I = aG
		J = aH
		K = aI
		L = aJ
		N = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	I = aG
	J = aH
	K = aI
	L = aJ
	N = aL
	goto n
e:
	bh = 0
	aG = bh
	aH = e
	aI = 33
	aJ = bh
	aK = f
	aL = bh
	goto W
aK:
	df = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < df {
		goto X
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dg
	if dg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
X:
	ge = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[186])))
	gf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gf)+76))
	if di == 0 {
		goto aL
	}
	gg = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, i, dh, a7)
	a = m.M
	dj = gg
aM:
	if 0 <= dj {
		goto aN
	}
	r = e
	B = 36
	s = d
	t = h
	goto a
c:
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		goto Y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	if z == 0 {
		I = v
		J = w
		K = x
		L = y
		N = A
		goto n
	}
	aG = v
	aH = w
	aI = x
	aJ = y
	aK = z
	aL = A
	goto W
o:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[187])))
	u = m.Env.PyObject_Format(m, H, fV)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	if u == 0 {
		v = E
		q = g
		w = e
		x = F
		y = d
		z = l
		A = n
		goto c
	}
	ai = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	cI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	cK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cL = f0 + f1 + f2 + f3 + 23
	aA = 25
	aB = 31
	aC = 2
	aD = 7
	cM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cN = cJ<<(uint(aA)%32)>>(uint(aB)%32) + int32(uint32(cJ)>>(uint(aC)%32))&aD | (cI<<(uint(aA)%32)>>(uint(aB)%32) + int32(uint32(cI)>>(uint(aC)%32))&aD) | (cK<<(uint(aA)%32)>>(uint(aB)%32) + int32(uint32(cK)>>(uint(aC)%32))&aD) | (cM<<(uint(aA)%32)>>(uint(aB)%32) + int32(uint32(cM)>>(uint(aC)%32))&aD)
	cO = 4
	if cN < cO {
		goto aO
	}
	be = cO
aP:
	f4 = *(*int32)(unsafe.Add(a, uint32(ai+701456+be<<2)))
	h = m.Env.PyUnicode_New(m, cL, f4)
	a = m.M
	if h == 0 {
		goto p
	}
	aE = be >> 1
	cP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cP&32 == 0 {
		goto aQ
	}
	if cP&64 != 0 {
		goto aR
	}
	cQ = 28
aS:
	cR = h + cQ
aT:
	cS = int32(base.Ui32(int32(2147483647)) >> (uint(aE) % 32))
	if cS < cL {
		goto aa
	}
	cT = 0
	bf = cT
	W = cT
aU:
	aj = *(*int32)(unsafe.Add(a, uint32(b+128+bf)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if ak == 0 {
		cY = W
		goto aV
	}
	if cS-ak < W {
		goto aa
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if bg&32 == 0 {
		goto aW
	}
	if bg&64 != 0 {
		goto aX
	}
	cU = 28
aY:
	cV = aj + cU
aZ:
	if int32(uint32(bg)>>2)&7 != int32(1)<<(uint(aE)%32) {
		goto a0
	}
	cW = ak << (uint(aE) % 32)
	if cW == 0 {
		goto ab
	}
	base.MemoryCopy(m, int32(int64(cR)+int64(W<<(uint(aE)%32))), cV, cW)
ab:
	cY = ak + W
aV:
	cZ = bf + 4
	if cZ != 32 {
		bf = cZ
		W = cY
		goto aU
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c0 {
		goto ac
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c1
	if c1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		goto ad
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	if c3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	f8 = m.G34
	X = *(*int32)(unsafe.Add(a, uint32(f8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c8 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	aF = m.Env.PyObject_VectorcallMethod(m, ga, b+116, int32(-2147483645), int32(0))
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c9 {
		goto ag
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = da
	if da != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ag:
	if aF != 0 {
		goto aK
	}
	r = e
	B = 35
	s = d
	t = h
	goto a
a2:
	cD = *(*int32)(unsafe.Add(a, uint32(cB)+48))
	if cD == 0 {
		goto F
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+64))
	if cE == 0 {
		goto F
	}
	az = m.T0[cE].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if az == 0 {
		goto F
	}
	fO = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fP = m.G27
	if fO == fP {
		H = az
		goto o
	}
	cF = Fn12459(m, az)
	a = m.M
	if cF != 0 {
		H = cF
		goto o
	}
	v = E
	q = g
	w = e
	x = F
	y = d
	z = l
	A = n
	goto c
q:
	v = E
	q = g
	w = e
	x = F
	y = d
	z = l
	A = 0
	goto c
r:
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[187])))
	n = m.Env.PyObject_Format(m, G, fM)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cz {
		goto ah
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cA
	if cA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	if n == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+87)))
	if fN&1 == 0 {
		goto a2
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		H = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cC + 1
	H = c
	goto o
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(ct)+48))
	if cw == 0 {
		goto G
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+64))
	if cx == 0 {
		goto G
	}
	ay = m.T0[cx].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ay == 0 {
		goto G
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fG = m.G27
	if fF == fG {
		G = ay
		goto r
	}
	cy = Fn12459(m, ay)
	a = m.M
	if cy != 0 {
		G = cy
		goto r
	}
	goto q
f:
	cv = 0
	v = ad
	q = ae
	w = af
	x = ag
	y = ah
	z = cv
	A = cv
	goto c
g:
	if V != 0 {
		e = V
		goto T
	}
	ba = 0
	ad = ba
	ae = k
	af = ba
	ag = 32
	ah = ba
	goto f
a4:
	bL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bJ != 0 {
		goto a5
	}
	bM = bL
a6:
	eC = m.Env.PyLong_FromLong(m, bM+1)
	a = m.M
	V = eC
	goto g
aG:
	ez = m.G25
	if bH != ez {
		goto a7
	}
	gC = *(*float64)(unsafe.Add(a, uint32(k)+8))
	eA = m.Env.PyFloat_FromDouble(m, base.F64_add(gC, float64(1)))
	a = m.M
	V = eA
	goto g
aH:
	bJ = a9 & 2
	bK = int32(uint32(a9) >> 3)
	if bK == 1 {
		goto a4
	}
	if bK != 2 {
		goto a8
	}
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	bl = d9<<30 | ea
	if bJ != 0 {
		goto a9
	}
	bm = bl
ba:
	eu = m.Env.PyLong_FromLongLong(m, bm+1)
	a = m.M
	V = eu
	goto g
a8:
	ev = m.G27
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+48))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, k, U)
	a = m.M
	V = ey
	goto g
a9:
	bm = 0 - bl
	goto ba
a7:
	eB = m.Env.PyNumber_Add(m, k, U)
	a = m.M
	V = eB
	goto g
a5:
	bM = 0 - bL
	goto a6
aJ:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = m.G25
	if bS != eG {
		goto bb
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eH = m.G25
	if av != eH {
		goto bc
	}
	gD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gE = *(*float64)(unsafe.Add(a, uint32(f)+8))
	eI = m.Env.PyFloat_FromDouble(m, base.F64_sub(gD, gE))
	a = m.M
	p = eI
b:
	if p == 0 {
		goto e
	}
	d = p
s:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto ai
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	fr = m.G1
	ci = 34
	aw = m.Env.PyObject_Str(m, a7)
	a = m.M
	if aw == 0 {
		am = ci
		an = d
		ao = au
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[193])))
	ft = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fu = m.G33
	if ft == fu {
		g = aw
		goto bd
	}
	cj = Fn12458(m, aw, fs)
	a = m.M
	if cj == 0 {
		am = ci
		an = d
		ao = au
		goto m
	}
	g = cj
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+87)))
	if fv&1 == 0 {
		goto be
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		D = e
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
	D = e
H:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[187])))
	l = m.Env.PyObject_Format(m, D, fD)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cr {
		goto aj
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cs
	if cs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	E = 0
	F = 34
	if l == E {
		ad = E
		ae = g
		af = e
		ag = F
		ah = d
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+87)))
	if fE&1 == 0 {
		goto a3
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		G = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cu + 1
	G = d
	goto r
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
	d = c
	goto s
bb:
	e2 = m.G27
	if bS != e2 {
		goto bf
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e3 = m.G27
	if bc != e3 {
		goto bg
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(b3) {
		goto bh
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(b4) {
		goto ak
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = e4 * (1 - b4&3)
	if b5 != 0 {
		goto bi
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= b6 {
		d = c
		goto s
	}
	bd = b6
	goto I
bc:
	eJ = m.G27
	if av != eJ {
		goto bj
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bT) {
		goto bk
	}
	eK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bU = eK * (1 - bT&3)
	if bU != 0 {
		goto bl
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV < 1073741824 {
		bd = bV
		goto I
	}
	d = c
	goto s
bj:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if eN&1 == 0 {
		goto J
	}
	eO = m.G25
	bW = *(*int32)(unsafe.Add(a, uint32(eO)+48))
	if bW == 0 {
		goto J
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if bX == 0 {
		goto J
	}
	eP = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	p = eP
	goto b
K:
	gF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eM = m.Env.PyFloat_FromDouble(m, base.F64_sub(gF, bi))
	a = m.M
	p = eM
	goto b
bl:
	bi = base.F64_convert_i32_s(bU)
	goto K
bk:
	d5 = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(d5, float64(-1)) != 0 {
		bi = d5
		goto K
	}
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		bi = float64(-1)
		goto K
	}
	goto e
J:
	bY = *(*int32)(unsafe.Add(a, uint32(av)+48))
	if bY == 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if bZ == 0 {
		goto t
	}
	eQ = m.G39
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	if eQ != b0 {
		p = b0
		goto b
	}
	eR = m.G39
	b1 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < b1 {
		goto t
	}
	eS = m.G39
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = b2
	if b2 != 0 {
		goto t
	}
	eT = m.G39
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	eU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eV
	eY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	eZ = m.G16
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, eY+107322, b)
	a = m.M
	goto e
bf:
	fq = m.Env.PyNumber_Subtract(m, c, f)
	a = m.M
	p = fq
	goto b
L:
	cb = *(*int32)(unsafe.Add(a, uint32(bc)+48))
	if cb == 0 {
		goto u
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if cc == 0 {
		goto u
	}
	fe = m.G39
	cd = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	if fe != cd {
		p = cd
		goto b
	}
	ff = m.G39
	ce = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < ce {
		goto u
	}
	fg = m.G39
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = cf
	if cf != 0 {
		goto u
	}
	fh = m.G39
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	fi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fj
	fm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 128
	fn = m.G16
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, fm+107322, b+16)
	a = m.M
	goto e
bg:
	fa = m.G25
	if bc != fa {
		goto L
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ca) {
		goto bm
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = base.F64_convert_i32_s(fb * (1 - ca&3))
al:
	gG = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fd = m.Env.PyFloat_FromDouble(m, base.F64_sub(bj, gG))
	a = m.M
	p = fd
	goto b
ak:
	e8 = m.G27
	b8 = *(*int32)(unsafe.Add(a, uint32(e8)+48))
	if b8 == 0 {
		goto L
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if b9 == 0 {
		goto L
	}
	e9 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	p = e9
	goto b
bh:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e7&1 == 0 {
		goto ak
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b7 < 1073741824 {
		bd = b7
		goto I
	}
	d = c
	goto s
bi:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e6 = m.Env.PyLong_FromSsize_t(m, e5*(1-b3&3)-b5)
	a = m.M
	p = e6
	goto b
bm:
	d6 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(d6, float64(-1)) != 0 {
		bj = d6
		goto al
	}
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc != 0 {
		goto e
	}
	bj = float64(-1)
	goto al
be:
	cm = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	if cm == 0 {
		goto M
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+64))
	if cn == 0 {
		goto M
	}
	ax = m.T0[cn].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ax == 0 {
		goto M
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fx = m.G27
	if fw == fx {
		D = ax
		goto H
	}
	co = Fn12459(m, ax)
	a = m.M
	if co != 0 {
		D = co
		goto H
	}
	ad = 0
	ae = g
	af = e
	ag = 34
	ah = d
	goto f
M:
	cp = 0
	cq = 34
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy != 0 {
		ad = cp
		ae = g
		af = e
		ag = cq
		ah = d
		goto f
	}
	fz = m.G1
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetString(m, fB, fz+77750)
	a = m.M
	ad = cp
	ae = g
	af = e
	ag = cq
	ah = d
	goto f
G:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH != 0 {
		goto q
	}
	fI = m.G1
	fJ = m.G16
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.Env.PyErr_SetString(m, fK, fI+77750)
	a = m.M
	goto q
F:
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ != 0 {
		v = E
		q = g
		w = e
		x = F
		y = d
		z = l
		A = n
		goto c
	}
	fR = m.G1
	fS = m.G16
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	m.Env.PyErr_SetString(m, fT, fR+77750)
	a = m.M
	v = E
	q = g
	w = e
	x = F
	y = d
	z = l
	A = n
	goto c
p:
	v = u
	q = g
	w = e
	x = F
	y = d
	z = l
	A = n
	goto c
aO:
	be = cN
	goto aP
aQ:
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cR = f5
	goto aT
aR:
	cQ = 20
	goto aS
am:
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto p
aa:
	gb = m.G1
	gc = m.G40
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	m.Env.PyErr_SetString(m, gd, gb+59094)
	a = m.M
	goto am
aW:
	f6 = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	cV = f6
	goto aZ
aX:
	cU = 20
	goto aY
a0:
	cX = 0
	f7 = m.Env.PyUnicode_CopyCharacters(m, h, W, aj, cX, ak)
	a = m.M
	if f7 < cX {
		goto am
	}
	goto ab
aL:
	gh = m.Env.PyObject_SetAttr(m, i, dh, a7)
	a = m.M
	dj = gh
	goto aM
aN:
	gi = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[194])))
	gj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gj)+76))
	if dl == 0 {
		goto bn
	}
	gk = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, i, dk, j)
	a = m.M
	dm = gk
bo:
	if 0 <= dm {
		goto bp
	}
	r = e
	B = 37
	s = d
	t = h
	goto a
bn:
	gl = m.Env.PyObject_SetAttr(m, i, dk, j)
	a = m.M
	dm = gl
	goto bo
bp:
	gm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[195])))
	gn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gn)+76))
	if do == 0 {
		goto bq
	}
	gp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, i, dn, c)
	a = m.M
	dp = gp
br:
	if 0 <= dp {
		goto bs
	}
	r = e
	B = 38
	s = d
	t = h
	goto a
bq:
	gq = m.Env.PyObject_SetAttr(m, i, dn, c)
	a = m.M
	dp = gq
	goto br
bs:
	gr = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[196])))
	gs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gs)+76))
	if dr == 0 {
		goto bt
	}
	gt = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, i, dq, e)
	a = m.M
	ds = gt
bu:
	if 0 <= ds {
		goto bv
	}
	am = 39
	an = d
	ao = h
	goto m
bt:
	gu = m.Env.PyObject_SetAttr(m, i, dq, e)
	a = m.M
	ds = gu
	goto bu
bv:
	gv = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[197])))
	gw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gw)+76))
	if du == 0 {
		goto bw
	}
	gx = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, i, dt, d)
	a = m.M
	dv = gx
bx:
	if 0 <= dv {
		goto by
	}
	am = 40
	an = d
	ao = h
	goto m
bw:
	gy = m.Env.PyObject_SetAttr(m, i, dt, d)
	a = m.M
	dv = gy
	goto bx
by:
	dw = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < dx {
		Y = dw
		Z = b
		aa = e
		ab = d
		ac = h
		goto B
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = dx + 1
	Y = dy
	Z = b
	aa = e
	ab = d
	ac = h
	goto B
}
