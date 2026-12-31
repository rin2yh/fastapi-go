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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 86993
	el = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ah
	}
	bb = G + 7696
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
	bd = G + 29060
am:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	em = m.G16
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, G+106516, b)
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
	Fn1914(m, bi+84291, 139, bi+2217)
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
	Fn1914(m, dY+84291, p, dY+2217)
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
	d9 = Fn2001(m, l3, l1+l2<<2, b+64, b+88, l2, ax, d8+86993)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 107136
	ed = m.G16
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, V+106516, b+32)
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
	bb = G + 8377
	goto ai
aj:
	bc = 1
	goto ak
al:
	bd = G + 107136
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
	Fn1914(m, aO+84291, 158, aO+2217)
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
	bc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[19])))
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
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[19]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[20]))) = al
	aE = 0
	if al != 0 {
		goto Z
	}
	c = aE
	d = 1
a:
	gI = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[19])))
	if eb == 0 {
		goto aa
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[20])))
	if c^1|base.B2i32(gK == 0) != 0 {
		aD = eb
		goto ab
	}
	ba = m.G1
	Fn4052(m, ba+74962, d, ba+2928)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[19])))
	if ec == 0 {
		goto d
	}
	aD = ec
ab:
	gL = m.G1
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[19]))) = 0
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
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[19])))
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
	m.Env.PyErr_SetString(m, ek, ei+105484)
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
	bh = m.Env.PyImport_AddModuleRef(m, bg+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[21]))) = bh
	if bh == 0 {
		c = aE
		d = 1
		goto a
	}
	bi = m.G1
	bj = m.Env.PyImport_AddModuleRef(m, bi+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[22]))) = bj
	if bj == 0 {
		c = aE
		d = 1
		goto a
	}
	bk = 0
	aF = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[19])))
	em = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[21])))
	en = m.Env.PyObject_SetAttrString(m, el, aF+88284, em)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH + 74967
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH + 57881
	bm = b + 48
	ep = m.Env.PyOS_snprintf(m, bm, int32(200), aH+79303, b+bl)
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
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[23]))) = bp
	if bp == 0 {
		c = bo
		d = 1
		goto a
	}
	bq = 0
	br = m.G1
	bs = m.Env.PyBytes_FromStringAndSize(m, br+107136, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[24]))) = bs
	if bs == 0 {
		c = bq
		d = 1
		goto a
	}
	bt = 0
	bu = m.G1
	bv = m.Env.PyUnicode_FromStringAndSize(m, bu+107136, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[25]))) = bv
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
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es+311648+aK))))
	Q = bx
	am = et | 65280
	y = aK + 1
ah:
	if am&1 == 0 {
		goto ai
	}
	eu = m.G1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+311648+y))))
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
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez+311360+aq))))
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
	bA = ew + 311648 + y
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
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+311648+y+2))))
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
	m.Env.PyErr_SetString(m, gH, gF+77807)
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
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[26]))) = bJ
	if bJ == 0 {
		goto s
	}
	eE = m.G1
	bK = m.Env.PyBytes_FromStringAndSize(m, bI+29, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[27]))) = bK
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
	eG = *(*int32)(unsafe.Add(a, uint32(eF+940804+aS)))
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
	bQ = Fn4036(m, 0, bP+764048, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[28]))) = bQ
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(eC+940804+aq+108))) = as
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
	bW = Fn4036(m, bT, bU+764136, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[29]))) = bW
	if bW == bV {
		goto aw
	}
	bX = m.G1
	bY = 0
	bZ = Fn4036(m, bY, bX+764156, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[30]))) = bZ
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
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[31])))
	if eS == 0 {
		goto ay
	}
	aU = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[19])))
	eU = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[32])))
	eV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[33])))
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
	eY = m.Env.PyDict_GetItemString(m, aV, eX+74967)
	a = m.M
	if eY != 0 {
		goto az
	}
	b0 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[19])))
	e0 = m.Env.PyDict_SetItemString(m, aV, b0+74967, eZ)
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
	e6 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	b2 = 1
	e7 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[35])))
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
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[28])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[34])))
	R = Fn4043(m, z, b4)
	a = m.M
	if R == 0 {
		I = b3
		J = z
		goto e
	}
	b5 = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[20])))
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
	gS = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gS
	cb = 2
	fc = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[37])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[38])))
	at = 2
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[36])))
	S = Fn4043(m, t, ce)
	a = m.M
	if S == 0 {
		I = at
		J = t
		goto e
	}
	cf = 0
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[20])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[20])))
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
	fj = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fj
	co = 1
	fk = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[40])))
	A = Fn4042(m, fk, b+48, co)
	a = m.M
	if A == 0 {
		c = co
		d = 4
		goto a
	}
	cp = 4
	fl = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[39])))
	U = Fn4043(m, A, cq)
	a = m.M
	if U == 0 {
		I = cp
		J = A
		goto e
	}
	cr = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[20])))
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
	fp = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fp
	cx = 1
	fq = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[42])))
	B = Fn4042(m, fq, b+48, cx)
	a = m.M
	if B == 0 {
		c = cx
		d = 5
		goto a
	}
	cy = 5
	fr = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[41])))
	V = Fn4043(m, B, cz)
	a = m.M
	if V == 0 {
		I = cy
		J = B
		goto e
	}
	cA = 0
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[20])))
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
	fv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fv
	cG = 1
	fw = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[44])))
	C = Fn4042(m, fw, b+48, cG)
	a = m.M
	if C == 0 {
		c = cG
		d = 6
		goto a
	}
	cH = 6
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[43])))
	W = Fn4043(m, C, fy)
	a = m.M
	if W == 0 {
		I = cH
		J = C
		goto e
	}
	cI = 0
	cJ = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[20])))
	fA = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[45])))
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
	fC = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	ae = 1
	fD = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[47])))
	D = Fn4042(m, fD, b+48, ae)
	a = m.M
	if D == 0 {
		c = ae
		d = 7
		goto a
	}
	cP = 7
	fE = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[46])))
	X = Fn4043(m, D, cQ)
	a = m.M
	if X == 0 {
		I = cP
		J = D
		goto e
	}
	cR = 0
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[20])))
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
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[46])))
	af = Fn4044(m, fJ)
	a = m.M
	if af == 0 {
		c = ae
		d = cW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[48])))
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
	fM = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[20])))
	fN = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[48])))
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
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[45])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[43])))
	fR = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[49])))
	fS = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[50])))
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
	fU = m.Env.PyDict_SetItemString(m, e, fT+88616, q)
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
	fV = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[51])))
	fW = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[52])))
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
	fY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[53])))
	fZ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[54])))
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
	f1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[55])))
	f2 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[56])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[57])))
	f5 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[58])))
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
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[59])))
	f8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[49])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[20])))
	ga = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[60])))
	u = Fn4049(m, ah+764016, dl, f7, f8, f9, ga)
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
	dm = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[61])))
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
	gi = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[57])))
	gj = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[58])))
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
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[62])))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[49])))
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[20])))
	gp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[63])))
	w = Fn4049(m, aj+764032, 8, gl, gm, gn, gp)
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
	dt = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[64])))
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
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[43])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[20])))
	gA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[43])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[20])))
	gD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[65])))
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
	m.Env.PyErr_SetString(m, gP, gN+74962)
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
	gN = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 66002
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN + 107136
	fq = m.G16
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aN+106516, b+16)
	a = m.M
b:
	fg = m.G1
	Fn4659(m, fg+65975, 281, fg+1823)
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
	Fn4659(m, e3+65975, bi, e3+1823)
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
	fo = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[67])))
	bp = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[68])))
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
	fk = Fn4926(m, l3, l1+l2<<2, b+80, b+76, l2, bn, fj+66002)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 66002
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK + 107136
	fl = m.G16
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aK+106516, b+48)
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
	fy = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[67])))
	br = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[69])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[70])))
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
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[71])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[72])))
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
		*(*int32)(unsafe.Add(a, uint32(b))) = cG + 23998
		fR = m.G4
		fS = *(*int32)(unsafe.Add(a, uint32(fR)))
		fT = m.Env.PyErr_Format(m, fS, cG+106776, b)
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
	cI = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[73])))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[67])))
	bB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[69])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[74])))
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
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[69])))
	E = Fn4654(m, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	d3 = 294
	d4 = 0
	if E == d4 {
		goto ae
	}
	gH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[75])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[76])))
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
	da = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[77])))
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
	dc = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[78])))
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
	gn = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[67])))
	bD = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[79])))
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
	di = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[80])))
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
	K = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[81])))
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
func Fn6062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, co, b, cp, c, y, z, ax, A, ay, cq, cr, cs, ct, az, cu int32
	var cv, cw, B, aA, cx, cy, aB, cz, cA, cB, C, aC, cC, D, aD, cD int32
	var E, aE, cE, F, aF, cF, G, aG, cG, H, aH, cH, cI, aI, cJ, cK int32
	var cL, cM, aJ, cN, cO, cP, cQ, aK, cR, cS, cT, cU, aL, cV, cW, cX int32
	var cY, aM, cZ, c0, c1, c2, aN, c3, c4, c5, c6, aO, c7, c8, c9, da int32
	var aP, db, dc, dd, I, aQ, de, J, aR, df, K, aS, dg, L, aT, dh int32
	var N, aU, di, O, aV, dj, P, aW, dk, Q, aX, dl, R, aY, dm, S int32
	var aZ, dn, T, a0, do, dp, a1, dq, dr, ds, U, a2, dt, du, a3, dv int32
	var dw, a4, l, a5, V, dx, n, dy, dz, dA, o, a6, a7, W, a8, dB int32
	var a9, dC, ba, dD, dE, dF, X, bb, dG, dH, bc, dI, dJ, dK, Y, bd int32
	var dL, Z, be, dM, aa, bf, dN, ab, bg, dO, ac, bh, dP, ad, bi, dQ int32
	var dR, bj, dS, dT, dU, dV, bk, dW, dX, dY, dZ, bl, d0, d1, d2, d3 int32
	var bm, d4, d5, d6, d7, bn, d8, d9, ea, eb, bo, ec, ed, ee, ef, bp int32
	var eg, eh, ei, ej, bq, ek, el, em, ae, br, en, af, bs, eo, ag, bt int32
	var ep, ah, bu, eq, ai, bv, er, aj, bw, es, ak, bx, et, al, by, eu int32
	var am, bz, ev, an, bA, ew, ao, bB, ex, ey, bC, ez, eA, eB, ap, bD int32
	var eC, eD, bE, eE, eF, bF, p, bG, q, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, bH, g, fb, fc, fd, fe, ff, fg int32
	var j, fh, bI, bJ, bK, fi, fj, fk, aq, r, bL, bM, bN, bO, fl, bP int32
	var fm, bQ, fn, fo, f, s, fp, bR, fq, bS, fr, fs, bT, t, bU, h int32
	var ft, fu, fv, bV, bW, bX, u, ar, fw, fx, fy, bY, bZ, fz, fA, d int32
	var b0, b1, k, as, b2, at, fB, i, b3, fC, fD, v, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, au, cg, ch, ci, e, cj, av, aw int32
	var w, ck, cl, cm, cn int32
	_, _, _ = dA, fh, fk
	x = 0
	co = m.G0
	b = co - 352
	m.G0 = b
	base.MemoryFill(m, b+208, x, int32(132))
	cp = m.G1
	base.MemoryCopy(m, b+64, cp+798064, int32(136))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == x {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 86993
	fh = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto u
	}
	bI = j + 7696
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	if l2 < 1 {
		goto w
	}
	bJ = 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	if l2 < 1 {
		goto y
	}
	bK = j + 29060
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	fi = m.G16
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, j+106516, b)
	a = m.M
c:
	aq = 0
A:
	r = *(*int32)(unsafe.Add(a, uint32(b+208+aq)))
	if r == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bN = aq + 4
	if bN != 132 {
		aq = bN
		goto A
	}
	bO = m.G1
	Fn5981(m, bO+85655, 146, bO+1665)
	a = m.M
	cn = 0
B:
	m.G0 = b + 352
	return cn
e:
	aw = 0
C:
	w = *(*int32)(unsafe.Add(a, uint32(b+208+aw)))
	if w == 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	cm = aw + 4
	if cm != 132 {
		aw = cm
		goto C
	}
	cn = av
	goto B
a:
	cj = m.G1
	Fn5981(m, cj+85655, e, cj+1665)
	a = m.M
	av = 0
	goto e
j:
	fl = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[83])))
	fm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if bQ == 0 {
		goto D
	}
	fn = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, g, bP)
	a = m.M
	f = fn
E:
	s = 196
	if f == 0 {
		e = s
		goto a
	}
	fp = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[83])))
	fq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(fq)+76))
	if bS == 0 {
		goto F
	}
	fr = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, g, bR, f)
	a = m.M
	bT = fr
G:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if bT < 0 {
		goto H
	}
	if 1073741823 < t {
		goto k
	}
	bU = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto I
	}
	ft = m.G1
	fu = m.G6
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	m.Env.PyErr_SetString(m, fv, ft+52915)
	a = m.M
	e = 197
	goto a
b:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(b)+332))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+304))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	g = *(*int32)(unsafe.Add(a, uint32(b)+208))
	fb = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[82])))
	if fb == 0 {
		goto j
	}
	fc = m.G62
	if bH == fc {
		goto j
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[84])))
	ff = m.G12
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	Fn6063(m, fg, fe)
	a = m.M
	e = 195
	goto a
g:
	switch l2 + -1 {
	case 0:
		a7 = x
		goto l
	case 1:
		goto J
	default:
		goto t
	}
h:
	cq = m.G1
	cr = Fn6038(m, l3, l1+l2<<2, b+64, b+208, l2, y, cq+86993)
	a = m.M
	if cr < 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cs != 0 {
		goto K
	}
	ct = m.G62
	az = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < az {
		goto L
	}
	cu = m.G62
	*(*int32)(unsafe.Add(a, uint32(cu))) = az + 1
L:
	cv = m.G62
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
K:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cw != 0 {
		goto M
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = B
M:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cx != 0 {
		goto O
	}
	cy = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aB {
		goto P
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aB + 1
P:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cA
O:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cB != 0 {
		goto Q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = C
Q:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cC != 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = D
S:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cD != 0 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = E
U:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cE != 0 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aF {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aF + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = F
W:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cF != 0 {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aG {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aG + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = G
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cG != 0 {
		goto aa
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aH + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = H
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cH != 0 {
		goto ac
	}
	cI = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aI {
		goto ad
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aI + 1
ad:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cK
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cL != 0 {
		goto ae
	}
	cM = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aJ {
		goto af
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aJ + 1
af:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cO
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cP != 0 {
		goto ag
	}
	cQ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aK {
		goto ah
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aK + 1
ah:
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cS
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cT != 0 {
		goto ai
	}
	cU = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aL {
		goto aj
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aL + 1
aj:
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cW
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cX != 0 {
		goto ak
	}
	cY = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < aM {
		goto al
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aM + 1
al:
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c0
ak:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if c1 != 0 {
		goto am
	}
	c2 = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aN {
		goto an
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aN + 1
an:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c4
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if c5 != 0 {
		goto ao
	}
	c6 = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aO {
		goto ap
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = aO + 1
ap:
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c8
ao:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if c9 != 0 {
		goto aq
	}
	da = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aP {
		goto ar
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aP + 1
ar:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dc
aq:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dd != 0 {
		goto as
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = I
as:
	de = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if de != 0 {
		goto au
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = J
au:
	df = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if df != 0 {
		goto aw
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = K
aw:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dg != 0 {
		goto ay
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = L
ay:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dh != 0 {
		goto aA
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = N
aA:
	di = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if di != 0 {
		goto aC
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aV + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = O
aC:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dj != 0 {
		goto aE
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = P
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dk != 0 {
		goto aG
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = Q
aG:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dl != 0 {
		goto aI
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aY {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aY + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = R
aI:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dm != 0 {
		goto aK
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aZ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = S
aK:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dn != 0 {
		goto aM
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a0 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = T
aM:
	do = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if do != 0 {
		goto aO
	}
	dp = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < a1 {
		goto aP
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = a1 + 1
aP:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dr
aO:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ds != 0 {
		goto aQ
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = U
aQ:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dt != 0 {
		goto aS
	}
	du = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < a3 {
		goto aT
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = a3 + 1
aT:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dw
aS:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if a4 != 0 {
		V = a4
		goto aU
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l
	V = l
aU:
	if l2 != 0 {
		q = V
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dx != 0 {
		q = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107136
	dy = m.G16
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, n+106516, b+32)
	a = m.M
	goto c
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ay + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A
	goto h
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
	goto i
l:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a8 {
		a9 = a7
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a8 + 1
	dB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a9 = dB
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = W
	if a9 != 0 {
		goto aZ
	}
	dC = m.G62
	ba = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ba {
		goto a0
	}
	dD = m.G62
	*(*int32)(unsafe.Add(a, uint32(dD))) = ba + 1
a0:
	dE = m.G62
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dE
aZ:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dF != 0 {
		goto a1
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bb {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bb + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = X
a1:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dG != 0 {
		goto a3
	}
	dH = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bc {
		goto a4
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bc + 1
a4:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dJ
a3:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dK != 0 {
		goto a5
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Y
a5:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dL != 0 {
		goto a7
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = be + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z
a7:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dM != 0 {
		goto a9
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bf {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aa
a9:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dN != 0 {
		goto bb
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bg {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bg + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ab
bb:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dO != 0 {
		goto bd
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bh {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ac
bd:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dP != 0 {
		goto bf
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bi + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ad
bf:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dQ != 0 {
		goto bh
	}
	dR = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bj {
		goto bi
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = bj + 1
bi:
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dT
bh:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dU != 0 {
		goto bj
	}
	dV = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bk {
		goto bk
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bk + 1
bk:
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dX
bj:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dY != 0 {
		goto bl
	}
	dZ = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bl {
		goto bm
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bl + 1
bm:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d1
bl:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if d2 != 0 {
		goto bn
	}
	d3 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bm {
		goto bo
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bm + 1
bo:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d5
bn:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if d6 != 0 {
		goto bp
	}
	d7 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bn {
		goto bq
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = bn + 1
bq:
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
bp:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ea != 0 {
		goto br
	}
	eb = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bo {
		goto bs
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bo + 1
bs:
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ed
br:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ee != 0 {
		goto bt
	}
	ef = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bp {
		goto bu
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bp + 1
bu:
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eh
bt:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ei != 0 {
		goto bv
	}
	ej = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < bq {
		goto bw
	}
	ek = m.G5
	*(*int32)(unsafe.Add(a, uint32(ek))) = bq + 1
bw:
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = el
bv:
	em = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if em != 0 {
		goto bx
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < br {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = br + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ae
bx:
	en = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if en != 0 {
		goto bz
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bs {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bs + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = af
bz:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if eo != 0 {
		goto bB
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ag
bB:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ep != 0 {
		goto bD
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ah
bD:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if eq != 0 {
		goto bF
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bv {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bv + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ai
bF:
	er = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if er != 0 {
		goto bH
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aj
bH:
	es = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if es != 0 {
		goto bJ
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ak
bJ:
	et = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if et != 0 {
		goto bL
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	by = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < by {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = by + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = al
bL:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if eu != 0 {
		goto bN
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bz {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bz + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = am
bN:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ev != 0 {
		goto bP
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bA {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bA + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = an
bP:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ew != 0 {
		goto bR
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ao
bR:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ex != 0 {
		goto bT
	}
	ey = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bC {
		goto bU
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = bC + 1
bU:
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eA
bT:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if eB != 0 {
		goto bV
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bD {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bD + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ap
bV:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if eC != 0 {
		goto bX
	}
	eD = m.G26
	bE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < bE {
		goto bY
	}
	eE = m.G26
	*(*int32)(unsafe.Add(a, uint32(eE))) = bE + 1
bY:
	eF = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eF
bX:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bF != 0 {
		q = bF
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bG + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = p
	q = p
	goto b
J:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a6 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	a7 = o
	goto l
u:
	bI = j + 8377
	goto v
w:
	bJ = 1
	goto x
y:
	bK = j + 107136
	goto z
D:
	fo = m.Env.PyObject_GetAttr(m, g, bP)
	a = m.M
	f = fo
	goto E
F:
	fs = m.Env.PyObject_SetAttr(m, g, bR, f)
	a = m.M
	bT = fs
	goto G
b1:
	if 1073741823 < at {
		e = k
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		ch = au
		goto b2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		e = k
		goto a
	}
	ch = cg
b2:
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = k
	goto a
H:
	if 1073741823 < t {
		e = s
		goto a
	}
	cf = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = s
	goto a
I:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bV + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bW = b + 68
	bX = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[85])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[86])))
	if ar != fw {
		goto b4
	}
	bY = 24
b5:
	bZ = *(*int32)(unsafe.Add(a, uint32(u+bY)))
	if bZ == 0 {
		goto m
	}
	fz = m.T0[bZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, bW, -2147483646, 0)
	a = m.M
	d = fz
b6:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	k = 197
	if d == 0 {
		e = k
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		at = as
		goto b7
	}
	b2 = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	at = b2
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fB = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[87])))
	if i == 0 {
		goto b1
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b3 + 1
b8:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[88])))
	v = m.Env.PyObject_VectorcallMethod(m, fD, b+64, int32(-2147483647), i)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if v == 0 {
		e = k
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	cc = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cd {
		av = cc
		goto e
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = cd + 1
	av = ce
	goto e
m:
	fA = m.Env.PyObject_VectorcallDict(m, u, bW, int32(-2147483646), int32(0))
	a = m.M
	d = fA
	goto b6
b4:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+85)))
	if fx&8 == 0 {
		goto m
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	bY = fy
	goto b5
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
	Fn6255(m, ea+73744, c, ea+2714)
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
	dZ = 29060
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dY + dZ
	gb = m.G34
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, dY+55638, b+80)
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
	dU = 29060
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT + dU
	f7 = m.G34
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, dT+55638, b+32)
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
	fH = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[90])))
	aQ = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[91])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[92])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[92])))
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
	m.Env.PyErr_SetString(m, eh, ef+68209)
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
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[89])))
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
	es = m.Env.PyErr_Format(m, er, ep+106600, b+48)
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
	bh = 29060
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg + bh
	et = m.G34
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, bg+55638, b+64)
	a = m.M
	g = e
	h = bf
	goto c
aQ:
	bh = 107136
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
	eB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[90])))
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[91])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[93])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[91])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[94])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[93])))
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
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[95])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[96])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[98])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[89])))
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
	fy = m.Env.PyErr_Format(m, fx, fv+106600, b)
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
	cT = 29060
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS + cT
	fz = m.G34
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, cS+55638, b+16)
	a = m.M
	g = f
	h = cR
	goto c
bz:
	cT = 107136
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
	dk = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[93])))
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
	dU = 107136
	goto ap
am:
	dZ = 107136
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
	gp = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[101])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af + 75050
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af + 29060
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, af+106516, b+16)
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
	Fn6255(m, bM+74986, 3089, bM+2714)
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
	fc = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[90])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[103])))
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
	r = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[104])))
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
	Fn6255(m, ex+74986, aL, ex+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB + 75050
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	e8 = m.G16
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, bB+96628, b+48)
	a = m.M
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag + 75050
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag + 29060
	e3 = m.G16
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, ag+106516, b+64)
	a = m.M
	goto b
C:
	if l2 != 2 {
		goto au
	}
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 75050
	eW = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eW
	eX = m.G16
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, aZ+96628, b)
	a = m.M
	goto b
D:
	aX = 0
	eQ = m.G1
	eR = Fn6687(m, l3, l1+l2<<2, b+96, aX, b+128, l2, aU, eQ+75050, aX)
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
	ad = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[105])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[105])))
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
	Fn6255(m, eB+74986, aM, eB+2714)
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
	Fn6255(m, ey+74986, H, ey+2714)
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
	dl = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[106])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[90])))
	bj = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[107])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[108])))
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
	cX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[106])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[90])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[109])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[106])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[90])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[110])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[111])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[112])))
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
	u = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[113])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[114])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[106])))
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
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[115])))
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
	w = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[116])))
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
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[117])))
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
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[118])))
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
func Fn8432(m *base.Module, l0 int32, l1 int32) int32 {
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
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[119])))
	f = Fn8151(m, et, z, z)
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
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[120])))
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
	e = 455
a:
	dS = m.G1
	Fn8161(m, dS+59862, e, dS+1010)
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
	Fn8161(m, em+59862, K, em+1010)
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
	I = 456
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
	Fn8161(m, ed+59862, aG, ed+1010)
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
	av = 461
	goto e
Q:
	au = ad
	av = 462
	goto e
o:
	bh = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[121])))
	aI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[123])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[124])))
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
	I = 456
	goto f
aC:
	bg = m.G1
	Fn8161(m, bg+59862, 453, bg+1010)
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
	ew = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[121])))
	aH = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[122])))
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
	e = 456
	goto a
T:
	bf = Fn8164(m, aH)
	a = m.M
	if bf != 0 {
		g = bf
		goto o
	}
	d = O
	e = 456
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
	bk = Fn8164(m, aI)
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
	c = Fn8154(m, R, bt, bu, bv)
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
	e = 456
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
	eM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[121])))
	aL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[125])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[126])))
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
	aj = Fn8154(m, T, bN, bO, bP)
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
	e = 457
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
	e = 457
	goto a
ab:
	bF = Fn8164(m, aL)
	a = m.M
	if bF != 0 {
		l = bF
		goto Y
	}
	d = c
	e = 457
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
	Fn8349(m, E, b+28, b+24, b+20)
	a = m.M
	c8 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[121])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[127])))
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
	dc = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[128])))
	fD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if dd == 0 {
		goto a3
	}
	fE = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, w, dc)
	a = m.M
	j = fE
a4:
	de = 461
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
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[129])))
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
	fI = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[121])))
	a2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[127])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[130])))
	fO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if dt == 0 {
		goto a8
	}
	fP = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, x, ds)
	a = m.M
	k = fP
a9:
	du = 462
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
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[129])))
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
	e = 459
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
	cs = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[128])))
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
	aF = 461
	goto O
aU:
	if 1073741823 < ai {
		J = c
		K = 457
		goto b
	}
	cq = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	cr = 457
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
	eX = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[121])))
	aO = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[123])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[131])))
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
	W = Fn8154(m, V, b9, ca, aR)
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
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[132])))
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
	b0 = Fn8164(m, aO)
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
	fa = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[121])))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[127])))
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
	e = 461
	goto a
au:
	cp = Fn8164(m, aS)
	a = m.M
	if cp != 0 {
		r = cp
		goto D
	}
	d = c
	e = 461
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
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[129])))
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
		e = 461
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
	fl = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[121])))
	aU = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[127])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[130])))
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
	I = 462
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
	e = 462
	goto a
ay:
	cH = Fn8164(m, aU)
	a = m.M
	if cH != 0 {
		s = cH
		goto ax
	}
	d = c
	e = 462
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
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[129])))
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
		e = 462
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
	db = Fn8164(m, a0)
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
	dr = Fn8164(m, a2)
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
func Fn10199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eA
	f1 = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[134])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 78000
	eN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aC
	}
	bM = N + 7696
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
	bO = N + 29060
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, N+106516, b)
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
	Fn10030(m, bR+77975, 626, bR+1036)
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
	Fn10030(m, eo+77975, ej, eo+1036)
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[135])))
	b3 = Fn10162(m, i, e0)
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
	bS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[136])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[137])))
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
	eC = Fn10131(m, l3, l1+l2<<2, b+64, aY, b+80, l2, aV, eB+78000, aY)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 78000
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 107136
	eG = m.G16
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, av+106516, b+32)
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
	bM = N + 8377
	goto aD
aE:
	bN = 1
	goto aF
aG:
	bO = N + 107136
	goto aH
aK:
	eU = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	x = eU
	goto aL
aM:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[138])))
	O = Fn10011(m, eW)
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
	bW = Fn10167(m, x, O)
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
	Fn10067(m, eY, X, X, X)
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
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[139])))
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
	fv = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[140])))
	bd = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[141])))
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
	Fn10030(m, dq+77975, Y, dq+1036)
	a = m.M
	Fn10132(m, s, b+100, b+108, b+104)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dr {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dr + 1
ba:
	ds = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[140])))
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[141])))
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[142])))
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
	ag = Fn10014(m, C, aI, aJ, dA)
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
	Fn10067(m, ag, dH, dH, V)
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
	Fn10132(m, ai, b+96, b+92, b+88)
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
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[143])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[142])))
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
	ck = Fn10200(m, d, f)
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[143])))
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
	z = Fn10194(m, f, d, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	cr = 635
	if z == a8 {
		t = d
		u = cr
		goto a
	}
	fi = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[144])))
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
	ba = Fn10194(m, d, f, 1)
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
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[135])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[144])))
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
	c3 = Fn10033(m, bd)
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
	dv = Fn10033(m, bp)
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
func Fn12079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var er, b, bs, es, ae, bt, aK, bu, aL, bv, et, eu, aM, bw, aN, bx int32
	var af, ev, ew, ex, ey, ez, by, aO, aP, bz, eA, bA, bB, aQ, H, I int32
	var eB, eC, eD, eE, bC, aR, c, bD, r, eF, aS, w, eG, bE, aT, bF int32
	var aU, bG, eH, x, g, l, bH, eI, eJ, d, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, s, aV, bR, J, bS, K, bT, p, e, bU, eK, aW, eL int32
	var R, bV, bW, eM, eN, eO, bX, f, eP, eQ, eR, eS, bY, eT, bZ, aX int32
	var b0, aY, aZ, b1, b2, a0, b3, eU, S, b4, a1, a2, b5, eV, b6, a3 int32
	var L, eW, eX, eY, ag, a4, b7, a5, b8, eZ, b9, a6, ca, e0, cb, T int32
	var a7, e1, ah, cc, cd, e2, e3, ai, ce, cf, cg, ch, ci, cj, a8, ck int32
	var cl, e4, e5, aj, cm, cn, co, cp, ak, cq, cr, cs, al, ct, cu, cv int32
	var am, cw, cx, cy, an, cz, cA, cB, cC, cD, cE, cF, t, e6, a9, y int32
	var e7, cG, ba, cH, bb, cI, e8, ao, h, i, cJ, e9, fa, U, cK, cL int32
	var bc, cM, ap, cN, cO, cP, cQ, cR, cS, cT, fb, fc, fd, cU, cV, bd int32
	var V, fe, z, u, ff, cW, fg, fh, fi, fj, fk, be, cX, bf, cY, fl int32
	var cZ, bg, c0, fm, fn, bh, fo, aq, c1, ar, c2, c3, c4, as, c5, c6 int32
	var c7, c8, c9, da, db, fp, fq, fr, dc, at, dd, de, df, dg, au, dh int32
	var di, fs, dj, ft, dk, fu, fv, A, W, dl, dm, dn, do, N, fw, bi int32
	var B, fx, dp, bj, dq, bk, dr, fy, av, n, o, ds, fz, fA, O, dt int32
	var du, dv, dw, aw, dx, dy, dz, dA, dB, dC, dD, dE, ax, dF, fB, ay int32
	var C, v, fC, dG, fD, fE, fF, fG, fH, bl, dH, dI, bm, fI, dJ, bn int32
	var dK, fJ, fK, bo, dL, dM, fL, fM, az, dN, dO, X, dP, aA, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, fN, bp, fO, fP, dY, dZ, d0, P, d1, Q int32
	var d2, aB, d3, d4, d5, d6, Y, d7, d8, j, k, aC, d9, ea, Z, aa int32
	var aD, eb, ec, aE, ed, ee, ef, bq, br, D, E, F, eg, eh, G, q int32
	var aF, ei, ej, aG, ek, el, ab, aH, fQ, fR, fS, aI, em, en, aJ, eo int32
	var ep, eq, ac, ad int32
	var fT int64
	_, _, _, _, _ = ex, e3, fd, fr, fS
	er = m.G0
	b = er - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bs = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = es
	fT = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fT
	if l3 == 0 {
		goto ab
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto i
	}
	if ae == 0 {
		goto ab
	}
	bt = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto ac
	case 2:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 58351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29060
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, af+106516, b+32)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ == 0 {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	eq = m.G1
	Fn11799(m, eq+58326, 491, eq+1278)
	a = m.M
	ac = 0
	ad = b
k:
	m.G0 = ad + 128
	return ac
i:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto j
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = en
	if en != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH + 58351
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH + 29060
	fQ = m.G16
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, aH+106516, b+64)
	a = m.M
	goto i
aA:
	ab = H + 2
	goto c
aB:
	ab = H + 3
	goto c
l:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aS = eF
aC:
	w = *(*int32)(unsafe.Add(a, uint32(aS)))
	if w == 0 {
		goto aD
	}
	eG = m.G5
	if w != eG {
		goto aE
	}
aD:
	bE = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bE != 0 {
		aS = bE
		goto aC
	}
	aT = 0
	x = aT
	g = aT
	l = aT
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	d = m.Env.PyObject_VectorcallMethod(m, eJ, b+88, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto ad
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if d == 0 {
		goto aH
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	if g == bK {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if l == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ == 0 {
		goto ae
	}
b:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	a9 = e6
aI:
	y = *(*int32)(unsafe.Add(a, uint32(a9)))
	if y == 0 {
		goto aJ
	}
	e7 = m.G5
	if y != e7 {
		goto aK
	}
aJ:
	cG = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if cG != 0 {
		a9 = cG
		goto aI
	}
	ba = 0
	ao = ba
	h = ba
	i = ba
aL:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 1
aM:
	if d == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	U = m.Env.PyObject_VectorcallMethod(m, fa, b+88, int32(-2147483646), int32(0))
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	if U == bc {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ao
	if ap == 0 {
		goto w
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	if h == 0 {
		goto x
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto x
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if i == 0 {
		D = d
		E = U
		F = b
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cR {
		D = d
		E = U
		F = b
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cS
	if cS != 0 {
		D = d
		E = U
		F = b
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	D = d
	E = U
	F = b
n:
	eg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eg {
		G = E
		q = F
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eh
	if eh != 0 {
		G = E
		q = F
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	G = E
	q = F
y:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if aF == 0 {
		goto z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ei {
		goto z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ej
	if ej != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
z:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if aG == 0 {
		ac = G
		ad = q
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ek {
		ac = G
		ad = q
		goto k
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = el
	if el != 0 {
		ac = G
		ad = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ac = G
	ad = q
	goto k
ag:
	by = (2 - l2) & 3
	if by == 0 {
		aQ = l2
		goto aO
	}
	aO = l2
	aP = b + 104 + l2<<2
	bz = by
aP:
	eA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eA == 0 {
		ab = aO
		goto c
	}
	bA = aO + 1
	bB = bz + -1
	if bB != 0 {
		aO = bA
		aP = aP + 4
		bz = bB
		goto aP
	}
	aQ = bA
aO:
	if uint32(l2+1) < 3 {
		goto l
	}
	H = aQ
	I = b + 104 + aQ<<2
aQ:
	eB = *(*int32)(unsafe.Add(a, uint32(I)))
	if eB == 0 {
		ab = H
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if eC != 0 {
		goto aR
	}
	ab = H + 1
	goto c
ax:
	ey = m.G1
	ez = Fn11985(m, l3, bt, b+88, b+104, l2, ae, ey+58351)
	a = m.M
	if ez < 0 {
		goto i
	}
	goto ag
ab:
	if l2 != 2 {
		goto az
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bx {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bx + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	goto l
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bv {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bv + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	et = m.G1
	eu = Fn11985(m, l3, bt, b+88, b+104, l2, ae, et+58351)
	a = m.M
	if eu < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ag
ay:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bu {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bu + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	goto ac
aR:
	eD = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if eD == 0 {
		goto aA
	}
	eE = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if eE == 0 {
		goto aB
	}
	bC = H + 4
	if bC != 2 {
		H = bC
		I = I + 16
		goto aQ
	}
	goto l
aE:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bF + 1
aW:
	aU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
aX:
	eH = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	g = aU
	l = eH
	goto aF
ah:
	if bq == 0 {
		G = br
		q = b
		goto y
	}
	D = bq
	E = br
	F = b
	goto n
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aD == 0 {
		goto A
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eb {
		goto A
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ec
	if ec != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == 0 {
		goto B
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		goto B
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee
	if ee != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	ef = m.G1
	Fn11799(m, ef+58326, aa, ef+1278)
	a = m.M
	bq = Z
	br = 0
	goto ah
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aC == 0 {
		Z = j
		aa = k
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d9 {
		Z = j
		aa = k
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ea
	if ea != 0 {
		Z = j
		aa = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	Z = j
	aa = k
	goto d
C:
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = x
	if aB == 0 {
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d3 {
		goto D
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d4
	if d4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
D:
	if g == 0 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	Y = 0
	if l == Y {
		j = Y
		k = Q
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d7 {
		j = Y
		k = Q
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d8
	if d8 != 0 {
		j = Y
		k = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	j = Y
	k = Q
	goto a
ae:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
aH:
	s = *(*int32)(unsafe.Add(a, uint32(r)+88))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	if s != 0 {
		goto aY
	}
	bR = 0
	p = bR
	e = bR
F:
	bU = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[149])))
	aW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[150])))
	eL = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aW, eL)
	a = m.M
	if R == 0 {
		goto aZ
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		f = R
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bV + 1
	f = R
ai:
	if e == f {
		ah = 1
		goto G
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+84))
	if -1 < eQ {
		goto H
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if eR&64 == 0 {
		goto H
	}
	eS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eS)+84))
	if -1 < bY {
		goto aj
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eT&64 == 0 {
		goto aj
	}
	bZ = 1
	if e == f {
		S = bZ
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aX == 0 {
		goto a0
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if 1 <= b0 {
		goto a1
	}
	b4 = 0
a2:
	ah = b4
G:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto ak
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	if s == 0 {
		goto al
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if e2 == p {
		goto al
	}
	e3 = m.Env.PyException_SetTraceback(m, s, p)
	a = m.M
al:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = s
	if ai == 0 {
		goto I
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ce {
		goto I
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cf
	if cf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if e == 0 {
		goto J
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		goto J
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if p == 0 {
		goto K
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto K
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	if ah != 0 {
		goto a3
	}
	Q = 506
	goto C
aY:
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bS + 1
a4:
	K = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	if K == 0 {
		p = 0
		e = J
		goto F
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		p = K
		e = J
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bT + 1
	p = K
	e = J
	goto F
aZ:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a5
	}
	eM = m.G20
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, bW, eN)
	a = m.M
	if eO == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	bX = Fn11806(m, aW)
	a = m.M
	if bX != 0 {
		f = bX
		goto ai
	}
a6:
	Q = 507
	goto C
H:
	e1 = m.Env.PyErr_GivenExceptionMatches(m, e, f)
	a = m.M
	ah = e1
	goto G
aj:
	if bY&67108864 == 0 {
		goto H
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= a1 {
		goto a7
	}
	a7 = 0
am:
	ah = a7
	goto G
e:
	b4 = S
	goto a2
a0:
	a0 = e
a8:
	if a0 == 0 {
		goto a9
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(a0)+128))
	if b3 != f {
		a0 = b3
		goto a8
	}
	S = bZ
	goto e
a1:
	aY = aX + 16
	aZ = b0 + -1
ba:
	b1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	b2 = base.B2i32(b1 == f)
	if b1 == f {
		S = b2
		goto e
	}
	if aZ != 0 {
		aY = aY + 4
		aZ = aZ + -1
		goto ba
	}
	S = b2
	goto e
a9:
	eU = m.G23
	S = base.B2i32(f == eU)
	goto e
a7:
	a2 = f + 16
	b5 = a1
bb:
	eV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if e == eV {
		goto bc
	}
	b6 = b5 + -1
	if b6 != 0 {
		a2 = a2 + 4
		b5 = b6
		goto bb
	}
	a3 = 0
bd:
	L = *(*int32)(unsafe.Add(a, uint32(f+16+a3<<2)))
	eW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+84))
	if -1 < eX {
		goto f
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if eY&64 == 0 {
		goto f
	}
	ag = 1
	if e == L {
		T = ag
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a4 == 0 {
		goto be
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if b7 < 1 {
		goto f
	}
	a5 = a4 + 16
	b8 = b7
bf:
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if eZ == L {
		T = ag
		goto g
	}
	b9 = b8 + -1
	if b9 == 0 {
		goto f
	}
	a5 = a5 + 4
	b8 = b9
	goto bf
bc:
	a7 = 1
	goto am
g:
	a7 = T
	goto am
bg:
	T = 0
	goto g
f:
	cb = a3 + 1
	if cb != a1 {
		a3 = cb
		goto bd
	}
	goto bg
be:
	a6 = e
bh:
	if a6 == 0 {
		goto bi
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if ca != L {
		a6 = ca
		goto bh
	}
	T = ag
	goto g
bi:
	e0 = m.G23
	if L == e0 {
		T = ag
		goto g
	}
	goto f
a3:
	ck = m.G1
	Fn11799(m, ck+58326, 506, ck+1278)
	a = m.M
	Fn11998(m, r, b+116, b+120, b+124)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, e5, b+88, int32(-2147483646), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto an
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if aj == 0 {
		Q = 508
		goto C
	}
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < co {
		goto ao
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cp
	if cp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak == 0 {
		goto L
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == cs {
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cv
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if am == cv {
		goto N
	}
	cw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cw {
		goto N
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cx
	if cx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	cy = *(*int32)(unsafe.Add(a, uint32(r)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = x
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cz
	if an == cz {
		goto O
	}
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cA {
		goto O
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cB
	if cB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	if g == 0 {
		goto P
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto P
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	if l == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		goto b
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	if cF != 0 {
		goto b
	}
	goto ae
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cH {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cH + 1
bk:
	bb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cI {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cI + 1
bl:
	e8 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	ao = y
	h = bb
	i = e8
	goto aL
m:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	V = *(*int32)(unsafe.Add(a, uint32(t)+88))
	fe = m.G34
	if V == bd {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(V)+4))
	u = *(*int32)(unsafe.Add(a, uint32(fe)))
	if z != u {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = 0
	ar = V
bn:
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c2 {
		goto Q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c3
	if c3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Q:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	as = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ao
	if as == 0 {
		goto R
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		goto R
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
R:
	if h == 0 {
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c7 {
		goto S
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c8
	if c8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if i == 0 {
		goto T
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c9 {
		goto T
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = da
	if da != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	if d != 0 {
		goto bo
	}
	db = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = db + 9434
	fp = m.G43
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, db+10539, b)
	a = m.M
	d1 = 0
bp:
	j = d1
	k = 519
	goto a
aN:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT + 9434
	fb = m.G43
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, cT+10539, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto m
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto m
bo:
	fs = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[152])))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if dk == 0 {
		goto bq
	}
	fu = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	A = fu
br:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	if A != 0 {
		goto bs
	}
	Z = d
	aa = 519
	goto d
o:
	dc = *(*int32)(unsafe.Add(a, uint32(t)+92))
	at = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ao
	if at == 0 {
		goto U
	}
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = de
	if de != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	if h == 0 {
		goto V
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto V
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	au = 514
	if i == 0 {
		j = d
		k = au
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dh {
		j = d
		k = au
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		j = d
		k = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = d
	k = au
	goto a
bm:
	ff = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ff)+84))
	if cW&67108864 == 0 {
		goto bt
	}
	fg = Fn11997(m, z, u)
	a = m.M
	bh = fg
ap:
	if bh == 0 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(t)+88))
	aq = fo
aq:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = c1
	if aq == c1 {
		goto Q
	}
	ar = aq
	goto bn
bt:
	fh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+84))
	if -1 < fi {
		goto p
	}
	if -1 < cW {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if fj&1073741824 == 0 {
		goto p
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if fk&64 == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if be == 0 {
		goto bu
	}
	cX = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if cX < 1 {
		goto o
	}
	bf = be + 16
	cY = cX
bv:
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fl == u {
		aq = V
		goto aq
	}
	cZ = cY + -1
	if cZ == 0 {
		goto o
	}
	bf = bf + 4
	cY = cZ
	goto bv
p:
	fn = m.Env.PyErr_GivenExceptionMatches(m, z, u)
	a = m.M
	bh = fn
	goto ap
bu:
	bg = z
bw:
	if bg == 0 {
		goto bx
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if c0 != u {
		bg = c0
		goto bw
	}
	aq = V
	goto aq
bx:
	fm = m.G23
	bh = base.B2i32(u == fm)
	goto ap
bq:
	fv = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	A = fv
	goto br
bs:
	W = Fn12073(m, d, A, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	if W == 0 {
		d1 = d
		goto bp
	}
	dl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dl {
		goto ar
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dm
	if dm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto as
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bi = fw
by:
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	if B == 0 {
		goto bz
	}
	fx = m.G5
	if B != fx {
		goto bA
	}
bz:
	dp = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if dp != 0 {
		bi = dp
		goto by
	}
	bj = 0
	av = bj
	n = bj
	o = bj
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ds + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	O = m.Env.PyObject_VectorcallMethod(m, fA, b+88, int32(-2147483646), int32(0))
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto at
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	if du != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dv
	if O == dv {
		goto bD
	}
	dw = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = av
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	if aw == dx {
		goto W
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
W:
	if o == 0 {
		goto X
	}
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dA {
		goto X
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dB
	if dB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	if n == 0 {
		P = O
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dC {
		P = O
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dD
	if dD != 0 {
		P = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	P = O
h:
	bq = W
	br = P
	goto ah
bA:
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dq + 1
bE:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dr {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dr + 1
bF:
	fy = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	av = B
	n = fy
	o = bk
	goto bB
bD:
	dE = 521
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	dF = *(*int32)(unsafe.Add(a, uint32(N)+88))
	fB = m.G34
	if dF == ax {
		X = dE
		goto q
	}
	if O != 0 {
		goto bG
	}
	ay = 521
bH:
	C = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	v = *(*int32)(unsafe.Add(a, uint32(fB)))
	if C == v {
		goto r
	}
	fC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(fC)+84))
	if dG&67108864 == 0 {
		goto bI
	}
	fD = Fn11997(m, C, v)
	a = m.M
	bo = fD
au:
	if bo != 0 {
		goto r
	}
	X = ay
q:
	dP = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = av
	if aA == 0 {
		goto Y
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto Y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Y:
	if o == 0 {
		goto Z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dS {
		goto Z
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dT
	if dT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if n == 0 {
		goto aa
	}
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		goto aa
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dV
	if dV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	j = W
	k = X
	goto a
bJ:
	dW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
av:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11758(m, fN)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	fO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11758(m, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	fP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11758(m, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	Fn11993(m, N, o, av, n)
	a = m.M
	dY = m.G5
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < dZ {
		P = dY
		goto h
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = dZ + 1
	P = d0
	goto h
bG:
	ay = 514
	goto bH
r:
	dL = m.G1
	Fn11799(m, dL+58326, ay, dL+1278)
	a = m.M
	Fn11998(m, N, b+120, b+124, b+116)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dM + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	az = m.Env.PyObject_VectorcallMethod(m, fM, b+88, int32(-2147483646), int32(0))
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto aw
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if az != 0 {
		goto bJ
	}
	X = 523
	goto q
bI:
	fE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+84))
	if -1 < fF {
		goto s
	}
	if -1 < dG {
		goto s
	}
	fG = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if fG&1073741824 == 0 {
		goto s
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if fH&64 == 0 {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if bl == 0 {
		goto bL
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if dH < 1 {
		X = dE
		goto q
	}
	dI = dH
	bm = bl + 16
bM:
	fI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fI == v {
		goto r
	}
	dJ = dI + -1
	if dJ != 0 {
		dI = dJ
		bm = bm + 4
		goto bM
	}
	X = ay
	goto q
s:
	fK = m.Env.PyErr_GivenExceptionMatches(m, C, v)
	a = m.M
	bo = fK
	goto au
bL:
	bn = C
bN:
	if bn == 0 {
		goto bO
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if dK != v {
		bn = dK
		goto bN
	}
	goto r
bO:
	fJ = m.G23
	bo = base.B2i32(v == fJ)
	goto au
}
func Fn12159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dG, b, a0, dH, aa, a1, ax, a2, ay, a3, dI, dJ, az, a4, aA, a5 int32
	var ab, dK, dL, dM, dN, dO, a6, aB, aC, a7, dP, a8, a9, aD, C, D int32
	var dQ, dR, dS, dT, ba, e, c, aE, dU, bb, dV, bc, dW, dX, y, bd int32
	var be, bf, bg, bh, aF, dY, dZ, bi, bj, d0, d1, bk, d2, bl, d3, bm int32
	var d4, d5, q, bn, bo, bp, bq, br, d6, d7, bs, K, bt, bu, bv, bw int32
	var r, d8, aG, z, d9, bx, aH, by, aI, bz, ea, h, A, i, bA, eb int32
	var ec, L, bB, bC, bD, bE, bF, bG, bH, bI, bJ, s, aJ, bK, E, bL int32
	var F, bM, p, f, bN, ed, aK, ee, N, bO, bP, ef, eg, eh, bQ, g int32
	var ei, ej, ek, el, bR, em, bS, aL, bT, aM, aN, bU, bV, aO, bW, en int32
	var O, bX, aP, aQ, bY, eo, bZ, aR, G, ep, eq, er, ac, aS, b0, aT int32
	var b1, es, b2, aU, b3, et, b4, P, aV, eu, ad, b5, b6, ev, ew, ae int32
	var b7, b8, b9, ca, cb, cc, aW, cd, ce, ex, ey, Q, cf, cg, af, ch int32
	var ci, cj, ag, ck, cl, cm, ah, cn, co, cp, ai, cq, cr, cs, ct, cu int32
	var cv, cw, cx, d, cy, cz, ez, aX, eA, R, cA, cB, eB, eC, eD, cC int32
	var aY, cD, t, cE, eE, eF, cF, S, cG, cH, cI, eG, eH, aj, ak, cJ int32
	var cK, cL, cM, T, cN, H, cO, j, cP, cQ, cR, cS, cT, cU, u, cV int32
	var cW, eI, cX, eJ, cY, eK, eL, B, cZ, eM, c0, c1, c2, c3, I, J int32
	var eN, c4, eO, c5, eP, eQ, o, c6, c7, c8, c9, eR, eS, eT, eU, U int32
	var da, db, dc, aZ, dd, al, de, df, dg, dh, di, dj, dk, k, l, n int32
	var dl, am, an, ao, ap, dm, dn, v, w, x, aq, do, dp, ar, dq, dr int32
	var ds, V, W, X, dt, du, dv, dw, as, dx, dy, at, dz, dA, Y, au int32
	var eV, eW, eX, av, dB, dC, aw, dD, dE, dF, Z int32
	var eY int64
	_, _, _ = dM, ew, eX
	dG = m.G0
	b = dG - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	a0 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dH
	eY = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eY
	if l3 == 0 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
		goto K
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto L
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 54897
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 29060
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, ab+106516, b)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	dF = m.G1
	Fn11799(m, dF+54879, 1153, dF+1278)
	a = m.M
	Z = 0
j:
	m.G0 = b + 96
	return Z
h:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto i
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto i
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 54897
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 29060
	eV = m.G16
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, au+106516, b+32)
	a = m.M
	goto h
am:
	Y = C + 2
	goto d
an:
	Y = C + 3
	goto d
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	dU = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[155])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bc == aE {
		goto ao
	}
	dW = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	y = dW
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if y != 0 {
		goto aq
	}
	bd = 0
	v = bd
	w = bd
	x = 1162
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < do {
		goto n
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dp
	if dp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	ds = m.G1
	Fn11799(m, ds+54879, x, ds+1278)
	a = m.M
	V = 0
	W = v
	X = w
ar:
	if X == 0 {
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dt {
		goto p
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = du
	if du != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dv {
		goto q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dw
	if dw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		goto r
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dy
	if dy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		Z = V
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dz {
		Z = V
		goto j
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dA
	if dA != 0 {
		Z = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Z = V
	goto j
M:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aD = l2
		goto as
	}
	aB = l2
	aC = b + 72 + l2<<2
	a7 = a6
at:
	dP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dP == 0 {
		Y = aB
		goto d
	}
	a8 = aB + 1
	a9 = a7 + -1
	if a9 != 0 {
		aB = a8
		aC = aC + 4
		a7 = a9
		goto at
	}
	aD = a8
as:
	if uint32(l2+1) < 3 {
		goto k
	}
	C = aD
	D = b + 72 + aD<<2
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if dQ == 0 {
		Y = C
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dR != 0 {
		goto av
	}
	Y = C + 1
	goto d
aj:
	dN = m.G1
	dO = Fn11985(m, l3, a1, b+56, b+72, l2, aa, dN+54897)
	a = m.M
	if dO < 0 {
		goto h
	}
	goto M
K:
	if l2 != 2 {
		goto al
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a4 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a4 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a5 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a5 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	goto k
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	dI = m.G1
	dJ = Fn11985(m, l3, a1, b+56, b+72, l2, aa, dI+54897)
	a = m.M
	if dJ < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto M
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto L
av:
	dS = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dS == 0 {
		goto am
	}
	dT = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dT == 0 {
		goto an
	}
	ba = C + 4
	if ba != 2 {
		C = ba
		D = D + 16
		goto au
	}
	goto k
ao:
	dX = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	y = dX
	goto ap
aq:
	be = 0
	bf = m.Env.PySequence_Contains(m, y, e)
	a = m.M
	if be <= bf {
		goto aA
	}
	k = be
	l = 0
	n = 1162
a:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dl == 0 {
		v = k
		w = l
		x = n
		goto c
	}
	am = dl
	an = k
	ao = l
	ap = n
aB:
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		v = an
		w = ao
		x = ap
		goto c
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	if dn != 0 {
		v = an
		w = ao
		x = ap
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	v = an
	w = ao
	x = ap
	goto c
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto N
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	if bf != 0 {
		I = aF
		J = aF
		goto l
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+87)))
	if dZ&1 == 0 {
		goto aC
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bi + 1
aD:
	bj = 0
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[156])))
	bk = Fn12078(m, d1, e)
	a = m.M
	if bj <= bk {
		goto aE
	}
	k = bj
	l = e
	n = 1165
	goto a
s:
	dd = *(*int32)(unsafe.Add(a, uint32(r)+92))
	al = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = A
	if al == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto u
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	di = 0
	if i == di {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto v
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	k = di
	l = 0
	n = aZ
	goto a
l:
	eN = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[155])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if c5 == 0 {
		goto aF
	}
	eP = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, c, c4)
	a = m.M
	o = eP
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if o != 0 {
		goto aH
	}
	v = I
	w = J
	x = 1177
	goto c
b:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[149])))
	aX = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[157])))
	eA = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aX, eA)
	a = m.M
	if R == cy {
		goto aI
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cA + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	t = R
aK:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	cF = 0
	S = m.Env.PyObject_VectorcallMethod(m, eF, b+56, int32(-2147483646), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto O
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cI = 1175
	if S == 0 {
		k = cF
		l = d
		n = cI
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eH = m.G32
	if eG == eH {
		goto aM
	}
	T = t
	cN = b + 60
	H = 0
	cO = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	j = Fn11792(m, T, cN, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if H == 0 {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if j != 0 {
		goto aO
	}
	k = 0
	l = d
	n = cI
	goto a
aC:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aG = d8
aP:
	z = *(*int32)(unsafe.Add(a, uint32(aG)))
	if z == 0 {
		goto aQ
	}
	d9 = m.G5
	if z != d9 {
		goto aR
	}
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bx != 0 {
		aG = bx
		goto aP
	}
	aH = 0
	h = aH
	A = aH
	i = aH
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ec, b+56, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto R
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if L == 0 {
		goto aU
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	if h == bD {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if A == 0 {
		goto y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if i == 0 {
		d = L
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		d = L
		goto b
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ == 0 {
		cx = L
		goto S
	}
	d = L
	goto b
aE:
	if bk == 0 {
		goto T
	}
	d2 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[160])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bm == 0 {
		goto aV
	}
	d4 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	q = d4
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if q != 0 {
		goto aX
	}
	v = 0
	w = e
	x = 1165
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bs = 0
	K = m.Env.PyObject_VectorcallMethod(m, d7, b+56, int32(-2147483646), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if K != 0 {
		goto aZ
	}
	k = bs
	l = e
	n = 1166
	goto a
aV:
	d5 = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	q = d5
	goto aW
aX:
	bn = 0
	bo = Fn12031(m, e, q)
	a = m.M
	if !(bn <= bo) {
		am = q
		an = bn
		ao = e
		ap = 1165
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto V
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if bo != 0 {
		d = e
		goto b
	}
	goto T
aZ:
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto W
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	if bw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d = e
	goto b
aR:
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = by + 1
a0:
	aI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bz + 1
a1:
	ea = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	h = aI
	A = z
	i = ea
	goto aS
S:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = cx
	goto b
aU:
	s = *(*int32)(unsafe.Add(a, uint32(r)+88))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	if s != 0 {
		goto a2
	}
	bK = 0
	p = bK
	f = bK
z:
	bN = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[149])))
	aK = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[161])))
	ee = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aK, ee)
	a = m.M
	if N == 0 {
		goto a3
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		g = N
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bO + 1
	g = N
X:
	if f == g {
		ad = 1
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+84))
	if -1 < ej {
		goto B
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ek&64 == 0 {
		goto B
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if -1 < bR {
		goto Y
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if em&64 == 0 {
		goto Y
	}
	bS = 1
	if f == g {
		O = bS
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aL == 0 {
		goto a4
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if 1 <= bT {
		goto a5
	}
	bX = 0
a6:
	ad = bX
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto Z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	if s == 0 {
		goto aa
	}
	ev = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ev == p {
		goto aa
	}
	ew = m.Env.PyException_SetTraceback(m, s, p)
	a = m.M
aa:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = s
	if ae == 0 {
		goto C
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto D
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto E
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	if ad != 0 {
		goto a7
	}
	aZ = 1170
	goto s
a2:
	E = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
a8:
	F = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	if F == 0 {
		p = 0
		f = E
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bM {
		p = F
		f = E
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bM + 1
	p = F
	f = E
	goto z
a3:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto a9
	}
	ef = m.G20
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, bP, eg)
	a = m.M
	if eh == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	bQ = Fn11806(m, aK)
	a = m.M
	if bQ != 0 {
		g = bQ
		goto X
	}
ba:
	aZ = 1171
	goto s
B:
	eu = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	ad = eu
	goto A
Y:
	if bR&67108864 == 0 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= aP {
		goto bb
	}
	aV = 0
ab:
	ad = aV
	goto A
e:
	bX = O
	goto a6
a4:
	aO = f
bc:
	if aO == 0 {
		goto bd
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if bW != g {
		aO = bW
		goto bc
	}
	O = bS
	goto e
a5:
	aM = aL + 16
	aN = bT + -1
be:
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	bV = base.B2i32(bU == g)
	if bU == g {
		O = bV
		goto e
	}
	if aN != 0 {
		aM = aM + 4
		aN = aN + -1
		goto be
	}
	O = bV
	goto e
bd:
	en = m.G23
	O = base.B2i32(g == en)
	goto e
bb:
	aQ = g + 16
	bY = aP
bf:
	eo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if f == eo {
		goto bg
	}
	bZ = bY + -1
	if bZ != 0 {
		aQ = aQ + 4
		bY = bZ
		goto bf
	}
	aR = 0
bh:
	G = *(*int32)(unsafe.Add(a, uint32(g+16+aR<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+84))
	if -1 < eq {
		goto f
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if er&64 == 0 {
		goto f
	}
	ac = 1
	if f == G {
		P = ac
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aS == 0 {
		goto bi
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if b0 < 1 {
		goto f
	}
	aT = aS + 16
	b1 = b0
bj:
	es = *(*int32)(unsafe.Add(a, uint32(aT)))
	if es == G {
		P = ac
		goto g
	}
	b2 = b1 + -1
	if b2 == 0 {
		goto f
	}
	aT = aT + 4
	b1 = b2
	goto bj
bg:
	aV = 1
	goto ab
g:
	aV = P
	goto ab
bk:
	P = 0
	goto g
f:
	b4 = aR + 1
	if b4 != aP {
		aR = b4
		goto bh
	}
	goto bk
bi:
	aU = f
bl:
	if aU == 0 {
		goto bm
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if b3 != G {
		aU = b3
		goto bl
	}
	P = ac
	goto g
bm:
	et = m.G23
	if G == et {
		P = ac
		goto g
	}
	goto f
a7:
	cd = m.G1
	Fn11799(m, cd+54879, 1170, cd+1278)
	a = m.M
	Fn11998(m, r, b+84, b+88, b+92)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, ey, b+56, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto ac
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	if Q == 0 {
		aZ = 1174
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == cj {
		goto G
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ck {
		goto G
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cl
	if cl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == cm {
		goto H
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cn {
		goto H
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	if co != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	cp = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = A
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cq
	if ai == cq {
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cr {
		goto I
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs
	if cs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		goto J
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if i == 0 {
		d = Q
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		d = Q
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		d = Q
		goto b
	}
	cx = Q
	goto S
aI:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto ad
	}
	eB = m.G20
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, cB, eC)
	a = m.M
	if eD != 0 {
		goto bo
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cC
	cD = cC
bp:
	k = cD
	l = d
	n = 1175
	goto a
ad:
	aY = Fn11806(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	if aY != 0 {
		t = aY
		goto aK
	}
	cD = 0
	goto bp
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aM:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cK {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cK + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		goto ae
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	T = ak
	cN = b + 56
	H = aj
	cO = 2
	goto aN
aO:
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	if u == 0 {
		v = j
		w = d
		x = 1176
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cV + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cW + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d
	eI = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[155])))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if cY == 0 {
		goto bu
	}
	eK = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	B = eK
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	cZ = 1176
	if B == 0 {
		k = j
		l = d
		n = cZ
		goto a
	}
	eM = m.Env.PyObject_SetItem(m, B, e, u)
	a = m.M
	if eM < 0 {
		k = j
		l = d
		n = cZ
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c2 {
		I = j
		J = d
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c3
	if c3 != 0 {
		I = j
		J = d
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	I = j
	J = d
	goto l
bu:
	eL = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	B = eL
	goto bv
aF:
	eQ = m.Env.PyObject_GetAttr(m, c, c4)
	a = m.M
	o = eQ
	goto aG
aH:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+52))
	c8 = *(*int32)(unsafe.Add(a, uint32(c6)+56))
	if c8 == 0 {
		goto ag
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if c9 == 0 {
		goto ag
	}
	eR = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, o, e)
	a = m.M
	U = eR
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	if U != 0 {
		goto bw
	}
	k = I
	l = J
	n = 1177
	goto a
ag:
	if c7 == 0 {
		goto bx
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	if eS != 0 {
		eT = Fn12160(m, o, e)
		a = m.M
		U = eT
		goto ah
	}
bx:
	eU = Fn12161(m, o, e)
	a = m.M
	U = eU
	goto ah
bw:
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto ai
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dc
	V = U
	W = I
	X = J
	goto ar
}
func Fn12424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ec = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ec
	d7 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[165])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 29060
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, at+106516, b+32)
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
	Fn12347(m, d4+84066, 31, d4+2383)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ + 29060
	gz = m.G16
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aQ+106516, b+64)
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
	ep = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[168])))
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
	Fn12347(m, bG+84066, 32, bG+2383)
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
	ej = Fn12425(m, l3, bn, b+128, b+96, l2, as, ei+86993)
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
	ee = Fn12425(m, l3, bn, b+128, b+96, l2, as, ed+86993)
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
	U = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[169])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[170])))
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
	Fn12347(m, dH+84066, am, dH+2383)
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
	Fn12347(m, dF+84066, B, dF+2383)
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
	dh = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[171])))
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[172])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[176])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(ai+700352+be<<2)))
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
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[177])))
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
	cF = Fn12427(m, az)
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
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[172])))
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
	cy = Fn12427(m, ay)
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
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[178])))
	ft = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fu = m.G33
	if ft == fu {
		g = aw
		goto bd
	}
	cj = Fn12426(m, aw, fs)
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[172])))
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
	e1 = m.Env.PyErr_Format(m, e0, eY+106916, b)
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
	fp = m.Env.PyErr_Format(m, fo, fm+106916, b+16)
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
	co = Fn12427(m, ax)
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
	m.Env.PyErr_SetString(m, fB, fz+77377)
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
	m.Env.PyErr_SetString(m, fK, fI+77377)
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
	m.Env.PyErr_SetString(m, fT, fR+77377)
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
	m.Env.PyErr_SetString(m, gd, gb+58795)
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
	dk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[179])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[180])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[181])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[182])))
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
