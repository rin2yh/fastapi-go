//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p44"
	"unsafe"
)

func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fm, n, bn, fn, aW, aX, bo, aY, bp, aZ, fo, fp, bq, fq, br, fr int32
	var bs, a0, fs, aI, ft, fu, fv, aJ, bt, bu, aK, bv, a1, a2, bw, fw int32
	var bx, fx, by, f, an, bz, bA, fy, a3, fz, ao, bB, Y, fA, bC, bD int32
	var bE, fB, fC, fD, aL, bF, bG, bH, bI, fE, fF, fG, bJ, y, fH, bK int32
	var fI, bL, fJ, fK, A, aM, bM, fL, fM, a4, a5, bN, bO, bP, bQ, bR int32
	var Z, ap, bS, d, bT, bU, bV, bW, a6, fN, fO, fP, fQ, a7, aq, bX int32
	var fR, fS, ar, bY, bZ, fT, a8, b0, fU, b1, b2, S, b3, b4, b5, fV int32
	var fW, b, b6, b7, b8, fX, fY, b9, fZ, f0, f1, e, ca, cb, f2, f3 int32
	var cc, f4, f5, f6, c, cd, f7, f8, ce, f9, ga, gb, aa, cf, cg, gc int32
	var gd, ge, F, ch, gf, gg, gh, ci, cj, ck, gi, gj, cl, gk, gl, gm int32
	var v, gn, gp, gq, gr, cm, cn, co, B, cp, cq, cr, cs, gs, gt, gu int32
	var as, gv, gw, at, ct, cu, cv, cw, cx, cy, cz, gx, gy, gz, gA, au int32
	var gB, gC, av, cA, cB, gD, cC, cD, cE, gE, cF, cG, cH, cI, a9, gF int32
	var gG, cJ, aw, cK, gH, ba, cL, gI, gJ, C, gK, gL, gM, cM, cN, cO int32
	var gN, gO, gP, gQ, cP, cQ, cR, gR, bb, cS, gS, gT, D, gU, gV, gW int32
	var cT, cU, cV, cW, gX, gY, cX, gZ, g0, g1, ab, cY, cZ, g2, c0, g3 int32
	var g4, g5, c1, g6, g7, c2, g8, g9, ha, q, hb, hc, hd, he, c3, c4 int32
	var T, c5, hf, bc, c6, hg, hh, r, hi, hj, c7, c8, c9, hk, bd, aN int32
	var da, G, hl, hm, hn, db, dc, dd, ho, hp, de, hq, hr, hs, ac, df int32
	var dg, ht, dh, hu, hv, di, hw, hx, hy, w, hz, hA, dj, dk, dl, hB int32
	var be, aO, dm, H, hC, hD, hE, dn, do, dp, hF, hG, dq, hH, hI, hJ int32
	var x, hK, dr, ds, hL, hM, hN, hO, dt, aP, du, dv, dw, hP, hQ, dx int32
	var hR, hS, hT, ad, dy, dz, dA, hU, dB, hV, hW, dC, hX, hY, hZ, I int32
	var h0, dD, dE, dF, dG, dH, dI, h1, h2, h3, dJ, h4, h5, dK, h6, h7 int32
	var h8, p, h9, dL, bf, ia, ib, ic, id, ax, bg, dM, dN, ie, dO, ig int32
	var ih, ii, ij, ik, dP, il, dQ, im, ay, in, dR, dS, az, dT, dU, dV int32
	var io, ip, iq, ir, dW, is, bh, it, aA, dX, dY, iu, iv, iw, ix, iy int32
	var dZ, d0, iz, iA, d1, iB, iC, iD, ae, d2, d3, iE, d4, iF, iG, iH int32
	var J, iI, bi, d5, iJ, iK, d6, d7, iL, bj, d8, iM, iN, iO, d9, ea int32
	var iP, iQ, iR, eb, ec, ed, iS, iT, iU, z, iV, ee, iW, ef, iX, iY int32
	var E, aQ, eg, iZ, i0, bk, bl, eh, ei, ej, ek, af, aB, el, em, en int32
	var eo, ep, eq, er, es, i1, i2, et, i3, eu, i4, o, ev, i5, i6, ew int32
	var i7, i8, i9, ag, ex, ey, ja, jb, jc, aC, jd, je, aD, ez, eA, eB int32
	var eC, eD, eE, eF, eG, jf, jg, eH, jh, ji, jj, U, jk, jl, jm, eI int32
	var eJ, eK, jn, jo, eL, jp, jq, jr, V, js, jt, ju, eM, eN, eO, jv int32
	var jw, eP, jx, jy, jz, W, jA, jB, jC, eQ, eR, X, eS, jD, jE, eT int32
	var jF, jG, jH, ah, eU, eV, jI, eW, jJ, jK, jL, eX, s, t, u, eY int32
	var eZ, jM, e0, e1, e2, aE, aF, e3, e4, K, L, N, O, P, Q, R int32
	var aR, aS, aT, e5, e6, bm, g, h, i, j, k, l, e7, ai, aj, ak int32
	var aG, al, am, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aU, fi, fj int32
	var aV, fk, fl, aH int32
	var jN int64
	var jO float64
	_, _, _ = fv, fA, fD
	fm = m.G0
	n = fm - 80
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = 0
	bn = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = fn
	jN = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = jN
	if l3 == 0 {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto n
	}
	if aW == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 40617
	fA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aD
	}
	bC = Y + 6360
aE:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bC
	if l2 < 1 {
		goto aF
	}
	bD = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bD
	if l2 < 1 {
		goto aH
	}
	bE = Y + 30796
aI:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bE
	fB = m.G10
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, Y+124823, n)
	a = m.M
g:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if aL == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	bH = m.G1
	Fn389(m, bH+40606, 6261, bH+2451)
	a = m.M
	aH = 0
h:
	m.G0 = n + 80
	return aH
p:
	if ai == 0 {
		goto q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fa {
		goto r
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fb
	if fb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if am == 0 {
		goto s
	}
	fc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fc {
		goto s
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fd
	if fd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	if al == 0 {
		goto t
	}
	fe = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fe {
		goto t
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ff
	if ff != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	fg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fg {
		goto K
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fh
	if fh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if aU == 0 {
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fi {
		goto u
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fj
	if fj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
u:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if aV == 0 {
		aH = aj
		goto h
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fk {
		aH = aj
		goto h
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fl
	if fl != 0 {
		aH = aj
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	aH = aj
	goto h
a:
	e7 = m.G1
	Fn389(m, e7+40606, l, e7+2451)
	a = m.M
	ai = g
	aj = 0
	ak = h
	aG = i
	al = j
	am = k
	goto p
L:
	bm = 0
	g = bm
	h = bm
	i = f
	j = e6
	k = bm
	l = 6280
	goto a
v:
	e6 = 0
	goto L
w:
	fH = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[4])))
	fI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if bL == 0 {
		goto aJ
	}
	fJ = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, y, bK)
	a = m.M
	A = fJ
aK:
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if A == 0 {
		goto aL
	}
	if 1073741823 < aM {
		goto M
	}
	bM = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	fL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fM = m.G43
	if fL == fM {
		goto aM
	}
	bR = n + 60
	Z = 0
	ap = A
	bS = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = Z
	d = Fn400(m, ap, bR, bS)
	a = m.M
	if Z == 0 {
		goto x
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bT {
		goto x
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bU
	if bU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	bV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	a6 = 0
	if d == a6 {
		e6 = a6
		goto L
	}
	fN = m.G5
	if d != fN {
		goto aO
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[5])))
	fQ = m.G5
	a7 = 6282
	aq = m.Env.PyNumber_Add(m, fP, an)
	a = m.M
	if aq == 0 {
		aR = fQ
		aS = a6
		aT = a7
		goto i
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = bX
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = aq
	fR = m.G25
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	ar = Fn400(m, fS, n+60, -2147483647)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	fT = m.G5
	if ar == 0 {
		aR = fT
		aS = bX
		aT = a7
		goto i
	}
	a8 = 0
	Fn402(m, ar, a8, a8)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	fU = m.G5
	if 1073741823 < b0 {
		aR = fU
		aS = a8
		aT = a7
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b1
	b2 = m.G5
	S = 0
	b3 = 6282
	if b1 == S {
		K = b2
		L = ar
		N = S
		O = f
		P = S
		Q = S
		R = b3
		goto c
	}
	g = b2
	h = S
	i = f
	j = S
	k = S
	l = b3
	goto a
aP:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aQ
	}
	fE = m.G11
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, bI, fF)
	a = m.M
	if fG == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bJ = Fn411(m, a3)
	a = m.M
	if bJ == 0 {
		goto v
	}
	y = bJ
	goto w
j:
	an = *(*int32)(unsafe.Add(a, uint32(n)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bz + 1
aR:
	bA = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[2])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[3])))
	fz = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fy, a3, fz)
	a = m.M
	if ao == 0 {
		goto aP
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		y = ao
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
	y = ao
	goto w
H:
	switch l2 + -1 {
	case 0:
		a1 = 0
		goto P
	case 1:
		goto aS
	default:
		goto aC
	}
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if aJ == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto g
I:
	aZ = 0
	fo = m.G1
	fp = Fn526(m, l3, l1+l2<<2, n+56, aZ, n+72, l2, aW, fo+40617, aZ)
	a = m.M
	if fp < aZ {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if bq != 0 {
		a0 = bq
		goto aT
	}
	fq = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < br {
		goto aU
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = br + 1
aU:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = bs
	a0 = bs
aT:
	if l2 != 0 {
		f = a0
		goto j
	}
	fs = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if fs != 0 {
		f = a0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aI + 40617
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = aI + 7330
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = aI + 125401
	ft = m.G10
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, aI+124823, n+32)
	a = m.M
	goto n
J:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bp {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bp + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = aY
	goto I
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bo {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bo + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = aX
	goto J
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bw + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = a2
	if a1 != 0 {
		f = a1
		goto j
	}
	fw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < bx {
		goto aY
	}
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(fx))) = bx + 1
aY:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = by
	f = by
	goto j
aS:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bv {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bv + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = aK
	a1 = aK
	goto P
aD:
	bC = Y + 7330
	goto aE
aF:
	bD = 1
	goto aG
aH:
	bE = Y + 125401
	goto aI
aJ:
	fK = m.Env.PyObject_GetAttr(m, y, bK)
	a = m.M
	A = fK
	goto aK
i:
	e5 = 0
	g = aR
	h = e5
	i = f
	j = aS
	k = e5
	l = aT
	goto a
c:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	g = K
	h = N
	i = O
	j = P
	k = Q
	l = R
	goto a
y:
	e3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e3 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = aF
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e4
	if e4 != 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = aF
		goto a
	}
	K = d
	L = aE
	N = b
	O = f
	P = c
	Q = e
	R = aF
	goto c
a0:
	jM = m.G5
	if aQ <= 1073741823 {
		goto a1
	}
	g = d
	h = b
	i = jM
	j = c
	k = e
	l = 6326
	goto a
b:
	eY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eY {
		g = d
		h = b
		i = t
		j = c
		k = e
		l = u
		goto a
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eZ
	if eZ == 0 {
		K = d
		L = s
		N = b
		O = t
		P = c
		Q = e
		R = u
		goto c
	}
	g = d
	h = b
	i = t
	j = c
	k = e
	l = u
	goto a
Q:
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto R
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if cq == 0 {
		goto a2
	}
	gs = m.G5
	if e == gs {
		goto a3
	}
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[6])))
	as = m.Env.PyNumber_Add(m, gu, an)
	a = m.M
	if as != 0 {
		goto a4
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6295
	goto a
aL:
	if 1073741823 < aM {
		goto v
	}
	co = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	B = 0
	cp = 6280
	if co == B {
		K = B
		L = y
		N = B
		O = f
		P = B
		Q = B
		R = cp
		goto c
	}
	g = B
	h = B
	i = f
	j = B
	k = B
	l = cp
	goto a
aM:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bN {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bN + 1
a5:
	bO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bO {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO + 1
a6:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto S
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	bR = n + 56
	Z = a5
	ap = a4
	bS = 2
	goto aN
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
a7:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = b5
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = d
	b = m.Env.PyObject_VectorcallMethod(m, fW, n+56, int32(-2147483647), b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto T
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	if b == 0 {
		aR = d
		aS = 0
		aT = 6285
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fX = m.G9
	fY = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[8])))
	if b8 == fX {
		goto a8
	}
	fZ = m.G28
	if b8 != fZ {
		goto a9
	}
a8:
	f0 = Fn784(m, b, b9)
	a = m.M
	e = f0
ba:
	if e != 0 {
		goto bb
	}
	ca = 0
	g = d
	h = b
	i = f
	j = ca
	k = ca
	l = 6289
	goto a
a9:
	f1 = m.Env.PyObject_GetItem(m, b, b9)
	a = m.M
	e = f1
	goto ba
bb:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f2 = m.G9
	f3 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[9])))
	if cb == f2 {
		goto bc
	}
	f4 = m.G28
	if cb != f4 {
		goto bd
	}
bc:
	f5 = Fn784(m, b, cc)
	a = m.M
	c = f5
be:
	if c != 0 {
		goto bf
	}
	g = d
	h = b
	i = f
	j = 0
	k = e
	l = 6290
	goto a
bd:
	f6 = m.Env.PyObject_GetItem(m, b, cc)
	a = m.M
	c = f6
	goto be
bf:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f7 = m.G9
	f8 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[10])))
	if cd == f7 {
		goto bg
	}
	f9 = m.G28
	if cd != f9 {
		goto bh
	}
bg:
	ga = Fn784(m, b, ce)
	a = m.M
	aa = ga
bi:
	if aa != 0 {
		goto bj
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6291
	goto a
bh:
	gb = m.Env.PyObject_GetItem(m, b, ce)
	a = m.M
	aa = gb
	goto bi
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	gc = m.G5
	gd = m.G31
	ge = m.G30
	if aa == gc {
		goto bk
	}
	F = gd
bl:
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ch + 1
bm:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[10])))
	gh = m.Env.PyObject_SetItem(m, b, gg, F)
	a = m.M
	if 0 <= gh {
		goto bn
	}
	s = F
	t = f
	u = 6291
	goto b
bk:
	F = ge
	goto bl
bn:
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gi = m.G9
	gj = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[10])))
	if ck == gi {
		goto bo
	}
	gk = m.G28
	if ck != gk {
		goto bp
	}
bo:
	gl = Fn784(m, b, cl)
	a = m.M
	v = gl
bq:
	if v != 0 {
		goto br
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6292
	goto a
bp:
	gm = m.Env.PyObject_GetItem(m, b, cl)
	a = m.M
	v = gm
	goto bq
br:
	gn = m.G31
	if v == gn {
		goto W
	}
	gp = m.G30
	if v == gp {
		goto W
	}
	gq = m.G5
	if v != gq {
		goto bs
	}
W:
	gr = m.G31
	cq = base.B2i32(v == gr)
	goto Q
bs:
	cm = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= cm {
		cq = cm
		goto Q
	}
	cn = 6292
	if v != 0 {
		s = v
		t = f
		u = cn
		goto b
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = cn
	goto a
d:
	if aw == 0 {
		goto bt
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		C = e
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cK + 1
	C = e
z:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[8])))
	gM = m.Env.PyObject_SetItem(m, b, gL, C)
	a = m.M
	if 0 <= gM {
		goto bu
	}
	cM = 6299
	if C != 0 {
		s = C
		t = f
		u = cM
		goto b
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = cM
	goto a
a2:
	cI = m.G31
	a9 = base.B2i32(e == cI)
	if e == cI {
		aw = a9
		goto d
	}
	gF = m.G30
	if e == gF {
		aw = a9
		goto d
	}
	gG = m.G5
	if e == gG {
		aw = a9
		goto d
	}
	cJ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cJ {
		aw = cJ
		goto d
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6299
	goto a
a3:
	gx = m.G5
	if c == gx {
		aw = 0
		goto d
	}
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[11])))
	gA = m.G5
	au = m.Env.PyNumber_Add(m, gz, an)
	a = m.M
	if au != 0 {
		goto bv
	}
	g = d
	h = b
	i = f
	j = c
	k = gA
	l = 6298
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = as
	gv = m.G25
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	at = Fn400(m, gw, n+60, -2147483647)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
X:
	cv = 6294
	if at == 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = cv
		goto a
	}
	cw = 0
	Fn402(m, at, cw, cw)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cx {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = cv
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cy
	cz = 6294
	if cy == 0 {
		K = d
		L = at
		N = b
		O = f
		P = c
		Q = e
		R = cz
		goto c
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = cz
	goto a
bv:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = au
	gB = m.G25
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	av = Fn400(m, gC, n+60, -2147483647)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cA {
		goto Y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cB
	if cB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	gD = m.G5
	cC = 6297
	if av == 0 {
		g = d
		h = b
		i = f
		j = c
		k = gD
		l = cC
		goto a
	}
	cD = 0
	Fn402(m, av, cD, cD)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(av)))
	gE = m.G5
	if 1073741823 < cE {
		g = d
		h = b
		i = f
		j = c
		k = gE
		l = cC
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cF
	cG = m.G5
	cH = 6297
	if cF == 0 {
		K = d
		L = av
		N = b
		O = f
		P = c
		Q = cG
		R = cH
		goto c
	}
	g = d
	h = b
	i = f
	j = c
	k = cG
	l = cH
	goto a
bt:
	gH = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[12])))
	cL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cL {
		C = ba
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cL + 1
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[12])))
	C = gJ
	goto z
bu:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	gN = m.G31
	if c == gN {
		goto aa
	}
	gO = m.G30
	if c == gO {
		goto aa
	}
	gP = m.G5
	if c != gP {
		goto bw
	}
aa:
	gQ = m.G31
	cQ = base.B2i32(c == gQ)
bx:
	if cQ == 0 {
		goto by
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		D = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cR + 1
	D = c
A:
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[9])))
	gW = m.Env.PyObject_SetItem(m, b, gV, D)
	a = m.M
	if 0 <= gW {
		goto bz
	}
	cT = 6303
	if D != 0 {
		s = D
		t = f
		u = cT
		goto b
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = cT
	goto a
bw:
	cP = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= cP {
		cQ = cP
		goto bx
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6303
	goto a
by:
	gR = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[13])))
	cS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cS {
		D = bb
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cS + 1
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[13])))
	D = gT
	goto A
bz:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto ab
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gX = m.G9
	gY = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[14])))
	if cW == gX {
		goto bA
	}
	gZ = m.G28
	if cW != gZ {
		goto bB
	}
bA:
	g0 = Fn784(m, b, cX)
	a = m.M
	ab = g0
bC:
	if ab != 0 {
		goto bD
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6306
	goto a
bB:
	g1 = m.Env.PyObject_GetItem(m, b, cX)
	a = m.M
	ab = g1
	goto bC
bD:
	cY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	g2 = m.G5
	if ab != g2 {
		goto bE
	}
	c0 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[14])))
	g4 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[15])))
	g5 = m.Env.PyObject_SetItem(m, b, g3, g4)
	a = m.M
	if !(0 <= g5) {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = 6307
		goto a
	}
bE:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g6 = m.G9
	g7 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[16])))
	if c1 == g6 {
		goto bF
	}
	g8 = m.G28
	if c1 != g8 {
		goto bG
	}
bF:
	g9 = Fn784(m, b, c2)
	a = m.M
	q = g9
bH:
	if q != 0 {
		goto bI
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6310
	goto a
bG:
	ha = m.Env.PyObject_GetItem(m, b, c2)
	a = m.M
	q = ha
	goto bH
bI:
	hb = m.G31
	if q == hb {
		goto ad
	}
	hc = m.G30
	if q == hc {
		goto ad
	}
	hd = m.G5
	if q != hd {
		goto bJ
	}
ad:
	he = m.G31
	c4 = base.B2i32(q == he)
bK:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if c4 != 0 {
		goto bL
	}
	if 1073741823 < T {
		goto ae
	}
	c5 = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	hf = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[17])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < c6 {
		r = bc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = c6 + 1
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[17])))
	r = hh
e:
	hi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hj = m.G36
	if hi != hj {
		goto bM
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c7 <= 1073741823 {
		goto bN
	}
	G = r
B:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[16])))
	hn = m.Env.PyObject_SetItem(m, b, hm, G)
	a = m.M
	if 0 <= hn {
		goto bO
	}
	aE = G
	aF = 6310
	goto y
bJ:
	c3 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= c3 {
		c4 = c3
		goto bK
	}
	aE = q
	aF = 6310
	goto y
bL:
	if 1073741823 < T {
		r = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	if T == 1073741823 {
		r = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		r = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = q
	goto e
af:
	if 1073741823 < bd {
		G = aN
		goto B
	}
	da = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		G = aN
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	G = aN
	goto B
bM:
	c9 = m.Env.PyNumber_Long(m, r)
	a = m.M
	if c9 != 0 {
		goto bP
	}
	s = r
	t = f
	u = 6310
	goto b
bN:
	c8 = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c8
	bd = c8
	aN = r
	goto af
bP:
	hk = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = hk
	aN = c9
	goto af
bO:
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < db {
		goto ag
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dc
	if dc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ho = m.G9
	hp = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[18])))
	if dd == ho {
		goto bQ
	}
	hq = m.G28
	if dd != hq {
		goto bR
	}
bQ:
	hr = Fn784(m, b, de)
	a = m.M
	ac = hr
bS:
	if ac != 0 {
		goto bT
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6311
	goto a
bR:
	hs = m.Env.PyObject_GetItem(m, b, de)
	a = m.M
	ac = hs
	goto bS
bT:
	df = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < df {
		goto ah
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dg
	if dg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ah:
	ht = m.G5
	if ac == ht {
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hu = m.G9
	hv = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[18])))
	if dh == hu {
		goto bU
	}
	hw = m.G28
	if dh != hw {
		goto bV
	}
bU:
	hx = Fn784(m, b, di)
	a = m.M
	w = hx
bW:
	if w != 0 {
		goto bX
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6312
	goto a
k:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hF = m.G9
	hG = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[18])))
	if dp == hF {
		goto bY
	}
	hH = m.G28
	if dp != hH {
		goto bZ
	}
bY:
	hI = Fn784(m, b, dq)
	a = m.M
	x = hI
b0:
	if x != 0 {
		goto b1
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6316
	goto a
bV:
	hy = m.Env.PyObject_GetItem(m, b, di)
	a = m.M
	w = hy
	goto bW
bX:
	hz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hA = m.G36
	if hz != hA {
		goto b2
	}
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if dj <= 1073741823 {
		goto b3
	}
	H = w
C:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[18])))
	hE = m.Env.PyObject_SetItem(m, b, hD, H)
	a = m.M
	if 0 <= hE {
		goto b4
	}
	s = H
	t = f
	u = 6312
	goto b
ai:
	if 1073741823 < be {
		H = aO
		goto C
	}
	dm = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dm
	if dm != 0 {
		H = aO
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	H = aO
	goto C
b2:
	dl = m.Env.PyNumber_Long(m, w)
	a = m.M
	if dl != 0 {
		goto b5
	}
	aE = w
	aF = 6312
	goto y
b3:
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	be = dk
	aO = w
	goto ai
b5:
	hB = *(*int32)(unsafe.Add(a, uint32(w)))
	be = hB
	aO = dl
	goto ai
b4:
	dn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto k
bZ:
	hJ = m.Env.PyObject_GetItem(m, b, dq)
	a = m.M
	x = hJ
	goto b0
b1:
	hK = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[19])))
	if x != dr {
		goto b6
	}
	aP = 1
D:
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	if aP == 0 {
		goto E
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hP = m.G9
	hQ = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[20])))
	if dw == hP {
		goto b7
	}
	hR = m.G28
	if dw != hR {
		goto b8
	}
b7:
	hS = Fn784(m, b, dx)
	a = m.M
	ad = hS
b9:
	dy = 6317
	if ad == 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = dy
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		goto ak
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ak:
	hU = m.G5
	if ad == hU {
		goto ca
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hV = m.G9
	hW = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[20])))
	if dB == hV {
		goto cb
	}
	hX = m.G28
	if dB != hX {
		goto cc
	}
cb:
	hY = Fn784(m, b, dC)
	a = m.M
	I = hY
cd:
	if I == 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = dy
		goto a
	}
	h0 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[21])))
	if I != dD {
		goto ce
	}
	dF = 0
cf:
	dG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dG {
		goto al
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dH
	if dH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	if dF != 0 {
		goto E
	}
ca:
	dI = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[18])))
	h2 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[22])))
	h3 = m.Env.PyObject_SetItem(m, b, h1, h2)
	a = m.M
	if 0 <= h3 {
		goto E
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6318
	goto a
b6:
	ds = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hL = m.G36
	if ds == hL {
		hM = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aP = hM & 1
		goto D
	}
	hN = m.G35
	if ds == hN {
		jO = *(*float64)(unsafe.Add(a, uint32(x)+8))
		aP = base.F64_eq(jO, float64(0))
		goto D
	}
	hO = m.Env.PyObject_RichCompare(m, x, dr, int32(2))
	a = m.M
	dt = Fn424(m, hO)
	a = m.M
	if 0 <= dt {
		aP = dt
		goto D
	}
	s = x
	t = f
	u = 6316
	goto b
f:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto am
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	if az == 0 {
		goto cg
	}
	dV = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[20])))
	ip = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[23])))
	iq = m.Env.PyObject_SetItem(m, b, io, ip)
	a = m.M
	if 0 <= iq {
		goto ch
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6324
	goto a
an:
	az = 1
	goto f
ci:
	s = I
	t = f
	u = 6317
	goto b
E:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h4 = m.G9
	h5 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[20])))
	if dJ == h4 {
		goto cj
	}
	h6 = m.G28
	if dJ != h6 {
		goto ck
	}
cj:
	h7 = Fn784(m, b, dK)
	a = m.M
	p = h7
cl:
	if p != 0 {
		goto cm
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6322
	goto a
b8:
	hT = m.Env.PyObject_GetItem(m, b, dx)
	a = m.M
	ad = hT
	goto b9
cc:
	hZ = m.Env.PyObject_GetItem(m, b, dC)
	a = m.M
	I = hZ
	goto cd
ce:
	dE = m.Env.PyUnicode_Contains(m, dD, I)
	a = m.M
	if dE < 0 {
		goto ci
	}
	dF = base.B2i32(dE != 1)
	goto cf
ck:
	h8 = m.Env.PyObject_GetItem(m, b, dK)
	a = m.M
	p = h8
	goto cl
cm:
	h9 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[24])))
	if p == dL {
		goto an
	}
	bf = 0
	ia = m.G5
	if p == ia {
		az = bf
		goto f
	}
	ib = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ic = m.G17
	if ib != ic {
		goto cn
	}
	id = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if id != 1 {
		az = bf
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bg = ax & 32
	dM = int32(uint32(ax)>>2) & 7
	if dM == 1 {
		goto co
	}
	if dM != 2 {
		goto cp
	}
	if bg == 0 {
		goto cq
	}
	if ax&64 != 0 {
		goto cr
	}
	dN = 28
cs:
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(p+dN))))
	ay = ie
l:
	if ay == 110 {
		goto an
	}
	az = bf
	goto f
cn:
	in = m.Env.PyObject_RichCompare(m, p, dL, int32(2))
	a = m.M
	dR = Fn424(m, in)
	a = m.M
	if 0 <= dR {
		az = dR
		goto f
	}
	dS = 6322
	if p != 0 {
		s = p
		t = f
		u = dS
		goto b
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = dS
	goto a
cp:
	if bg == 0 {
		goto ct
	}
	if ax&64 != 0 {
		goto cu
	}
	dP = 28
cv:
	dQ = p + dP
cw:
	im = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ay = im
	goto l
cq:
	ij = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(ij))))
	ay = ik
	goto l
co:
	if bg == 0 {
		goto cx
	}
	if ax&64 != 0 {
		goto cy
	}
	dO = 28
cz:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(p+dO))))
	ay = ig
	goto l
cr:
	dN = 20
	goto cs
cx:
	ih = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	ay = ii
	goto l
cy:
	dO = 20
	goto cz
ct:
	il = *(*int32)(unsafe.Add(a, uint32(p)+28))
	dQ = il
	goto cw
cu:
	dP = 20
	goto cv
m:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jD = m.G9
	jE = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[25])))
	if eS == jD {
		goto cA
	}
	jF = m.G28
	if eS != jF {
		goto cB
	}
cA:
	jG = Fn784(m, b, eT)
	a = m.M
	ah = jG
cC:
	if ah != 0 {
		goto cD
	}
	g = d
	h = b
	i = X
	j = c
	k = e
	l = 6339
	goto a
ao:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i5 = m.G9
	i6 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[26])))
	if ev == i5 {
		goto cE
	}
	i7 = m.G28
	if ev != i7 {
		goto cF
	}
cE:
	i8 = Fn784(m, b, ew)
	a = m.M
	ag = i8
cG:
	if ag != 0 {
		goto cH
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6327
	goto a
F:
	iV = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[27])))
	iW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if ef == 0 {
		goto cI
	}
	iX = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, z, ee)
	a = m.M
	E = iX
cJ:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if E == 0 {
		goto a0
	}
	if 1073741823 < aQ {
		goto ap
	}
	eg = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eg
	if eg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	iZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i0 = m.G43
	if iZ == i0 {
		goto cK
	}
	af = 0
	aB = E
	el = n + 60
	em = -2147483648
cL:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = en
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = af
	eo = Fn400(m, aB, el, em)
	a = m.M
	if af == en {
		goto G
	}
	ep = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ep {
		goto G
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eq
	if eq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	er = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < er {
		goto aq
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = es
	if es != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	i1 = m.G5
	if eo != 0 {
		goto cM
	}
	g = d
	h = b
	i = i1
	j = c
	k = e
	l = 6326
	goto a
cg:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iz = m.G9
	iA = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[26])))
	if d0 == iz {
		goto cN
	}
	iB = m.G28
	if d0 != iB {
		goto cO
	}
cN:
	iC = Fn784(m, b, d1)
	a = m.M
	ae = iC
cP:
	if ae != 0 {
		goto cQ
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6334
	goto a
ch:
	ir = m.G5
	if f != ir {
		o = f
		goto ao
	}
	dW = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[2])))
	bh = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[28])))
	it = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, is, bh, it)
	a = m.M
	if aA == 0 {
		goto cR
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dX {
		z = aA
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dX + 1
	z = aA
	goto F
cR:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto ar
	}
	iu = m.G11
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.G5
	ix = m.Env.PyErr_GivenExceptionMatches(m, dY, iv)
	a = m.M
	if ix != 0 {
		goto cS
	}
	g = d
	h = b
	i = iw
	j = c
	k = e
	l = 6326
	goto a
ar:
	iy = m.G5
	dZ = Fn411(m, bh)
	a = m.M
	if dZ != 0 {
		z = dZ
		goto F
	}
	g = d
	h = b
	i = iy
	j = c
	k = e
	l = 6326
	goto a
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
cO:
	iD = m.Env.PyObject_GetItem(m, b, d1)
	a = m.M
	ae = iD
	goto cP
cQ:
	d2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d2 {
		goto as
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d3
	if d3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
as:
	iE = m.G5
	if ae != iE {
		goto cT
	}
	d4 = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[26])))
	iG = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[29])))
	iH = m.Env.PyObject_SetItem(m, b, iF, iG)
	a = m.M
	if !(0 <= iH) {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = 6335
		goto a
	}
cT:
	J = m.Env.PyList_New(m, int32(2))
	a = m.M
	if J == 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = 6336
		goto a
	}
	iI = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[30])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < d5 {
		d6 = bi
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = d5 + 1
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[30])))
	d6 = iK
cU:
	d7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d6
	iL = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[19])))
	d8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < d8 {
		d9 = bj
		ea = d7
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = d8 + 1
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[19])))
	iO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d9 = iN
	ea = iO
cV:
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = d9
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[31])))
	iR = m.Env.PyObject_SetItem(m, b, iQ, J)
	a = m.M
	if !(0 <= iR) {
		s = J
		t = f
		u = 6336
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eb {
		goto at
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ec
	if ec != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
at:
	ed = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[32])))
	iT = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[33])))
	iU = m.Env.PyObject_SetItem(m, b, iS, iT)
	a = m.M
	if 0 <= iU {
		X = f
		goto m
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6337
	goto a
cI:
	iY = m.Env.PyObject_GetAttr(m, z, ee)
	a = m.M
	E = iY
	goto cJ
cK:
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eh {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eh + 1
cW:
	ei = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ei {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ei + 1
cX:
	ej = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	af = bl
	aB = bk
	el = n + 56
	em = 1
	goto cL
cM:
	i2 = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < et {
		goto av
	}
	i3 = m.G5
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = eu
	if eu != 0 {
		goto av
	}
	i4 = m.G5
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
av:
	o = eo
	goto ao
cF:
	i9 = m.Env.PyObject_GetItem(m, b, ew)
	a = m.M
	ag = i9
	goto cG
cH:
	ex = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ex {
		goto aw
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ey
	if ey != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aw:
	ja = m.G5
	if ag == ja {
		goto cY
	}
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[34])))
	aC = m.Env.PyNumber_Add(m, jc, an)
	a = m.M
	if aC != 0 {
		goto cZ
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6329
	goto a
cY:
	eG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jf = m.G9
	jg = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[26])))
	if eG == jf {
		goto c0
	}
	jh = m.G28
	if eG != jh {
		goto c1
	}
c0:
	ji = Fn784(m, o, eH)
	a = m.M
	U = ji
c2:
	if U != 0 {
		goto c3
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6330
	goto a
cZ:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = aC
	jd = m.G25
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	aD = Fn400(m, je, n+60, -2147483647)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ez {
		goto ax
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eA
	if eA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	eB = 6328
	if aD == 0 {
		g = d
		h = b
		i = o
		j = c
		k = e
		l = eB
		goto a
	}
	eC = 0
	Fn402(m, aD, eC, eC)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eD {
		g = d
		h = b
		i = o
		j = c
		k = e
		l = eB
		goto a
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eE
	eF = 6328
	if eE == 0 {
		K = d
		L = aD
		N = b
		O = o
		P = c
		Q = e
		R = eF
		goto c
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = eF
	goto a
c1:
	jj = m.Env.PyObject_GetItem(m, o, eH)
	a = m.M
	U = jj
	goto c2
c3:
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[26])))
	jm = m.Env.PyObject_SetItem(m, b, jl, U)
	a = m.M
	if !(0 <= jm) {
		s = U
		t = o
		u = 6330
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eI {
		goto ay
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eJ
	if eJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ay:
	eK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jn = m.G9
	jo = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[31])))
	if eK == jn {
		goto c4
	}
	jp = m.G28
	if eK != jp {
		goto c5
	}
c4:
	jq = Fn784(m, o, eL)
	a = m.M
	V = jq
c6:
	if V != 0 {
		goto c7
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6331
	goto a
c5:
	jr = m.Env.PyObject_GetItem(m, o, eL)
	a = m.M
	V = jr
	goto c6
c7:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[31])))
	ju = m.Env.PyObject_SetItem(m, b, jt, V)
	a = m.M
	if !(0 <= ju) {
		s = V
		t = o
		u = 6331
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eM {
		goto az
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eN
	if eN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
az:
	eO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jv = m.G9
	jw = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[32])))
	if eO == jv {
		goto c8
	}
	jx = m.G28
	if eO != jx {
		goto c9
	}
c8:
	jy = Fn784(m, o, eP)
	a = m.M
	W = jy
da:
	if W != 0 {
		goto db
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6332
	goto a
c9:
	jz = m.Env.PyObject_GetItem(m, o, eP)
	a = m.M
	W = jz
	goto da
db:
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[32])))
	jC = m.Env.PyObject_SetItem(m, b, jB, W)
	a = m.M
	if !(0 <= jC) {
		s = W
		t = o
		u = 6332
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eQ {
		X = o
		goto m
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eR
	if eR != 0 {
		X = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	X = o
	goto m
cB:
	jH = m.Env.PyObject_GetItem(m, b, eT)
	a = m.M
	ah = jH
	goto cC
cD:
	eU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eU {
		goto aA
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eV
	if eV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aA:
	jI = m.G5
	if ah != jI {
		goto dc
	}
	eW = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[25])))
	jK = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[29])))
	jL = m.Env.PyObject_SetItem(m, b, jJ, jK)
	a = m.M
	if !(0 <= jL) {
		g = d
		h = b
		i = X
		j = c
		k = e
		l = 6340
		goto a
	}
dc:
	eX = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(eX <= 1073741823) {
		ai = d
		aj = b
		ak = b
		aG = X
		al = c
		am = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eX + 1
	ai = d
	aj = b
	ak = b
	aG = X
	al = c
	am = e
	goto p
a1:
	e0 = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e0
	e1 = m.G5
	e2 = 6326
	if e0 != 0 {
		g = d
		h = b
		i = e1
		j = c
		k = e
		l = e2
		goto a
	}
	K = d
	L = z
	N = b
	O = e1
	P = c
	Q = e
	R = e2
	goto c
}
func Fn4959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, a7, b, g, a8, a9, J, ba, bb, bc, bd, K, w, be, L, bf int32
	var bg, d, r, bh, bi, bj, bk, N, O, P, Q, R, bl, x, bm, l int32
	var S, T, bn, bo, bp, U, i, bq, br, bs, V, bt, W, X, s, y int32
	var bu, bv, bw, Y, Z, bx, by, e, aa, ab, z, ac, bz, bA, bB, n int32
	var ad, A, ae, af, ag, ah, ai, aj, t, ak, al, am, an, ao, h, bC int32
	var bD, B, C, ap, aq, ar, as, j, o, at, au, av, p, aw, ax, ay int32
	var az, aA, aB, aC, aD, D, aE, aF, bE, aG, E, bF, aH, bG, u, aI int32
	var aJ, bH, f, aK, aL, bI, bJ, bK, aM, aN, F, aO, aP, aQ, k, aR int32
	var aS, bL, bM, q, aT, aU, aV, aW, aX, aY, G, aZ, a0, H, a1, bN int32
	var a2, v, a3, a4, c, bO, a5, bP, a6 int32
	I = 0
	a7 = m.G0
	b = a7 - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a8 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
		a6 = I
	}
D:
	m.G0 = b + 16
	return a6
c:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a6 = bP
	goto D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	goto c
a:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bO == 0 {
		goto b
	}
	a5 = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, a5+71449, c, a5+2676)
	a = m.M
	goto b
E:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
d:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		a2 = H
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 1
	bN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = bN
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	goto b
l:
	aK = 425
	if f == 0 {
		c = aK
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
G:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aM = m.Env.PyObject_VectorcallMethod(m, bK, b, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto f
	}
	F = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		aP = F
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO
H:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if aM == 0 {
		c = aK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aM
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aR + 1
I:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	q = m.Env.PyObject_VectorcallMethod(m, bM, b, int32(-2147483647), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aV = 426
	if q == 0 {
		c = aV
		goto a
	}
	aW = Fn4904(m, l0, q, b+12)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if aW == 1 {
		goto E
	}
	if aW != 0 {
		c = aV
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
J:
	bH = m.Env.PyObject_GetAttr(m, E, aG)
	a = m.M
	f = bH
	goto l
K:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
o:
	bE = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[40])))
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aH == 0 {
		goto J
	}
	bG = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, E, aG)
	a = m.M
	f = bG
	goto l
h:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = m.G43
	if bC == bD {
		goto L
	}
	j = 0
	o = h
	at = b + 4
	au = -2147483648
M:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	p = Fn4629(m, o, at, au)
	a = m.M
	if j == av {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	aA = 424
	if p == 0 {
		c = aA
		goto a
	}
	aB = Fn4904(m, l0, p, b+12)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if aB == 1 {
		goto K
	}
	if aB != 0 {
		c = aA
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto o
N:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		c = r
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = r
	goto a
C:
	if l2 != 0 {
		goto O
	}
	c = 429
	goto a
P:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		goto Q
	}
	bq = m.G1
	br = m.G6
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	m.Env.PyErr_SetString(m, bs, bq+55529)
	a = m.M
	c = 429
	goto a
B:
	if l2 != 0 {
		goto d
	}
	c = 426
	goto a
A:
	if l2 != 0 {
		goto o
	}
	c = 424
	goto a
z:
	a9 = m.G5
	if l2 == a9 {
		goto R
	}
	J = 411
	if l2 == 0 {
		c = J
		goto a
	}
	ba = m.G1
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+79133)
	a = m.M
	c = J
	goto a
R:
	bd = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[35])))
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	L = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if L == 0 {
		goto S
	}
	bf = m.T0[L].(func(*base.Module, int32, int32) int32)(m, w, K)
	a = m.M
	d = bf
T:
	r = 423
	if d == 0 {
		c = r
		goto a
	}
	bh = m.G31
	if d == bh {
		goto s
	}
	bi = m.G30
	if d == bi {
		goto s
	}
	bj = m.G5
	if d != bj {
		goto U
	}
s:
	bk = m.G31
	O = base.B2i32(d == bk)
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto t
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if O != 0 {
		goto P
	}
	R = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[41])))
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[42])))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bl, x, bm)
	a = m.M
	if l == 0 {
		goto W
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		h = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	h = l
	goto h
S:
	bg = m.Env.PyObject_GetAttr(m, w, K)
	a = m.M
	d = bg
	goto T
U:
	N = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if N < 0 {
		goto N
	}
	O = N
	goto V
W:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto u
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, T, bo)
	a = m.M
	if bp != 0 {
		goto X
	}
	c = 424
	goto a
u:
	U = Fn4636(m, x)
	a = m.M
	if U != 0 {
		h = U
		goto h
	}
	c = 424
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
Q:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	W = b + 4
	X = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[36])))
	y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[37])))
	if y != bu {
		goto Z
	}
	Y = 24
aa:
	Z = *(*int32)(unsafe.Add(a, uint32(s+Y)))
	if Z == 0 {
		goto v
	}
	bx = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, W, -2147483646, 0)
	a = m.M
	e = bx
ab:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto w
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	z = 429
	if e == 0 {
		c = z
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	n = m.Env.PyObject_VectorcallMethod(m, bB, b, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	A = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		af = A
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto j
	}
	af = ae
ad:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if n == 0 {
		c = z
		goto a
	}
	ah = Fn4904(m, l0, n, b+12)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto x
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if ah == 1 {
		goto ae
	}
	if ah != 0 {
		c = z
		goto a
	}
	goto b
v:
	by = m.Env.PyObject_VectorcallDict(m, s, W, int32(-2147483646), int32(0))
	a = m.M
	e = by
	goto ab
Z:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y)+85)))
	if bv&8 == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(y)+28))
	Y = bw
	goto aa
ae:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
O:
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < am {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = am + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
L:
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
ag:
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aq + 1
ah:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	j = C
	o = B
	at = b
	au = 1
	goto M
}
func Fn5115(m *base.Module, l0 int32) int32 {
	a := m.M
	var f1, b, f2, bU, f3, f4, f5, bV, bW, a3, bh, bX, bY, bZ, b0, b1 int32
	var b2, bi, f6, f7, f8, f9, bj, b3, bk, b4, ga, b5, bl, gb, b6, gc int32
	var b7, b8, b9, ca, cb, cc, cd, bm, o, aD, ce, cf, bn, gd, ge, ao int32
	var a4, W, gf, gg, cg, ch, gh, ci, cj, bo, aE, gi, gj, bp, a5, bq int32
	var br, a6, a7, bs, a8, bt, bu, gk, ck, cl, a9, gl, ba, cm, cn, gm int32
	var co, cp, gn, ap, cq, gp, cr, gq, cs, gr, ct, gs, cu, gt, cv, cw int32
	var cx, bv, bw, bx, gu, gv, gw, cy, gx, cz, gy, cA, gz, gA, cB, aF int32
	var cC, cD, cE, cF, gB, gC, cG, gD, gE, gF, gG, by, gH, gI, gJ, gK int32
	var bz, gL, gM, cH, gN, gO, gP, gQ, gR, gS, O, gT, gU, gV, bb, aq int32
	var cI, cJ, gW, gX, gY, cK, cL, cM, bA, gZ, D, cN, cO, bc, cP, ar int32
	var cQ, g0, g1, g2, cR, cS, as, cT, g3, g4, g5, cU, cV, cW, cX, aG int32
	var g6, g7, g8, g9, bB, ha, j, bd, cY, cZ, c0, P, c1, at, c2, hb int32
	var hc, hd, c3, c4, au, c5, he, hf, hg, c6, c7, av, c8, hh, hi, hj int32
	var c9, da, aw, db, hk, hl, hm, dc, dd, de, df, bC, hn, ho, dg, hp int32
	var X, dh, hq, di, ax, dj, hr, hs, ht, dk, dl, dm, dn, hu, hv, Q int32
	var hw, do, hx, dp, hy, hz, Y, dq, dr, bD, hA, hB, hC, ds, dt, du int32
	var dv, hD, bE, hE, Z, hF, dw, ay, dx, hG, hH, hI, dy, dz, dA, dB int32
	var dC, hJ, hK, aH, hL, hM, az, dD, dE, dF, dG, hN, hO, hP, dH, dI int32
	var dJ, hQ, hR, aI, hS, hT, aA, dK, dL, dM, dN, hU, hV, hW, dO, dP int32
	var dQ, hX, hY, aJ, hZ, h0, aB, dR, dS, dT, dU, h1, h2, h3, dV, dW int32
	var F, dX, dY, dZ, h4, h5, h6, d0, aK, h7, h8, h9, ia, R, d1, ib int32
	var aL, d2, d3, ic, id, ie, d4, d5, bF, ig, ih, ii, k, d6, z, G int32
	var d7, d8, ij, ik, il, aM, im, in, io, ip, H, iq, ir, aN, aa, d9 int32
	var ea, is, it, iu, eb, iv, iw, ec, ed, ee, ef, ix, iy, S, iz, eg int32
	var eh, ei, ej, iA, iB, iC, ek, el, em, en, bG, iD, iE, iF, c, be int32
	var I, eo, ep, iG, iH, iI, eq, aO, iJ, iK, iL, iM, ab, iN, aP, er int32
	var iO, iP, ac, es, et, iQ, iR, iS, eu, iT, iU, ev, ew, ex, ey, iV int32
	var iW, J, bf, C, K, L, N, ez, eA, eB, iX, iY, iZ, eC, eD, i0 int32
	var i1, i2, bH, aQ, i3, i4, i5, i6, ad, i7, aR, ae, eE, eF, eG, eH int32
	var i8, i9, ja, eI, jb, jc, eJ, eK, eL, eM, eN, af, jd, je, E, eO int32
	var eP, eQ, p, eR, eS, jf, jg, jh, eT, eU, ji, jj, jk, eV, eW, jl int32
	var jm, jn, eX, aS, jo, jp, jq, jr, ag, js, aT, ah, eY, eZ, e0, e1 int32
	var jt, ju, jv, e2, jw, jx, e3, e4, e5, e6, bI, e7, jy, jz, A, l int32
	var e8, aU, e9, jA, jB, jC, fa, fb, jD, jE, jF, fc, fd, jG, jH, jI int32
	var aV, jJ, jK, jL, jM, B, jN, jO, jP, fe, ff, jQ, jR, fg, jS, jT int32
	var aW, ai, fh, fi, fj, fk, jU, jV, jW, fl, jX, jY, fm, fn, fo, fp int32
	var fq, jZ, j0, aj, j1, fr, fs, j2, j3, j4, ft, fu, fv, fw, aC, fx int32
	var fy, j5, j6, j7, fz, fA, fB, T, U, V, fC, aX, aY, aZ, a0, a1 int32
	var f, g, h, i, fD, fE, a2, q, r, s, n, t, fF, fG, bJ, bK int32
	var bL, bM, bN, u, v, w, x, y, fH, fI, ak, al, am, an, fJ, fK int32
	var fL, fM, fN, fO, fP, bO, bP, fQ, fR, j8, j9, ka, bQ, bR, fS, fT int32
	var fU, fV, d, e, kb, fW, kc, kd, bS, fX, bg, ke, fY, fZ, kf, kg int32
	var kh, ki, kj, kk, f0, bT int32
	var kl int64
	_, _, _, _, _, _, _, _, _, _ = ga, ib, iq, ir, iz, iN, i7, js, jN, j1
	f1 = m.G0
	b = f1 - 256
	m.G0 = b
	f2 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[43])))
	if bU == 0 {
		goto au
	}
	if bU != l0 {
		goto av
	}
	bT = 0
v:
	m.G0 = b + 256
	return bT
au:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bV + 1
aw:
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[43]))) = l0
	a3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[44]))) = a3
	bh = 0
	if a3 != 0 {
		goto ax
	}
	d = bh
	e = 1
a:
	kb = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[43])))
	if fW == 0 {
		goto ay
	}
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[44])))
	if d^1|base.B2i32(kd == 0) != 0 {
		bg = fW
		goto az
	}
	bS = m.G1
	Fn5133(m, bS+30798, e, bS+2109)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[43])))
	if fX == 0 {
		goto f
	}
	bg = fX
az:
	ke = m.G1
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[43]))) = 0
	fY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fY {
		goto f
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fZ
	if fZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
f:
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[43])))
	if kk != 0 {
		goto aA
	}
	f0 = -1
aB:
	bT = f0
	goto v
av:
	f3 = m.G1
	f4 = m.G6
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	m.Env.PyErr_SetString(m, f5, f3+122313)
	a = m.M
	bT = -1
	goto v
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bX + 1
aC:
	bY = m.G1
	bZ = m.Env.PyImport_AddModuleRef(m, bY+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[45]))) = bZ
	if bZ == 0 {
		d = bh
		e = 1
		goto a
	}
	b0 = m.G1
	b1 = m.Env.PyImport_AddModuleRef(m, b0+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[46]))) = b1
	if b1 == 0 {
		d = bh
		e = 1
		goto a
	}
	b2 = 0
	bi = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[43])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[45])))
	f8 = m.Env.PyObject_SetAttrString(m, f6, bi+106005, f7)
	a = m.M
	if !(b2 <= f8) {
		d = b2
		e = 1
		goto a
	}
	f9 = m.G7
	bj = *(*int32)(unsafe.Add(a, uint32(f9)))
	if bj&-65536 == 51314688 {
		goto aD
	}
	b3 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bj) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bj)>>(uint(b3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk + 30803
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk + 61814
	b4 = b + 48
	ga = m.Env.PyOS_snprintf(m, b4, int32(200), bk+92658, b+b3)
	a = m.M
	b5 = 1
	bl = 0
	gb = m.Env.PyErr_WarnEx(m, bl, b4, b5)
	a = m.M
	if gb < bl {
		d = bl
		e = b5
		goto a
	}
aD:
	b6 = 0
	gc = m.G1
	b7 = m.Env.PyTuple_New(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[47]))) = b7
	if b7 == 0 {
		d = b6
		e = 1
		goto a
	}
	b8 = 0
	b9 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, b9+125401, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[48]))) = ca
	if ca == 0 {
		d = b8
		e = 1
		goto a
	}
	cb = 0
	cc = m.G1
	cd = m.Env.PyUnicode_FromStringAndSize(m, cc+125401, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[49]))) = cd
	if cd == 0 {
		d = cb
		e = 1
		goto a
	}
	bm = 0
	o = m.Env.PyBytes_FromStringAndSize(m, bm, int32(1303))
	a = m.M
	if o == bm {
		d = bm
		e = 1
		goto a
	}
	aD = o + 16
	ce = 0
	cf = ce
	bn = ce
aE:
	gd = m.G1
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+360784+bn))))
	ao = cf
	a4 = ge | 65280
	W = bn + 1
aF:
	if a4&1 == 0 {
		goto aG
	}
	gf = m.G1
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf+360784+W))))
	*(*uint8)(unsafe.Add(a, uint32(aD+ao))) = uint8(gg)
	cg = 1
	a6 = ao + cg
	a7 = W + cg
aH:
	if 1303 <= uint32(a6) {
		goto aI
	}
	if a4&512 == 0 {
		cf = a6
		bn = a7
		goto aE
	}
	ao = a6
	a4 = int32(uint32(a4) >> 1)
	W = a7
	goto aF
aI:
	if a7 != 939 {
		goto aJ
	}
	bs = 0
	a8 = bs
	bt = bs
	bu = bs
aK:
	gk = m.G1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(gk+360464+a8))))
	cl = 0
	a9 = m.Env.PyUnicode_DecodeUTF8(m, aD+bt, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	if a9 == cl {
		ba = a9
		goto w
	}
	if uint32(bu) < 15 {
		ba = a9
		goto w
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = gl
w:
	if ba != 0 {
		goto aL
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto x
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	d = 0
	e = 1
	goto a
aG:
	ch = W + 2
	gh = m.G1
	ci = gh + 360784 + W
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	bo = cj & 255
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ci+1))))
	if cj <= -1 {
		goto aM
	}
	bp = ch
	a5 = aE
	bq = bo
y:
	br = a5 + 3
	if br == 0 {
		goto aN
	}
	base.MemoryCopy(m, aD+ao, aD+(ao-(bq+a5))+-3, br)
aN:
	a6 = br + ao
	a7 = bp
	goto aH
aM:
	if !(base.I32_extend8_s(aE) < 0) {
		bp = ch
		a5 = aE & 31
		bq = aE<<2&384 + bo
		goto y
	}
	gi = m.G1
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi+360784+W+2))))
	bp = W + 3
	a5 = gj
	bq = aE<<7&16256 + bo
	goto y
z:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = fU
	e = fV
	goto a
aJ:
	j8 = m.G1
	j9 = m.G6
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	m.Env.PyErr_SetString(m, ka, j8+90949)
	a = m.M
	bQ = 0
	bR = 1
	fS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fS {
		d = bQ
		e = bR
		goto a
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fT
	if fT != 0 {
		d = bQ
		e = bR
		goto a
	}
	fU = bQ
	fV = bR
	goto z
aO:
	gn = m.G1
	ap = aD + co
	cq = m.Env.PyBytes_FromStringAndSize(m, ap, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[50]))) = cq
	if cq == 0 {
		goto i
	}
	gp = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, ap+7, int32(65))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[51]))) = cr
	if cr == 0 {
		goto i
	}
	gq = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, ap+72, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[52]))) = cs
	if cs == 0 {
		goto i
	}
	gr = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, ap+81, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[53]))) = ct
	if ct == 0 {
		goto i
	}
	gs = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, ap+93, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[54]))) = cu
	if cu == 0 {
		goto i
	}
	gt = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, ap+105, int32(97))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[55]))) = cv
	if cv == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto A
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	bv = 140
aP:
	bw = 0
	bx = 1
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu+953860+bv)))
	gw = m.Env.PyObject_Hash(m, gv)
	a = m.M
	if gw == -1 {
		d = bw
		e = bx
		goto a
	}
	cy = bv + 4
	if cy != 480 {
		bv = cy
		goto aP
	}
	gx = m.G1
	cz = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[56]))) = cz
	if cz == 0 {
		d = bw
		e = bx
		goto a
	}
	gy = m.G1
	cA = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[57]))) = cA
	if cA == 0 {
		d = bw
		e = bx
		goto a
	}
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz != 0 {
		goto d
	}
	gA = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = gA
	cB = 1
	aF = m.Env.PyTuple_Pack(m, cB, b)
	a = m.M
	if aF == 0 {
		goto aQ
	}
	cC = m.G1
	cD = Fn5116(m, 0, cC+748480, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[58]))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cE {
		cG = cD
		goto aR
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cF
	if cF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aS:
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[58])))
	cG = gC
aR:
	if cG != 0 {
		goto B
	}
aQ:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD == 0 {
		goto B
	}
	d = 1
	e = cB
	goto a
aL:
	gm = m.G1
	*(*int32)(unsafe.Add(a, uint32(gm+953860+a8+140))) = ba
	co = bt + ck
	cp = bu + 1
	if cp != 79 {
		a8 = a8 + 4
		bt = co
		bu = cp
		goto aK
	}
	goto aO
i:
	bO = 0
	bP = 1
	fQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fQ {
		d = bO
		e = bP
		goto a
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fR
	if fR == 0 {
		fU = bO
		fV = bP
		goto z
	}
	d = bO
	e = bP
	goto a
d:
	fP = 1
	d = fP
	e = fP
	goto a
B:
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE != 0 {
		goto d
	}
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[59])))
	if gG == 0 {
		goto aT
	}
	by = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	gI = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[60])))
	gJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[61])))
	gK = m.Env.PyObject_SetAttr(m, gH, gI, gJ)
	a = m.M
	if gK < 0 {
		goto d
	}
aT:
	bz = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bz == 0 {
		goto d
	}
	gL = m.G1
	gM = m.Env.PyDict_GetItemString(m, bz, gL+30803)
	a = m.M
	if gM != 0 {
		goto aU
	}
	cH = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[43])))
	gO = m.Env.PyDict_SetItemString(m, bz, cH+30803, gN)
	a = m.M
	if gO < 0 {
		goto d
	}
aU:
	gP = Fn5117(m)
	a = m.M
	if gP < 0 {
		goto d
	}
	gQ = Fn5118(m)
	a = m.M
	if gQ < 0 {
		goto d
	}
	gR = Fn5119(m)
	a = m.M
	if gR < 0 {
		goto d
	}
	gS = Fn5120(m)
	a = m.M
	if gS < 0 {
		goto d
	}
	O = 1
	gT = Fn5121(m)
	a = m.M
	if !(0 <= gT) {
		d = O
		e = 1
		goto a
	}
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[62])))
	bb = 0
	aq = Fn5122(m, gV, bb, bb, bb, bb)
	a = m.M
	if aq == 0 {
		d = O
		e = 3
		goto a
	}
	cI = 0
	cJ = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[44])))
	gX = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[62])))
	gY = m.Env.PyDict_SetItem(m, gW, gX, aq)
	a = m.M
	if cI <= gY {
		goto aV
	}
	aZ = aq
	a0 = 3
	a1 = cI
k:
	f = aZ
	g = a0
	h = a1
	i = 0
b:
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fD {
		goto C
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fE
	if fE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	a2 = 0
	if i == a2 {
		bJ = g
		bK = h
		bL = a2
		bM = a2
		goto aW
	}
	q = g
	r = h
	s = a2
	n = i
	t = a2
c:
	fF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fF {
		goto D
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fG
	if fG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	bJ = q
	bK = r
	bL = s
	bM = t
aW:
	bN = 0
	if bK == bN {
		ak = bJ
		al = bN
		am = bL
		an = bM
		goto m
	}
	u = bJ
	v = bK
	w = bN
	x = bL
	y = bM
e:
	fH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fH {
		ak = u
		al = w
		am = x
		an = y
		goto m
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fI
	if fI != 0 {
		ak = u
		al = w
		am = x
		an = y
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ak = u
	al = w
	am = x
	an = y
m:
	if an == 0 {
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fJ {
		goto n
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fK
	if fK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	if am == 0 {
		goto o
	}
	fL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fL {
		goto o
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fM
	if fM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	if al == 0 {
		d = O
		e = ak
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fN {
		d = O
		e = ak
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fO
	if fO != 0 {
		d = O
		e = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = O
	e = ak
	goto a
aV:
	cK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cK {
		goto E
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cL
	if cL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	cM = m.G1
	kl = *(*int64)(unsafe.Add(a, uint32(cM)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kl
	bA = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[64])))
	D = Fn5122(m, gZ, b+48, 2, bA, bA)
	a = m.M
	if D == 0 {
		d = O
		e = 4
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[65])))
	bc = 4
	cP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[63])))
	ar = Fn5123(m, D, cP)
	a = m.M
	if ar == 0 {
		aZ = D
		a0 = bc
		a1 = bA
		goto k
	}
	cQ = 0
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[44])))
	g2 = m.Env.PyDict_SetItem(m, g1, cP, ar)
	a = m.M
	if g2 < cQ {
		f = D
		g = bc
		h = cQ
		i = ar
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cR {
		goto F
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cS
	if cS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
F:
	as = Fn5123(m, D, cO)
	a = m.M
	if as == 0 {
		aX = D
		aY = bc
		goto j
	}
	cT = 0
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[44])))
	g5 = m.Env.PyDict_SetItem(m, g4, cO, as)
	a = m.M
	if g5 < cT {
		f = D
		g = bc
		h = cT
		i = as
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		goto G
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cV
	if cV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	cW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cX
	if cX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	aG = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g9
	bB = 0
	ha = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[70])))
	j = Fn5122(m, ha, b+48, 4, bB, bB)
	a = m.M
	if j != 0 {
		goto aX
	}
	d = O
	e = 5
	goto a
j:
	aZ = aX
	a0 = aY
	a1 = 0
	goto k
aX:
	bd = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[69])))
	cZ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[68])))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[67])))
	P = 5
	c1 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[66])))
	at = Fn5123(m, j, c1)
	a = m.M
	if at == 0 {
		aZ = j
		a0 = P
		a1 = bB
		goto k
	}
	c2 = 0
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[44])))
	hd = m.Env.PyDict_SetItem(m, hc, c1, at)
	a = m.M
	if hd < c2 {
		f = j
		g = P
		h = c2
		i = at
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
I:
	au = Fn5123(m, j, c0)
	a = m.M
	if au == 0 {
		aX = j
		aY = P
		goto j
	}
	c5 = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[44])))
	hg = m.Env.PyDict_SetItem(m, hf, c0, au)
	a = m.M
	if hg < c5 {
		f = j
		g = P
		h = c5
		i = au
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	av = Fn5123(m, j, cZ)
	a = m.M
	if av == 0 {
		aX = j
		aY = P
		goto j
	}
	c8 = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[44])))
	hj = m.Env.PyDict_SetItem(m, hi, cZ, av)
	a = m.M
	if hj < c8 {
		f = j
		g = P
		h = c8
		i = av
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = da
	if da != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	aw = Fn5123(m, j, cY)
	a = m.M
	if aw == 0 {
		aX = j
		aY = P
		goto j
	}
	db = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[44])))
	hm = m.Env.PyDict_SetItem(m, hl, cY, aw)
	a = m.M
	if hm < db {
		f = j
		g = P
		h = db
		i = aw
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
L:
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < de {
		goto M
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = df
	if df != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	bC = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[72])))
	dg = 1
	hp = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[73])))
	X = Fn5122(m, ho, b+48, dg, hp, dg)
	a = m.M
	if X == 0 {
		d = 1
		e = 7
		goto a
	}
	dh = 7
	hq = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[71])))
	ax = Fn5123(m, X, di)
	a = m.M
	if ax == 0 {
		aX = X
		aY = dh
		goto j
	}
	dj = 0
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[44])))
	ht = m.Env.PyDict_SetItem(m, hs, di, ax)
	a = m.M
	if ht < dj {
		f = X
		g = dh
		h = dj
		i = ax
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dl
	if dl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	dm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dm {
		goto O
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dn
	if dn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[62])))
	Q = Fn5124(m, hv)
	a = m.M
	if Q == 0 {
		d = 1
		e = 9
		goto a
	}
	hw = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[74])))
	hx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dp == 0 {
		goto aY
	}
	hy = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, Q, do)
	a = m.M
	Y = hy
aZ:
	if Y != 0 {
		goto a0
	}
	aZ = Q
	a0 = 9
	a1 = 0
	goto k
aY:
	hz = m.Env.PyObject_GetAttr(m, Q, do)
	a = m.M
	Y = hz
	goto aZ
a0:
	dq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dq {
		goto P
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dr
	if dr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	bD = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[75])))
	hC = m.Env.PyObject_RichCompare(m, Y, hB, bD)
	a = m.M
	ds = Fn5125(m, hC)
	a = m.M
	if bD <= ds {
		goto a1
	}
	K = 9
	L = bD
	N = Y
g:
	ez = 0
	q = K
	r = L
	s = ez
	n = N
	t = ez
	goto c
h:
	fC = 0
	u = T
	v = U
	w = V
	x = fC
	y = fC
	goto e
Q:
	T = fB
	U = c
	V = 0
	goto h
R:
	T = 61
	U = c
	V = 0
	goto h
a2:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto a3
	}
	u = af
	v = c
	w = E
	x = eN
	y = 0
	goto e
S:
	eQ = 0
	u = eO
	v = c
	w = eQ
	x = eP
	y = eQ
	goto e
a4:
	eA = 0
	eB = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[76])))
	iY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[77])))
	iZ = m.Env.PyDict_SetItem(m, C, iX, iY)
	a = m.M
	if iZ < eA {
		q = bf
		r = c
		s = eA
		n = J
		t = C
		goto c
	}
	eC = 0
	eD = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[78])))
	i1 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[77])))
	i2 = m.Env.PyDict_SetItem(m, C, i0, i1)
	a = m.M
	if i2 < eC {
		q = bf
		r = c
		s = eC
		n = J
		t = C
		goto c
	}
	bH = 0
	aQ = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[79])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[80])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[44])))
	i6 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[81])))
	ad = Fn5127(m, aQ+748432, bH, i3, i4, i5, i6)
	a = m.M
	if ad == bH {
		q = bf
		r = c
		s = bH
		n = J
		t = C
		goto c
	}
	i7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = C
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
	if aR == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = Fn5126(m, J, b+52, -2147483647)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eE {
		goto T
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eF
	if eF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	eG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eG {
		goto U
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eH
	if eH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	if ae == 0 {
		goto R
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i9 = m.G9
	ja = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[82])))
	if i8 != i9 {
		goto a5
	}
	jb = m.Env.PyDict_SetItem(m, c, eI, ae)
	a = m.M
	eJ = jb
a6:
	eK = 0
	if eK <= eJ {
		goto a7
	}
	f = ae
	g = 61
	h = c
	i = eK
	goto b
a1:
	dt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dt {
		goto V
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = du
	if du != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	if ds == 0 {
		goto l
	}
	dv = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hD
	bE = 0
	hE = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[84])))
	Z = Fn5122(m, hE, b+48, 1, bE, bE)
	a = m.M
	if Z != 0 {
		goto a8
	}
	d = 1
	e = 10
	goto a
l:
	dC = 12
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[67])))
	aH = Fn5124(m, hK)
	a = m.M
	if aH != 0 {
		goto a9
	}
	d = 1
	e = dC
	goto a
a8:
	hF = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[83])))
	ay = Fn5123(m, Z, dw)
	a = m.M
	if ay == 0 {
		K = 10
		L = bE
		N = Z
		goto g
	}
	dx = 0
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[44])))
	hI = m.Env.PyDict_SetItem(m, hH, dw, ay)
	a = m.M
	if !(dx <= hI) {
		f = ay
		g = 10
		h = dx
		i = Z
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
W:
	dA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dA {
		goto l
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dB
	if dB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto l
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hM
	az = Fn5126(m, aH, b+52, -2147483647)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dD {
		goto X
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dE
	if dE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
X:
	if az == 0 {
		d = 1
		e = dC
		goto a
	}
	dF = 0
	dG = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[44])))
	hO = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[77])))
	hP = m.Env.PyDict_SetItem(m, hN, hO, az)
	a = m.M
	if !(dF <= hP) {
		K = 12
		L = dF
		N = az
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dH {
		goto Y
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dI
	if dI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Y:
	dJ = 13
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[67])))
	aI = Fn5124(m, hR)
	a = m.M
	if aI == 0 {
		d = 1
		e = dJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hT
	aA = Fn5126(m, aI, b+52, -2147483647)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dK {
		goto Z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dL
	if dL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	if aA == 0 {
		d = 1
		e = dJ
		goto a
	}
	dM = 0
	dN = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[44])))
	hV = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[85])))
	hW = m.Env.PyDict_SetItem(m, hU, hV, aA)
	a = m.M
	if !(dM <= hW) {
		K = 13
		L = dM
		N = aA
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		goto aa
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dP
	if dP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aa:
	dQ = 14
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[83])))
	aJ = Fn5124(m, hY)
	a = m.M
	if aJ == 0 {
		d = 1
		e = dQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h0
	aB = Fn5126(m, aJ, b+52, -2147483647)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dR {
		goto ab
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dS
	if dS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ab:
	if aB == 0 {
		d = 1
		e = dQ
		goto a
	}
	dT = 0
	dU = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[44])))
	h2 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[86])))
	h3 = m.Env.PyDict_SetItem(m, h1, h2, aB)
	a = m.M
	if !(dT <= h3) {
		K = 14
		L = dT
		N = aB
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dV {
		goto ac
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW
	if dW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ac:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		d = 1
		e = 17
		goto a
	}
	dX = 0
	dY = 17
	dZ = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[78])))
	h5 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[66])))
	h6 = m.Env.PyDict_SetItem(m, F, h4, h5)
	a = m.M
	if h6 < dX {
		K = dY
		L = dX
		N = F
		goto g
	}
	d0 = 0
	aK = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[87])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[80])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[44])))
	ia = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[88])))
	R = Fn5127(m, aK+748384, d0, h7, h8, h9, ia)
	a = m.M
	if R == 0 {
		d1 = 0
		q = dY
		r = d1
		s = d1
		n = F
		t = d0
		goto c
	}
	ib = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = F
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aL + 1
	if aL == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	d2 = 0
	d3 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[44])))
	id = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[87])))
	ie = m.Env.PyDict_SetItem(m, ic, id, R)
	a = m.M
	if !(d2 <= ie) {
		T = 17
		U = R
		V = d2
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d4 {
		goto ad
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d5
	if d5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ad:
	bF = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[89])))
	ih = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[80])))
	ii = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[90])))
	k = Fn5128(m, ig, ih, ii)
	a = m.M
	if k == 0 {
		d = 1
		e = 22
		goto a
	}
	d6 = 0
	z = m.Env.PyList_New(m, d6)
	a = m.M
	if z == 0 {
		T = 22
		U = k
		V = d6
		goto h
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		K = 29
		L = k
		N = z
		goto g
	}
	d7 = 29
	d8 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[78])))
	ik = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[91])))
	il = m.Env.PyDict_SetItem(m, G, ij, ik)
	a = m.M
	if il < 0 {
		f = G
		g = d7
		h = k
		i = z
		goto b
	}
	aM = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[92])))
	in = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[80])))
	io = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[44])))
	ip = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[93])))
	H = Fn5127(m, aM+748400, 2, im, in, io, ip)
	a = m.M
	if H == 0 {
		f = G
		g = d7
		h = k
		i = z
		goto b
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	ir = m.Env.PyList_Append(m, z, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = G
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aN + 1
	if aN == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	aa = Fn5129(m, H)
	a = m.M
	if aa == 0 {
		q = 29
		r = k
		s = 0
		n = z
		t = H
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d9 {
		goto ae
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ea
	if ea != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	is = *(*int32)(unsafe.Add(a, uint32(k)+4))
	it = m.G9
	iu = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[94])))
	if is != it {
		goto ba
	}
	iv = m.Env.PyDict_SetItem(m, k, eb, aa)
	a = m.M
	ec = iv
bb:
	if 0 <= ec {
		goto bc
	}
	f = aa
	g = 29
	h = k
	i = z
	goto b
ba:
	iw = m.Env.PyObject_SetItem(m, k, eb, aa)
	a = m.M
	ec = iw
	goto bb
bc:
	ed = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ed {
		goto af
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ee
	if ee != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
af:
	ef = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[89])))
	iy = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[47])))
	S = Fn5130(m, ix, iy, k)
	a = m.M
	if S == 0 {
		K = 22
		L = k
		N = z
		goto g
	}
	iz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	Fn5131(m, z, S)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eg {
		goto ag
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eh
	if eh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	ei = 0
	ej = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[44])))
	iB = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[89])))
	iC = m.Env.PyDict_SetItem(m, iA, iB, S)
	a = m.M
	if !(ei <= iC) {
		f = S
		g = 22
		h = k
		i = ei
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ek {
		goto ah
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = el
	if el != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto ai
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = en
	if en != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	bG = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[95])))
	iE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[80])))
	iF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[96])))
	c = Fn5128(m, iD, iE, iF)
	a = m.M
	if c == 0 {
		d = 1
		e = 45
		goto a
	}
	be = 48
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		fB = be
		goto Q
	}
	eo = 0
	ep = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[78])))
	iH = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[97])))
	iI = m.Env.PyDict_SetItem(m, I, iG, iH)
	a = m.M
	if !(eo <= iI) {
		u = be
		v = c
		w = eo
		x = 0
		y = I
		goto e
	}
	eq = 0
	aO = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[98])))
	iK = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[80])))
	iL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[44])))
	iM = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[99])))
	ab = Fn5127(m, aO+748416, eq, iJ, iK, iL, iM)
	a = m.M
	if ab == 0 {
		u = be
		v = c
		w = eq
		x = 0
		y = I
		goto e
	}
	iN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = I
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = Fn5126(m, iP, b+52, -2147483647)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < es {
		goto aj
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = et
	if et != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	if ac == 0 {
		eO = be
		eP = er
		goto S
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iR = m.G9
	iS = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[101])))
	if iQ != iR {
		goto bd
	}
	iT = m.Env.PyDict_SetItem(m, c, eu, ac)
	a = m.M
	ev = iT
be:
	ew = 0
	if ew <= ev {
		goto bf
	}
	f = ac
	g = 48
	h = c
	i = ew
	goto b
bd:
	iU = m.Env.PyObject_SetItem(m, c, eu, ac)
	a = m.M
	ev = iU
	goto be
bf:
	ex = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ex {
		goto ak
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ey
	if ey != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[69])))
	J = Fn5124(m, iW)
	a = m.M
	if J == 0 {
		goto R
	}
	bf = 61
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto a4
	}
	K = bf
	L = c
	N = J
	goto g
a5:
	jc = m.Env.PyObject_SetItem(m, c, eI, ae)
	a = m.M
	eJ = jc
	goto a6
a7:
	eL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eL {
		goto al
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eM
	if eM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	eN = 0
	af = 64
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[69])))
	E = Fn5124(m, je)
	a = m.M
	if E != 0 {
		goto a2
	}
	eO = af
	eP = eN
	goto S
a3:
	eR = 0
	eS = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[76])))
	jg = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[77])))
	jh = m.Env.PyDict_SetItem(m, p, jf, jg)
	a = m.M
	if !(eR <= jh) {
		u = af
		v = c
		w = E
		x = p
		y = eR
		goto e
	}
	eT = 0
	eU = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[102])))
	jj = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[85])))
	jk = m.Env.PyDict_SetItem(m, p, ji, jj)
	a = m.M
	if !(eT <= jk) {
		u = af
		v = c
		w = E
		x = p
		y = eT
		goto e
	}
	eV = 0
	eW = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[78])))
	jm = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[103])))
	jn = m.Env.PyDict_SetItem(m, p, jl, jm)
	a = m.M
	if !(eV <= jn) {
		u = af
		v = c
		w = E
		x = p
		y = eV
		goto e
	}
	eX = 0
	aS = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[79])))
	jp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[80])))
	jq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[44])))
	jr = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[104])))
	ag = Fn5127(m, aS+748448, eX, jo, jp, jq, jr)
	a = m.M
	if ag == 0 {
		u = af
		v = c
		w = E
		x = p
		y = eX
		goto e
	}
	js = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = p
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
	if aT == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	ah = Fn5126(m, E, b+52, -2147483647)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eY {
		goto am
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eZ
	if eZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
am:
	e0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e0 {
		goto an
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e1
	if e1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	if ah == 0 {
		fB = af
		goto Q
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ju = m.G9
	jv = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[82])))
	if jt != ju {
		goto bg
	}
	jw = m.Env.PyDict_SetItem(m, c, e2, ah)
	a = m.M
	e3 = jw
bh:
	e4 = 0
	if e4 <= e3 {
		goto bi
	}
	f = ah
	g = 64
	h = c
	i = e4
	goto b
bg:
	jx = m.Env.PyObject_SetItem(m, c, e2, ah)
	a = m.M
	e3 = jx
	goto bh
bi:
	e5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e5 {
		goto ao
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e6
	if e6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	bI = 0
	e7 = 67
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[68])))
	A = Fn5124(m, jz)
	a = m.M
	if A == bI {
		T = e7
		U = c
		V = bI
		goto h
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		u = e7
		v = c
		w = bI
		x = 0
		y = A
		goto e
	}
	e8 = 0
	aU = 67
	e9 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[76])))
	jB = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[66])))
	jC = m.Env.PyDict_SetItem(m, l, jA, jB)
	a = m.M
	if jC < e8 {
		q = aU
		r = c
		s = e8
		n = l
		t = A
		goto c
	}
	fa = 0
	fb = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[102])))
	jE = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[105])))
	jF = m.Env.PyDict_SetItem(m, l, jD, jE)
	a = m.M
	if jF < fa {
		q = aU
		r = c
		s = fa
		n = l
		t = A
		goto c
	}
	fc = 0
	fd = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[78])))
	jH = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[105])))
	jI = m.Env.PyDict_SetItem(m, l, jG, jH)
	a = m.M
	if jI < fc {
		q = aU
		r = c
		s = fc
		n = l
		t = A
		goto c
	}
	aV = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[79])))
	jK = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[80])))
	jL = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[44])))
	jM = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[106])))
	B = Fn5127(m, aV+748464, 0, jJ, jK, jL, jM)
	a = m.M
	if B == 0 {
		q = aU
		r = c
		s = 0
		n = l
		t = A
		goto c
	}
	jN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[107])))
	fe = 0
	ff = m.Env.PyObject_CallObject(m, jP, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = ff
	if ff == fe {
		q = aU
		r = c
		s = B
		n = l
		t = A
		goto c
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[86])))
	fg = Fn5124(m, jR)
	a = m.M
	if fg == 0 {
		q = 68
		r = c
		s = B
		n = l
		t = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = l
	jS = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(jS)+8)) = fg
	jT = m.G2
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = jT + 3204
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aW + 1
	if aW == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	ai = Fn5126(m, A, b+52, -2147483647)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fh {
		goto ap
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fi
	if fi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fj {
		goto aq
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fk
	if fk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	if ai == 0 {
		T = 67
		U = c
		V = 0
		goto h
	}
	jU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jV = m.G9
	jW = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[82])))
	if jU != jV {
		goto bj
	}
	jX = m.Env.PyDict_SetItem(m, c, fl, ai)
	a = m.M
	fm = jX
bk:
	fn = 0
	if fn <= fm {
		goto bl
	}
	f = ai
	g = 67
	h = c
	i = fn
	goto b
bj:
	jY = m.Env.PyObject_SetItem(m, c, fl, ai)
	a = m.M
	fm = jY
	goto bk
bl:
	fo = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fo {
		goto ar
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fp
	if fp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ar:
	fq = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[95])))
	j0 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[47])))
	aj = Fn5130(m, jZ, j0, c)
	a = m.M
	if aj == 0 {
		T = 45
		U = c
		V = 0
		goto h
	}
	j1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	fr = 0
	fs = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[44])))
	j3 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[95])))
	j4 = m.Env.PyDict_SetItem(m, j2, j3, aj)
	a = m.M
	if !(fr <= j4) {
		f = aj
		g = 45
		h = c
		i = fr
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ft {
		goto as
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fu
	if fu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
as:
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fv {
		goto at
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fw
	if fw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		goto d
	}
	fx = 0
	fy = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[44])))
	j6 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[108])))
	j7 = m.Env.PyDict_SetItem(m, j5, j6, aC)
	a = m.M
	if !(fx <= j7) {
		T = 1
		U = aC
		V = fx
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fz {
		goto f
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fA
	if fA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto f
ay:
	kf = m.Env.PyErr_Occurred(m)
	a = m.M
	if kf != 0 {
		goto f
	}
	kg = m.G1
	kh = m.G3
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	m.Env.PyErr_SetString(m, ki, kg+30798)
	a = m.M
	goto f
aA:
	f0 = 0
	goto aB
}
func Fn6457(m *base.Module, l0 int32) int32 {
	a := m.M
	var gK, b, gL, cv, gM, gN, gO, cw, cx, bk, bN, cy, cz, cA, cB, cC int32
	var cD, bO, gP, gQ, gR, gS, bP, cE, bQ, cF, gT, cG, bR, gU, cH, gV int32
	var cI, cJ, cK, cL, cM, cN, cO, bS, n, aY, cP, cQ, bT, gW, gX, av int32
	var bl, N, gY, gZ, cR, cS, g0, cT, cU, bU, aZ, g1, g2, bV, bm, bW int32
	var bX, bn, bo, bY, bp, bZ, b0, g3, g4, cV, cW, bq, g5, br, cX, cY int32
	var g6, cZ, c0, g7, a0, c1, g8, c2, g9, c3, ha, c4, hb, c5, c6, c7 int32
	var b1, b2, b3, hc, hd, he, c8, hf, c9, hg, da, hh, db, a1, dc, dd int32
	var de, df, hi, hj, dg, hk, hl, hm, hn, b4, ho, hp, hq, hr, b5, hs int32
	var ht, dh, hu, hv, C, b6, hw, hx, l, hy, hz, hA, di, aw, dj, dk int32
	var hB, hC, hD, dl, dm, bs, hE, hF, ax, dn, hG, hH, hI, do, dp, b7 int32
	var hJ, hK, hL, s, dq, dr, bt, ds, ay, dt, hM, hN, hO, du, dv, az int32
	var dw, hP, hQ, hR, dx, dy, dz, dA, b8, hS, f, bu, dB, dC, dD, H int32
	var dE, aA, dF, hT, hU, hV, dG, dH, aB, dI, hW, hX, hY, dJ, dK, aC int32
	var dL, hZ, h0, h1, dM, dN, aD, dO, h2, h3, h4, dP, dQ, dR, dS, b9 int32
	var h5, h6, h7, t, dT, dU, bv, dV, aE, dW, h8, h9, ia, dX, dY, aF int32
	var dZ, ib, ic, id, d0, d1, d2, d3, ie, ig, I, ih, d4, ii, d5, ij int32
	var ik, O, d6, d7, bw, il, im, in, d8, d9, ea, eb, io, ip, P, iq int32
	var ec, aG, ed, ir, is, it, ee, ef, eg, eh, ei, iu, iv, Q, iw, ej int32
	var aH, ek, ix, iy, iz, el, em, en, eo, ep, eq, iA, iB, a2, er, iC int32
	var iD, aI, es, et, bx, eu, iE, iF, iG, ev, ew, q, ex, iH, iI, u int32
	var by, iJ, ey, iK, iL, e, bz, D, ca, ez, iM, iN, iO, a3, iP, iQ int32
	var iR, iS, E, iT, a4, iU, iV, iW, eA, iX, iY, eB, eC, eD, eE, cb int32
	var F, iZ, i0, r, k, eF, eG, i1, i2, i3, eH, eI, i4, i5, i6, eJ int32
	var eK, i7, i8, i9, cc, eL, ja, jb, jc, a5, jd, je, jf, jg, R, jh int32
	var a6, eM, S, eN, eO, eP, eQ, ji, jj, jk, eR, jl, jm, eS, eT, eU int32
	var eV, eW, J, jn, jo, v, eX, o, eY, eZ, jp, jq, jr, e0, e1, js int32
	var jt, ju, cd, e2, jv, jw, jx, a7, jy, jz, jA, jB, T, jC, a8, e3 int32
	var U, e4, e5, e6, e7, jD, jE, jF, e8, jG, jH, e9, fa, fb, fc, ce int32
	var K, jI, jJ, w, p, fd, fe, jK, jL, jM, ff, fg, jN, jO, jP, cf int32
	var fh, jQ, jR, jS, a9, jT, jU, jV, jW, V, jX, ba, fi, W, fj, fk int32
	var fl, fm, jY, jZ, j0, fn, j1, j2, fo, fp, fq, fr, cg, bb, j3, j4 int32
	var X, x, fs, ft, j5, j6, j7, fu, fv, j8, j9, ka, ch, fw, kb, kc int32
	var kd, bc, ke, kf, kg, kh, Y, ki, bd, fx, Z, fy, fz, fA, fB, kj int32
	var kk, kl, fC, km, kn, fD, fE, fF, fG, ci, aJ, ko, kp, L, G, cj int32
	var fH, kq, kr, ks, be, kt, ku, kv, kw, aa, kx, bf, fI, ab, fJ, fK int32
	var fL, fM, ky, kz, kA, fN, kB, kC, fO, fP, fQ, fR, fS, fT, kD, kE int32
	var ac, kF, fU, fV, kG, kH, kI, fW, fX, fY, fZ, f0, f1, f2, f3, aK int32
	var f4, f5, kJ, kK, kL, f6, f7, bA, f8, f9, ga, gb, gc, gd, bB, bC int32
	var ge, ad, ae, af, ck, cl, cm, cn, aL, aM, aN, aO, gf, ag, co, g int32
	var h, i, j, gg, ah, ai, aj, ak, bD, al, am, y, z, A, B, bg int32
	var bh, bi, bj, aP, an, aQ, aR, aS, aT, aU, aV, aW, aX, gh, gi, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, gj, gk, ao, ap, aq, ar, as, at, au int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, cp, cq, gz int32
	var gA, kM, kN, kO, cr, cs, gB, gC, gD, gE, c, d, kP, gF, kQ, kR int32
	var ct, gG, bM, kS, gH, gI, kT, kU, kV, kW, kX, kY, gJ, cu int32
	var kZ, k0 int64
	_, _, _, _, _, _, _, _ = gT, iT, jh, jC, jX, ki, kx, kF
	gK = m.G0
	b = gK - 256
	m.G0 = b
	gL = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[109])))
	if cv == 0 {
		goto aB
	}
	if cv != l0 {
		goto aC
	}
	cu = 0
D:
	m.G0 = b + 256
	return cu
aB:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cw + 1
aD:
	cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[109]))) = l0
	bk = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[110]))) = bk
	bN = 0
	if bk != 0 {
		goto aE
	}
	c = bN
	d = 1
a:
	kP = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[109])))
	if gF == 0 {
		goto aF
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[110])))
	if c^1|base.B2i32(kR == 0) != 0 {
		bM = gF
		goto aG
	}
	ct = m.G1
	Fn6470(m, ct+62667, d, ct+2550)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[109])))
	if gG == 0 {
		goto d
	}
	bM = gG
aG:
	kS = m.G1
	*(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[109]))) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gH {
		goto d
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gI
	if gI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
d:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[109])))
	if kY != 0 {
		goto aH
	}
	gJ = -1
aI:
	cu = gJ
	goto D
aC:
	gM = m.G1
	gN = m.G6
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	m.Env.PyErr_SetString(m, gO, gM+123456)
	a = m.M
	cu = -1
	goto D
aE:
	cy = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cy {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cy + 1
aJ:
	cz = m.G1
	cA = m.Env.PyImport_AddModuleRef(m, cz+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[111]))) = cA
	if cA == 0 {
		c = bN
		d = 1
		goto a
	}
	cB = m.G1
	cC = m.Env.PyImport_AddModuleRef(m, cB+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[112]))) = cC
	if cC == 0 {
		c = bN
		d = 1
		goto a
	}
	cD = 0
	bO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[109])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[111])))
	gR = m.Env.PyObject_SetAttrString(m, gP, bO+106005, gQ)
	a = m.M
	if !(cD <= gR) {
		c = cD
		d = 1
		goto a
	}
	gS = m.G7
	bP = *(*int32)(unsafe.Add(a, uint32(gS)))
	if bP&-65536 == 51314688 {
		goto aK
	}
	cE = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bP) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bP)>>(uint(cE)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bQ + 62672
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bQ + 61814
	cF = b + 48
	gT = m.Env.PyOS_snprintf(m, cF, int32(200), bQ+92658, b+cE)
	a = m.M
	cG = 1
	bR = 0
	gU = m.Env.PyErr_WarnEx(m, bR, cF, cG)
	a = m.M
	if gU < bR {
		c = bR
		d = cG
		goto a
	}
aK:
	cH = 0
	gV = m.G1
	cI = m.Env.PyTuple_New(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[113]))) = cI
	if cI == 0 {
		c = cH
		d = 1
		goto a
	}
	cJ = 0
	cK = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, cK+125401, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[114]))) = cL
	if cL == 0 {
		c = cJ
		d = 1
		goto a
	}
	cM = 0
	cN = m.G1
	cO = m.Env.PyUnicode_FromStringAndSize(m, cN+125401, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[115]))) = cO
	if cO == 0 {
		c = cM
		d = 1
		goto a
	}
	bS = 0
	n = m.Env.PyBytes_FromStringAndSize(m, bS, int32(1041))
	a = m.M
	if n == bS {
		c = bS
		d = 1
		goto a
	}
	aY = n + 16
	cP = 0
	cQ = cP
	bT = cP
aL:
	gW = m.G1
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW+388400+bT))))
	av = cQ
	bl = gX | 65280
	N = bT + 1
aM:
	if bl&1 == 0 {
		goto aN
	}
	gY = m.G1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY+388400+N))))
	*(*uint8)(unsafe.Add(a, uint32(aY+av))) = uint8(gZ)
	cR = 1
	bn = av + cR
	bo = N + cR
aO:
	if 1041 <= uint32(bn) {
		goto aP
	}
	if bl&512 == 0 {
		cQ = bn
		bT = bo
		goto aL
	}
	av = bn
	bl = int32(uint32(bl) >> 1)
	N = bo
	goto aM
aP:
	if bo != 709 {
		goto aQ
	}
	bY = 0
	bp = bY
	bZ = bY
	b0 = bY
aR:
	g3 = m.G1
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3+388112+bp))))
	cV = g4 & 127
	cW = 0
	bq = m.Env.PyUnicode_DecodeUTF8(m, aY+bZ, cV, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	if bq == cW {
		br = bq
		goto E
	}
	if uint32(b0) < 13 {
		br = bq
		goto E
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	br = g5
E:
	if br != 0 {
		goto aS
	}
	cX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cX {
		goto F
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cY
	if cY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	c = 0
	d = 1
	goto a
aN:
	cS = N + 2
	g0 = m.G1
	cT = g0 + 388400 + N
	cU = int32(*(*int8)(unsafe.Add(a, uint32(cT))))
	bU = cU & 255
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(cT+1))))
	if cU <= -1 {
		goto aT
	}
	bV = cS
	bm = aZ
	bW = bU
G:
	bX = bm + 3
	if bX == 0 {
		goto aU
	}
	base.MemoryCopy(m, aY+av, aY+(av-(bW+bm))+-3, bX)
aU:
	bn = bX + av
	bo = bV
	goto aO
aT:
	if !(base.I32_extend8_s(aZ) < 0) {
		bV = cS
		bm = aZ & 31
		bW = aZ<<2&384 + bU
		goto G
	}
	g1 = m.G1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1+388400+N+2))))
	bV = N + 3
	bm = g2
	bW = aZ<<7&16256 + bU
	goto G
H:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = gD
	d = gE
	goto a
aQ:
	kM = m.G1
	kN = m.G6
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	m.Env.PyErr_SetString(m, kO, kM+90949)
	a = m.M
	cr = 0
	cs = 1
	gB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gB {
		c = cr
		d = cs
		goto a
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gC
	if gC != 0 {
		c = cr
		d = cs
		goto a
	}
	gD = cr
	gE = cs
	goto H
aV:
	g7 = m.G1
	a0 = aY + cZ
	c1 = m.Env.PyBytes_FromStringAndSize(m, a0, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[116]))) = c1
	if c1 == 0 {
		goto k
	}
	g8 = m.G1
	c2 = m.Env.PyBytes_FromStringAndSize(m, a0+5, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[117]))) = c2
	if c2 == 0 {
		goto k
	}
	g9 = m.G1
	c3 = m.Env.PyBytes_FromStringAndSize(m, a0+15, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[118]))) = c3
	if c3 == 0 {
		goto k
	}
	ha = m.G1
	c4 = m.Env.PyBytes_FromStringAndSize(m, a0+31, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[119]))) = c4
	if c4 == 0 {
		goto k
	}
	hb = m.G1
	c5 = m.Env.PyBytes_FromStringAndSize(m, a0+44, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[120]))) = c5
	if c5 == 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c6 {
		goto I
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c7
	if c7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	b1 = 112
aW:
	b2 = 0
	b3 = 1
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc+962292+b1)))
	he = m.Env.PyObject_Hash(m, hd)
	a = m.M
	if he == -1 {
		c = b2
		d = b3
		goto a
	}
	c8 = b1 + 4
	if c8 != 420 {
		b1 = c8
		goto aW
	}
	hf = m.G1
	c9 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[121]))) = c9
	if c9 == 0 {
		c = b2
		d = b3
		goto a
	}
	hg = m.G1
	da = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[122]))) = da
	if da == 0 {
		c = b2
		d = b3
		goto a
	}
	hh = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hh
	db = 1
	a1 = m.Env.PyTuple_Pack(m, db, b)
	a = m.M
	if a1 == 0 {
		goto aX
	}
	dc = m.G1
	dd = Fn6458(m, 0, dc+773424, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[123]))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < de {
		dg = dd
		goto aY
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = df
	if df != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aZ:
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[123])))
	dg = hj
aY:
	if dg != 0 {
		goto J
	}
aX:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto J
	}
	c = 1
	d = db
	goto a
aS:
	g6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g6+962292+bp+112))) = br
	cZ = bZ + cV
	c0 = b0 + 1
	if c0 != 72 {
		bp = bp + 4
		bZ = cZ
		b0 = c0
		goto aR
	}
	goto aV
k:
	cp = 0
	cq = 1
	gz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gz {
		c = cp
		d = cq
		goto a
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gA
	if gA == 0 {
		gD = cp
		gE = cq
		goto H
	}
	c = cp
	d = cq
	goto a
J:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl != 0 {
		goto e
	}
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[124])))
	if hn == 0 {
		goto a0
	}
	b4 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[109])))
	hp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[125])))
	hq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[126])))
	hr = m.Env.PyObject_SetAttr(m, ho, hp, hq)
	a = m.M
	if hr < 0 {
		goto e
	}
a0:
	b5 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b5 == 0 {
		goto e
	}
	hs = m.G1
	ht = m.Env.PyDict_GetItemString(m, b5, hs+62672)
	a = m.M
	if ht != 0 {
		goto a1
	}
	dh = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[109])))
	hv = m.Env.PyDict_SetItemString(m, b5, dh+62672, hu)
	a = m.M
	if hv < 0 {
		goto e
	}
a1:
	C = m.G1
	b6 = m.G9
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[127]))) = b6
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[128]))) = b6
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129]))) = b6
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130]))) = C + 962684
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[131]))) = C + 962636
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[132]))) = C + 962628
	hw = Fn6459(m)
	a = m.M
	if hw < 0 {
		goto e
	}
	hx = Fn6460(m)
	a = m.M
	if hx < 0 {
		goto e
	}
	l = 1
	hy = Fn6461(m)
	a = m.M
	if 0 <= hy {
		goto a2
	}
	c = l
	d = 1
	goto a
e:
	gy = 1
	c = gy
	d = gy
	goto a
a2:
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[133])))
	di = 0
	aw = Fn6462(m, hA, di, di)
	a = m.M
	if aw == 0 {
		c = l
		d = 3
		goto a
	}
	dj = 0
	dk = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[110])))
	hC = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[133])))
	hD = m.Env.PyDict_SetItem(m, hB, hC, aw)
	a = m.M
	if dj <= hD {
		goto a3
	}
	bh = aw
	bi = 3
	bj = dj
m:
	aP = 0
	an = bh
	aQ = bi
	aR = aP
	aS = bj
	aT = aP
	aU = aP
	aV = aP
	aW = aP
	aX = aP
n:
	gh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gh {
		goto K
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gi
	if gi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
K:
	if aU == 0 {
		ao = aQ
		ap = aR
		aq = aS
		ar = aT
		as = aV
		at = aW
		au = aX
		goto q
	}
	bE = aQ
	bF = aR
	bG = aS
	bH = aT
	bI = aU
	bJ = aV
	bK = aW
	bL = aX
a4:
	gj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gj {
		ao = bE
		ap = bF
		aq = bG
		ar = bH
		as = bJ
		at = bK
		au = bL
		goto q
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gk
	if gk != 0 {
		ao = bE
		ap = bF
		aq = bG
		ar = bH
		as = bJ
		at = bK
		au = bL
		goto q
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	ao = bE
	ap = bF
	aq = bG
	ar = bH
	as = bJ
	at = bK
	au = bL
q:
	if as == 0 {
		goto r
	}
	gl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gl {
		goto r
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gm
	if gm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
r:
	if at == 0 {
		goto s
	}
	gn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gn {
		goto s
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gp
	if gp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
s:
	if ar == 0 {
		goto t
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gq {
		goto t
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gr
	if gr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	if au == 0 {
		goto u
	}
	gs = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gs {
		goto u
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gt
	if gt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	if ap == 0 {
		goto v
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gu {
		goto v
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gv
	if gv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
v:
	if aq == 0 {
		c = l
		d = ao
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gw {
		c = l
		d = ao
		goto a
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gx
	if gx != 0 {
		c = l
		d = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	c = l
	d = ao
	goto a
a3:
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto L
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm
	if dm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
L:
	bs = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[134])))
	ax = Fn6462(m, hF, bs, bs)
	a = m.M
	if ax == 0 {
		c = l
		d = 4
		goto a
	}
	dn = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[110])))
	hH = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[134])))
	hI = m.Env.PyDict_SetItem(m, hG, hH, ax)
	a = m.M
	if !(0 <= hI) {
		bh = ax
		bi = 4
		bj = bs
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < do {
		goto M
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dp
	if dp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
M:
	b7 = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[137])))
	s = Fn6462(m, hL, b+48, 2)
	a = m.M
	if s == 0 {
		c = l
		d = 5
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[136])))
	bt = 5
	ds = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[135])))
	ay = Fn6463(m, s, ds)
	a = m.M
	if ay == 0 {
		bh = s
		bi = bt
		bj = bs
		goto m
	}
	dt = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[110])))
	hO = m.Env.PyDict_SetItem(m, hN, ds, ay)
	a = m.M
	if hO < dt {
		y = s
		z = bt
		A = dt
		B = ay
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < du {
		goto N
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dv
	if dv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
N:
	az = Fn6463(m, s, dr)
	a = m.M
	if az == 0 {
		al = s
		am = bt
		goto f
	}
	dw = 0
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[110])))
	hR = m.Env.PyDict_SetItem(m, hQ, dr, az)
	a = m.M
	if hR < dw {
		y = s
		z = bt
		A = dw
		B = az
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dx {
		goto O
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dy
	if dy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	dz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dz {
		goto P
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dA
	if dA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	b8 = m.G1
	kZ = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k0
	hS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[140])))
	f = Fn6462(m, hS, b+48, 4)
	a = m.M
	if f != 0 {
		goto a5
	}
	c = l
	d = 6
	goto a
c:
	bg = 0
	an = y
	aQ = z
	aR = bg
	aS = A
	aT = bg
	aU = B
	aV = bg
	aW = bg
	aX = bg
	goto n
f:
	bh = al
	bi = am
	bj = 0
	goto m
a5:
	bu = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[141])))
	dC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[139])))
	dD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[142])))
	H = 6
	dE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[138])))
	aA = Fn6463(m, f, dE)
	a = m.M
	if aA == 0 {
		al = f
		am = H
		goto f
	}
	dF = 0
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[110])))
	hV = m.Env.PyDict_SetItem(m, hU, dE, aA)
	a = m.M
	if hV < dF {
		y = f
		z = H
		A = dF
		B = aA
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dG {
		goto Q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dH
	if dH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Q:
	aB = Fn6463(m, f, dD)
	a = m.M
	if aB == 0 {
		al = f
		am = H
		goto f
	}
	dI = 0
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[110])))
	hY = m.Env.PyDict_SetItem(m, hX, dD, aB)
	a = m.M
	if hY < dI {
		y = f
		z = H
		A = dI
		B = aB
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dJ {
		goto R
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dK
	if dK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	aC = Fn6463(m, f, dC)
	a = m.M
	if aC == 0 {
		al = f
		am = H
		goto f
	}
	dL = 0
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[110])))
	h1 = m.Env.PyDict_SetItem(m, h0, dC, aC)
	a = m.M
	if h1 < dL {
		y = f
		z = H
		A = dL
		B = aC
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dM {
		goto S
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dN
	if dN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
S:
	aD = Fn6463(m, f, dB)
	a = m.M
	if aD == 0 {
		al = f
		am = H
		goto f
	}
	dO = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[110])))
	h4 = m.Env.PyDict_SetItem(m, h3, dB, aD)
	a = m.M
	if h4 < dO {
		y = f
		z = H
		A = dO
		B = aD
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dP {
		goto T
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dQ
	if dQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
T:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto U
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	b9 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[145])))
	t = Fn6462(m, h7, b+48, 2)
	a = m.M
	if t == 0 {
		c = l
		d = 7
		goto a
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[144])))
	bv = 7
	dV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[143])))
	aE = Fn6463(m, t, dV)
	a = m.M
	if aE == 0 {
		al = t
		am = bv
		goto f
	}
	dW = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[110])))
	ia = m.Env.PyDict_SetItem(m, h9, dV, aE)
	a = m.M
	if ia < dW {
		y = t
		z = bv
		A = dW
		B = aE
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dX {
		goto V
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dY
	if dY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
V:
	aF = Fn6463(m, t, dU)
	a = m.M
	if aF == 0 {
		al = t
		am = bv
		goto f
	}
	dZ = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[110])))
	id = m.Env.PyDict_SetItem(m, ic, dU, aF)
	a = m.M
	if id < dZ {
		y = t
		z = bv
		A = dZ
		B = aF
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d0 {
		goto W
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d1
	if d1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	d2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d2 {
		goto X
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d3
	if d3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[133])))
	I = Fn6464(m, ig)
	a = m.M
	if I == 0 {
		c = l
		d = 9
		goto a
	}
	ih = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[146])))
	ii = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if d5 == 0 {
		goto a6
	}
	ij = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, I, d4)
	a = m.M
	O = ij
a7:
	if O != 0 {
		goto a8
	}
	bh = I
	bi = 9
	bj = 0
	goto m
a6:
	ik = m.Env.PyObject_GetAttr(m, I, d4)
	a = m.M
	O = ik
	goto a7
a8:
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto Y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	bw = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[147])))
	in = m.Env.PyObject_RichCompare(m, O, im, int32(5))
	a = m.M
	d8 = Fn6465(m, in)
	a = m.M
	if bw <= d8 {
		goto a9
	}
	ah = 9
	ai = O
	aj = bw
	ak = 0
i:
	bD = 0
	bE = ah
	bF = bD
	bG = bD
	bH = bD
	bI = ai
	bJ = aj
	bK = ak
	bL = bD
	goto a4
a9:
	d9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d9 {
		goto Z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ea
	if ea != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Z:
	if d8 == 0 {
		goto ba
	}
	eb = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[145])))
	P = Fn6462(m, ip, b+48, 1)
	a = m.M
	if P != 0 {
		goto bb
	}
	c = 1
	d = 10
	goto a
l:
	eq = 14
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[144])))
	a2 = Fn6464(m, iB)
	a = m.M
	if a2 == 0 {
		c = l
		d = eq
		goto a
	}
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iD
	aI = Fn6466(m, a2, b+52, -2147483647, er)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < es {
		goto aa
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = et
	if et != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aa:
	if aI == 0 {
		c = l
		d = eq
		goto a
	}
	bx = 0
	eu = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[110])))
	iF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[149])))
	iG = m.Env.PyDict_SetItem(m, iE, iF, aI)
	a = m.M
	if bx <= iG {
		goto bc
	}
	ah = 14
	ai = aI
	aj = 0
	ak = bx
	goto i
ab:
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	goto l
ba:
	ei = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[150])))
	Q = Fn6462(m, iv, b+48, 1)
	a = m.M
	if Q != 0 {
		goto bd
	}
	c = 1
	d = 12
	goto a
bb:
	iq = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[148])))
	aG = Fn6463(m, P, ec)
	a = m.M
	if aG == 0 {
		ah = 10
		ai = P
		aj = bw
		ak = 0
		goto i
	}
	ed = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[110])))
	it = m.Env.PyDict_SetItem(m, is, ec, aG)
	a = m.M
	if !(ed <= it) {
		y = aG
		z = 10
		A = ed
		B = P
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ee {
		goto ac
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ef
	if ef != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ac:
	eg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eg {
		goto l
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eh
	if eh == 0 {
		ep = P
		goto ab
	}
	goto l
bd:
	iw = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[148])))
	aH = Fn6463(m, Q, ej)
	a = m.M
	if aH == 0 {
		ah = 12
		ai = Q
		aj = bw
		ak = 0
		goto i
	}
	ek = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[110])))
	iz = m.Env.PyDict_SetItem(m, iy, ej, aH)
	a = m.M
	if !(ek <= iz) {
		y = aH
		z = 12
		A = ek
		B = Q
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < el {
		goto ad
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = em
	if em != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ad:
	en = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < en {
		goto l
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eo
	if eo != 0 {
		goto l
	}
	ep = Q
	goto ab
bc:
	ev = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ev {
		goto ae
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ew
	if ew != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ae:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = l
		d = 17
		goto a
	}
	ex = 17
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[135])))
	u = Fn6464(m, iI)
	a = m.M
	if u == 0 {
		ah = ex
		ai = q
		aj = 0
		ak = bx
		goto i
	}
	by = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[113])))
	ey = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[151])))
	iK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[152])))
	iL = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[153])))
	e = Fn6467(m, u, iJ, ey, ey, q, iK, iL)
	a = m.M
	if e == 0 {
		ah = ex
		ai = q
		aj = u
		ak = bx
		goto i
	}
	bz = 23
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		ag = bz
		goto g
	}
	ca = 0
	ez = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[154])))
	iN = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[148])))
	iO = m.Env.PyDict_SetItem(m, D, iM, iN)
	a = m.M
	if iO < ca {
		cl = bz
		cm = ca
		cn = D
		goto w
	}
	a3 = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[155])))
	iQ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[152])))
	iR = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[110])))
	iS = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[156])))
	E = Fn6468(m, a3+773328, iP, iQ, iR, iS)
	a = m.M
	if E == 0 {
		cl = bz
		cm = ca
		cn = D
		goto w
	}
	iT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = D
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
	if a4 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	iU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iV = m.G9
	iW = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[157])))
	if iU != iV {
		goto be
	}
	iX = m.Env.PyDict_SetItem(m, e, eA, E)
	a = m.M
	eB = iX
bf:
	eC = 0
	if eB < eC {
		ad = bz
		ae = eC
		af = E
		goto h
	}
	eD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eD {
		goto af
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eE
	if eE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	cb = 0
	F = 26
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[136])))
	r = Fn6464(m, i0)
	a = m.M
	if r == cb {
		bB = F
		bC = cb
		goto o
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		gb = F
		gc = cb
		gd = r
		goto ag
	}
	eF = 0
	eG = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[158])))
	i2 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[159])))
	i3 = m.Env.PyDict_SetItem(m, k, i1, i2)
	a = m.M
	if i3 < eF {
		g = F
		h = k
		i = eF
		j = r
		goto b
	}
	eH = 0
	eI = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[160])))
	i5 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[161])))
	i6 = m.Env.PyDict_SetItem(m, k, i4, i5)
	a = m.M
	if i6 < eH {
		g = F
		h = k
		i = eH
		j = r
		goto b
	}
	eJ = 0
	eK = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[162])))
	i8 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[163])))
	i9 = m.Env.PyDict_SetItem(m, k, i7, i8)
	a = m.M
	if i9 < eJ {
		g = F
		h = k
		i = eJ
		j = r
		goto b
	}
	cc = 0
	eL = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[154])))
	jb = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[164])))
	jc = m.Env.PyDict_SetItem(m, k, ja, jb)
	a = m.M
	if jc < cc {
		g = F
		h = k
		i = cc
		j = r
		goto b
	}
	a5 = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[165])))
	je = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[152])))
	jf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[110])))
	jg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[166])))
	R = Fn6468(m, a5+773344, jd, je, jf, jg)
	a = m.M
	if R == 0 {
		g = F
		h = k
		i = cc
		j = r
		goto b
	}
	jh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = k
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a6 + 1
	if a6 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = Fn6466(m, r, b+52, -2147483647, eM)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eN {
		goto ah
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eO
	if eO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eP {
		goto ai
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if S == 0 {
		ag = F
		goto g
	}
	ji = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jj = m.G9
	jk = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[167])))
	if ji != jj {
		goto bg
	}
	jl = m.Env.PyDict_SetItem(m, e, eR, S)
	a = m.M
	eS = jl
bh:
	eT = 0
	if eS < eT {
		ad = F
		ae = eT
		af = S
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eU {
		goto aj
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eV
	if eV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aj:
	eW = 0
	J = 34
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[136])))
	v = Fn6464(m, jo)
	a = m.M
	if v != 0 {
		goto bi
	}
	eX = 0
	g = J
	h = eW
	i = eX
	j = eX
b:
	gg = 0
	an = e
	aQ = g
	aR = h
	aS = i
	aT = gg
	aU = q
	aV = u
	aW = gg
	aX = j
	goto n
g:
	co = 0
	g = ag
	h = co
	i = co
	j = co
	goto b
j:
	gf = 0
	an = e
	aQ = aL
	aR = aM
	aS = aN
	aT = gf
	aU = q
	aV = u
	aW = aO
	aX = gf
	goto n
w:
	aL = cl
	aM = 0
	aN = cm
	aO = cn
	goto j
be:
	iY = m.Env.PyObject_SetItem(m, e, eA, E)
	a = m.M
	eB = iY
	goto bf
h:
	ck = 0
	an = e
	aQ = ad
	aR = ck
	aS = ae
	aT = af
	aU = q
	aV = u
	aW = ck
	aX = ck
	goto n
o:
	ge = 0
	g = bB
	h = ge
	i = bC
	j = ge
	goto b
ag:
	g = gb
	h = 0
	i = gc
	j = gd
	goto b
bg:
	jm = m.Env.PyObject_SetItem(m, e, eR, S)
	a = m.M
	eS = jm
	goto bh
bi:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		f8 = J
		f9 = eW
		ga = v
		goto ak
	}
	eY = 0
	eZ = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[168])))
	jq = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[169])))
	jr = m.Env.PyDict_SetItem(m, o, jp, jq)
	a = m.M
	if jr < eY {
		aL = J
		aM = eY
		aN = v
		aO = o
		goto j
	}
	e0 = 0
	e1 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[170])))
	jt = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[171])))
	ju = m.Env.PyDict_SetItem(m, o, js, jt)
	a = m.M
	if ju < e0 {
		aL = J
		aM = e0
		aN = v
		aO = o
		goto j
	}
	cd = 0
	e2 = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[154])))
	jw = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[172])))
	jx = m.Env.PyDict_SetItem(m, o, jv, jw)
	a = m.M
	if jx < cd {
		aL = J
		aM = cd
		aN = v
		aO = o
		goto j
	}
	a7 = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[173])))
	jz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[152])))
	jA = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[110])))
	jB = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[174])))
	T = Fn6468(m, a7+773360, jy, jz, jA, jB)
	a = m.M
	if T == 0 {
		aL = J
		aM = cd
		aN = v
		aO = o
		goto j
	}
	jC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = o
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a8 + 1
	if a8 == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	U = Fn6466(m, v, b+52, -2147483647, e3)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e4 {
		goto al
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e5
	if e5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	e6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e6 {
		goto am
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e7
	if e7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	if U == 0 {
		ag = J
		goto g
	}
	jD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jE = m.G9
	jF = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[175])))
	if jD != jE {
		goto bj
	}
	jG = m.Env.PyDict_SetItem(m, e, e8, U)
	a = m.M
	e9 = jG
bk:
	fa = 0
	if e9 < fa {
		ad = J
		ae = fa
		af = U
		goto h
	}
	fb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fb {
		goto an
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fc
	if fc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	ce = 0
	K = 48
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[136])))
	w = Fn6464(m, jJ)
	a = m.M
	if w == ce {
		bB = K
		bC = ce
		goto o
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		f8 = K
		f9 = w
		ga = ce
		goto ak
	}
	fd = 0
	fe = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[168])))
	jL = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[176])))
	jM = m.Env.PyDict_SetItem(m, p, jK, jL)
	a = m.M
	if jM < fd {
		g = K
		h = w
		i = fd
		j = p
		goto b
	}
	ff = 0
	fg = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[170])))
	jO = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[171])))
	jP = m.Env.PyDict_SetItem(m, p, jN, jO)
	a = m.M
	if jP < ff {
		g = K
		h = w
		i = ff
		j = p
		goto b
	}
	cf = 0
	fh = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[154])))
	jR = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[149])))
	jS = m.Env.PyDict_SetItem(m, p, jQ, jR)
	a = m.M
	if jS < cf {
		g = K
		h = w
		i = cf
		j = p
		goto b
	}
	a9 = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[177])))
	jU = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[152])))
	jV = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[110])))
	jW = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[178])))
	V = Fn6468(m, a9+773376, jT, jU, jV, jW)
	a = m.M
	if V == 0 {
		g = K
		h = w
		i = cf
		j = p
		goto b
	}
	jX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = p
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ba + 1
	if ba == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = Fn6466(m, w, b+52, -2147483647, fi)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fj {
		goto ao
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fk
	if fk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ao:
	fl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fl {
		goto ap
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fm
	if fm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	if W == 0 {
		ag = K
		goto g
	}
	jY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jZ = m.G9
	j0 = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[179])))
	if jY != jZ {
		goto bl
	}
	j1 = m.Env.PyDict_SetItem(m, e, fn, W)
	a = m.M
	fo = j1
bm:
	fp = 0
	if fo < fp {
		ad = K
		ae = fp
		af = W
		goto h
	}
	fq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fq {
		goto aq
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fr
	if fr != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	cg = 0
	bb = 62
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[136])))
	X = Fn6464(m, j4)
	a = m.M
	if X == cg {
		bB = bb
		bC = cg
		goto o
	}
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		cl = bb
		cm = cg
		cn = X
		goto w
	}
	fs = 0
	ft = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[180])))
	j6 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[181])))
	j7 = m.Env.PyDict_SetItem(m, x, j5, j6)
	a = m.M
	if j7 < fs {
		bA = fs
		goto p
	}
	fu = 0
	fv = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[170])))
	j9 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[171])))
	ka = m.Env.PyDict_SetItem(m, x, j8, j9)
	a = m.M
	if ka < fu {
		bA = fu
		goto p
	}
	ch = 0
	fw = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[154])))
	kc = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[182])))
	kd = m.Env.PyDict_SetItem(m, x, kb, kc)
	a = m.M
	if kd < ch {
		bA = ch
		goto p
	}
	bc = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[183])))
	kf = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[152])))
	kg = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[110])))
	kh = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[184])))
	Y = Fn6468(m, bc+773392, ke, kf, kg, kh)
	a = m.M
	if Y == 0 {
		bA = ch
		goto p
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = x
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bd + 1
	if bd == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = Fn6466(m, X, b+52, -2147483647, fx)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fy {
		goto ar
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fz
	if fz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	fA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fA {
		goto as
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fB
	if fB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
as:
	if Z == 0 {
		ag = bb
		goto g
	}
	kj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kk = m.G9
	kl = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[185])))
	if kj != kk {
		goto bn
	}
	km = m.Env.PyDict_SetItem(m, e, fC, Z)
	a = m.M
	fD = km
bo:
	fE = 0
	if fD < fE {
		ad = bb
		ae = fE
		af = Z
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fF {
		goto at
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fG
	if fG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	ci = 0
	aJ = 73
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[136])))
	L = Fn6464(m, kp)
	a = m.M
	if L == ci {
		bB = aJ
		bC = ci
		goto o
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		gb = aJ
		gc = ci
		gd = L
		goto ag
	}
	cj = 0
	fH = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[154])))
	kr = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[186])))
	ks = m.Env.PyDict_SetItem(m, G, kq, kr)
	a = m.M
	if ks < cj {
		g = aJ
		h = G
		i = cj
		j = L
		goto b
	}
	be = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[187])))
	ku = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[152])))
	kv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[110])))
	kw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[188])))
	aa = Fn6468(m, be+773408, kt, ku, kv, kw)
	a = m.M
	if aa == 0 {
		g = aJ
		h = G
		i = cj
		j = L
		goto b
	}
	kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = G
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
	if bf == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = Fn6466(m, L, b+52, -2147483647, fI)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fJ {
		goto au
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fK
	if fK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	fL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fL {
		goto av
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fM
	if fM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
av:
	if ab == 0 {
		ag = aJ
		goto g
	}
	ky = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kz = m.G9
	kA = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[189])))
	if ky != kz {
		goto bp
	}
	kB = m.Env.PyDict_SetItem(m, e, fN, ab)
	a = m.M
	fO = kB
bq:
	fP = 0
	if fO < fP {
		ad = aJ
		ae = fP
		af = ab
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fQ {
		goto aw
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fR
	if fR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aw:
	fS = 17
	fT = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[151])))
	kE = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[113])))
	ac = Fn6469(m, u, kD, kE, e, q)
	a = m.M
	if ac == 0 {
		ag = fS
		goto g
	}
	kF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	fU = 0
	fV = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[110])))
	kH = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[151])))
	kI = m.Env.PyDict_SetItem(m, kG, kH, ac)
	a = m.M
	if kI < fU {
		ad = fS
		ae = fU
		af = ac
		goto h
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fW {
		goto ax
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fX
	if fX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ax:
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fY {
		goto ay
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fZ
	if fZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ay:
	f0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f0 {
		goto az
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f1
	if f1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	f2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f2 {
		goto aA
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f3
	if f3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		goto e
	}
	f4 = 0
	f5 = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[110])))
	kK = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[190])))
	kL = m.Env.PyDict_SetItem(m, kJ, kK, aK)
	a = m.M
	if f4 <= kL {
		goto br
	}
	ah = 1
	ai = aK
	aj = f4
	ak = 0
	goto i
ak:
	g = f8
	h = f9
	i = ga
	j = 0
	goto b
bj:
	jH = m.Env.PyObject_SetItem(m, e, e8, U)
	a = m.M
	e9 = jH
	goto bk
bl:
	j2 = m.Env.PyObject_SetItem(m, e, fn, W)
	a = m.M
	fo = j2
	goto bm
p:
	aL = bb
	aM = bA
	aN = x
	aO = X
	goto j
bn:
	kn = m.Env.PyObject_SetItem(m, e, fC, Z)
	a = m.M
	fD = kn
	goto bo
bp:
	kC = m.Env.PyObject_SetItem(m, e, fN, ab)
	a = m.M
	fO = kC
	goto bq
br:
	f6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f6 {
		goto d
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f7
	if f7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto d
aF:
	kT = m.Env.PyErr_Occurred(m)
	a = m.M
	if kT != 0 {
		goto d
	}
	kU = m.G1
	kV = m.G3
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	m.Env.PyErr_SetString(m, kW, kU+62667)
	a = m.M
	goto d
aH:
	gJ = 0
	goto aI
}
func Fn10611(m *base.Module, l0 int32) int32 {
	a := m.M
	var fD, o, fE, bB, fF, fG, fH, bC, bD, aO, a3, bE, bF, bG, bH, bI int32
	var bJ, a4, fI, fJ, fK, fL, a5, bK, a6, bL, fM, bM, a7, fN, bN, fO int32
	var bO, bP, bQ, bR, bS, bT, bU, a8, F, ao, bV, bW, a9, fP, fQ, ai int32
	var aP, ab, fR, fS, bX, bY, fT, bZ, b0, ba, ap, fU, fV, bb, aQ, bc int32
	var bd, aR, aS, be, aT, bf, bg, fW, fX, b1, b2, aU, fY, aV, b3, b4 int32
	var fZ, b5, b6, f0, b7, b8, f1, b9, ca, cb, bh, f2, f3, f4, cc, f5 int32
	var cd, aq, ce, cf, cg, ch, f6, f7, ci, f8, f9, ga, gb, bi, gc, gd int32
	var ge, gf, bj, gg, gh, cj, gi, gj, K, bk, gk, gl, L, gm, bl, gn int32
	var gp, gq, gr, aW, gs, ck, gt, gu, i, gv, gw, cl, cm, cn, gx, gy int32
	var co, bm, cp, ar, gz, gA, gB, gC, N, gD, gE, gF, gG, cq, gH, gI int32
	var cr, cs, ct, cu, cv, as, gJ, gK, gL, gM, O, gN, gO, gP, gQ, cw int32
	var gR, gS, cx, cy, cz, cA, cB, at, gT, gU, gV, gW, P, gX, gY, gZ int32
	var g0, cC, g1, g2, cD, cE, cF, cG, cH, au, g3, g4, g5, g6, Q, g7 int32
	var g8, g9, ha, cI, hb, hc, cJ, cK, cL, cM, cN, hd, he, cO, hf, ac int32
	var hg, cP, cQ, hh, hi, hj, cR, cS, cT, cU, hk, hl, aj, cV, bn, t int32
	var cW, cX, cY, r, cZ, c0, z, aX, bo, c1, hm, hn, l, ho, hp, c2 int32
	var c3, hq, hr, c4, c5, c6, hs, ht, c7, bp, av, hu, hv, hw, hx, R int32
	var hy, hz, hA, hB, c8, hC, hD, c9, da, db, aw, hE, hF, hG, hH, S int32
	var hI, hJ, hK, hL, dc, hM, hN, dd, de, df, hO, hP, ad, hQ, dg, hR int32
	var hS, hT, dh, di, dj, dk, dl, dm, dn, do, hU, hV, ak, u, dp, dq int32
	var dr, aY, p, ds, dt, v, bq, du, hW, hX, j, hY, hZ, dv, dw, h0 int32
	var h1, dx, dy, dz, h2, h3, dA, ax, h4, h5, h6, h7, T, h8, h9, ia int32
	var ib, dB, ic, id, dC, dD, dE, ay, ie, ig, ih, ii, U, ij, ik, il int32
	var im, dF, in, io, dG, dH, dI, az, ip, iq, ir, is, V, it, iu, iv int32
	var iw, dJ, ix, iy, dK, dL, dM, iz, iA, ae, iB, dN, iC, iD, iE, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, iF, iG, al, w, dW, dX, dY, s, dZ int32
	var d0, d1, A, br, d2, iH, iI, n, iJ, iK, d3, d4, iL, iM, d5, d6 int32
	var d7, iN, iO, d8, bs, d9, aA, iP, iQ, iR, iS, W, iT, iU, iV, iW int32
	var ea, iX, iY, eb, ec, ed, ee, aB, iZ, i0, i1, i2, X, i3, i4, i5 int32
	var i6, ef, i7, i8, eg, eh, ei, ej, i9, ja, af, jb, ek, jc, jd, je int32
	var el, em, en, eo, ep, eq, er, es, jf, jg, am, et, eu, y, ev, ew int32
	var ex, q, ey, ez, x, bt, eA, jh, ji, k, eB, jj, jk, eC, eD, jl int32
	var jm, eE, eF, eG, jn, jo, eH, bu, eI, aC, jp, jq, jr, js, Y, jt int32
	var ju, jv, jw, eJ, jx, jy, eK, eL, eM, eN, aD, jz, jA, jB, jC, Z int32
	var jD, jE, jF, jG, eO, jH, jI, eP, eQ, eR, eS, aE, jJ, jK, jL, jM int32
	var aa, jN, jO, jP, jQ, eT, jR, jS, eU, eV, eW, jT, jU, ag, jV, eX int32
	var jW, jX, jY, eY, eZ, e0, e1, e2, e3, e4, e5, aF, jZ, j0, j1, j2 int32
	var ah, j3, e6, e7, j4, j5, j6, e8, e9, an, fa, fb, j7, j8, j9, fc int32
	var fd, fe, ff, fg, fh, aZ, fi, B, C, D, E, c, b, d, e, f int32
	var fj, fk, G, H, I, J, fl, fm, aG, aH, aI, aJ, aK, aL, fn, fo int32
	var aM, aN, a0, a1, fp, fq, fr, bv, bw, fs, ft, ka, kb, kc, bx, by int32
	var fu, fv, fw, fx, g, h, kd, fy, ke, kf, bz, fz, a2, kg, fA, fB int32
	var kh, ki, kj, kk, kl, km, fC, bA int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fM, gD, gN, gX, g7, hg, hy, hI, hQ, h8, ij, it, iB, iT, i3, jb
	_, _, _, _, _ = jt, jD, jN, jV, j3
	fD = m.G0
	o = fD - 256
	m.G0 = o
	fE = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[191])))
	if bB == 0 {
		goto ao
	}
	if bB != l0 {
		goto ap
	}
	bA = 0
k:
	m.G0 = o + 256
	return bA
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bC + 1
aq:
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[191]))) = l0
	aO = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[192]))) = aO
	a3 = 0
	if aO != 0 {
		goto ar
	}
	g = a3
	h = 1
b:
	kd = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[191])))
	if fy == 0 {
		goto as
	}
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[192])))
	if g^1|base.B2i32(kf == 0) != 0 {
		a2 = fy
		goto at
	}
	bz = m.G1
	Fn10622(m, bz+25975, h, bz+1558)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[191])))
	if fz == 0 {
		goto e
	}
	a2 = fz
at:
	kg = m.G1
	*(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[191]))) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fA {
		goto e
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fB
	if fB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
e:
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[191])))
	if km != 0 {
		goto au
	}
	fC = -1
av:
	bA = fC
	goto k
ap:
	fF = m.G1
	fG = m.G6
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	m.Env.PyErr_SetString(m, fH, fF+120996)
	a = m.M
	bA = -1
	goto k
ar:
	bE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bE + 1
aw:
	bF = m.G1
	bG = m.Env.PyImport_AddModuleRef(m, bF+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[193]))) = bG
	if bG == 0 {
		g = a3
		h = 1
		goto b
	}
	bH = m.G1
	bI = m.Env.PyImport_AddModuleRef(m, bH+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[194]))) = bI
	if bI == 0 {
		g = a3
		h = 1
		goto b
	}
	bJ = 0
	a4 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[191])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[193])))
	fK = m.Env.PyObject_SetAttrString(m, fI, a4+106005, fJ)
	a = m.M
	if !(bJ <= fK) {
		g = bJ
		h = 1
		goto b
	}
	fL = m.G7
	a5 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if a5&-65536 == 51314688 {
		goto ax
	}
	bK = 16
	*(*int32)(unsafe.Add(a, uint32(o+32))) = int32(uint32(a5) >> 24)
	*(*int32)(unsafe.Add(a, uint32(o+36))) = int32(uint32(a5)>>(uint(bK)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 64424509443
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = a6 + 25980
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = a6 + 61814
	bL = o + 48
	fM = m.Env.PyOS_snprintf(m, bL, int32(200), a6+92658, o+bK)
	a = m.M
	bM = 1
	a7 = 0
	fN = m.Env.PyErr_WarnEx(m, a7, bL, bM)
	a = m.M
	if fN < a7 {
		g = a7
		h = bM
		goto b
	}
ax:
	bN = 0
	fO = m.G1
	bO = m.Env.PyTuple_New(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[195]))) = bO
	if bO == 0 {
		g = bN
		h = 1
		goto b
	}
	bP = 0
	bQ = m.G1
	bR = m.Env.PyBytes_FromStringAndSize(m, bQ+125401, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[196]))) = bR
	if bR == 0 {
		g = bP
		h = 1
		goto b
	}
	bS = 0
	bT = m.G1
	bU = m.Env.PyUnicode_FromStringAndSize(m, bT+125401, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[197]))) = bU
	if bU == 0 {
		g = bS
		h = 1
		goto b
	}
	a8 = 0
	F = m.Env.PyBytes_FromStringAndSize(m, a8, int32(3237))
	a = m.M
	if F == a8 {
		g = a8
		h = 1
		goto b
	}
	ao = F + 16
	bV = 0
	bW = bV
	a9 = bV
ay:
	fP = m.G1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+500960+a9))))
	ai = bW
	aP = fQ | 65280
	ab = a9 + 1
az:
	if aP&1 == 0 {
		goto aA
	}
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+500960+ab))))
	*(*uint8)(unsafe.Add(a, uint32(ao+ai))) = uint8(fS)
	bX = 1
	aR = ai + bX
	aS = ab + bX
aB:
	if 3237 <= uint32(aR) {
		goto aC
	}
	if aP&512 == 0 {
		bW = aR
		a9 = aS
		goto ay
	}
	ai = aR
	aP = int32(uint32(aP) >> 1)
	ab = aS
	goto az
aC:
	if aS != 1839 {
		goto aD
	}
	be = 0
	aT = be
	bf = be
	bg = be
aE:
	fW = m.G1
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(fW+500656+aT))))
	b1 = fX & 1023
	b2 = 0
	aU = m.Env.PyUnicode_DecodeUTF8(m, ao+bf, b1, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = aU
	if aU == b2 {
		aV = aU
		goto l
	}
	if uint32(bg) < 8 {
		aV = aU
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, o+48)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(o)+48))
	aV = fY
l:
	if aV != 0 {
		goto aF
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	g = 0
	h = 1
	goto b
aA:
	bY = ab + 2
	fT = m.G1
	bZ = fT + 500960 + ab
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	ba = b0 & 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+1))))
	if b0 <= -1 {
		goto aG
	}
	bb = bY
	aQ = ap
	bc = ba
m:
	bd = aQ + 3
	if bd == 0 {
		goto aH
	}
	base.MemoryCopy(m, ao+ai, ao+(ai-(bc+aQ))+-3, bd)
aH:
	aR = bd + ai
	aS = bb
	goto aB
aG:
	if !(base.I32_extend8_s(ap) < 0) {
		bb = bY
		aQ = ap & 31
		bc = ap<<2&384 + ba
		goto m
	}
	fU = m.G1
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+500960+ab+2))))
	bb = ab + 3
	aQ = fV
	bc = ap<<7&16256 + ba
	goto m
n:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	g = fw
	h = fx
	goto b
aD:
	ka = m.G1
	kb = m.G6
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	m.Env.PyErr_SetString(m, kc, ka+90949)
	a = m.M
	bx = 0
	by = 1
	fu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fu {
		g = bx
		h = by
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fv
	if fv != 0 {
		g = bx
		h = by
		goto b
	}
	fw = bx
	fx = by
	goto n
aI:
	f0 = m.G1
	b7 = ao + b5
	b8 = m.Env.PyBytes_FromStringAndSize(m, b7, int32(122))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[198]))) = b8
	if b8 == 0 {
		goto o
	}
	f1 = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, b7+122, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[199]))) = b9
	if b9 == 0 {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	bh = 148
aJ:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+993364+bh)))
	f4 = m.Env.PyObject_Hash(m, f3)
	a = m.M
	if f4 == -1 {
		goto h
	}
	cc = bh + 4
	if cc != 456 {
		bh = cc
		goto aJ
	}
	f5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(o))) = f5
	cd = 1
	aq = m.Env.PyTuple_Pack(m, cd, o)
	a = m.M
	if aq == 0 {
		goto aK
	}
	ce = m.G1
	cf = Fn10612(m, 0, ce+847984, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[200]))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cg {
		ci = cf
		goto aL
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ch
	if ch != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aM:
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[200])))
	ci = f7
aL:
	if ci != 0 {
		goto q
	}
aK:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto q
	}
	g = 1
	h = cd
	goto b
aF:
	fZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fZ+993364+aT+148))) = aV
	b5 = bf + b1
	b6 = bg + 1
	if b6 != 75 {
		aT = aT + 4
		bf = b5
		bg = b6
		goto aE
	}
	goto aI
o:
	bv = 0
	bw = 1
	fs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fs {
		g = bv
		h = bw
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ft
	if ft == 0 {
		fw = bv
		fx = bw
		goto n
	}
	g = bv
	h = bw
	goto b
q:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 != 0 {
		goto f
	}
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[201])))
	if gb == 0 {
		goto aN
	}
	bi = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[191])))
	gd = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[202])))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[203])))
	gf = m.Env.PyObject_SetAttr(m, gc, gd, ge)
	a = m.M
	if gf < 0 {
		goto f
	}
aN:
	bj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bj == 0 {
		goto f
	}
	gg = m.G1
	gh = m.Env.PyDict_GetItemString(m, bj, gg+25980)
	a = m.M
	if gh != 0 {
		goto aO
	}
	cj = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[191])))
	gj = m.Env.PyDict_SetItemString(m, bj, cj+25980, gi)
	a = m.M
	if gj < 0 {
		goto f
	}
aO:
	K = m.G1
	bk = m.G9
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[204]))) = bk
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[205]))) = bk
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[206]))) = bk
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[207]))) = K + 993808
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[208]))) = K + 993776
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[209]))) = K + 993756
	gk = Fn10613(m)
	a = m.M
	if gk < 0 {
		goto f
	}
	gl = Fn10614(m)
	a = m.M
	if gl < 0 {
		goto f
	}
	L = 1
	gm = Fn10615(m)
	a = m.M
	if 0 <= gm {
		goto aP
	}
	g = L
	h = 1
	goto b
f:
	fr = 1
	g = fr
	h = fr
	goto b
aP:
	bl = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[192])))
	gp = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[210])))
	gq = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[211])))
	gr = m.Env.PyDict_SetItem(m, gn, gp, gq)
	a = m.M
	if !(0 <= gr) {
		g = L
		h = 3
		goto b
	}
	aW = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[195])))
	ck = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[212])))
	gt = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[213])))
	gu = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[214])))
	i = Fn10616(m, 0, gs, ck, ck, gt, gu)
	a = m.M
	if i == 0 {
		g = L
		h = 9
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gw = m.G9
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[195])))
	cn = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[215])))
	if gv != gw {
		goto aQ
	}
	gx = m.Env.PyDict_SetItem(m, i, cn, cm)
	a = m.M
	co = gx
aR:
	bm = 0
	if bm <= co {
		goto aS
	}
	B = 19
	C = i
	D = 0
	E = bm
c:
	c = B
	b = C
	d = D
	e = E
	f = 0
a:
	fj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fj {
		goto r
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fk
	if fk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if e == 0 {
		aG = c
		aH = d
		aI = f
		goto i
	}
	G = c
	H = d
	I = e
	J = f
d:
	fl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fl {
		aG = G
		aH = H
		aI = J
		goto i
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fm
	if fm != 0 {
		aG = G
		aH = H
		aI = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aG = G
	aH = H
	aI = J
i:
	if aH == 0 {
		aM = aG
		aN = aI
		goto j
	}
	aJ = aG
	aK = aH
	aL = aI
s:
	fn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fn {
		aM = aJ
		aN = aL
		goto j
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fo
	if fo != 0 {
		aM = aJ
		aN = aL
		goto j
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	aM = aJ
	aN = aL
j:
	if aN == 0 {
		g = L
		h = aM
		goto b
	}
	a0 = aM
	a1 = aN
aT:
	fp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fp {
		g = L
		h = a0
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fq
	if fq != 0 {
		g = L
		h = a0
		goto b
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	g = L
	h = a0
	goto b
aQ:
	gy = m.Env.PyObject_SetItem(m, i, cn, cm)
	a = m.M
	co = gy
	goto aR
aS:
	cp = 21
	ar = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[216])))
	gA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[213])))
	gB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[192])))
	gC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[217])))
	N = Fn10617(m, ar+847744, gz, gA, gB, gC)
	a = m.M
	if N == 0 {
		B = cp
		C = i
		D = 0
		E = bm
		goto c
	}
	gD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gF = m.G9
	gG = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[218])))
	if gE != gF {
		goto aU
	}
	gH = m.Env.PyDict_SetItem(m, i, cq, N)
	a = m.M
	cr = gH
aV:
	cs = 0
	if cs <= cr {
		goto aW
	}
	B = cp
	C = i
	D = cs
	E = N
	goto c
aU:
	gI = m.Env.PyObject_SetItem(m, i, cq, N)
	a = m.M
	cr = gI
	goto aV
aW:
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto t
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	cv = 29
	as = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[219])))
	gK = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[213])))
	gL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[192])))
	gM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[220])))
	O = Fn10617(m, as+847760, gJ, gK, gL, gM)
	a = m.M
	if O == 0 {
		aZ = cv
		goto g
	}
	gN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gP = m.G9
	gQ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[221])))
	if gO != gP {
		goto aX
	}
	gR = m.Env.PyDict_SetItem(m, i, cw, O)
	a = m.M
	cx = gR
aY:
	cy = 0
	if cx < cy {
		B = cv
		C = i
		D = cy
		E = O
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cz {
		goto u
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cA
	if cA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
u:
	cB = 37
	at = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[222])))
	gU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[213])))
	gV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[192])))
	gW = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[223])))
	P = Fn10617(m, at+847776, gT, gU, gV, gW)
	a = m.M
	if P == 0 {
		aZ = cB
		goto g
	}
	gX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gZ = m.G9
	g0 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[224])))
	if gY != gZ {
		goto aZ
	}
	g1 = m.Env.PyDict_SetItem(m, i, cC, P)
	a = m.M
	cD = g1
a0:
	cE = 0
	if cD < cE {
		B = cB
		C = i
		D = cE
		E = P
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cF {
		goto v
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cG
	if cG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	cH = 59
	au = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[225])))
	g4 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[213])))
	g5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[192])))
	g6 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[226])))
	Q = Fn10617(m, au+847792, g3, g4, g5, g6)
	a = m.M
	if Q == 0 {
		aZ = cH
		goto g
	}
	g7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g9 = m.G9
	ha = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[227])))
	if g8 != g9 {
		goto a1
	}
	hb = m.Env.PyDict_SetItem(m, i, cI, Q)
	a = m.M
	cJ = hb
a2:
	cK = 0
	if cJ < cK {
		B = cH
		C = i
		D = cK
		E = Q
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cL {
		goto w
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cM
	if cM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	cN = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[195])))
	he = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[212])))
	cO = 9
	hf = m.G8
	ac = Fn10618(m, hf, he, hd, i)
	a = m.M
	if ac == 0 {
		aZ = cO
		goto g
	}
	hg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	cP = 0
	cQ = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[192])))
	hi = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[212])))
	hj = m.Env.PyDict_SetItem(m, hh, hi, ac)
	a = m.M
	if hj < cP {
		B = cO
		C = i
		D = cP
		E = ac
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cR {
		goto x
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS
	if cS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto y
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[212])))
	aj = Fn10619(m, hl)
	a = m.M
	if aj != 0 {
		goto a3
	}
	g = L
	h = 66
	goto b
g:
	fi = 0
	B = aZ
	C = i
	D = fi
	E = fi
	goto c
aX:
	gS = m.Env.PyObject_SetItem(m, i, cw, O)
	a = m.M
	cx = gS
	goto aY
aZ:
	g2 = m.Env.PyObject_SetItem(m, i, cC, P)
	a = m.M
	cD = g2
	goto a0
a1:
	hc = m.Env.PyObject_SetItem(m, i, cI, Q)
	a = m.M
	cJ = hc
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = aj
	cV = 66
	bn = 0
	t = m.Env.PyTuple_FromArray(m, o+48, int32(1))
	a = m.M
	if t == bn {
		fe = cV
		ff = aj
		fg = bn
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	cY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cY {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cY + 1
a4:
	r = Fn10620(m, t)
	a = m.M
	if r != 0 {
		goto a5
	}
	c = cV
	b = t
	d = 0
	e = t
	f = bn
	goto a
z:
	fh = 0
	c = fe
	b = ff
	d = fh
	e = fh
	f = fg
	goto a
a5:
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	z = Fn10621(m, r)
	a = m.M
	if z == 0 {
		G = 66
		H = r
		I = t
		J = 0
		goto d
	}
	aX = 66
	bo = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[228])))
	hm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[213])))
	hn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[229])))
	l = Fn10616(m, z, r, c1, c1, hm, hn)
	a = m.M
	if l == 0 {
		B = aX
		C = z
		D = r
		E = t
		goto c
	}
	if r == t {
		goto a6
	}
	ho = m.G1
	hp = m.Env.PyDict_SetItemString(m, l, ho+106098, t)
	a = m.M
	if hp < 0 {
		c = aX
		b = z
		d = r
		e = t
		f = l
		goto a
	}
a6:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	hq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hr = m.G9
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[195])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[215])))
	if hq != hr {
		goto a7
	}
	hs = m.Env.PyDict_SetItem(m, l, c6, c5)
	a = m.M
	c7 = hs
a8:
	bp = 0
	if bp <= c7 {
		goto a9
	}
	c = 92
	b = z
	d = r
	e = bp
	f = l
	goto a
a7:
	ht = m.Env.PyObject_SetItem(m, l, c6, c5)
	a = m.M
	c7 = ht
	goto a8
a9:
	av = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[230])))
	hv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[213])))
	hw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[192])))
	hx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[231])))
	R = Fn10617(m, av+847808, hu, hv, hw, hx)
	a = m.M
	if R == 0 {
		c = 94
		b = z
		d = r
		e = bp
		f = l
		goto a
	}
	hy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hA = m.G9
	hB = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[232])))
	if hz != hA {
		goto ba
	}
	hC = m.Env.PyDict_SetItem(m, l, c8, R)
	a = m.M
	c9 = hC
bb:
	if 0 <= c9 {
		goto bc
	}
	c = 94
	b = z
	d = r
	e = R
	f = l
	goto a
ba:
	hD = m.Env.PyObject_SetItem(m, l, c8, R)
	a = m.M
	c9 = hD
	goto bb
bc:
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < da {
		goto D
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = db
	if db != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	aw = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[233])))
	hF = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[213])))
	hG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[192])))
	hH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[234])))
	S = Fn10617(m, aw+847824, hE, hF, hG, hH)
	a = m.M
	if S == 0 {
		c = 100
		b = z
		d = r
		e = 0
		f = l
		goto a
	}
	hI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hK = m.G9
	hL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[235])))
	if hJ != hK {
		goto bd
	}
	hM = m.Env.PyDict_SetItem(m, l, dc, S)
	a = m.M
	dd = hM
be:
	if 0 <= dd {
		goto bf
	}
	c = 100
	b = z
	d = r
	e = S
	f = l
	goto a
bd:
	hN = m.Env.PyObject_SetItem(m, l, dc, S)
	a = m.M
	dd = hN
	goto be
bf:
	de = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < de {
		goto E
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = df
	if df != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[228])))
	ad = Fn10618(m, z, hP, r, l)
	a = m.M
	if ad == 0 {
		c = aX
		b = z
		d = r
		e = 0
		f = l
		goto a
	}
	hQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	dg = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[192])))
	hS = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[228])))
	hT = m.Env.PyDict_SetItem(m, hR, hS, ad)
	a = m.M
	if hT < 0 {
		c = aX
		b = z
		d = r
		e = ad
		f = l
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dh {
		goto F
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = di
	if di != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
F:
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dj {
		goto G
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dk
	if dk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto H
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dn {
		goto I
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = do
	if do != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[212])))
	ak = Fn10619(m, hV)
	a = m.M
	if ak == 0 {
		g = 1
		h = 109
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = ak
	u = m.Env.PyTuple_FromArray(m, o+48, int32(1))
	a = m.M
	if u == 0 {
		aJ = 109
		aK = ak
		aL = 0
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto J
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dr + 1
bg:
	aY = 109
	p = Fn10620(m, u)
	a = m.M
	if p == 0 {
		B = aY
		C = u
		D = u
		E = 0
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ds {
		goto K
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dt
	if dt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	v = Fn10621(m, p)
	a = m.M
	if v == 0 {
		fe = aY
		ff = u
		fg = p
		goto z
	}
	bq = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[236])))
	hW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[213])))
	hX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[237])))
	j = Fn10616(m, v, p, du, du, hW, hX)
	a = m.M
	if j == 0 {
		c = aY
		b = u
		d = v
		e = 0
		f = p
		goto a
	}
	if p == u {
		goto bh
	}
	hY = m.G1
	hZ = m.Env.PyDict_SetItemString(m, j, hY+106098, u)
	a = m.M
	if hZ < 0 {
		c = aY
		b = u
		d = v
		e = j
		f = p
		goto a
	}
bh:
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dv {
		goto L
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dw
	if dw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h1 = m.G9
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[195])))
	dz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[215])))
	if h0 != h1 {
		goto bi
	}
	h2 = m.Env.PyDict_SetItem(m, j, dz, dy)
	a = m.M
	dA = h2
bj:
	if 0 <= dA {
		goto bk
	}
	G = 133
	H = v
	I = j
	J = p
	goto d
bi:
	h3 = m.Env.PyObject_SetItem(m, j, dz, dy)
	a = m.M
	dA = h3
	goto bj
bk:
	ax = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[238])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[213])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[192])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[239])))
	T = Fn10617(m, ax+847840, h4, h5, h6, h7)
	a = m.M
	if T == 0 {
		G = 135
		H = v
		I = j
		J = p
		goto d
	}
	h8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ia = m.G9
	ib = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[240])))
	if h9 != ia {
		goto bl
	}
	ic = m.Env.PyDict_SetItem(m, j, dB, T)
	a = m.M
	dC = ic
bm:
	if 0 <= dC {
		goto bn
	}
	c = 135
	b = T
	d = v
	e = j
	f = p
	goto a
bl:
	id = m.Env.PyObject_SetItem(m, j, dB, T)
	a = m.M
	dC = id
	goto bm
bn:
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dD {
		goto M
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dE
	if dE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
M:
	ay = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[241])))
	ig = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[213])))
	ih = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[192])))
	ii = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[242])))
	U = Fn10617(m, ay+847856, ie, ig, ih, ii)
	a = m.M
	if U == 0 {
		G = 146
		H = v
		I = j
		J = p
		goto d
	}
	ij = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(j)+4))
	il = m.G9
	im = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[243])))
	if ik != il {
		goto bo
	}
	in = m.Env.PyDict_SetItem(m, j, dF, U)
	a = m.M
	dG = in
bp:
	if 0 <= dG {
		goto bq
	}
	c = 146
	b = U
	d = v
	e = j
	f = p
	goto a
bo:
	io = m.Env.PyObject_SetItem(m, j, dF, U)
	a = m.M
	dG = io
	goto bp
bq:
	dH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dH {
		goto N
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dI
	if dI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	az = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[244])))
	iq = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[213])))
	ir = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[192])))
	is = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[245])))
	V = Fn10617(m, az+847872, ip, iq, ir, is)
	a = m.M
	if V == 0 {
		G = 153
		H = v
		I = j
		J = p
		goto d
	}
	it = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iv = m.G9
	iw = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[235])))
	if iu != iv {
		goto br
	}
	ix = m.Env.PyDict_SetItem(m, j, dJ, V)
	a = m.M
	dK = ix
bs:
	if 0 <= dK {
		goto bt
	}
	c = 153
	b = V
	d = v
	e = j
	f = p
	goto a
br:
	iy = m.Env.PyObject_SetItem(m, j, dJ, V)
	a = m.M
	dK = iy
	goto bs
bt:
	dL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dL {
		goto O
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dM
	if dM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
O:
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[236])))
	ae = Fn10618(m, v, iA, p, j)
	a = m.M
	if ae == 0 {
		G = 109
		H = v
		I = j
		J = p
		goto d
	}
	iB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	dN = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[192])))
	iD = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[236])))
	iE = m.Env.PyDict_SetItem(m, iC, iD, ae)
	a = m.M
	if !(0 <= iE) {
		c = 109
		b = ae
		d = v
		e = j
		f = p
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dO {
		goto P
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dP
	if dP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
P:
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	dS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dS {
		goto R
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dT
	if dT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dU {
		goto S
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dV
	if dV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[212])))
	al = Fn10619(m, iG)
	a = m.M
	if al == 0 {
		g = 1
		h = 162
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = al
	w = m.Env.PyTuple_FromArray(m, o+48, int32(1))
	a = m.M
	if w == 0 {
		a0 = 162
		a1 = al
		goto aT
	}
	dW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dW {
		goto T
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dX
	if dX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	dY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dY {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dY + 1
bu:
	s = Fn10620(m, w)
	a = m.M
	if s == 0 {
		aJ = 162
		aK = w
		aL = w
		goto s
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto U
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	d1 = 162
	A = Fn10621(m, s)
	a = m.M
	if A == 0 {
		G = d1
		H = w
		I = s
		J = 0
		goto d
	}
	br = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[246])))
	iH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[213])))
	iI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[247])))
	n = Fn10616(m, A, s, d2, d2, iH, iI)
	a = m.M
	if n == 0 {
		G = d1
		H = w
		I = s
		J = A
		goto d
	}
	if s == w {
		goto bv
	}
	iJ = m.G1
	iK = m.Env.PyDict_SetItemString(m, n, iJ+106098, w)
	a = m.M
	if !(0 <= iK) {
		c = 162
		b = n
		d = w
		e = s
		f = A
		goto a
	}
bv:
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto V
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d4
	if d4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	iL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iM = m.G9
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[195])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[215])))
	if iL != iM {
		goto bw
	}
	iN = m.Env.PyDict_SetItem(m, n, d7, d6)
	a = m.M
	d8 = iN
bx:
	bs = 0
	if bs <= d8 {
		goto by
	}
	c = 165
	b = n
	d = bs
	e = s
	f = A
	goto a
bw:
	iO = m.Env.PyObject_SetItem(m, n, d7, d6)
	a = m.M
	d8 = iO
	goto bx
by:
	d9 = 167
	aA = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[248])))
	iQ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[213])))
	iR = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[192])))
	iS = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[249])))
	W = Fn10617(m, aA+847888, iP, iQ, iR, iS)
	a = m.M
	if W == 0 {
		c = d9
		b = n
		d = bs
		e = s
		f = A
		goto a
	}
	iT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iV = m.G9
	iW = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[250])))
	if iU != iV {
		goto bz
	}
	iX = m.Env.PyDict_SetItem(m, n, ea, W)
	a = m.M
	eb = iX
bA:
	if 0 <= eb {
		goto bB
	}
	c = d9
	b = n
	d = W
	e = s
	f = A
	goto a
bz:
	iY = m.Env.PyObject_SetItem(m, n, ea, W)
	a = m.M
	eb = iY
	goto bA
bB:
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto W
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	ee = 170
	aB = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[251])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[213])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[192])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[252])))
	X = Fn10617(m, aB+847904, iZ, i0, i1, i2)
	a = m.M
	if X == 0 {
		c = ee
		b = n
		d = 0
		e = s
		f = A
		goto a
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i5 = m.G9
	i6 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[253])))
	if i4 != i5 {
		goto bC
	}
	i7 = m.Env.PyDict_SetItem(m, n, ef, X)
	a = m.M
	eg = i7
bD:
	if eg < 0 {
		c = ee
		b = n
		d = X
		e = s
		f = A
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eh {
		goto X
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ei
	if ei != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	ej = 162
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[246])))
	af = Fn10618(m, A, ja, s, n)
	a = m.M
	if af != 0 {
		goto bE
	}
	c = ej
	b = n
	d = 0
	e = s
	f = A
	goto a
bC:
	i8 = m.Env.PyObject_SetItem(m, n, ef, X)
	a = m.M
	eg = i8
	goto bD
bE:
	jb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	ek = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[192])))
	jd = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[246])))
	je = m.Env.PyDict_SetItem(m, jc, jd, af)
	a = m.M
	if je < 0 {
		c = ej
		b = n
		d = af
		e = s
		f = A
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		goto Y
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = em
	if em != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Y:
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < en {
		goto Z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eo
	if eo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto aa
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eq
	if eq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	er = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < er {
		goto ab
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = es
	if es != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[212])))
	am = Fn10619(m, jg)
	a = m.M
	if am == 0 {
		g = 1
		h = 177
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = am
	et = 177
	eu = 0
	y = m.Env.PyTuple_FromArray(m, o+48, int32(1))
	a = m.M
	if y == 0 {
		G = et
		H = eu
		I = am
		J = 0
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ev {
		goto ac
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ew
	if ew != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	ex = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ex {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ex + 1
bF:
	q = Fn10620(m, y)
	a = m.M
	if q == 0 {
		G = et
		H = eu
		I = y
		J = y
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ey {
		goto ad
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ez
	if ez != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	x = Fn10621(m, q)
	a = m.M
	if x != 0 {
		goto bG
	}
	eB = 0
bH:
	c = 177
	b = q
	d = 0
	e = eB
	f = y
	goto a
bI:
	if q == y {
		goto ae
	}
	jj = m.G1
	jk = m.Env.PyDict_SetItemString(m, k, jj+106098, y)
	a = m.M
	if 0 <= jk {
		goto ae
	}
	c = 177
	b = q
	d = k
	e = x
	f = y
	goto a
bG:
	bt = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[254])))
	jh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[213])))
	ji = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[255])))
	k = Fn10616(m, x, q, eA, eA, jh, ji)
	a = m.M
	if k != 0 {
		goto bI
	}
	eB = x
	goto bH
ae:
	eC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eC {
		goto af
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eD
	if eD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	jl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jm = m.G9
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[195])))
	eG = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[215])))
	if jl != jm {
		goto bJ
	}
	jn = m.Env.PyDict_SetItem(m, k, eG, eF)
	a = m.M
	eH = jn
bK:
	bu = 0
	if bu <= eH {
		goto bL
	}
	c = 180
	b = q
	d = k
	e = x
	f = bu
	goto a
bJ:
	jo = m.Env.PyObject_SetItem(m, k, eG, eF)
	a = m.M
	eH = jo
	goto bK
bL:
	eI = 182
	aC = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[256])))
	jq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[213])))
	jr = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[192])))
	js = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[257])))
	Y = Fn10617(m, aC+847920, jp, jq, jr, js)
	a = m.M
	if Y == 0 {
		c = eI
		b = q
		d = k
		e = x
		f = bu
		goto a
	}
	jt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jv = m.G9
	jw = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[258])))
	if ju != jv {
		goto bM
	}
	jx = m.Env.PyDict_SetItem(m, k, eJ, Y)
	a = m.M
	eK = jx
bN:
	if 0 <= eK {
		goto bO
	}
	c = eI
	b = q
	d = k
	e = x
	f = Y
	goto a
bM:
	jy = m.Env.PyObject_SetItem(m, k, eJ, Y)
	a = m.M
	eK = jy
	goto bN
bO:
	eL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eL {
		goto ag
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eM
	if eM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	eN = 189
	aD = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[259])))
	jA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[213])))
	jB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[192])))
	jC = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[260])))
	Z = Fn10617(m, aD+847936, jz, jA, jB, jC)
	a = m.M
	if Z == 0 {
		B = eN
		C = q
		D = k
		E = x
		goto c
	}
	jD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jF = m.G9
	jG = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[261])))
	if jE != jF {
		goto bP
	}
	jH = m.Env.PyDict_SetItem(m, k, eO, Z)
	a = m.M
	eP = jH
bQ:
	if eP < 0 {
		c = eN
		b = q
		d = k
		e = x
		f = Z
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eQ {
		goto ah
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eR
	if eR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ah:
	eS = 196
	aE = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[262])))
	jK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[213])))
	jL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[192])))
	jM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[263])))
	aa = Fn10617(m, aE+847952, jJ, jK, jL, jM)
	a = m.M
	if aa == 0 {
		B = eS
		C = q
		D = k
		E = x
		goto c
	}
	jN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jP = m.G9
	jQ = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[264])))
	if jO != jP {
		goto bR
	}
	jR = m.Env.PyDict_SetItem(m, k, eT, aa)
	a = m.M
	eU = jR
bS:
	if eU < 0 {
		c = eS
		b = q
		d = k
		e = x
		f = aa
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eV {
		goto ai
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eW
	if eW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ai:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[254])))
	ag = Fn10618(m, x, jU, q, k)
	a = m.M
	if ag != 0 {
		goto bT
	}
	c = 177
	b = q
	d = k
	e = x
	f = 0
	goto a
bP:
	jI = m.Env.PyObject_SetItem(m, k, eO, Z)
	a = m.M
	eP = jI
	goto bQ
bR:
	jS = m.Env.PyObject_SetItem(m, k, eT, aa)
	a = m.M
	eU = jS
	goto bS
bT:
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	eX = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[192])))
	jX = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[254])))
	jY = m.Env.PyDict_SetItem(m, jW, jX, ag)
	a = m.M
	if !(0 <= jY) {
		c = 177
		b = q
		d = k
		e = x
		f = ag
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eZ
	if eZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aj:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	e4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e4 {
		goto am
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e5
	if e5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	aF = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[265])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[213])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[192])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[266])))
	ah = Fn10617(m, aF+847968, jZ, j0, j1, j2)
	a = m.M
	if ah == 0 {
		g = 1
		h = 200
		goto b
	}
	j3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	e6 = 0
	e7 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[192])))
	j5 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[265])))
	j6 = m.Env.PyDict_SetItem(m, j4, j5, ah)
	a = m.M
	if !(e6 <= j6) {
		B = 200
		C = ah
		D = 0
		E = e6
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e8 {
		goto an
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e9
	if e9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
an:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		goto f
	}
	fa = 0
	fb = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[192])))
	j8 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[267])))
	j9 = m.Env.PyDict_SetItem(m, j7, j8, an)
	a = m.M
	if !(fa <= j9) {
		B = 1
		C = an
		D = 0
		E = fa
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fc {
		goto e
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fd
	if fd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto e
as:
	kh = m.Env.PyErr_Occurred(m)
	a = m.M
	if kh != 0 {
		goto e
	}
	ki = m.G1
	kj = m.G3
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	m.Env.PyErr_SetString(m, kk, ki+25975)
	a = m.M
	goto e
au:
	fC = 0
	goto av
}
func Fn12177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, g8, b, c, g9, ha, bo, cq, hb, hc, hd, cr, he, cs, hf, hg int32
	var ct, cu, cv, hh, bp, hi, an, cw, cx, hj, hk, hl, cy, bq, cz, cA int32
	var hm, br, hn, ao, cB, cC, ho, hp, hq, cD, bs, bt, hr, cE, cF, bu int32
	var bv, bw, bx, cG, hs, ht, by, bz, cH, hu, bA, cI, cJ, cK, cL, cM int32
	var cN, cO, E, hv, cP, hw, cQ, hx, hy, i, aE, cR, cS, hz, hA, aF int32
	var aG, cT, cU, cV, cW, T, ap, cX, cY, hB, cZ, F, c0, c1, aH, c2 int32
	var c3, c4, hC, c5, c6, G, hD, c7, c8, c9, y, da, hE, db, dc, H int32
	var dd, de, df, aI, hF, I, dg, hG, aJ, aK, dh, di, dj, dk, aq, U int32
	var dl, dm, bB, V, dn, do, dp, dq, dr, ds, dt, du, dv, hH, aL, dw int32
	var dx, bC, bD, aM, dy, W, bE, dz, dA, hI, bF, J, hJ, dB, bG, dC int32
	var bH, dD, hK, aN, aO, aP, hL, dE, hM, dF, X, Y, ar, Z, aQ, dG int32
	var hN, hO, hP, bI, as, dH, dI, bJ, dJ, dK, dL, dM, dN, dO, hQ, dP int32
	var aR, dQ, dR, hR, bK, bL, aa, n, ab, dS, aS, dT, dU, dV, dW, dX int32
	var dY, dZ, bM, d0, hS, d1, hT, d2, hU, hV, d3, hW, hX, j, at, z int32
	var o, A, hY, hZ, h0, h1, h2, bN, d4, d5, h3, h4, h5, h6, bO, ac int32
	var p, q, d6, aT, d7, d8, d9, ea, au, aU, eb, ec, aV, ed, ee, ef int32
	var aW, eg, eh, ei, aX, ej, ek, el, aY, em, en, eo, ep, eq, er, es int32
	var h7, et, h8, eu, h9, ia, ib, ev, ic, id, ie, ig, K, ew, ex, bP int32
	var ey, ez, eA, eB, eC, ih, aZ, eD, eE, bQ, bR, eF, eG, eH, ii, ij int32
	var ik, eI, il, im, in, io, L, eJ, eK, bS, eL, eM, eN, eO, eP, ip int32
	var a0, eQ, eR, bT, bU, a1, eS, av, iq, ir, N, bV, bW, eT, eU, is int32
	var it, B, iu, iv, a2, a3, eV, eW, eX, eY, aw, ad, eZ, e0, iw, e1 int32
	var bX, e2, e3, e4, e5, e6, bY, e7, e8, O, e9, bZ, ix, iy, k, fa int32
	var fb, fc, fd, iz, iA, iB, iC, fe, ff, fg, fh, fi, b0, a4, fj, a5 int32
	var iD, iE, b1, iF, fk, iG, iH, r, fl, iI, iJ, a6, b2, fm, fn, fo int32
	var fp, ax, fq, b3, fr, iK, fs, ae, ft, fu, b4, fv, fw, fx, fy, b5 int32
	var fz, fA, iL, b6, P, iM, fB, b7, fC, b8, fD, iN, b9, s, t, Q int32
	var fE, fF, iO, iP, fG, fH, fI, fJ, a7, fK, fL, fM, fN, fO, fP, C int32
	var ca, fQ, af, fR, ag, fS, u, g, fT, iQ, cb, iR, ay, fU, fV, iS int32
	var iT, iU, fW, v, iV, fX, iW, fY, iX, iY, h, fZ, f0, iZ, i0, i1 int32
	var i2, f1, i3, f2, cc, f3, cd, ce, f4, f5, cf, f6, i4, az, f7, cg int32
	var ch, f8, i5, f9, ci, ah, i6, i7, i8, a8, cj, ga, ck, gb, i9, gc int32
	var cl, gd, ja, ge, aA, cm, jb, a9, gf, gg, gh, jc, jd, ba, gi, gj int32
	var gk, gl, gm, gn, bb, gp, bc, gq, ai, je, jf, aj, gr, w, jg, gs int32
	var gt, cn, gu, aB, gv, co, gw, aC, aD, gx, cp, gy, gz, gA, gB, bd int32
	var gC, gD, gE, gF, gG, gH, ak, be, bf, jh, ji, bg, gI, gJ, gK, gL int32
	var gM, gN, bh, D, R, S, gO, bi, gP, gQ, gR, gS, gT, gU, d, e int32
	var f, bj, gV, gW, al, x, am, bk, gX, gY, bl, gZ, g0, g1, g2, bm int32
	var g3, g4, jj, g5, jk, g6 int32
	var g7, bn int64
	_, _ = jd, ji
	l = 0
	g8 = m.G0
	b = g8 - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch g9 {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	case 3:
		goto a6
	case 4:
		goto a7
	case 5:
		goto a8
	case 6:
		goto a9
	default:
		g6 = l
	}
ba:
	m.G0 = b + 48
	return g6
c:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g6 = jk
	goto ba
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11966(m, l0)
	a = m.M
	goto c
d:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bk == 0 {
		goto m
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gX {
		goto m
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gY
	if gY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bl == 0 {
		goto n
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gZ {
		goto n
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g0
	if g0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g1 {
		goto o
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g2
	if g2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bm == 0 {
		goto p
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g3 {
		goto p
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g4
	if g4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
p:
	jj = *(*int32)(unsafe.Add(a, uint32(al)+88))
	if jj == 0 {
		goto b
	}
	g5 = m.G1
	Fn12169(m)
	a = m.M
	Fn11952(m, g5+35646, am, g5+1743)
	a = m.M
	goto b
a:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bj == 0 {
		al = d
		x = e
		am = f
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gV {
		al = d
		x = e
		am = f
		goto d
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gW
	if gW != 0 {
		al = d
		x = e
		am = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	al = d
	x = e
	am = f
	goto d
ad:
	iL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b6 = iL
bb:
	P = *(*int32)(unsafe.Add(a, uint32(b6)))
	if P == 0 {
		goto bc
	}
	iM = m.G5
	if P != iM {
		goto bd
	}
bc:
	fB = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if fB != 0 {
		b6 = fB
		goto bb
	}
	b7 = 0
	b9 = b7
	s = b7
	t = b7
be:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	fE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fE {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fE + 1
bf:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	fG = m.Env.PyObject_VectorcallMethod(m, iP, b+4, int32(-2147483647), fF)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fH {
		goto ae
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fI
	if fI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	if fG == 0 {
		goto bg
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fG
	if a7 == 0 {
		goto q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fK {
		goto q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fL
	if fL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	if s == 0 {
		goto r
	}
	fM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fM {
		goto r
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fN
	if fN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if t == 0 {
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fO {
		goto b
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fP
	if fP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
af:
	iu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iv = m.G43
	if iu == iv {
		goto bh
	}
	aw = B
	ad = 0
	eZ = b + 8
	e0 = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	iw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iw
	e1 = 0
	bX = Fn11940(m, aw, eZ, e0, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bX
	if ad == e1 {
		goto s
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e2 {
		goto s
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e3
	if e3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e5 {
		goto ag
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e6
	if e6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if bX != 0 {
		goto bj
	}
	d = l1
	e = e4
	f = 483
	goto a
bk:
	is = m.G4
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	m.Env.PyErr_SetObject(m, it, c6)
	a = m.M
	d = l1
	e = aH
	f = aE
	goto a
f:
	bV = 0
	bW = 494
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		d = l1
		e = bV
		f = bW
		goto a
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		d = l1
		e = bV
		f = bW
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	d = l1
	e = bV
	f = bW
	goto a
bl:
	iq = m.G4
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	m.Env.PyErr_SetObject(m, ir, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	N = y
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	goto b
ah:
	if 1073741823 < bU {
		av = a1
		goto g
	}
	eS = bU + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = eS
	if eS != 0 {
		av = a1
		goto g
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	av = a1
	goto g
t:
	eJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eJ {
		goto ai
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eK
	if eK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	bS = 0
	eL = 494
	if L == bS {
		d = l1
		e = bS
		f = eL
		goto a
	}
	eM = Fn12168(m, l0, L, b+44)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eN {
		goto aj
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eO
	if eO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	if eM == 1 {
		goto bm
	}
	if eM != 0 {
		d = l1
		e = bS
		f = eL
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(eP)))
	bT = eP
	bU = ip
	a1 = bM
	goto ah
bn:
	ij = m.G1
	ik = m.Env.Py_EnterRecursiveCall(m, ij+19531)
	a = m.M
	if ik != 0 {
		goto ak
	}
	eI = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, n, d1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eI != 0 {
		L = eI
		goto t
	}
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il != 0 {
		goto ak
	}
	im = m.G1
	in = m.G12
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	m.Env.PyErr_SetString(m, io, im+56327)
	a = m.M
ak:
	L = 0
	goto t
h:
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < eH {
		goto b
	}
	ii = m.G5
	*(*int32)(unsafe.Add(a, uint32(ii))) = eH + 1
	goto b
al:
	if 1073741823 < bR {
		goto h
	}
	eF = bR + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eF
	if eF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto h
bo:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aV == 0 {
		goto u
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ed {
		goto u
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee
	if ee != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ef
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aW == ef {
		goto v
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eg {
		goto v
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eh
	if eh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ei
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aX == ei {
		goto w
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ej {
		goto w
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ek
	if ek != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = at
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = em
	if aY == em {
		goto x
	}
	en = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < en {
		goto x
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eo
	if eo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	if z == 0 {
		goto y
	}
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eq
	if eq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if A == 0 {
		goto z
	}
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < er {
		goto z
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = es
	if es != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if o == 0 {
		goto h
	}
	h7 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[269])))
	h8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(h8)+64))
	if eu != 0 {
		goto bp
	}
	h9 = m.Env.PyObject_Call(m, o, et, int32(0))
	a = m.M
	K = h9
am:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto an
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ex
	if ex != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	bP = 0
	ey = 494
	if K == bP {
		d = l1
		e = bP
		f = ey
		goto a
	}
	ez = Fn12168(m, l0, K, b+44)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eA {
		goto ao
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eB
	if eB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	if ez == 1 {
		goto bq
	}
	if ez != 0 {
		d = l1
		e = bP
		f = ey
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(eC)))
	bQ = eC
	bR = ih
	goto al
e:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ac
	if aT == 0 {
		goto A
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d7 {
		goto A
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d8
	if d8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	if p == 0 {
		goto B
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d9 {
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ea
	if ea != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	au = 0
	aU = 494
	if q == au {
		d = l1
		e = au
		f = aU
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eb {
		d = l1
		e = au
		f = aU
		goto a
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ec
	if ec != 0 {
		d = l1
		e = au
		f = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = l1
	e = au
	f = aU
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hY = m.G31
	if j == hY {
		goto ap
	}
	hZ = m.G30
	if j == hZ {
		goto ap
	}
	h0 = m.G5
	if j != h0 {
		goto br
	}
ap:
	h1 = m.G31
	bN = base.B2i32(j == h1)
bs:
	d4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aq:
	if bN < 0 {
		ac = at
		p = z
		q = A
		goto e
	}
	if bN != 0 {
		goto bo
	}
	h3 = m.Env.PyThreadState_Get(m)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11962(m, h3, h4, h5, h6)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO
	ac = at
	p = z
	q = A
	goto e
bt:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hV
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	hW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hW
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d3
	hX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hX
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
D:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bL
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK
	if aS == dT {
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dU {
		goto E
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
E:
	if aa == 0 {
		goto F
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if ab == 0 {
		goto G
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dY {
		goto G
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dZ
	if dZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d0
	if n == d0 {
		av = bM
		goto g
	}
	hS = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[269])))
	hT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hT)+64))
	if d2 != 0 {
		goto bn
	}
	hU = m.Env.PyObject_Call(m, n, d1, int32(0))
	a = m.M
	L = hU
	goto t
bu:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bK = hR
	bL = aN
	aa = aO
	n = W
	ab = aP
	goto D
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aN
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aR == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dQ {
		goto H
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dR
	if dR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
ar:
	aQ = 0
	Fn11915(m, aQ)
	a = m.M
	Fn11915(m, aQ)
	a = m.M
	Fn11915(m, dF)
	a = m.M
	Fn11915(m, aQ)
	a = m.M
	dG = m.G1
	Fn11952(m, dG+35551, 495, dG+1743)
	a = m.M
	Fn12132(m, l1, b+40, b+28, b+32)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hP
	bI = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	if bI == aQ {
		ac = X
		p = Y
		q = Z
		goto e
	}
	as = Fn11988(m, ar, bI, 0)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dH {
		goto as
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dI
	if dI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dJ {
		goto at
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dK
	if dK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
at:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dL
	if as == dL {
		ac = X
		p = Y
		q = Z
		goto e
	}
	dM = Fn12168(m, l0, as, b+44)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
au:
	if dM == 1 {
		goto bt
	}
	if dM != 0 {
		ac = X
		p = Y
		q = Z
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dP
	j = hQ
	at = X
	z = Y
	o = dP
	A = Z
	goto C
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto av
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dA
	if dA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hI = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bF = hI
bw:
	J = *(*int32)(unsafe.Add(a, uint32(bF)))
	if J == 0 {
		goto bx
	}
	hJ = m.G5
	if J != hJ {
		goto by
	}
bx:
	dB = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if dB != 0 {
		bF = dB
		goto bw
	}
	bG = 0
	aN = bG
	aO = bG
	aP = bG
bz:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dE = Fn12168(m, l0, hL, b+44)
	a = m.M
	if dE == 1 {
		goto bv
	}
	if dE == 0 {
		goto bu
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dF = hM
	X = aN
	Y = aO
	ar = W
	Z = aP
	goto ar
aw:
	if 1073741823 < bD {
		W = aM
		goto l
	}
	dy = bD + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dy
	if dy != 0 {
		W = aM
		goto l
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	W = aM
	goto l
ax:
	hv = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[270])))
	hw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if cQ == 0 {
		goto bA
	}
	hx = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, E, cP)
	a = m.M
	i = hx
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	aE = 494
	if i != 0 {
		goto bC
	}
	d = l1
	e = 0
	f = aE
	goto a
ay:
	d = l1
	e = 0
	f = 494
	goto a
a9:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cM
	if l2 != 0 {
		goto bD
	}
	d = l1
	e = cM
	f = 494
	goto a
a8:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	if l2 == 0 {
		goto ay
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cJ {
		goto h
	}
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cK
	bQ = l2
	bR = cK
	goto al
a7:
	hs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bn
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bn
	cH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bn
	bA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hu
	if l2 == 0 {
		ac = bz
		p = by
		q = bA
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cI {
		j = l2
		at = bz
		z = by
		o = cH
		A = bA
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cI + 1
	j = l2
	at = bz
	z = by
	o = cH
	A = bA
	goto C
a6:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = g7
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = g7
	if l2 != 0 {
		goto bE
	}
	dF = 0
	X = bv
	Y = bu
	ar = bx
	Z = bw
	goto ar
a5:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hr
	if l2 == 0 {
		N = bt
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cE {
		W = bt
		goto l
	}
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cF
	bC = l2
	bD = cF
	aM = bt
	goto aw
az:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cz
	cA = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[271])))
	br = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[272])))
	hn = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hm, br, hn)
	a = m.M
	if ao == cz {
		goto bF
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cB + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	E = ao
	goto ax
a4:
	if l2 != 0 {
		goto ad
	}
	d = l1
	e = 0
	f = 488
	goto a
a3:
	ha = m.G5
	if l2 == ha {
		goto bH
	}
	bo = 0
	cq = 449
	if l2 == bo {
		d = l1
		e = bo
		f = cq
		goto a
	}
	hb = m.G1
	hc = m.G10
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	m.Env.PyErr_SetString(m, hd, hb+79133)
	a = m.M
	d = l1
	e = bo
	f = cq
	goto a
bH:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	he = m.G5
	if cr == he {
		goto az
	}
	cs = 0
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[273])))
	ct = Fn12178(m, cr, hg)
	a = m.M
	if !(cs <= ct) {
		d = l1
		e = cs
		f = 482
		goto a
	}
	if ct == 0 {
		goto az
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu
	cv = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[271])))
	bp = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[274])))
	hi = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bp, hi)
	a = m.M
	if an == cu {
		goto bI
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cw + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	B = an
	goto af
bI:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto aA
	}
	hj = m.G11
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, cx, hk)
	a = m.M
	if hl != 0 {
		goto bK
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy
	d = l1
	e = cy
	f = 483
	goto a
aA:
	bq = Fn11955(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	if bq != 0 {
		B = bq
		goto af
	}
	d = l1
	e = 0
	f = 483
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bF:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto aB
	}
	ho = m.G11
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, cC, hp)
	a = m.M
	if hq != 0 {
		goto bL
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	d = l1
	e = cD
	f = 494
	goto a
aB:
	bs = Fn11955(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	if bs != 0 {
		E = bs
		goto ax
	}
	goto ay
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bE:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cG {
		bK = l2
		bL = bv
		aa = bu
		n = bx
		ab = bw
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cG + 1
	bK = l2
	bL = bv
	aa = bu
	n = bx
	ab = bw
	goto D
bD:
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cN {
		av = cL
		goto g
	}
	cO = cN + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cO
	bT = l2
	bU = cO
	a1 = cL
	goto ah
bA:
	hy = m.Env.PyObject_GetAttr(m, E, cP)
	a = m.M
	i = hy
	goto bB
bC:
	cR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cR {
		goto aC
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cS
	if cS != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hA = m.G43
	if hz == hA {
		goto bM
	}
	T = 0
	ap = i
	cX = b + 8
	cY = -2147483647
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	hB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hB
	cZ = 0
	F = Fn11940(m, ap, cX, cY, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	if T == cZ {
		goto I
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto I
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c1
	if c1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c2 {
		goto aD
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c3
	if c3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4
	if F == c4 {
		d = l1
		e = aH
		f = aE
		goto a
	}
	hC = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[275])))
	G = m.Env.X_PyType_Lookup(m, c5, c6)
	a = m.M
	if G == 0 {
		goto bk
	}
	hD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(hD)+136))
	if c7 != 0 {
		goto bO
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c8 {
		y = G
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = c8 + 1
	y = G
aE:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = da
	hE = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[276])))
	H = m.Env.X_PyType_Lookup(m, db, dc)
	a = m.M
	if H == da {
		goto bl
	}
	dd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+136))
	if de != 0 {
		goto bP
	}
	df = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < df {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = df + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	I = H
	dg = dd
bR:
	hG = m.G43
	if dg == hG {
		goto bS
	}
	aq = I
	U = 0
	dl = b + 8
	dm = -2147483648
bT:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = Fn11940(m, aq, dl, dm, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if U == bB {
		goto J
	}
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto J
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dp {
		goto aF
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dq
	if dq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aF:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	if V == dr {
		N = y
		goto f
	}
	ds = Fn12168(m, l0, V, b+44)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dt {
		goto aG
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = du
	if du != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if ds == 1 {
		goto bU
	}
	if ds != 0 {
		N = y
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(dv)))
	bC = dv
	bD = hH
	aM = y
	goto aw
bM:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cT {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cT + 1
bV:
	cU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cU {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cU + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto aH
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	T = aF
	ap = aG
	cX = b + 4
	cY = 2
	goto bN
bO:
	c9 = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, G, F, c5)
	a = m.M
	if c9 == 0 {
		d = l1
		e = aH
		f = aE
		goto a
	}
	y = c9
	goto aE
bP:
	aI = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, H, F, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	if aI == 0 {
		N = y
		goto f
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	I = aI
	dg = hF
	goto bR
bS:
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dh {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dh + 1
bX:
	di = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < di {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = di + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		goto aI
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	aq = aK
	U = aJ
	dl = b + 4
	dm = 1
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dw {
		goto K
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dx
	if dx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
by:
	dC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dC {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dC + 1
bZ:
	bH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dD + 1
b0:
	hK = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aN = J
	aO = bH
	aP = hK
	goto bz
br:
	h2 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	bN = h2
	goto bs
bp:
	ia = m.G1
	ib = m.Env.Py_EnterRecursiveCall(m, ia+19531)
	a = m.M
	if ib != 0 {
		goto aJ
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, o, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		K = ev
		goto am
	}
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic != 0 {
		goto aJ
	}
	id = m.G1
	ie = m.G12
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	m.Env.PyErr_SetString(m, ig, id+56327)
	a = m.M
aJ:
	K = 0
	goto am
bq:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eD {
		goto L
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eE
	if eE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto c
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bM
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a0 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eQ {
		goto M
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eR
	if eR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	goto c
bh:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eV {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eV + 1
b1:
	eW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eW {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = eW + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	eX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	aw = a3
	ad = a2
	eZ = b + 4
	e0 = 2
	goto bi
bj:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX
	e7 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e7 {
		goto aL
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = e8
	if e8 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aL:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	e9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e9 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = e9 + 1
b3:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	k = m.Env.PyObject_VectorcallMethod(m, iy, b+4, int32(-2147483647), bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	fa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fa {
		goto aM
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fb
	if fb != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aM:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fc
	fd = 485
	if k == fc {
		d = l1
		e = bZ
		f = fd
		goto a
	}
	iz = m.G31
	if k == iz {
		goto aN
	}
	iA = m.G30
	if k == iA {
		goto aN
	}
	iB = m.G5
	if k != iB {
		goto b4
	}
aN:
	iC = m.G31
	fg = base.B2i32(k == iC)
b5:
	fh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fh {
		goto aO
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fi
	if fi != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aO:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b0
	if fg == b0 {
		goto b6
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fj {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fj + 1
b7:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[268])))
	b1 = m.Env.PyObject_VectorcallMethod(m, iE, b+4, int32(-2147483647), a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	Fn11915(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	if b1 != 0 {
		goto b8
	}
	al = l1
	x = a5
	am = 486
	goto d
b4:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if ff < fe {
		d = l1
		e = fe
		f = fd
		goto a
	}
	fg = ff
	goto b5
b6:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fk
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[278])))
	r = Fn11939(m, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	fl = 488
	if r == fk {
		d = l1
		e = b0
		f = fl
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iJ = m.G43
	if iI == iJ {
		goto b9
	}
	ax = r
	fq = b + 8
	b3 = 0
	fr = -2147483647
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	iK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iK
	fs = 0
	ae = Fn11940(m, ax, fq, fr, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn11915(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ft {
		goto aP
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fu
	if fu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aP:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4
	if ae == b4 {
		d = l1
		e = b4
		f = fl
		goto a
	}
	fv = Fn12168(m, l0, ae, b+44)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fw {
		goto aQ
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fx
	if fx != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fy
	if fv == 1 {
		goto cb
	}
	if fv == 0 {
		goto cc
	}
	al = l1
	x = fy
	am = 488
	goto d
b8:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	Fn11915(m, iF)
	a = m.M
	goto b
b9:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fm {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fm + 1
cd:
	fn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fn {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fn + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	fo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fo {
		goto aR
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fp
	if fp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	ax = a6
	fq = b + 4
	b3 = b2
	fr = 2
	goto ca
cc:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fz = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fz {
		goto aS
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fA
	if fA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto ad
cb:
	Fn11976(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
bd:
	fC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fC {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fC + 1
cf:
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fD {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fD + 1
cg:
	iN = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	b9 = P
	s = b8
	t = iN
	goto be
bg:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	if C != 0 {
		goto ch
	}
	fQ = 0
	u = fQ
	g = fQ
N:
	fT = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[271])))
	cb = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[279])))
	iR = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, cb, iR)
	a = m.M
	if ay == 0 {
		goto ci
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fU {
		v = ay
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fU + 1
	v = ay
aT:
	iV = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[280])))
	iW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if fY == 0 {
		goto cj
	}
	iX = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, v, fX)
	a = m.M
	h = iX
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h != 0 {
		goto cl
	}
	D = l1
	R = v
	S = 491
O:
	gO = *(*int32)(unsafe.Add(a, uint32(D)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = b9
	if bi == 0 {
		goto P
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gP {
		goto P
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gQ
	if gQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
P:
	if s == 0 {
		goto Q
	}
	gR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gR {
		goto Q
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gS
	if gS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if t == 0 {
		d = D
		e = R
		f = S
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		d = D
		e = R
		f = S
		goto a
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		d = D
		e = R
		f = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = D
	e = R
	f = S
	goto a
ch:
	af = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	fR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fR {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fR + 1
cm:
	ag = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	if ag == 0 {
		u = 0
		g = af
		goto N
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fS {
		u = ag
		g = af
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fS + 1
	u = ag
	g = af
	goto N
aU:
	D = l1
	R = 0
	S = 491
	goto O
ci:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto cn
	}
	iS = m.G11
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, fV, iT)
	a = m.M
	if iU == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	fW = Fn11955(m, cb)
	a = m.M
	if fW == 0 {
		goto aU
	}
	v = fW
	goto aT
cj:
	iY = m.Env.PyObject_GetAttr(m, v, fX)
	a = m.M
	h = iY
	goto ck
cl:
	fZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fZ {
		goto aV
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f0
	if f0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aV:
	if g == h {
		a9 = 1
		goto R
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+84))
	if -1 < i0 {
		goto S
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if i1&64 == 0 {
		goto S
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(i2)+84))
	if -1 < f1 {
		goto aW
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if i3&64 == 0 {
		goto aW
	}
	f2 = 1
	if g == h {
		az = f2
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cc == 0 {
		goto co
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if 1 <= f3 {
		goto cp
	}
	f7 = 0
cq:
	a9 = f7
R:
	gf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gf {
		goto aX
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gg
	if gg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aX:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gh
	if C == gh {
		goto aY
	}
	jc = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if jc == u {
		goto aY
	}
	jd = m.Env.PyException_SetTraceback(m, C, u)
	a = m.M
aY:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = C
	if ba == 0 {
		goto T
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gi {
		goto T
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gj
	if gj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
T:
	if g == 0 {
		goto U
	}
	gk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gk {
		goto U
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gl
	if gl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	if u == 0 {
		goto V
	}
	gm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gm {
		goto V
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gn
	if gn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	if a9 != 0 {
		goto cr
	}
	D = l1
	R = bb
	S = 490
	goto O
S:
	jb = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	a9 = jb
	goto R
aW:
	if f1&67108864 == 0 {
		goto S
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= cg {
		goto cs
	}
	cm = 0
aZ:
	a9 = cm
	goto R
i:
	f7 = az
	goto cq
co:
	cf = g
ct:
	if cf == 0 {
		goto cu
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if f6 != h {
		cf = f6
		goto ct
	}
	az = f2
	goto i
cp:
	cd = cc + 16
	ce = f3 + -1
cv:
	f4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	f5 = base.B2i32(f4 == h)
	if f4 == h {
		az = f5
		goto i
	}
	if ce != 0 {
		cd = cd + 4
		ce = ce + -1
		goto cv
	}
	az = f5
	goto i
cu:
	i4 = m.G14
	az = base.B2i32(h == i4)
	goto i
cs:
	ch = h + 16
	f8 = cg
cw:
	i5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if g == i5 {
		goto cx
	}
	f9 = f8 + -1
	if f9 != 0 {
		ch = ch + 4
		f8 = f9
		goto cw
	}
	ci = 0
cy:
	ah = *(*int32)(unsafe.Add(a, uint32(h+16+ci<<2)))
	i6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if -1 < i7 {
		goto j
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if i8&64 == 0 {
		goto j
	}
	a8 = 1
	if g == ah {
		aA = a8
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cj == 0 {
		goto cz
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if ga < 1 {
		goto j
	}
	ck = cj + 16
	gb = ga
cA:
	i9 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if i9 == ah {
		aA = a8
		goto k
	}
	gc = gb + -1
	if gc == 0 {
		goto j
	}
	ck = ck + 4
	gb = gc
	goto cA
cx:
	cm = 1
	goto aZ
k:
	cm = aA
	goto aZ
cB:
	aA = 0
	goto k
j:
	ge = ci + 1
	if ge != cg {
		ci = ge
		goto cy
	}
	goto cB
cz:
	cl = g
cC:
	if cl == 0 {
		goto cD
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if gd != ah {
		cl = gd
		goto cC
	}
	aA = a8
	goto k
cD:
	ja = m.G14
	if ah == ja {
		aA = a8
		goto k
	}
	goto j
cr:
	gp = m.G1
	Fn11952(m, gp+35551, 490, gp+1743)
	a = m.M
	Fn12132(m, l1, b+32, b+36, b+40)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gq {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gq + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bc
	ai = 0
	je = m.G71
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	Fn11986(m, jf, ai, ai, bc)
	a = m.M
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	w = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	if w == ai {
		goto cF
	}
	jg = m.G5
	if w != jg {
		goto cG
	}
cF:
	if w == 0 {
		goto W
	}
	gs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gs {
		goto W
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gt
	if gt != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	gw = 0
	aC = gw
	aD = gw
	gx = ai
cH:
	Fn12132(m, aj, b+24, b+20, b+16)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gy {
		goto a0
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gz
	if gz != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a0:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gx
	if bd == gA {
		goto X
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gC {
		goto X
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gD
	if gD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
X:
	if aD == 0 {
		goto Y
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gE {
		goto Y
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gF
	if gF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Y:
	if aC == 0 {
		goto Z
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gG {
		goto Z
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gH
	if gH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bf == 0 {
		goto a1
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if jh == ak {
		goto a1
	}
	ji = m.Env.PyException_SetTraceback(m, bf, ak)
	a = m.M
a1:
	bg = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	*(*int32)(unsafe.Add(a, uint32(aj)+88)) = bf
	if bg == 0 {
		goto aa
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gI {
		goto aa
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gJ
	if gJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aa:
	if be == 0 {
		goto ab
	}
	gK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gK {
		goto ab
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gL
	if gL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	if ak == 0 {
		goto ac
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gM {
		goto ac
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gN
	if gN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	D = aj
	R = bh
	S = 492
	goto O
cG:
	cn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gu {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gu + 1
cI:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aB != 0 {
		goto cJ
	}
	co = 0
a2:
	aC = co
	aD = cn
	gx = w
	goto cH
cJ:
	gv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gv {
		co = aB
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gv + 1
	co = aB
	goto a2
}
func Fn12207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i5, b, dI, dJ, i6, cn, aE, i7, i8, am, i9, dK, ja, dL, bJ, jb int32
	var jc, jd, dM, dN, dO, dP, dQ, dR, je, dS, bK, dT, bL, dU, jf, dV int32
	var dW, N, jg, co, jh, dX, dY, dZ, d0, d1, c, d2, d3, ji, jj, bM int32
	var jk, p, d4, d5, jl, jm, jn, d6, r, jo, d7, jp, d8, jq, jr, s int32
	var t, d9, ea, js, jt, cp, cq, eb, ec, ed, ee, aF, an, ef, eg, cr int32
	var o, eh, ei, ej, ek, el, cs, ju, jv, u, em, en, eo, ep, aG, ao int32
	var jw, jx, bN, eq, er, es, et, eu, ev, ct, ew, jy, ex, ey, jz, jA int32
	var jB, ez, v, jC, eA, jD, eB, jE, jF, w, F, eC, eD, jG, jH, cu int32
	var cv, eE, eF, eG, eH, aH, ap, eI, eJ, cw, l, eK, eL, eM, eN, eO int32
	var jI, eP, jJ, cx, jK, aI, eQ, eR, jL, jM, jN, eS, x, jO, jP, cy int32
	var cz, eT, eU, eV, eW, aJ, aq, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, i, e8, aK, jQ, jR, jS, jT, f, e9, jU, jV, cA, aL, fa int32
	var jW, fb, jX, h, fc, fd, jY, cB, fe, jZ, j0, ff, j1, cC, fg, j2 int32
	var j3, fh, fi, e, j4, fj, j5, j6, cD, fk, fl, j7, fm, cE, cF, j int32
	var aM, y, cG, fn, g, fo, fp, fq, fr, fs, ft, j8, cH, j9, aN, fu int32
	var fv, ka, kb, kc, fw, z, kd, ke, cI, cJ, fx, fy, fz, fA, ar, O int32
	var fB, fC, kf, P, fD, d, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, kg, fP, kh, cK, ki, aO, fQ, fR, kj, kk, kl, km, kn, fS, A int32
	var ko, fT, kp, fU, kq, kr, B, fV, ks, cL, fW, fX, kt, ku, cM, cN int32
	var fY, fZ, f0, f1, aP, f2, as, f3, f4, bO, f5, f6, f7, f8, kv, kw int32
	var f9, kx, ga, ky, k, kz, gb, kA, gc, kB, kC, kD, kE, gd, ge, G int32
	var gf, kF, kG, at, cO, gg, gh, gi, kH, kI, kJ, kK, kL, kM, kN, kO int32
	var kP, kQ, kR, aQ, kS, kT, gj, gk, kU, kV, gl, gm, gn, gp, gq, kW int32
	var au, cP, cQ, gr, gs, Q, kX, gt, gu, kY, kZ, q, gv, gw, gx, k0 int32
	var k1, k2, k3, gy, gz, gA, gB, gC, gD, bP, gE, k4, k5, k6, gF, k7 int32
	var cR, k8, aR, gG, gH, k9, la, lb, gI, C, lc, gJ, ld, gK, le, lf int32
	var D, gL, gM, gN, lg, lh, cS, cT, gO, gP, gQ, gR, aS, av, gS, gT int32
	var gU, bQ, gV, gW, gX, gY, gZ, g0, g1, li, lj, bR, g2, g3, g4, g5 int32
	var n, H, aT, g6, bS, g7, lk, ll, g8, lm, ln, aU, aV, cU, aw, g9 int32
	var ha, lo, cV, lp, aW, hb, hc, lq, lr, ls, hd, E, lt, lu, cW, cX int32
	var he, hf, hg, hh, hi, ax, hj, R, lv, lw, S, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, hv, cY, hw, hx, cZ, hy, hz, lx, hA, aX int32
	var hB, c0, ly, ay, hC, hD, hE, c1, bT, hF, hG, hH, lz, lA, hI, c2 int32
	var hJ, c3, hK, lB, hL, az, aA, hM, hN, c4, c5, hO, hP, hQ, bU, bV int32
	var bW, hR, hS, hT, hU, c6, c7, c8, c9, da, db, dc, dd, de, hV, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, hW, hX, hY, hZ, h0, h1 int32
	var bX, h2, h3, h4, h5, h6, h7, h8, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, a9, h9, ia, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var ib, ic, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, id, ie, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, ig, ih, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, ii, bI, ij, ik, I, J, K, L, il, im, in, io int32
	var ip, iq, ir, is, it, iu, iv, dp, dq, dr, ds, dt, du, dv, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, iJ, iK, aB, af, ag, aC, ah, aD, ai, aj, ak, al, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, ck, iZ, i0, i1, i2 int32
	var cl, cm int32
	var lC, dH, lD, lE, i3, i4 int64
	var lF float64
	_, _ = jd, jg
	i5 = m.G0
	b = i5 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dI + 1
a0:
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i6 = m.G1
	lC = *(*int64)(unsafe.Add(a, uint32(i6)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lC
	if l2 == 0 {
		goto N
	}
	cn = m.Env.PyDict_Size(m, l2)
	a = m.M
	if cn <= -1 {
		goto b
	}
	if cn == 0 {
		goto N
	}
	aE = 0
	i7 = m.G1
	i8 = Fn12121(m, l2, aE, b+48, aE, b+44, aE, cn, i7+41174, aE)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i8 < aE {
		goto a1
	}
	if am != 0 {
		bK = am
		goto a2
	}
	i9 = m.G30
	dK = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741824 <= dK {
		goto O
	}
	dR = dK
a3:
	je = m.G30
	*(*int32)(unsafe.Add(a, uint32(je))) = dR + 1
O:
	dS = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dS
	bK = dS
a2:
	dT = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[282])))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[283])))
	if dU < 1 {
		goto P
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if jf != 28 {
		goto P
	}
	dV = m.G1
	dW = dU + -1
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[283]))) = dW
	N = *(*int32)(unsafe.Add(a, uint32(dV+1003508+dW<<2)+2492))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 0
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = dH
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = dH
	*(*int64)(unsafe.Add(a, uint32(N))) = dH
	jg = m.Env.PyObject_Init(m, N, bL)
	a = m.M
	m.Env.PyObject_GC_Track(m, N)
	a = m.M
	c = N
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bK
	d2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = d2 + 1
a5:
	d3 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[271])))
	bM = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[284])))
	jk = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, jj, bM, jk)
	a = m.M
	if ji != 0 {
		goto a6
	}
	if p == 0 {
		goto a7
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d4 {
		r = p
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d4 + 1
	r = p
Q:
	jo = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[285])))
	jp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if d8 == 0 {
		goto a8
	}
	jq = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, r, d7)
	a = m.M
	s = jq
a9:
	if s != 0 {
		goto ba
	}
	t = 0
	bY = t
	bZ = t
	b0 = t
	b1 = r
	b2 = t
	b3 = 827
	b4 = t
	b5 = t
	b6 = t
	b7 = t
	b8 = t
bb:
	ib = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ib {
		ba = bY
		bb = bZ
		bc = b0
		bd = b2
		be = b3
		bf = b4
		bg = b5
		bh = b6
		bi = b7
		bj = b8
		goto l
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ic
	if ic != 0 {
		ba = bY
		bb = bZ
		bc = b0
		bd = b2
		be = b3
		bf = b4
		bg = b5
		bh = b6
		bi = b7
		bj = b8
		goto l
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	ba = bY
	bb = bZ
	bc = b0
	bd = b2
	be = b3
	bf = b4
	bg = b5
	bh = b6
	bi = b7
	bj = b8
l:
	if bc == 0 {
		T = l1
		U = ba
		V = b
		W = c
		X = bb
		Y = bd
		Z = be
		aa = bf
		ab = bg
		ac = bh
		ad = bi
		ae = bj
		goto m
	}
	bk = l1
	bl = ba
	bm = b
	bn = c
	bo = bb
	bp = bc
	bq = bd
	br = be
	bs = bf
	bt = bg
	bu = bh
	bv = bi
	bw = bj
R:
	id = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < id {
		T = bk
		U = bl
		V = bm
		W = bn
		X = bo
		Y = bq
		Z = br
		aa = bs
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		goto m
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ie
	if ie != 0 {
		T = bk
		U = bl
		V = bm
		W = bn
		X = bo
		Y = bq
		Z = br
		aa = bs
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		goto m
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	T = bk
	U = bl
	V = bm
	W = bn
	X = bo
	Y = bq
	Z = br
	aa = bs
	ab = bt
	ac = bu
	ad = bv
	ae = bw
m:
	if ae == 0 {
		bx = T
		by = U
		bz = V
		bA = W
		bB = X
		bC = Y
		bD = Z
		bE = aa
		bF = ab
		bG = ac
		bH = ad
		goto g
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ig {
		bx = T
		by = U
		bz = V
		bA = W
		bB = X
		bC = Y
		bD = Z
		bE = aa
		bF = ab
		bG = ac
		bH = ad
		goto g
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ih
	if ih != 0 {
		bx = T
		by = U
		bz = V
		bA = W
		bB = X
		bC = Y
		bD = Z
		bE = aa
		bF = ab
		bG = ac
		bH = ad
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bx = T
	by = U
	bz = V
	bA = W
	bB = X
	bC = Y
	bD = Z
	bE = aa
	bF = ab
	bG = ac
	bH = ad
g:
	ix = bx
	iy = by
	iz = bz
	iA = bA
	iB = bB
	iC = bH
	iD = bC
	iE = bD
	iF = bE
	iG = bG
	iH = bF
bc:
	iI = m.G1
	Fn11952(m, iI+41160, iE, iI+1743)
	a = m.M
	dw = ix
	dx = iy
	dy = iz
	dz = iA
	dA = iB
	dB = 0
	dC = iC
	dD = iD
	dE = iF
	dF = iG
	dG = iH
bd:
	if dD == 0 {
		aB = dw
		af = dx
		ag = dy
		aC = dz
		ah = dA
		aD = dB
		ai = dC
		aj = dE
		ak = dF
		al = dG
		goto n
	}
	b9 = dw
	ca = dx
	cb = dy
	cc = dz
	cd = dA
	ce = dB
	cf = dC
	cg = dD
	ch = dE
	ci = dF
	cj = dG
be:
	iJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iJ {
		aB = b9
		af = ca
		ag = cb
		aC = cc
		ah = cd
		aD = ce
		ai = cf
		aj = ch
		ak = ci
		al = cj
		goto n
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iK
	if iK != 0 {
		aB = b9
		af = ca
		ag = cb
		aC = cc
		ah = cd
		aD = ce
		ai = cf
		aj = ch
		ak = ci
		al = cj
		goto n
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	aB = b9
	af = ca
	ag = cb
	aC = cc
	ah = cd
	aD = ce
	ai = cf
	aj = ch
	ak = ci
	al = cj
n:
	if aj == 0 {
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iL {
		goto o
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iM
	if iM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	if al == 0 {
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iN {
		goto p
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iO
	if iO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iP {
		goto q
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iQ
	if iQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if ai == 0 {
		goto r
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iR {
		goto r
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iS
	if iS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
r:
	if ah == 0 {
		goto s
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iT {
		goto s
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iU
	if iU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	if af == 0 {
		goto t
	}
	iV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iV {
		goto t
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iW
	if iW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	iX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iX {
		goto S
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iY
	if iY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
S:
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+44))
	if ck == 0 {
		goto u
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iZ {
		goto u
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = i0
	if i0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
u:
	i1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i1 {
		cl = ag
		cm = aD
		goto v
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i2
	if i2 != 0 {
		cl = ag
		cm = aD
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	cl = ag
	cm = aD
v:
	m.G0 = cl + 64
	return cm
b:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dO {
		goto T
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dP
	if dP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
T:
	dQ = m.G1
	Fn11952(m, dQ+41160, 796, dQ+1743)
	a = m.M
	cl = b
	cm = 0
	goto v
a1:
	if am == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dM {
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dN
	if dN != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto b
N:
	if dJ < 0 {
		goto bf
	}
	ja = m.G30
	dL = *(*int32)(unsafe.Add(a, uint32(ja)))
	if dL < 1073741824 {
		dR = dL
		goto a3
	}
	goto O
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ + 41174
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ + 30796
	jb = m.G10
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_Format(m, jc, bJ+124823, b)
	a = m.M
	goto b
w:
	iw = 0
	ix = l1
	iy = iw
	iz = b
	iA = dp
	iB = iw
	iC = dq
	iD = dr
	iE = ds
	iF = dt
	iG = du
	iH = dv
	goto bc
U:
	dp = iq
	dq = 0
	dr = ir
	ds = is
	dt = it
	du = iu
	dv = iv
	goto w
V:
	iq = il
	ir = im
	is = in
	it = io
	iu = 0
	iv = ip
	goto U
a:
	il = I
	im = J
	in = K
	io = L
	ip = 0
	goto V
P:
	co = 0
	jh = *(*int32)(unsafe.Add(a, uint32(bL)+152))
	dX = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, bL, co)
	a = m.M
	if dX != 0 {
		c = dX
		goto a4
	}
	dY = 796
	dZ = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if !(d0 <= 1073741823) {
		I = dZ
		J = co
		K = dY
		L = 0
		goto a
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0 + 1
	I = d1
	J = co
	K = dY
	L = 0
	goto a
W:
	ik = 0
	I = c
	J = ik
	K = ij
	L = ik
	goto a
x:
	ij = 827
	goto W
X:
	bI = 0
	b9 = l1
	ca = bI
	cb = b
	cc = c
	cd = bI
	ce = ii
	cf = bI
	cg = o
	ch = 0
	ci = bI
	cj = bI
	goto be
Y:
	ij = 832
	goto W
Z:
	I = c
	J = l
	K = 834
	L = eO
	goto a
a6:
	if p == 0 {
		goto bg
	}
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ex {
		v = p
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ex + 1
	v = p
aa:
	jC = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[286])))
	jD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if eB == 0 {
		goto bh
	}
	jE = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, v, eA)
	a = m.M
	w = jE
bi:
	if w != 0 {
		goto bj
	}
	F = 0
	bk = l1
	bl = F
	bm = b
	bn = c
	bo = F
	bp = v
	bq = F
	br = 832
	bs = F
	bt = F
	bu = F
	bv = F
	bw = F
	goto R
a7:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bk
	}
	jl = m.G11
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, d5, jm)
	a = m.M
	if jn == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	d6 = Fn11955(m, bM)
	a = m.M
	if d6 == 0 {
		goto x
	}
	r = d6
	goto Q
a8:
	jr = m.Env.PyObject_GetAttr(m, r, d7)
	a = m.M
	s = jr
	goto a9
ba:
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d9 {
		goto ab
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ea
	if ea != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	js = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jt = m.G43
	if js == jt {
		goto bl
	}
	aF = s
	an = 0
	ef = b + 52
	eg = -2147483648
bm:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	o = Fn11940(m, aF, ef, eg, cr)
	a = m.M
	if an == cr {
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eh {
		goto y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ei
	if ei != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
y:
	ej = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ej {
		goto ac
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ek
	if ek != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ac:
	if o == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < el {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = el + 1
bn:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	u = m.Env.PyObject_VectorcallMethod(m, jv, b+48, int32(-2147483647), cs)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		goto ad
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if u != 0 {
		goto bo
	}
	I = c
	J = o
	K = 828
	L = cs
	goto a
bl:
	cp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eb {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eb + 1
bp:
	ec = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ec {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ec + 1
bq:
	ed = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ed {
		goto ae
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ee
	if ee != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	aF = cp
	an = cq
	ef = b + 48
	eg = 1
	goto bm
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eo {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eo + 1
br:
	ep = 0
	aG = m.Env.PyList_New(m, ep)
	a = m.M
	if aG == 0 {
		ao = 0
		bk = l1
		bl = ao
		bm = b
		bn = c
		bo = ao
		bp = u
		bq = o
		br = 829
		bs = ao
		bt = ao
		bu = ao
		bv = ao
		bw = ep
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	bN = m.Env.PyObject_VectorcallMethod(m, jx, b+48, int32(-2147483646), int32(0))
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto af
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = er
	if er != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	es = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < es {
		goto ag
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = et
	if et != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ag:
	if bN == 0 {
		I = c
		J = o
		K = 829
		L = 0
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eu {
		goto ah
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ev
	if ev != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ah:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ew {
		ii = ct
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ew + 1
	jy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ii = jy
	goto X
bg:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto bs
	}
	jz = m.G11
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, ey, jA)
	a = m.M
	if jB == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	ez = Fn11955(m, bM)
	a = m.M
	if ez == 0 {
		goto Y
	}
	v = ez
	goto aa
bh:
	jF = m.Env.PyObject_GetAttr(m, v, eA)
	a = m.M
	w = jF
	goto bi
bj:
	eC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eC {
		goto ai
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eD
	if eD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	jG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jH = m.G43
	if jG == jH {
		goto bt
	}
	aH = w
	ap = 0
	eI = b + 52
	eJ = -2147483648
bu:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	l = Fn11940(m, aH, eI, eJ, cw)
	a = m.M
	if ap == cw {
		goto z
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eK {
		goto z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eL
	if eL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	eM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eM {
		goto aj
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eN
	if eN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aj:
	eO = 0
	if l != 0 {
		goto bv
	}
	I = c
	J = 0
	K = 832
	L = eO
	goto a
bt:
	cu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eE {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eE + 1
bw:
	eF = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eF {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = eF + 1
bx:
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eG {
		goto ak
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eH
	if eH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	aH = cu
	ap = cv
	eI = b + 48
	eJ = 1
	goto bu
bv:
	jI = m.G5
	if l == jI {
		goto by
	}
	eP = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[271])))
	cx = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[289])))
	jK = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, cx, jK)
	a = m.M
	if aI == 0 {
		goto bz
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eQ {
		x = aI
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eQ + 1
	x = aI
al:
	jO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jP = m.G43
	if jO == jP {
		goto bA
	}
	aJ = x
	aq = 0
	eX = b + 52
	eY = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	eZ = 0
	e0 = Fn11940(m, aJ, eX, eY, eZ)
	a = m.M
	if aq == eZ {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e3 {
		goto am
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e4
	if e4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	if e0 != 0 {
		i = e0
		goto B
	}
	I = c
	J = l
	K = 834
	L = 0
	goto a
B:
	e8 = 0
	aK = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[290])))
	jR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[291])))
	jS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[271])))
	jT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[292])))
	f = Fn11941(m, aK+874752, e8, jQ, c, jR, jS, jT)
	a = m.M
	if f != 0 {
		goto bC
	}
	il = c
	im = l
	in = 838
	io = i
	ip = e8
	goto V
by:
	e5 = m.G5
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < e6 {
		i = e5
		goto B
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = e6 + 1
	i = e7
	goto B
bz:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto bD
	}
	jL = m.G11
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, eR, jM)
	a = m.M
	if jN == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	eS = Fn11955(m, cx)
	a = m.M
	if eS == 0 {
		goto Z
	}
	x = eS
	goto al
bA:
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eT {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eT + 1
bE:
	eU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = eU + 1
bF:
	eV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eV {
		goto an
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eW
	if eW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	aJ = cy
	aq = cz
	eX = b + 48
	eY = 2
	goto bB
bC:
	e9 = 0
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[293])))
	cA = m.Env.PyObject_CallObject(m, jV, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = cA
	if cA != 0 {
		goto bG
	}
	aL = 0
	c6 = aL
	c7 = aL
	c8 = l
	c9 = 838
	da = f
	db = aL
	dc = aL
	dd = e9
	de = aL
ao:
	hV = 0
	aY = c6
	aZ = c7
	a0 = hV
	a1 = hV
	a2 = c8
	a3 = c9
	a4 = da
	a5 = db
	a6 = dc
	a7 = dd
	a8 = de
h:
	hW = aY
	hX = aZ
	hY = a0
	hZ = a1
	h0 = a2
	h1 = a3
	bX = a4
	h2 = a5
	h3 = a6
	h4 = 0
	h5 = a7
	h6 = a8
bH:
	h7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h7 {
		goto ap
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h8
	if h8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ap:
	df = hW
	dg = hX
	dh = hY
	di = hZ
	dj = h0
	dk = h1
	dl = h5
	dm = h2
	dn = h3
	do = h4
	a9 = h6
bI:
	if a9 == 0 {
		goto C
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < h9 {
		goto C
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ia
	if ia != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
C:
	if di == 0 {
		ba = df
		bb = dg
		bc = dh
		bd = dj
		be = dk
		bf = i
		bg = dl
		bh = dm
		bi = dn
		bj = do
		goto l
	}
	bY = df
	bZ = dg
	b0 = dh
	b1 = di
	b2 = dj
	b3 = dk
	b4 = i
	b5 = dl
	b6 = dm
	b7 = dn
	b8 = do
	goto bb
bG:
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		fb = cA
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fa + 1
	jW = *(*int32)(unsafe.Add(a, uint32(f)+56))
	fb = jW
bJ:
	*(*int32)(unsafe.Add(a, uint32(fb)+8)) = i
	jX = m.G2
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = jX + 7421
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		iq = c
		ir = l
		is = 899
		it = i
		iu = 0
		iv = f
		goto U
	}
	fc = 0
	fd = m.Env.PyList_New(m, fc)
	a = m.M
	if fd == 0 {
		dp = c
		dq = fc
		dr = l
		ds = 900
		dt = i
		du = h
		dv = f
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fd
	jY = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[273])))
	fe = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fe {
		ff = cB
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fe + 1
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[273])))
	ff = j0
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ff
	j1 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[273])))
	fg = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fg {
		fh = cC
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fg + 1
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[273])))
	fh = j3
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fh
	fi = 0
	e = m.Env.PyList_New(m, fi)
	a = m.M
	if e == 0 {
		dp = c
		dq = fi
		dr = l
		ds = 903
		dt = i
		du = h
		dv = f
		goto w
	}
	j4 = m.G5
	fj = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < fj {
		goto bM
	}
	j5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j5))) = fj + 1
bM:
	j6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j6
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cD {
		fl = cD
		goto bN
	}
	fk = cD + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fk
	fl = fk
bN:
	j7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j7 {
		goto bO
	}
	fm = 0
	aU = fm
	aV = fm
	cU = fl
	aw = l
bP:
	if 1073741823 < cU {
		goto aq
	}
	g9 = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g9
	if g9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aq:
	ha = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[271])))
	cV = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[294])))
	lp = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, lo, cV, lp)
	a = m.M
	if aW == 0 {
		goto bQ
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hb {
		E = aW
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hb + 1
	E = aW
ar:
	lt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lu = m.G43
	if lt == lu {
		goto bR
	}
	hi = -2147483647
	ax = E
	hj = b + 52
	R = 0
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	lv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lv
	lw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[295])))
	if S == 0 {
		ht = ax
		hu = R
		goto bT
	}
	hk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hk {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hk + 1
bU:
	hl = m.Env.PyObject_Vectorcall(m, ax, hj, hi, S)
	a = m.M
	if R == 0 {
		goto D
	}
	hm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hm {
		goto D
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hn
	if hn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	ho = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ho {
		goto as
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hp
	if hp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	hq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hq {
		goto at
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hr
	if hr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	if hl != 0 {
		goto bV
	}
	hs = 0
	ht = hs
	hu = hs
bT:
	hv = 0
	df = aU
	dg = aV
	dh = hv
	di = hv
	dj = aw
	dk = 931
	dl = f
	dm = h
	dn = e
	do = ht
	a9 = hu
	goto bI
au:
	c6 = hR
	c7 = g
	c8 = hS
	c9 = hT
	da = l1
	db = h
	dc = e
	dd = f
	de = hU
	goto ao
i:
	hR = bU
	hS = bV
	hT = bW
	hU = fr
	goto au
av:
	bU = j
	bV = y
	bW = 907
	goto i
aw:
	hR = d
	hS = hO
	hT = hP
	hU = hQ
	goto au
E:
	hO = c4
	hP = c5
	hQ = 0
	goto aw
ax:
	c4 = hN
	c5 = 909
	goto E
c:
	hM = 0
	aY = d
	aZ = g
	a0 = hM
	a1 = az
	a2 = k
	a3 = aA
	a4 = l1
	a5 = h
	a6 = e
	a7 = f
	a8 = hM
	goto h
ay:
	az = Q
	aA = 922
	goto c
bO:
	cE = b + 52
	cF = 0
	j = cF
	aM = cF
	y = l
	cG = l1 + 16
	fn = cF
bW:
	g = *(*int32)(unsafe.Add(a, uint32(cG)))
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fo {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fo + 1
bX:
	if aM == 0 {
		goto F
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fp {
		goto F
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fq
	if fq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
F:
	fr = 0
	fs = m.Env.PyDict_Contains(m, h, g)
	a = m.M
	if fr <= fs {
		goto bY
	}
	bU = j
	bV = y
	bW = 906
	goto i
bZ:
	ln = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = n
	aV = g
	cU = ln
	aw = H
	goto bP
bY:
	if fs != 0 {
		goto b0
	}
	ft = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[271])))
	cH = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[274])))
	j9 = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j8, cH, j9)
	a = m.M
	if aN == 0 {
		goto b1
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		z = aN
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fu + 1
	z = aN
az:
	kd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ke = m.G43
	if kd == ke {
		goto b2
	}
	ar = z
	O = 0
	fB = cE
	fC = -2147483647
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	kf = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[295])))
	if P == 0 {
		fL = ar
		fM = O
		goto b4
	}
	fD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fD {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fD + 1
b5:
	d = m.Env.PyObject_Vectorcall(m, ar, fB, fC, P)
	a = m.M
	if O == 0 {
		goto G
	}
	fE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fE {
		goto G
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fF
	if fF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	fG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fG {
		goto aA
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fH
	if fH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	fI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fI {
		goto aB
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fJ
	if fJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	if d != 0 {
		goto b6
	}
	fK = 0
	fL = fK
	fM = fK
b4:
	aY = j
	aZ = g
	a0 = fL
	a1 = fM
	a2 = y
	a3 = 907
	a4 = l1
	a5 = h
	a6 = e
	a7 = f
	a8 = 0
	goto h
d:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if g6 <= bS {
		goto aC
	}
	if bS <= g6>>1 {
		goto aC
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g7 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g7 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bS + 1
	lk = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(lk+bS<<2))) = n
b8:
	g8 = fn + 1
	lm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g8 < lm {
		j = n
		aM = g
		y = H
		cG = cG + 4
		fn = g8
		goto bW
	}
	goto bZ
H:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	gr = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gr {
		goto aD
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gs
	if gs != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aD:
	Q = 0
	kX = m.Env.PyDict_SetItem(m, h, g, d)
	a = m.M
	if Q <= kX {
		goto b9
	}
	az = Q
	aA = 917
	goto c
e:
	if au != 0 {
		cP = au
		goto H
	}
	c4 = k
	c5 = 916
	goto E
ca:
	gp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if gh != 0 {
		goto cb
	}
	gq = gp
cc:
	kW = m.Env.PyLong_FromLong(m, gq+1)
	a = m.M
	au = kW
	goto e
b0:
	kP = m.Env.PyDict_GetItemRef(m, h, g, b+48)
	a = m.M
	if kP != 0 {
		goto f
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+87)))
	if kR&4 == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	aQ = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if aQ == 0 {
		goto f
	}
	kS = m.G54
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	m.Env.PyErr_SetObject(m, kT, aQ)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gj {
		goto f
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gk
	if gk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
f:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if gl != 0 {
		goto ce
	}
	bU = j
	bV = y
	bW = 927
	goto i
b1:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cf
	}
	ka = m.G11
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fv, kb)
	a = m.M
	if kc == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	fw = Fn11955(m, cH)
	a = m.M
	if fw == 0 {
		goto av
	}
	z = fw
	goto az
b2:
	cI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fx {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fx + 1
cg:
	fy = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fy {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fy + 1
ch:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto aE
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fA
	if fA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	ar = cI
	O = cJ
	fB = b + 48
	fC = 2
	goto b3
b6:
	if j == 0 {
		goto I
	}
	fN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fN {
		goto I
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fO
	if fO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	kg = m.G5
	if y != kg {
		k = y
		goto j
	}
	fP = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[271])))
	cK = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[296])))
	ki = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kh, cK, ki)
	a = m.M
	if aO == 0 {
		goto ci
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fQ {
		A = aO
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fQ + 1
	A = aO
aF:
	ko = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[297])))
	kp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fU == 0 {
		goto cj
	}
	kq = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, A, fT)
	a = m.M
	B = kq
ck:
	fV = 909
	ks = m.G5
	if B != 0 {
		goto cl
	}
	cL = 0
	hW = d
	hX = g
	hY = cL
	hZ = cL
	h0 = ks
	h1 = fV
	bX = l1
	h2 = h
	h3 = e
	h4 = A
	h5 = f
	h6 = cL
	goto bH
j:
	if d == g {
		goto aG
	}
	kz = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[298])))
	kA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(kA)+76))
	if gc == 0 {
		goto cm
	}
	kB = m.G30
	kC = m.T0[gc].(func(*base.Module, int32, int32, int32) int32)(m, d, gb, kB)
	a = m.M
	gd = kC
cn:
	ge = 0
	if ge <= gd {
		goto aG
	}
	az = ge
	aA = 915
	goto c
ci:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto co
	}
	kj = m.G11
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.G5
	km = m.Env.PyErr_GivenExceptionMatches(m, fR, kk)
	a = m.M
	if km == 0 {
		hN = kl
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	kn = m.G5
	fS = Fn11955(m, cK)
	a = m.M
	if fS == 0 {
		hN = kn
		goto ax
	}
	A = fS
	goto aF
cj:
	kr = m.Env.PyObject_GetAttr(m, A, fT)
	a = m.M
	B = kr
	goto ck
cl:
	fW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fW {
		goto aH
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fX
	if fX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aH:
	kt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ku = m.G43
	if kt == ku {
		goto cp
	}
	aP = B
	f2 = cE
	as = 0
	f3 = -2147483647
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	f4 = 0
	bO = Fn11940(m, aP, f2, f3, f4)
	a = m.M
	if as == f4 {
		goto J
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f5 {
		goto J
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f6
	if f6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
J:
	f7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f7 {
		goto aI
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f8
	if f8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aI:
	kv = m.G5
	if bO != 0 {
		goto cr
	}
	hO = kv
	hP = fV
	hQ = 0
	goto aw
cp:
	cM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fY {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fY + 1
cs:
	fZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fZ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fZ + 1
ct:
	f0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f0 {
		goto aJ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f1
	if f1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aJ:
	aP = cM
	f2 = b + 48
	as = cN
	f3 = 2
	goto cq
cr:
	kw = m.G5
	f9 = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < f9 {
		k = bO
		goto j
	}
	kx = m.G5
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = ga
	if ga != 0 {
		k = bO
		goto j
	}
	ky = m.G5
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
	k = bO
	goto j
aG:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kF = m.G36
	kG = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[299])))
	if gf != kF {
		goto cu
	}
	cO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if cO&1 == 0 {
		goto cv
	}
	gg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gg {
		cP = at
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gg + 1
	cP = at
	goto H
cm:
	kD = m.G30
	kE = m.Env.PyObject_SetAttr(m, d, gb, kD)
	a = m.M
	gd = kE
	goto cn
cu:
	kM = m.G35
	if gf != kM {
		goto cw
	}
	lF = *(*float64)(unsafe.Add(a, uint32(G)+8))
	kN = m.Env.PyFloat_FromDouble(m, base.F64_add(lF, float64(1)))
	a = m.M
	au = kN
	goto e
cv:
	gh = cO & 2
	gi = int32(uint32(cO) >> 3)
	if gi == 1 {
		goto ca
	}
	if gi != 2 {
		goto cx
	}
	lD = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	lE = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	i3 = lD<<30 | lE
	if gh != 0 {
		goto cy
	}
	i4 = i3
cz:
	kH = m.Env.PyLong_FromLongLong(m, i4+1)
	a = m.M
	au = kH
	goto e
cx:
	kI = m.G36
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+48))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, G, at)
	a = m.M
	au = kL
	goto e
cy:
	i4 = 0 - i3
	goto cz
cw:
	kO = m.Env.PyNumber_InPlaceAdd(m, G, at)
	a = m.M
	au = kO
	goto e
cd:
	kU = m.G54
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	m.Env.PyErr_SetObject(m, kV, g)
	a = m.M
	goto f
ce:
	if j == 0 {
		goto K
	}
	gm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gm {
		goto K
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gn
	if gn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	n = gl
	H = y
	goto d
cb:
	gq = 0 - gp
	goto cc
b9:
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gt {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gt + 1
cA:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gu
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	q = m.Env.PyObject_VectorcallMethod(m, kZ, b+48, int32(-2147483647), gu)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gv {
		goto aK
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gw
	if gw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	gx = 918
	if q == 0 {
		az = Q
		aA = gx
		goto c
	}
	k0 = m.G31
	if q == k0 {
		goto aL
	}
	k1 = m.G30
	if q == k1 {
		goto aL
	}
	k2 = m.G5
	if q != k2 {
		goto cB
	}
aL:
	k3 = m.G31
	gA = base.B2i32(q == k3)
cC:
	gB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gB {
		goto aM
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gC
	if gC != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	if gA == 0 {
		goto cD
	}
	gD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gD <= bP {
		goto aN
	}
	if bP <= gD>>1 {
		goto aN
	}
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gE {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gE + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bP + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(k4+bP<<2))) = d
	n = d
	H = k
	goto d
cB:
	gy = 0
	gz = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if gy <= gz {
		gA = gz
		goto cC
	}
	aY = d
	aZ = g
	a0 = gy
	a1 = 0
	a2 = k
	a3 = gx
	a4 = l1
	a5 = h
	a6 = e
	a7 = f
	a8 = q
	goto h
cD:
	k6 = m.G5
	if i == k6 {
		goto k
	}
	gF = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[271])))
	cR = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[296])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cR, k8)
	a = m.M
	if aR == 0 {
		goto cF
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gG {
		C = aR
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gG + 1
	C = aR
aO:
	lc = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[300])))
	ld = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if gK == 0 {
		goto cG
	}
	le = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, C, gJ)
	a = m.M
	D = le
cH:
	gL = 922
	if D != 0 {
		goto cI
	}
	aY = d
	aZ = g
	a0 = C
	a1 = Q
	a2 = k
	a3 = gL
	a4 = l1
	a5 = h
	a6 = e
	a7 = f
	a8 = 0
	goto h
aN:
	k5 = m.Env.PyList_Append(m, e, d)
	a = m.M
	if k5 != -1 {
		n = d
		H = k
		goto d
	}
	az = Q
	aA = 919
	goto c
k:
	g1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g1 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g1 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	bR = m.Env.PyObject_VectorcallMethod(m, lj, b+48, int32(-2147483646), int32(0))
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g2 {
		goto aP
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g3
	if g3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	if bR != 0 {
		goto cK
	}
	az = Q
	aA = 923
	goto c
cF:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto cL
	}
	k9 = m.G11
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gH, la)
	a = m.M
	if lb == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	gI = Fn11955(m, cR)
	a = m.M
	if gI == 0 {
		goto ay
	}
	C = gI
	goto aO
cG:
	lf = m.Env.PyObject_GetAttr(m, C, gJ)
	a = m.M
	D = lf
	goto cH
cI:
	gM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gM {
		goto aQ
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gN
	if gN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	lg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lh = m.G43
	if lg == lh {
		goto cM
	}
	aS = D
	av = 0
	gS = -2147483646
	gT = cE
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	gU = 0
	bQ = Fn11940(m, aS, gT, gS, gU)
	a = m.M
	if av == gU {
		goto L
	}
	gV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gV {
		goto L
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gW
	if gW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	gX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gX {
		goto aR
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gY
	if gY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aR:
	if bQ == 0 {
		c4 = k
		c5 = gL
		goto E
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gZ {
		goto k
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g0
	if g0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto k
cM:
	cS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gO {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gO + 1
cO:
	gP = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gP {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = gP + 1
cP:
	gQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gQ {
		goto aS
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gR
	if gR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aS:
	aS = cS
	av = cT
	gS = 3
	gT = b + 48
	goto cN
cK:
	g4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if !(g4 <= 1073741823) {
		n = d
		H = k
		goto d
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = g5
	if g5 != 0 {
		n = d
		H = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	n = d
	H = k
	goto d
aC:
	ll = m.Env.PyList_Append(m, aT, n)
	a = m.M
	if ll != -1 {
		goto b8
	}
	bU = n
	bV = H
	bW = 929
	goto i
aT:
	bx = l1
	by = aU
	bz = b
	bA = c
	bB = aV
	bC = aw
	bD = 931
	bE = i
	bF = f
	bG = h
	bH = e
	goto g
bQ:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto cQ
	}
	lq = m.G11
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, hc, lr)
	a = m.M
	if ls == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	hd = Fn11955(m, cV)
	a = m.M
	if hd == 0 {
		goto aT
	}
	E = hd
	goto ar
bR:
	cW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	he = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < he {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = he + 1
cR:
	hf = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hf {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hf + 1
cS:
	hg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hg {
		goto aU
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hh
	if hh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aU:
	hi = 2
	ax = cW
	hj = b + 48
	R = cX
	goto bS
bV:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hl
	hw = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hw {
		goto aV
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hx
	if hx != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aV:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		hz = cZ
		goto cT
	}
	hy = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hy
	hz = hy
cT:
	lx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if lx < 1 {
		hI = aU
		c2 = hz
		goto aW
	}
	hA = 0
	aX = aU
	hB = hA
	c0 = hA
cU:
	ly = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ly+c0)))
	hC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hC {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = hC + 1
cV:
	if aX == 0 {
		goto M
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hD {
		goto M
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hE
	if hE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	bT = Fn11940(m, f, b+52, -2147483647, c1)
	a = m.M
	if bT != 0 {
		goto cW
	}
	c6 = ay
	c7 = aV
	c8 = aw
	c9 = 938
	da = e
	db = h
	dc = e
	dd = f
	de = c1
	goto ao
aW:
	if 1073741823 < c2 {
		goto aX
	}
	hJ = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hJ
	if hJ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aX:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hK {
		hL = c3
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = hK + 1
	lB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hL = lB
cX:
	dw = l1
	dx = hI
	dy = b
	dz = c
	dA = aV
	dB = hL
	dC = e
	dD = aw
	dE = i
	dF = h
	dG = f
	goto bd
aY:
	lA = *(*int32)(unsafe.Add(a, uint32(e)))
	hI = ay
	c2 = lA
	goto aW
cW:
	hF = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hF {
		goto aZ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hG
	if hG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aZ:
	hH = hB + 1
	lz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hH < lz {
		aX = ay
		hB = hH
		c0 = c0 + 4
		goto cU
	}
	goto aY
	goto aY
}
func Fn12939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, gE, b, k, au, av, b9, bc, ca, bd, cb, be, cc, bf, cd, bg int32
	var ce, bh, cf, bi, cg, gF, gG, bj, ch, bk, ci, bl, cj, bm, ck, bn int32
	var cl, bo, cm, bp, cn, aw, gH, gI, gJ, gK, gL, co, cp, bq, br, gM int32
	var bs, bt, I, J, gN, gO, gP, gQ, cq, cr, gR, gS, gT, gU, K, c int32
	var bu, cs, gV, ct, gW, cu, gX, bv, gY, ab, cv, cw, gZ, g0, g1, g2 int32
	var g3, cx, q, g4, cy, g5, cz, g6, g7, D, cA, cB, cC, cD, cE, g8 int32
	var cF, g9, bw, ha, ac, cG, cH, hb, hc, hd, he, hf, cI, r, hg, cJ int32
	var hh, cK, hi, hj, n, cL, cM, cN, cO, hk, hl, o, cP, bx, cQ, cR int32
	var cS, hm, hn, ho, hp, hq, cT, cU, cV, cW, hr, cX, hs, by, ht, ad int32
	var cY, cZ, hu, hv, hw, hx, hy, c0, s, hz, c1, hA, c2, hB, hC, t int32
	var c3, c4, hD, hE, bz, bA, c5, c6, c7, c8, c9, L, ae, da, bB, e int32
	var db, dc, dd, de, hF, df, hG, hH, dg, dh, ax, di, hI, dj, bC, dk int32
	var dl, af, hJ, hK, hL, hM, dm, dn, do, hN, hO, hP, ay, dp, bD, dq int32
	var dr, bE, ds, ag, ah, dt, du, l, dv, dw, hQ, bF, z, ai, hR, hS int32
	var dx, dy, dz, dA, dB, aj, ak, dC, dD, hT, dE, hU, dF, hV, d, f int32
	var dG, hW, bG, hX, al, dH, dI, hY, hZ, h0, dJ, u, h1, dK, h2, dL int32
	var h3, h4, p, bH, dM, dN, h, bI, dO, h5, h6, h7, dP, h8, h9, ia int32
	var dQ, ib, ic, id, dR, ie, ig, ih, dS, ii, ij, ik, il, dT, im, in int32
	var io, bJ, ip, iq, ir, is, it, iu, dU, dV, iv, iw, bK, bL, dW, dX int32
	var dY, dZ, bM, d0, am, d1, E, d2, d3, d4, d5, ix, d6, iy, d7, iz int32
	var iA, d8, d9, ea, eb, iB, ec, bN, iC, iD, az, ed, ee, ef, eg, eh int32
	var bO, iE, iF, N, ei, ej, an, aA, ek, iG, F, el, iH, iI, A, em int32
	var en, eo, ep, bP, bQ, bR, iJ, eq, iK, er, iL, iM, v, es, iN, et int32
	var iO, eu, iP, iQ, ev, ew, bS, bT, bU, bV, ex, ey, ez, eA, eB, iR int32
	var eC, iS, eD, eE, eF, eG, bW, eH, O, bX, bY, bZ, b0, aB, aC, eI int32
	var eJ, eK, eL, eM, eN, P, Q, b1, R, S, T, U, aD, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, w, b2, iT, eZ, e0, b3, e1, ao int32
	var e2, b4, e3, x, y, b5, iU, e4, e5, iV, iW, aE, e6, e7, e8, e9 int32
	var fa, fb, iX, iY, aF, fc, fd, fe, ff, fg, aG, fh, fi, fj, fk, fl int32
	var fm, V, aH, aI, iZ, i0, aJ, fn, fo, fp, fq, fr, fs, ft, ap, fu int32
	var aK, fv, fw, fx, fy, fz, fA, aL, fB, fC, fD, aM, fE, fF, fG, aN int32
	var fH, fI, aq, fJ, fK, fL, fM, fN, i1, fO, fP, i2, i3, i4, B, C int32
	var fQ, i5, fR, i6, fS, fT, fU, aO, aP, aQ, aR, fV, fW, W, X, Y int32
	var aS, aT, aU, fX, fY, G, H, i7, fZ, i8, f0, i9, f1, ja, g, i int32
	var j, f2, jb, b6, b7, aV, aW, f3, Z, aa, f4, f5, aX, f6, f7, aY int32
	var f8, f9, aZ, ga, gb, a0, gc, gd, a1, ge, gf, a2, gg, gh, a3, gi int32
	var gj, gk, gl, ar, a4, jc, jd, je, a5, gm, gn, a6, gp, gq, a7, gr int32
	var gs, a8, gt, gu, a9, gv, gw, ba, gx, gy, bb, gz, gA, gB, gC, gD int32
	var as int32
	var b8, jf, jg, jh, ji int64
	_, _, _, _, _, _ = gJ, hM, hP, i0, i4, je
	at = 0
	gE = m.G0
	b = gE - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == at {
		as = at
		goto e
	}
	au = m.G1
	jf = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ji
	if l3 == 0 {
		goto Z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto f
	}
	if av == 0 {
		goto Z
	}
	b9 = l1 + l2<<2
	switch l2 {
	case 0:
		goto a3
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto ae
	case 6:
		goto af
	case 7:
		goto a4
	default:
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw + 9621
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw + 30796
	gH = m.G10
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, aw+124823, b+48)
	a = m.M
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a6 == 0 {
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gp {
		goto o
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gq
	if gq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a7 == 0 {
		goto p
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gr {
		goto p
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gs
	if gs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a8 == 0 {
		goto q
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gt {
		goto q
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gu
	if gu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a9 == 0 {
		goto r
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gv {
		goto r
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gw
	if gw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto s
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gx {
		goto s
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gy
	if gy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bb == 0 {
		goto t
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gz {
		goto t
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gA
	if gA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	gB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= gB {
		goto ag
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gC
	if gC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	gD = m.G1
	Fn12702(m, gD+9521, 849, gD+903)
	a = m.M
	as = at
e:
	m.G0 = b + 192
	return as
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a5 == 0 {
		goto g
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gm {
		goto g
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gn
	if gn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4 + 9621
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4 + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4 + 30796
	jc = m.G10
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_Format(m, jd, a4+124823, b+80)
	a = m.M
	goto f
a6:
	ar = J + 2
	goto c
a7:
	ar = J + 3
	goto c
a8:
	ar = l2 + br
	goto c
h:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	K = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bu
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cs + 1
a9:
	gV = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < ct {
		goto ba
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = ct + 1
ba:
	cu = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[306])))
	bv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[307])))
	gY = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bv, gY)
	a = m.M
	if ab == 0 {
		goto bb
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		q = ab
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv + 1
	q = ab
ah:
	g4 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[308])))
	g5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cz == 0 {
		goto bc
	}
	g6 = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, q, cy)
	a = m.M
	D = g6
bd:
	if D != 0 {
		goto be
	}
	fS = q
	fT = 851
bf:
	fU = 0
	aO = fS
	aP = fU
	aQ = fU
	aR = fT
bg:
	fV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fV {
		W = aP
		X = aQ
		Y = aR
		goto i
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fW
	if fW != 0 {
		W = aP
		X = aQ
		Y = aR
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	W = aP
	X = aQ
	Y = aR
i:
	if X == 0 {
		G = W
		H = Y
		goto u
	}
	aS = W
	aT = X
	aU = Y
bh:
	fX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fX {
		G = aS
		H = aU
		goto u
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fY
	if fY != 0 {
		G = aS
		H = aU
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	G = aS
	H = aU
u:
	i7 = m.G5
	if G != 0 {
		goto bi
	}
	g = i7
	i = c
	j = H
a:
	f2 = m.G1
	Fn12702(m, f2+9521, j, f2+903)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = jb
	b7 = g
	aV = 0
	aW = i
bj:
	if 1073741823 < b6 {
		Z = aV
		aa = aW
		goto v
	}
	f3 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = f3
	if f3 != 0 {
		Z = aV
		aa = aW
		goto v
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	Z = aV
	aa = aW
v:
	f4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f4 {
		goto ai
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f5
	if f5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aX == 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aY == 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f8 {
		goto x
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f9
	if f9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aZ == 0 {
		goto y
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ga {
		goto y
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gb
	if gb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a0 == 0 {
		goto z
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gc {
		goto z
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gd
	if gd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a1 == 0 {
		goto A
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ge {
		goto A
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gf
	if gf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a2 == 0 {
		goto B
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gg {
		goto B
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gh
	if gh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a3 == 0 {
		goto C
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gi {
		goto C
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gj
	if gj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= gk {
		as = Z
		goto e
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gl
	if gl != 0 {
		as = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	as = Z
	goto e
aj:
	co = 3
	cp = l2 & co
	if cp == co {
		bt = l2
		goto bk
	}
	bq = b + 144 + l2<<2
	br = 0
bl:
	gM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if gM == 0 {
		goto a8
	}
	bs = br + 1
	if cp^bs != 3 {
		bq = bq + 4
		br = bs
		goto bl
	}
	bt = l2 + bs
bk:
	if uint32(l2+-4) < 3 {
		goto h
	}
	I = b + 144 + bt<<2
	J = bt
bm:
	gN = *(*int32)(unsafe.Add(a, uint32(I)))
	if gN == 0 {
		ar = J
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if gO != 0 {
		goto bn
	}
	ar = J + 1
	goto c
a3:
	gK = m.G1
	gL = Fn12822(m, l3, b9, b+112, k, b+144, l2, av, gK+9621, 1)
	a = m.M
	if gL < 0 {
		goto f
	}
	goto aj
Z:
	if l2 != 7 {
		goto a5
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ch {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ch + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ci {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ci + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cj {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cj + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ck {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ck + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cl + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cm {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cm + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cn + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bp
	goto h
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cg {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cg + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
	gF = m.G1
	gG = Fn12822(m, l3, b9, b+112, k, b+144, l2, av, gF+9621, 1)
	a = m.M
	if gG < 0 {
		goto f
	}
	if 6 < uint32(l2) {
		goto h
	}
	goto aj
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cf {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cf + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bh
	goto aa
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ce {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ce + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bg
	goto ab
ad:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bf
	goto ac
ae:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cc + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = be
	goto ad
af:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cb {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cb + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bd
	goto ae
a4:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ca {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ca + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	goto af
bn:
	gP = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if gP == 0 {
		goto a6
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if gQ == 0 {
		goto a7
	}
	cq = J + 4
	if cq != 7 {
		I = I + 16
		J = cq
		goto bm
	}
	goto h
bb:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto ak
	}
	gZ = m.G11
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.G5
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cw, g0)
	a = m.M
	if g2 != 0 {
		goto bC
	}
	g = g1
	i = c
	j = 851
	goto a
ak:
	g3 = m.G5
	cx = Fn12705(m, bv)
	a = m.M
	if cx != 0 {
		q = cx
		goto ah
	}
	g = g3
	i = c
	j = 851
	goto a
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bc:
	g7 = m.Env.PyObject_GetAttr(m, q, cy)
	a = m.M
	D = g7
	goto bd
al:
	ja = m.G5
	g = ja
	i = c
	j = f1
	goto a
be:
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto am
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	cC = Fn12842(m, c, D)
	a = m.M
	if 0 <= cC {
		goto bD
	}
	B = D
	C = 851
d:
	fQ = *(*int32)(unsafe.Add(a, uint32(B)))
	i5 = m.G5
	if 1073741823 < fQ {
		g = i5
		i = c
		j = C
		goto a
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fR
	i6 = m.G5
	if fR != 0 {
		g = i6
		i = c
		j = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	f1 = C
	goto al
bD:
	cD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cD {
		goto an
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cE
	if cE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	g8 = m.G5
	if cC == 0 {
		d = g8
		f = c
		goto D
	}
	cF = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[306])))
	bw = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[309])))
	ha = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bw, ha)
	a = m.M
	if ac == 0 {
		goto bE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		r = ac
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG + 1
	r = ac
ao:
	hg = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[310])))
	hh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if cK == 0 {
		goto bF
	}
	hi = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, r, cJ)
	a = m.M
	n = hi
bG:
	if n != 0 {
		goto bH
	}
	aS = 0
	aT = r
	aU = 851
	goto bh
ap:
	fK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fK {
		goto aq
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fL
	if fL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	fM = 0
	fN = 856
	i1 = Fn12861(m)
	a = m.M
	if i1 != 0 {
		W = fM
		X = z
		Y = fN
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fJ
	fO = m.G1
	if z != 0 {
		goto bI
	}
	fP = 30796
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fO + fP
	i2 = m.G25
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_Format(m, i3, fO+60307, b+32)
	a = m.M
	W = fM
	X = z
	Y = fN
	goto i
D:
	dG = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[306])))
	bG = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[307])))
	hX = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hW, bG, hX)
	a = m.M
	if al == 0 {
		goto bK
	}
	dH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dH {
		u = al
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dH + 1
	u = al
ar:
	h1 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[311])))
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if dL == 0 {
		goto bL
	}
	h3 = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, u, dK)
	a = m.M
	p = h3
bM:
	bH = 858
	if p != 0 {
		goto bN
	}
	bP = u
	bQ = bH
	bR = 0
as:
	eJ = bP
	eK = 0
	eL = bQ
	eM = bR
bO:
	eN = 0
	P = eJ
	Q = eK
	b1 = eL
	R = eN
	S = eN
	T = eM
at:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	if R == aD {
		goto E
	}
	eO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eO {
		goto E
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eP
	if eP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	if S == 0 {
		goto F
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eQ {
		goto F
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eR
	if eR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	if P == 0 {
		goto G
	}
	eS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eS {
		goto G
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eT
	if eT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	if Q == 0 {
		goto H
	}
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eU {
		goto H
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV
	if eV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	if T == 0 {
		goto I
	}
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto I
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	eY = *(*int32)(unsafe.Add(a, uint32(U)+92))
	w = *(*int32)(unsafe.Add(a, uint32(eY)))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(eY))) = b2
	if w == b2 {
		goto bP
	}
	iT = m.G5
	if w != iT {
		goto bQ
	}
bP:
	if w == 0 {
		goto J
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eZ {
		goto J
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e0
	if e0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	e3 = 0
	x = e3
	y = e3
	b5 = b2
bR:
	Fn12840(m, U, b+188, b+184, b+180)
	a = m.M
	iU = m.G5
	if d == iU {
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e4 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e4 + 1
bS:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e5
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	aE = m.Env.PyObject_VectorcallMethod(m, iW, b+112, int32(-2147483647), e5)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e6 {
		goto au
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e7
	if e7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	if aE != 0 {
		goto bT
	}
	ap = 867
bU:
	fu = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = b5
	if aK == 0 {
		goto K
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fv {
		goto K
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fw
	if fw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	if y == 0 {
		goto L
	}
	fx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fx {
		goto L
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fy
	if fy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if x == 0 {
		goto M
	}
	fz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fz {
		goto M
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fA
	if fA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aL == 0 {
		goto N
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fB {
		goto N
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fC
	if fC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
N:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fD
	aM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aM == fD {
		goto O
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fE {
		goto O
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fF
	if fF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
O:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fG
	aN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aN == fG {
		aq = ap
		goto k
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fH {
		aq = ap
		goto k
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fI
	if fI != 0 {
		aq = ap
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aq = ap
k:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	g = d
	i = f
	j = aq
	goto a
bE:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto av
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.G5
	he = m.Env.PyErr_GivenExceptionMatches(m, cH, hc)
	a = m.M
	if he != 0 {
		goto bV
	}
	g = hd
	i = c
	j = 851
	goto a
av:
	hf = m.G5
	cI = Fn12705(m, bw)
	a = m.M
	if cI != 0 {
		r = cI
		goto ao
	}
	g = hf
	i = c
	j = 851
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bF:
	hj = m.Env.PyObject_GetAttr(m, r, cJ)
	a = m.M
	n = hj
	goto bG
bH:
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cL {
		goto aw
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	if cM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aw:
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cN + 1
bW:
	cO = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	o = m.Env.PyObject_VectorcallMethod(m, hl, b+112, int32(-2147483646), int32(0))
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto P
	}
	bx = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		cR = bx
		goto bX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		goto P
	}
	cR = cQ
bX:
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	hm = m.G5
	if o == 0 {
		g = hm
		i = c
		j = 851
		goto a
	}
	hn = m.G31
	if o == hn {
		goto ax
	}
	ho = m.G30
	if o == ho {
		goto ax
	}
	hp = m.G5
	if o != hp {
		goto bY
	}
ax:
	hq = m.G31
	cU = base.B2i32(o == hq)
bZ:
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto ay
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	hr = m.G5
	if cU == 0 {
		d = hr
		f = c
		goto D
	}
	cX = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[306])))
	by = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[315])))
	ht = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, hs, by, ht)
	a = m.M
	if ad == 0 {
		goto b0
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cY {
		s = ad
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cY + 1
	s = ad
az:
	hz = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[316])))
	hA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if c2 == 0 {
		goto b1
	}
	hB = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, s, c1)
	a = m.M
	t = hB
b2:
	if t != 0 {
		goto b3
	}
	fS = s
	fT = 856
	goto bf
bY:
	cT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= cT {
		cU = cT
		goto bZ
	}
	B = o
	C = 851
	goto d
b0:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto aA
	}
	hu = m.G11
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.G5
	hx = m.Env.PyErr_GivenExceptionMatches(m, cZ, hv)
	a = m.M
	if hx != 0 {
		goto b4
	}
	g = hw
	i = c
	j = 856
	goto a
aA:
	hy = m.G5
	c0 = Fn12705(m, by)
	a = m.M
	if c0 != 0 {
		s = c0
		goto az
	}
	g = hy
	i = c
	j = 856
	goto a
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
b1:
	hC = m.Env.PyObject_GetAttr(m, s, c1)
	a = m.M
	t = hC
	goto b2
b3:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto aB
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	hD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hE = m.G43
	if hD == hE {
		goto b5
	}
	c9 = b + 116
	L = 0
	ae = t
	da = -2147483648
b6:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	e = Fn12691(m, ae, c9, da, bB)
	a = m.M
	if L == bB {
		goto Q
	}
	db = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < db {
		goto Q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dc
	if dc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	dd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dd {
		goto aC
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = de
	if de != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	hF = m.G5
	if e != 0 {
		goto b7
	}
	g = hF
	i = c
	j = 856
	goto a
b5:
	bz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c5 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c5 + 1
b8:
	c6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < c6 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = c6 + 1
b9:
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c7 {
		goto aD
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c8
	if c8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	c9 = b + 112
	L = bA
	ae = bz
	da = 1
	goto b6
b7:
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hG = m.G21
	if df == hG {
		goto ca
	}
	hH = m.G20
	if df != hH {
		goto cb
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dg != 2 {
		af = dg
		goto aE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < di {
		dj = dh
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = di + 1
	hI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dj = hI
cc:
	bC = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dk <= 1073741823 {
		dr = dk
		bE = bC
		ds = ax
		goto aF
	}
	ag = bC
	ah = ax
aG:
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dt {
		aj = ag
		ak = ah
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du == 0 {
		dz = e
		dA = ag
		dB = ah
		goto aH
	}
	aj = ag
	ak = ah
l:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto aI
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	hT = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < dE {
		goto aJ
	}
	hU = m.G5
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = dF
	if dF != 0 {
		goto aJ
	}
	hV = m.G5
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
aJ:
	d = aj
	f = ak
	goto D
aH:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	aj = dA
	ak = dB
	goto l
cb:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto cd
	}
	B = e
	C = 856
	goto d
aF:
	*(*int32)(unsafe.Add(a, uint32(bE))) = dr + 1
	ag = bE
	ah = ds
	goto aG
ce:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dp {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp + 1
cf:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741824 <= dq {
		ag = bD
		ah = ay
		goto aG
	}
	dr = dq
	bE = bD
	ds = ay
	goto aF
aE:
	if af < 3 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hJ = m.G1
	hK = m.G25
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, hJ+124907, b)
	a = m.M
	B = e
	C = 856
	goto d
ca:
	dl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dl == 2 {
		goto ce
	}
	af = dl
	goto aE
cg:
	dm = 856
	if af < 0 {
		B = e
		C = dm
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	dn = m.G1
	if af == 1 {
		goto ch
	}
	do = 30796
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dn + do
	hN = m.G25
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, dn+60307, b+16)
	a = m.M
	B = e
	C = dm
	goto d
ch:
	do = 125401
	goto ci
cd:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto aK
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aK:
	hQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(hQ)+112))
	z = m.T0[bF].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if z == 0 {
		fJ = 0
		goto ap
	}
	ai = m.T0[bF].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ai == 0 {
		fJ = 1
		goto ap
	}
	hR = m.T0[bF].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hS = Fn12864(m, hR)
	a = m.M
	if !(0 <= hS) {
		aO = l
		aP = ai
		aQ = z
		aR = 856
		goto bg
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		aj = ai
		ak = z
		goto l
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		aj = ai
		ak = z
		goto l
	}
	dz = l
	dA = ai
	dB = z
	goto aH
m:
	eI = 0
	eJ = eI
	eK = eI
	eL = aB
	eM = aC
	goto bO
aL:
	aB = 858
	aC = 0
	goto m
bK:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto cj
	}
	hY = m.G11
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, dI, hZ)
	a = m.M
	if h0 == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	dJ = Fn12705(m, bG)
	a = m.M
	if dJ == 0 {
		goto aL
	}
	u = dJ
	goto ar
bL:
	h4 = m.Env.PyObject_GetAttr(m, u, dK)
	a = m.M
	p = h4
	goto bM
R:
	P = bX
	Q = bY
	b1 = bZ
	R = p
	S = 0
	T = b0
	goto at
b:
	bX = 0
	bY = O
	bZ = 859
	b0 = h
	goto R
n:
	eF = m.G5
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < eG {
		Z = eF
		aa = f
		goto v
	}
	bW = m.G5
	eH = eG + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eH
	b6 = eH
	b7 = bW
	aV = bW
	aW = f
	goto bj
ck:
	ey = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ey {
		goto aM
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ez
	if ez != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aM:
	eA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eA {
		goto aN
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eB
	if eB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	iR = m.G5
	eC = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < eC {
		goto cl
	}
	iS = m.G5
	*(*int32)(unsafe.Add(a, uint32(iS))) = eC + 1
cl:
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto n
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eE
	if eE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto n
S:
	ex = 0
	P = ex
	Q = bS
	b1 = bT
	R = ex
	S = bU
	T = bV
	goto at
cm:
	iJ = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[317])))
	iK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	er = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if er == 0 {
		goto cn
	}
	iL = m.T0[er].(func(*base.Module, int32, int32) int32)(m, K, eq)
	a = m.M
	v = iL
co:
	if v != 0 {
		goto cp
	}
	es = 0
	bS = es
	bT = an
	bU = A
	bV = es
	goto S
bN:
	dM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dM {
		goto aO
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dN
	if dN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aO:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		bI = 0
		bX = bI
		bY = bI
		bZ = 859
		b0 = bI
		goto R
	}
	dO = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[318])))
	h7 = m.Env.PyDict_SetItem(m, h, h6, gT)
	a = m.M
	if h7 < dO {
		O = dO
		goto b
	}
	dP = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[319])))
	ia = m.Env.PyDict_SetItem(m, h, h9, f)
	a = m.M
	if ia < dP {
		O = dP
		goto b
	}
	dQ = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[320])))
	id = m.Env.PyDict_SetItem(m, h, ic, gS)
	a = m.M
	if id < dQ {
		O = dQ
		goto b
	}
	dR = 0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[321])))
	ih = m.Env.PyDict_SetItem(m, h, ig, gR)
	a = m.M
	if ih < dR {
		O = dR
		goto b
	}
	dS = 0
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[322])))
	ik = m.G30
	il = m.Env.PyDict_SetItem(m, h, ij, ik)
	a = m.M
	if il < dS {
		O = dS
		goto b
	}
	dT = 0
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[323])))
	io = m.Env.PyDict_SetItem(m, h, in, cr)
	a = m.M
	if io < dT {
		O = dT
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	iq = m.G28
	if bJ == iq {
		goto aP
	}
	if ip&536870912 != 0 {
		goto aP
	}
	ir = m.G28
	is = m.Env.PyType_IsSubtype(m, bJ, ir)
	a = m.M
	if is == 0 {
		goto cq
	}
aP:
	it = Fn12856(m, h, k)
	a = m.M
	dU = it
cr:
	dV = 0
	if dV <= dU {
		goto cs
	}
	bX = h
	bY = 0
	bZ = 860
	b0 = dV
	goto R
cq:
	iu = Fn12857(m, h, k)
	a = m.M
	dU = iu
	goto cr
cs:
	iv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iw = m.G43
	if iv == iw {
		goto ct
	}
	bM = 0
	d0 = b + 116
	am = p
	d1 = -2147483647
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gU
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	E = Fn12691(m, am, d0, d1, h)
	a = m.M
	Fn12674(m, bM)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto aQ
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aQ:
	d4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d4 {
		goto aR
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d5
	if d5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aR:
	if E != 0 {
		goto cv
	}
	aB = bH
	aC = 0
	goto m
ct:
	bK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dW {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dW + 1
cw:
	dX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dX {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dX + 1
cx:
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dY {
		goto aS
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dZ
	if dZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	bM = bL
	d0 = b + 112
	am = bK
	d1 = 2
	goto cu
cv:
	ix = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[317])))
	iy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iy)+76))
	if d7 == 0 {
		goto cy
	}
	iz = m.T0[d7].(func(*base.Module, int32, int32, int32) int32)(m, K, d6, E)
	a = m.M
	d8 = iz
cz:
	d9 = 0
	if d9 <= d8 {
		goto cA
	}
	bS = 0
	bT = bH
	bU = E
	bV = d9
	goto S
cy:
	iA = m.Env.PyObject_SetAttr(m, K, d6, E)
	a = m.M
	d8 = iA
	goto cz
cA:
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ea {
		goto aT
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eb
	if eb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	iB = m.G5
	if d == iB {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ec + 1
cB:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	az = m.Env.PyObject_VectorcallMethod(m, iD, b+112, int32(-2147483647), bN)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ed {
		goto aU
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ee
	if ee != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aU:
	if az == 0 {
		aB = 862
		aC = bN
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ef {
		goto aV
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eg
	if eg != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aV:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eh + 1
cC:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	N = m.Env.PyObject_VectorcallMethod(m, iF, b+112, int32(-2147483647), bO)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto aW
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	an = 863
	if N == 0 {
		aB = an
		aC = bO
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	ek = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iG
	F = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[326])))
	if F == aA {
		bP = N
		bQ = an
		bR = aA
		goto as
	}
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = el + 1
cD:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[327])))
	A = m.Env.PyObject_Vectorcall(m, iI, b+112|4, int32(-2147483646), F)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < em {
		goto aX
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = en
	if en != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eo {
		goto aY
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ep
	if ep != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aY:
	if A != 0 {
		goto cm
	}
	bP = 0
	bQ = an
	bR = aA
	goto as
cn:
	iM = m.Env.PyObject_GetAttr(m, K, eq)
	a = m.M
	v = iM
	goto co
cp:
	iN = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[319])))
	iO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iO)+76))
	if eu == 0 {
		goto cE
	}
	iP = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, v, et, A)
	a = m.M
	ev = iP
cF:
	ew = 0
	if ew <= ev {
		goto ck
	}
	bS = v
	bT = an
	bU = A
	bV = ew
	goto S
cE:
	iQ = m.Env.PyObject_SetAttr(m, v, et, A)
	a = m.M
	ev = iQ
	goto cF
bQ:
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < e1 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = e1 + 1
cG:
	ao = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ao != 0 {
		goto cH
	}
	b4 = 0
aZ:
	x = b4
	y = b3
	b5 = w
	goto bR
cH:
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e2 {
		b4 = ao
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = e2 + 1
	b4 = ao
	goto aZ
j:
	fg = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = b5
	if aG == 0 {
		goto T
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fh {
		goto T
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fi
	if fi != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
T:
	if y == 0 {
		goto U
	}
	fj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fj {
		goto U
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fk
	if fk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if x == 0 {
		goto V
	}
	fl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fl {
		goto V
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fm
	if fm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	V = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aI == 0 {
		goto a0
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if iZ == V {
		goto a0
	}
	i0 = m.Env.PyException_SetTraceback(m, aI, V)
	a = m.M
a0:
	aJ = *(*int32)(unsafe.Add(a, uint32(U)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = aI
	if aJ == 0 {
		goto W
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fn {
		goto W
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fo
	if fo != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	if aH == 0 {
		goto X
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fp {
		goto X
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fq
	if fq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
X:
	if V == 0 {
		goto Y
	}
	fr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fr {
		goto Y
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fs
	if fs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ft
	aq = b1
	goto k
bT:
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e8 {
		goto a1
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e9
	if e9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a1:
	fa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fa {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fa + 1
cI:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	aF = m.Env.PyObject_VectorcallMethod(m, iY, b+112, int32(-2147483647), fb)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fc {
		goto a2
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fd
	if fd != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	if aF == 0 {
		ap = 868
		goto bU
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fe {
		goto j
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ff
	if ff != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto j
bI:
	fP = 125401
	goto bJ
bi:
	fZ = *(*int32)(unsafe.Add(a, uint32(G)))
	i8 = m.G5
	if !(fZ <= 1073741823) {
		g = i8
		i = c
		j = H
		goto a
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f0
	i9 = m.G5
	if f0 != 0 {
		g = i9
		i = c
		j = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f1 = H
	goto al
}
