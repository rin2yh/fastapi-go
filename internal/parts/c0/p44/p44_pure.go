//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p43"
	"unsafe"
)

func Fn902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 39787
	fA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aD
	}
	bC = Y + 6181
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
	bE = Y + 30144
aI:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bE
	fB = m.G10
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, Y+122397, n)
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
	Fn388(m, bH+39776, 6261, bH+2351)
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
	Fn388(m, e7+39776, l, e7+2351)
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
	d = Fn399(m, ap, bR, bS)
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
	ar = Fn399(m, fS, n+60, -2147483647)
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
	Fn401(m, ar, a8, a8)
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
	bJ = Fn410(m, a3)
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
	fp = Fn524(m, l3, l1+l2<<2, n+56, aZ, n+72, l2, aW, fo+39787, aZ)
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
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aI + 39787
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = aI + 7131
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = aI + 122975
	ft = m.G10
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, aI+122397, n+32)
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
	bC = Y + 7131
	goto aE
aF:
	bD = 1
	goto aG
aH:
	bE = Y + 122975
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
	f0 = Fn782(m, b, b9)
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
	f5 = Fn782(m, b, cc)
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
	ga = Fn782(m, b, ce)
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
	gl = Fn782(m, b, cl)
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
	at = Fn399(m, gw, n+60, -2147483647)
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
	Fn401(m, at, cw, cw)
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
	av = Fn399(m, gC, n+60, -2147483647)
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
	Fn401(m, av, cD, cD)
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
	g0 = Fn782(m, b, cX)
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
	g9 = Fn782(m, b, c2)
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
	hr = Fn782(m, b, de)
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
	hx = Fn782(m, b, di)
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
	hI = Fn782(m, b, dq)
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
	hS = Fn782(m, b, dx)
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
	hY = Fn782(m, b, dC)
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
	dt = Fn423(m, hO)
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
	h7 = Fn782(m, b, dK)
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
	dR = Fn423(m, in)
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
	jG = Fn782(m, b, eT)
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
	i8 = Fn782(m, b, ew)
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
	eo = Fn399(m, aB, el, em)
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
	iC = Fn782(m, b, d1)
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
	dZ = Fn410(m, bh)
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
	ji = Fn782(m, o, eH)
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
	aD = Fn399(m, je, n+60, -2147483647)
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
	Fn401(m, aD, eC, eC)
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
	jq = Fn782(m, o, eL)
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
	jy = Fn782(m, o, eP)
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
func Fn4887(m *base.Module, l0 int32) int32 {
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
	bU = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[35]))) = l0
	a3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[36]))) = a3
	bh = 0
	if a3 != 0 {
		goto ax
	}
	d = bh
	e = 1
a:
	kb = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[35])))
	if fW == 0 {
		goto ay
	}
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[36])))
	if d^1|base.B2i32(kd == 0) != 0 {
		bg = fW
		goto az
	}
	bS = m.G1
	Fn4905(m, bS+30146, e, bS+2009)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[35])))
	if fX == 0 {
		goto f
	}
	bg = fX
az:
	ke = m.G1
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[35]))) = 0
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
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[35])))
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
	m.Env.PyErr_SetString(m, f5, f3+120048)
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
	bZ = m.Env.PyImport_AddModuleRef(m, bY+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[37]))) = bZ
	if bZ == 0 {
		d = bh
		e = 1
		goto a
	}
	b0 = m.G1
	b1 = m.Env.PyImport_AddModuleRef(m, b0+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[38]))) = b1
	if b1 == 0 {
		d = bh
		e = 1
		goto a
	}
	b2 = 0
	bi = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[35])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[37])))
	f8 = m.Env.PyObject_SetAttrString(m, f6, bi+104043, f7)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk + 30151
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk + 60639
	b4 = b + 48
	ga = m.Env.PyOS_snprintf(m, b4, int32(200), bk+90976, b+b3)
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
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[39]))) = b7
	if b7 == 0 {
		d = b6
		e = 1
		goto a
	}
	b8 = 0
	b9 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, b9+122975, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[40]))) = ca
	if ca == 0 {
		d = b8
		e = 1
		goto a
	}
	cb = 0
	cc = m.G1
	cd = m.Env.PyUnicode_FromStringAndSize(m, cc+122975, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[41]))) = cd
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
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+348704+bn))))
	ao = cf
	a4 = ge | 65280
	W = bn + 1
aF:
	if a4&1 == 0 {
		goto aG
	}
	gf = m.G1
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf+348704+W))))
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
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(gk+348384+a8))))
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
	ci = gh + 348704 + W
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
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi+348704+W+2))))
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
	m.Env.PyErr_SetString(m, ka, j8+89267)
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
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[42]))) = cq
	if cq == 0 {
		goto i
	}
	gp = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, ap+7, int32(65))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[43]))) = cr
	if cr == 0 {
		goto i
	}
	gq = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, ap+72, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[44]))) = cs
	if cs == 0 {
		goto i
	}
	gr = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, ap+81, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[45]))) = ct
	if ct == 0 {
		goto i
	}
	gs = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, ap+93, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[46]))) = cu
	if cu == 0 {
		goto i
	}
	gt = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, ap+105, int32(97))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[47]))) = cv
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
	gv = *(*int32)(unsafe.Add(a, uint32(gu+924436+bv)))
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
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[48]))) = cz
	if cz == 0 {
		d = bw
		e = bx
		goto a
	}
	gy = m.G1
	cA = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[49]))) = cA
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
	cD = Fn4888(m, 0, cC+723824, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[50]))) = cD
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
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(gm+924436+a8+140))) = ba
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
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[51])))
	if gG == 0 {
		goto aT
	}
	by = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[35])))
	gI = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[52])))
	gJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[53])))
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
	gM = m.Env.PyDict_GetItemString(m, bz, gL+30151)
	a = m.M
	if gM != 0 {
		goto aU
	}
	cH = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[35])))
	gO = m.Env.PyDict_SetItemString(m, bz, cH+30151, gN)
	a = m.M
	if gO < 0 {
		goto d
	}
aU:
	gP = Fn4889(m)
	a = m.M
	if gP < 0 {
		goto d
	}
	gQ = Fn4890(m)
	a = m.M
	if gQ < 0 {
		goto d
	}
	gR = Fn4891(m)
	a = m.M
	if gR < 0 {
		goto d
	}
	gS = Fn4892(m)
	a = m.M
	if gS < 0 {
		goto d
	}
	O = 1
	gT = Fn4893(m)
	a = m.M
	if !(0 <= gT) {
		d = O
		e = 1
		goto a
	}
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[54])))
	bb = 0
	aq = Fn4894(m, gV, bb, bb, bb, bb)
	a = m.M
	if aq == 0 {
		d = O
		e = 3
		goto a
	}
	cI = 0
	cJ = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[36])))
	gX = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[54])))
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
	kl = *(*int64)(unsafe.Add(a, uint32(cM)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kl
	bA = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[56])))
	D = Fn4894(m, gZ, b+48, 2, bA, bA)
	a = m.M
	if D == 0 {
		d = O
		e = 4
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[57])))
	bc = 4
	cP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[55])))
	ar = Fn4895(m, D, cP)
	a = m.M
	if ar == 0 {
		aZ = D
		a0 = bc
		a1 = bA
		goto k
	}
	cQ = 0
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[36])))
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
	as = Fn4895(m, D, cO)
	a = m.M
	if as == 0 {
		aX = D
		aY = bc
		goto j
	}
	cT = 0
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[36])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g9
	bB = 0
	ha = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[62])))
	j = Fn4894(m, ha, b+48, 4, bB, bB)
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
	cY = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[61])))
	cZ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[60])))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[59])))
	P = 5
	c1 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[58])))
	at = Fn4895(m, j, c1)
	a = m.M
	if at == 0 {
		aZ = j
		a0 = P
		a1 = bB
		goto k
	}
	c2 = 0
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[36])))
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
	au = Fn4895(m, j, c0)
	a = m.M
	if au == 0 {
		aX = j
		aY = P
		goto j
	}
	c5 = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[36])))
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
	av = Fn4895(m, j, cZ)
	a = m.M
	if av == 0 {
		aX = j
		aY = P
		goto j
	}
	c8 = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[36])))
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
	aw = Fn4895(m, j, cY)
	a = m.M
	if aw == 0 {
		aX = j
		aY = P
		goto j
	}
	db = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[36])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[64])))
	dg = 1
	hp = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[65])))
	X = Fn4894(m, ho, b+48, dg, hp, dg)
	a = m.M
	if X == 0 {
		d = 1
		e = 7
		goto a
	}
	dh = 7
	hq = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[63])))
	ax = Fn4895(m, X, di)
	a = m.M
	if ax == 0 {
		aX = X
		aY = dh
		goto j
	}
	dj = 0
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[36])))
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
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[54])))
	Q = Fn4896(m, hv)
	a = m.M
	if Q == 0 {
		d = 1
		e = 9
		goto a
	}
	hw = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[66])))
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
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[67])))
	hC = m.Env.PyObject_RichCompare(m, Y, hB, bD)
	a = m.M
	ds = Fn4897(m, hC)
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
	iX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[68])))
	iY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[69])))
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
	i0 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[70])))
	i1 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[69])))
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
	i3 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[71])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[72])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[36])))
	i6 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[73])))
	ad = Fn4899(m, aQ+723776, bH, i3, i4, i5, i6)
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
	ae = Fn4898(m, J, b+52, -2147483647)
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
	eI = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[74])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hD
	bE = 0
	hE = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[76])))
	Z = Fn4894(m, hE, b+48, 1, bE, bE)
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
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[59])))
	aH = Fn4896(m, hK)
	a = m.M
	if aH != 0 {
		goto a9
	}
	d = 1
	e = dC
	goto a
a8:
	hF = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[75])))
	ay = Fn4895(m, Z, dw)
	a = m.M
	if ay == 0 {
		K = 10
		L = bE
		N = Z
		goto g
	}
	dx = 0
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[36])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hM
	az = Fn4898(m, aH, b+52, -2147483647)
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
	hN = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[36])))
	hO = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[69])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[59])))
	aI = Fn4896(m, hR)
	a = m.M
	if aI == 0 {
		d = 1
		e = dJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hT
	aA = Fn4898(m, aI, b+52, -2147483647)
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
	hU = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[36])))
	hV = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[77])))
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
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[75])))
	aJ = Fn4896(m, hY)
	a = m.M
	if aJ == 0 {
		d = 1
		e = dQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h0
	aB = Fn4898(m, aJ, b+52, -2147483647)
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
	h1 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[36])))
	h2 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[78])))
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
	h4 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[70])))
	h5 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[58])))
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
	h7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[79])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[72])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[36])))
	ia = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[80])))
	R = Fn4899(m, aK+723728, d0, h7, h8, h9, ia)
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
	ic = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[36])))
	id = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[79])))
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
	ig = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[81])))
	ih = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[72])))
	ii = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[82])))
	k = Fn4900(m, ig, ih, ii)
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
	ij = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[70])))
	ik = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[83])))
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
	im = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[84])))
	in = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[72])))
	io = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[36])))
	ip = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[85])))
	H = Fn4899(m, aM+723744, 2, im, in, io, ip)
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
	aa = Fn4901(m, H)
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
	eb = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[86])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[81])))
	iy = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[39])))
	S = Fn4902(m, ix, iy, k)
	a = m.M
	if S == 0 {
		K = 22
		L = k
		N = z
		goto g
	}
	iz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	Fn4903(m, z, S)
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
	iA = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[36])))
	iB = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[81])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[87])))
	iE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[72])))
	iF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[88])))
	c = Fn4900(m, iD, iE, iF)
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
	iG = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[70])))
	iH = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[89])))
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
	iJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[90])))
	iK = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[72])))
	iL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[36])))
	iM = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[91])))
	ab = Fn4899(m, aO+723760, eq, iJ, iK, iL, iM)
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
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = Fn4898(m, iP, b+52, -2147483647)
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
	eu = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[93])))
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
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[61])))
	J = Fn4896(m, iW)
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
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[61])))
	E = Fn4896(m, je)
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
	jf = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[68])))
	jg = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[69])))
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
	ji = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[94])))
	jj = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[77])))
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
	jl = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[70])))
	jm = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[95])))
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
	jo = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[71])))
	jp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[72])))
	jq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[36])))
	jr = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[96])))
	ag = Fn4899(m, aS+723792, eX, jo, jp, jq, jr)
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
	ah = Fn4898(m, E, b+52, -2147483647)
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
	e2 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[74])))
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
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[60])))
	A = Fn4896(m, jz)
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
	jA = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[68])))
	jB = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[58])))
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
	jD = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[94])))
	jE = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[97])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[70])))
	jH = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[97])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[71])))
	jK = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[72])))
	jL = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[36])))
	jM = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[98])))
	B = Fn4899(m, aV+723808, 0, jJ, jK, jL, jM)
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
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[99])))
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
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[78])))
	fg = Fn4896(m, jR)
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
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = jT + 3062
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
	ai = Fn4898(m, A, b+52, -2147483647)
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
	fl = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[74])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[87])))
	j0 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[39])))
	aj = Fn4902(m, jZ, j0, c)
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
	j2 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[36])))
	j3 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[87])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[36])))
	j6 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[100])))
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
	m.Env.PyErr_SetString(m, ki, kg+30146)
	a = m.M
	goto f
aA:
	f0 = 0
	goto aB
}
func Fn6223(m *base.Module, l0 int32) int32 {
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
	cv = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[101])))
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
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[101]))) = l0
	bk = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[102]))) = bk
	bN = 0
	if bk != 0 {
		goto aE
	}
	c = bN
	d = 1
a:
	kP = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[101])))
	if gF == 0 {
		goto aF
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[102])))
	if c^1|base.B2i32(kR == 0) != 0 {
		bM = gF
		goto aG
	}
	ct = m.G1
	Fn6236(m, ct+61492, d, ct+2450)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[101])))
	if gG == 0 {
		goto d
	}
	bM = gG
aG:
	kS = m.G1
	*(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[101]))) = 0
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
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[101])))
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
	m.Env.PyErr_SetString(m, gO, gM+121191)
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
	cA = m.Env.PyImport_AddModuleRef(m, cz+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[103]))) = cA
	if cA == 0 {
		c = bN
		d = 1
		goto a
	}
	cB = m.G1
	cC = m.Env.PyImport_AddModuleRef(m, cB+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[104]))) = cC
	if cC == 0 {
		c = bN
		d = 1
		goto a
	}
	cD = 0
	bO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[101])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[103])))
	gR = m.Env.PyObject_SetAttrString(m, gP, bO+104043, gQ)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bQ + 61497
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bQ + 60639
	cF = b + 48
	gT = m.Env.PyOS_snprintf(m, cF, int32(200), bQ+90976, b+cE)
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
	*(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[105]))) = cI
	if cI == 0 {
		c = cH
		d = 1
		goto a
	}
	cJ = 0
	cK = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, cK+122975, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[106]))) = cL
	if cL == 0 {
		c = cJ
		d = 1
		goto a
	}
	cM = 0
	cN = m.G1
	cO = m.Env.PyUnicode_FromStringAndSize(m, cN+122975, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[107]))) = cO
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
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW+376320+bT))))
	av = cQ
	bl = gX | 65280
	N = bT + 1
aM:
	if bl&1 == 0 {
		goto aN
	}
	gY = m.G1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY+376320+N))))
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
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3+376032+bp))))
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
	cT = g0 + 376320 + N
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
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1+376320+N+2))))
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
	m.Env.PyErr_SetString(m, kO, kM+89267)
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
	*(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[108]))) = c1
	if c1 == 0 {
		goto k
	}
	g8 = m.G1
	c2 = m.Env.PyBytes_FromStringAndSize(m, a0+5, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[109]))) = c2
	if c2 == 0 {
		goto k
	}
	g9 = m.G1
	c3 = m.Env.PyBytes_FromStringAndSize(m, a0+15, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[110]))) = c3
	if c3 == 0 {
		goto k
	}
	ha = m.G1
	c4 = m.Env.PyBytes_FromStringAndSize(m, a0+31, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[111]))) = c4
	if c4 == 0 {
		goto k
	}
	hb = m.G1
	c5 = m.Env.PyBytes_FromStringAndSize(m, a0+44, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[112]))) = c5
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
	hd = *(*int32)(unsafe.Add(a, uint32(hc+932868+b1)))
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
	*(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[113]))) = c9
	if c9 == 0 {
		c = b2
		d = b3
		goto a
	}
	hg = m.G1
	da = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[114]))) = da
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
	dd = Fn6224(m, 0, dc+748672, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[115]))) = dd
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
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(g6+932868+bp+112))) = br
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
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[116])))
	if hn == 0 {
		goto a0
	}
	b4 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[101])))
	hp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[117])))
	hq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[118])))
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
	ht = m.Env.PyDict_GetItemString(m, b5, hs+61497)
	a = m.M
	if ht != 0 {
		goto a1
	}
	dh = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[101])))
	hv = m.Env.PyDict_SetItemString(m, b5, dh+61497, hu)
	a = m.M
	if hv < 0 {
		goto e
	}
a1:
	C = m.G1
	b6 = m.G9
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[119]))) = b6
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[120]))) = b6
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121]))) = b6
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122]))) = C + 933260
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[123]))) = C + 933212
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[124]))) = C + 933204
	hw = Fn6225(m)
	a = m.M
	if hw < 0 {
		goto e
	}
	hx = Fn6226(m)
	a = m.M
	if hx < 0 {
		goto e
	}
	l = 1
	hy = Fn6227(m)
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
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[125])))
	di = 0
	aw = Fn6228(m, hA, di, di)
	a = m.M
	if aw == 0 {
		c = l
		d = 3
		goto a
	}
	dj = 0
	dk = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[102])))
	hC = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[125])))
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
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[126])))
	ax = Fn6228(m, hF, bs, bs)
	a = m.M
	if ax == 0 {
		c = l
		d = 4
		goto a
	}
	dn = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[102])))
	hH = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[126])))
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
	hJ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[129])))
	s = Fn6228(m, hL, b+48, 2)
	a = m.M
	if s == 0 {
		c = l
		d = 5
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[128])))
	bt = 5
	ds = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[127])))
	ay = Fn6229(m, s, ds)
	a = m.M
	if ay == 0 {
		bh = s
		bi = bt
		bj = bs
		goto m
	}
	dt = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[102])))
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
	az = Fn6229(m, s, dr)
	a = m.M
	if az == 0 {
		al = s
		am = bt
		goto f
	}
	dw = 0
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[102])))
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
	kZ = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k0
	hS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[132])))
	f = Fn6228(m, hS, b+48, 4)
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
	dB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[133])))
	dC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[131])))
	dD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[134])))
	H = 6
	dE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[130])))
	aA = Fn6229(m, f, dE)
	a = m.M
	if aA == 0 {
		al = f
		am = H
		goto f
	}
	dF = 0
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[102])))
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
	aB = Fn6229(m, f, dD)
	a = m.M
	if aB == 0 {
		al = f
		am = H
		goto f
	}
	dI = 0
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[102])))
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
	aC = Fn6229(m, f, dC)
	a = m.M
	if aC == 0 {
		al = f
		am = H
		goto f
	}
	dL = 0
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[102])))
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
	aD = Fn6229(m, f, dB)
	a = m.M
	if aD == 0 {
		al = f
		am = H
		goto f
	}
	dO = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[102])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[137])))
	t = Fn6228(m, h7, b+48, 2)
	a = m.M
	if t == 0 {
		c = l
		d = 7
		goto a
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[136])))
	bv = 7
	dV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[135])))
	aE = Fn6229(m, t, dV)
	a = m.M
	if aE == 0 {
		al = t
		am = bv
		goto f
	}
	dW = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[102])))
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
	aF = Fn6229(m, t, dU)
	a = m.M
	if aF == 0 {
		al = t
		am = bv
		goto f
	}
	dZ = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[102])))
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
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[125])))
	I = Fn6230(m, ig)
	a = m.M
	if I == 0 {
		c = l
		d = 9
		goto a
	}
	ih = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[138])))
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
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[139])))
	in = m.Env.PyObject_RichCompare(m, O, im, int32(5))
	a = m.M
	d8 = Fn6231(m, in)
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
	io = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[137])))
	P = Fn6228(m, ip, b+48, 1)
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
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[136])))
	a2 = Fn6230(m, iB)
	a = m.M
	if a2 == 0 {
		c = l
		d = eq
		goto a
	}
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iD
	aI = Fn6232(m, a2, b+52, -2147483647, er)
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
	iE = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[102])))
	iF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[141])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[142])))
	Q = Fn6228(m, iv, b+48, 1)
	a = m.M
	if Q != 0 {
		goto bd
	}
	c = 1
	d = 12
	goto a
bb:
	iq = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[140])))
	aG = Fn6229(m, P, ec)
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
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[102])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[140])))
	aH = Fn6229(m, Q, ej)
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
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[102])))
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
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[127])))
	u = Fn6230(m, iI)
	a = m.M
	if u == 0 {
		ah = ex
		ai = q
		aj = 0
		ak = bx
		goto i
	}
	by = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[105])))
	ey = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[143])))
	iK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[144])))
	iL = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[145])))
	e = Fn6233(m, u, iJ, ey, ey, q, iK, iL)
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
	iM = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[146])))
	iN = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[140])))
	iO = m.Env.PyDict_SetItem(m, D, iM, iN)
	a = m.M
	if iO < ca {
		cl = bz
		cm = ca
		cn = D
		goto w
	}
	a3 = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[147])))
	iQ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[144])))
	iR = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[102])))
	iS = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[148])))
	E = Fn6234(m, a3+748576, iP, iQ, iR, iS)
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
	eA = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[149])))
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
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[128])))
	r = Fn6230(m, i0)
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
	i1 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[150])))
	i2 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[151])))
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
	i4 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[152])))
	i5 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[153])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[154])))
	i8 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[155])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[146])))
	jb = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[156])))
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
	jd = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[157])))
	je = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[144])))
	jf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[102])))
	jg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[158])))
	R = Fn6234(m, a5+748592, jd, je, jf, jg)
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
	S = Fn6232(m, r, b+52, -2147483647, eM)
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
	eR = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[159])))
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
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[128])))
	v = Fn6230(m, jo)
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
	jp = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[160])))
	jq = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[161])))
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
	js = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[162])))
	jt = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[163])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[146])))
	jw = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[164])))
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
	jy = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[165])))
	jz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[144])))
	jA = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[102])))
	jB = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[166])))
	T = Fn6234(m, a7+748608, jy, jz, jA, jB)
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
	U = Fn6232(m, v, b+52, -2147483647, e3)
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
	e8 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[167])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[128])))
	w = Fn6230(m, jJ)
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
	jK = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[160])))
	jL = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[168])))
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
	jN = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[162])))
	jO = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[163])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[146])))
	jR = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[141])))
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
	jT = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[169])))
	jU = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[144])))
	jV = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[102])))
	jW = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[170])))
	V = Fn6234(m, a9+748624, jT, jU, jV, jW)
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
	W = Fn6232(m, w, b+52, -2147483647, fi)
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
	fn = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[171])))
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
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[128])))
	X = Fn6230(m, j4)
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
	j5 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[172])))
	j6 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[173])))
	j7 = m.Env.PyDict_SetItem(m, x, j5, j6)
	a = m.M
	if j7 < fs {
		bA = fs
		goto p
	}
	fu = 0
	fv = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[162])))
	j9 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[163])))
	ka = m.Env.PyDict_SetItem(m, x, j8, j9)
	a = m.M
	if ka < fu {
		bA = fu
		goto p
	}
	ch = 0
	fw = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[146])))
	kc = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[174])))
	kd = m.Env.PyDict_SetItem(m, x, kb, kc)
	a = m.M
	if kd < ch {
		bA = ch
		goto p
	}
	bc = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[175])))
	kf = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[144])))
	kg = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[102])))
	kh = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[176])))
	Y = Fn6234(m, bc+748640, ke, kf, kg, kh)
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
	Z = Fn6232(m, X, b+52, -2147483647, fx)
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
	fC = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[177])))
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
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[128])))
	L = Fn6230(m, kp)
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
	kq = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[146])))
	kr = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[178])))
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
	kt = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[179])))
	ku = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[144])))
	kv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[102])))
	kw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[180])))
	aa = Fn6234(m, be+748656, kt, ku, kv, kw)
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
	ab = Fn6232(m, L, b+52, -2147483647, fI)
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
	fN = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[181])))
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
	kD = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[143])))
	kE = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[105])))
	ac = Fn6235(m, u, kD, kE, e, q)
	a = m.M
	if ac == 0 {
		ag = fS
		goto g
	}
	kF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	fU = 0
	fV = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[102])))
	kH = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[143])))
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
	kJ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[102])))
	kK = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[182])))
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
	m.Env.PyErr_SetString(m, kW, kU+61492)
	a = m.M
	goto d
aH:
	gJ = 0
	goto aI
}
func Fn9336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, au, b, c, l, n, G, o, H, p, I, q, J, r, K, s int32
	var av, aw, ax, ay, L, az, aA, aB, aC, N, aD, aE, aF, aG, O, aH int32
	var aI, aJ, aK, P, aL, aM, aN, aO, Q, aP, aQ, aR, aS, R, aT, aU int32
	var aV, aW, S, aX, aY, aZ, a0, T, a1, a2, a3, a4, U, a5, a6, a7 int32
	var t, a8, u, a9, v, ba, w, V, W, x, X, y, Y, z, Z, A int32
	var aa, bb, ab, bc, bd, be, ac, bf, bg, bh, d, bi, ad, ae, bj, af int32
	var bk, bl, ag, B, bm, bn, ah, f, bo, ai, aj, bp, bq, br, bs, bt int32
	var C, bu, bv, bw, bx, ak, by, bz, bA, al, bB, bC, g, bD, bE, am int32
	var D, h, an, ao, ap, i, j, bF, bG, bH, E, k, aq, ar, as, at int32
	var e, bI, bJ, bK, bL, bM, bN, bO int64
	_, _, _ = bo, br, bH
	F = 0
	au = m.G0
	b = au - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	c = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == F {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 8183
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 30144
	bo = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto q
	}
	ai = f + 6181
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 4 {
		goto s
	}
	aj = 5
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, f+122397, b)
	a = m.M
c:
	E = 0
u:
	k = *(*int32)(unsafe.Add(a, uint32(b+128+E)))
	if k == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	as = E + 4
	if as != 52 {
		E = as
		goto u
	}
	at = m.G1
	Fn8947(m, at+8149, 508, at+918)
	a = m.M
v:
	m.G0 = b + 192
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 8183
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 30144
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, j+122397, b+32)
	a = m.M
	goto c
a:
	g = 0
	bD = m.G57
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	Fn8996(m, bE, g, g, g)
	a = m.M
	am = m.G1
	Fn8947(m, am+8149, 517, am+918)
	a = m.M
	D = g
w:
	h = *(*int32)(unsafe.Add(a, uint32(b+128+D)))
	if h == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	ap = D + 4
	if ap != 52 {
		D = ap
		goto w
	}
	goto v
l:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
	if 1073741823 < C {
		goto x
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = C + 1
x:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = m.G31
	ak = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ak {
		goto y
	}
	by = m.G31
	*(*int32)(unsafe.Add(a, uint32(by))) = ak + 1
y:
	bz = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bz
	bA = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < al {
		goto z
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = al + 1
z:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bC
	goto a
m:
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	C = bt
	goto l
f:
	switch l2 + -4 {
	case 0:
		W = 1
		goto n
	case 1:
		goto A
	default:
		goto p
	}
g:
	s = 0
	av = m.G1
	aw = Fn9245(m, l3, l1+l2<<2, b+64, s, b+128, l2, l, av+8183, s)
	a = m.M
	if aw < s {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ax != 0 {
		goto B
	}
	ay = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < L {
		goto C
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = L + 1
C:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aA
B:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aB != 0 {
		goto D
	}
	aC = m.G30
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < N {
		goto E
	}
	aD = m.G30
	*(*int32)(unsafe.Add(a, uint32(aD))) = N + 1
E:
	aE = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE
D:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aF != 0 {
		goto F
	}
	aG = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < O {
		goto G
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = O + 1
G:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aJ != 0 {
		goto H
	}
	aK = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < P {
		goto I
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = P + 1
I:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
H:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aN != 0 {
		goto J
	}
	aO = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Q {
		goto K
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = Q + 1
K:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aQ
J:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aR != 0 {
		goto L
	}
	aS = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < R {
		goto M
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = R + 1
M:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
L:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aV != 0 {
		goto N
	}
	aW = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < S {
		goto O
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = S + 1
O:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aZ != 0 {
		goto P
	}
	a0 = m.G31
	T = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < T {
		goto Q
	}
	a1 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a1))) = T + 1
Q:
	a2 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if a3 != 0 {
		goto R
	}
	a4 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < U {
		goto S
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = U + 1
S:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6
R:
	if 3 < uint32(l2) {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if a7 != 0 {
		goto T
	}
	i = l2
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	goto h
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	goto i
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < H {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	goto j
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	goto k
T:
	t = l2 + 1
	if t == 4 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+128+t<<2)))
	if a8 == 0 {
		i = t
		goto b
	}
	u = l2 + 2
	if u == 4 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+128+u<<2)))
	if a9 == 0 {
		i = u
		goto b
	}
	v = l2 + 3
	if v == 4 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+128+v<<2)))
	if ba == 0 {
		i = v
		goto b
	}
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	if W == 0 {
		goto ad
	}
	bb = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ab {
		goto ae
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab + 1
ae:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
ad:
	be = m.G30
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto af
	}
	bf = m.G30
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
af:
	bg = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bg
	bh = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	if d < 1073741824 {
		goto ag
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bi
ah:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = bj
ai:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	if 1073741823 < B {
		goto m
	}
	bn = m.G5
	ah = B + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ah
	C = ah
	goto l
A:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	W = 0
	goto n
ak:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	if d < 1073741822 {
		goto al
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	goto m
ag:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	if d != 1073741823 {
		goto ak
	}
	goto ah
al:
	bl = m.G5
	ag = d + 3
	*(*int32)(unsafe.Add(a, uint32(bl))) = ag
	B = ag
	goto ai
q:
	ai = f + 7131
	goto r
s:
	aj = 4
	goto t
}
func Fn10362(m *base.Module, l0 int32) int32 {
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
	bB = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[190])))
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
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[190]))) = l0
	aO = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[191]))) = aO
	a3 = 0
	if aO != 0 {
		goto ar
	}
	g = a3
	h = 1
b:
	kd = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[190])))
	if fy == 0 {
		goto as
	}
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[191])))
	if g^1|base.B2i32(kf == 0) != 0 {
		a2 = fy
		goto at
	}
	bz = m.G1
	Fn10373(m, bz+25372, h, bz+1487)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[190])))
	if fz == 0 {
		goto e
	}
	a2 = fz
at:
	kg = m.G1
	*(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[190]))) = 0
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
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[190])))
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
	m.Env.PyErr_SetString(m, fH, fF+118731)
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
	bG = m.Env.PyImport_AddModuleRef(m, bF+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[192]))) = bG
	if bG == 0 {
		g = a3
		h = 1
		goto b
	}
	bH = m.G1
	bI = m.Env.PyImport_AddModuleRef(m, bH+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[193]))) = bI
	if bI == 0 {
		g = a3
		h = 1
		goto b
	}
	bJ = 0
	a4 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[190])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[192])))
	fK = m.Env.PyObject_SetAttrString(m, fI, a4+104043, fJ)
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
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = a6 + 25377
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = a6 + 60639
	bL = o + 48
	fM = m.Env.PyOS_snprintf(m, bL, int32(200), a6+90976, o+bK)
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
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[194]))) = bO
	if bO == 0 {
		g = bN
		h = 1
		goto b
	}
	bP = 0
	bQ = m.G1
	bR = m.Env.PyBytes_FromStringAndSize(m, bQ+122975, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[195]))) = bR
	if bR == 0 {
		g = bP
		h = 1
		goto b
	}
	bS = 0
	bT = m.G1
	bU = m.Env.PyUnicode_FromStringAndSize(m, bT+122975, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[196]))) = bU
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
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+488880+a9))))
	ai = bW
	aP = fQ | 65280
	ab = a9 + 1
az:
	if aP&1 == 0 {
		goto aA
	}
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+488880+ab))))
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
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(fW+488576+aT))))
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
	bZ = fT + 488880 + ab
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
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+488880+ab+2))))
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
	m.Env.PyErr_SetString(m, kc, ka+89267)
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
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[197]))) = b8
	if b8 == 0 {
		goto o
	}
	f1 = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, b7+122, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[198]))) = b9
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
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+963940+bh)))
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
	cf = Fn10363(m, 0, ce+822864, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[199]))) = cf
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
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[199])))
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
	*(*int32)(unsafe.Add(a, uint32(fZ+963940+aT+148))) = aV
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
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[200])))
	if gb == 0 {
		goto aN
	}
	bi = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[190])))
	gd = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[201])))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[202])))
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
	gh = m.Env.PyDict_GetItemString(m, bj, gg+25377)
	a = m.M
	if gh != 0 {
		goto aO
	}
	cj = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[190])))
	gj = m.Env.PyDict_SetItemString(m, bj, cj+25377, gi)
	a = m.M
	if gj < 0 {
		goto f
	}
aO:
	K = m.G1
	bk = m.G9
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[203]))) = bk
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[204]))) = bk
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[205]))) = bk
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[206]))) = K + 964384
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[207]))) = K + 964352
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[208]))) = K + 964332
	gk = Fn10364(m)
	a = m.M
	if gk < 0 {
		goto f
	}
	gl = Fn10365(m)
	a = m.M
	if gl < 0 {
		goto f
	}
	L = 1
	gm = Fn10366(m)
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
	gn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[191])))
	gp = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[209])))
	gq = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[210])))
	gr = m.Env.PyDict_SetItem(m, gn, gp, gq)
	a = m.M
	if !(0 <= gr) {
		g = L
		h = 3
		goto b
	}
	aW = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[194])))
	ck = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[211])))
	gt = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[212])))
	gu = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[213])))
	i = Fn10367(m, 0, gs, ck, ck, gt, gu)
	a = m.M
	if i == 0 {
		g = L
		h = 9
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gw = m.G9
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[194])))
	cn = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[214])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[215])))
	gA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[212])))
	gB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[191])))
	gC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[216])))
	N = Fn10368(m, ar+822624, gz, gA, gB, gC)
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
	cq = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[217])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[218])))
	gK = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[212])))
	gL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[191])))
	gM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[219])))
	O = Fn10368(m, as+822640, gJ, gK, gL, gM)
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
	cw = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[220])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[221])))
	gU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[212])))
	gV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[191])))
	gW = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[222])))
	P = Fn10368(m, at+822656, gT, gU, gV, gW)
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
	cC = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[223])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[224])))
	g4 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[212])))
	g5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[191])))
	g6 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[225])))
	Q = Fn10368(m, au+822672, g3, g4, g5, g6)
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
	cI = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[226])))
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
	hd = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[194])))
	he = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[211])))
	cO = 9
	hf = m.G8
	ac = Fn10369(m, hf, he, hd, i)
	a = m.M
	if ac == 0 {
		aZ = cO
		goto g
	}
	hg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	cP = 0
	cQ = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[191])))
	hi = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[211])))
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
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[211])))
	aj = Fn10370(m, hl)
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
	r = Fn10371(m, t)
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
	z = Fn10372(m, r)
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
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[227])))
	hm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[212])))
	hn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[228])))
	l = Fn10367(m, z, r, c1, c1, hm, hn)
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
	hp = m.Env.PyDict_SetItemString(m, l, ho+104136, t)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[194])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[214])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[229])))
	hv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[212])))
	hw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[191])))
	hx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[230])))
	R = Fn10368(m, av+822688, hu, hv, hw, hx)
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
	c8 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[231])))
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
	hE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[232])))
	hF = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[212])))
	hG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[191])))
	hH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[233])))
	S = Fn10368(m, aw+822704, hE, hF, hG, hH)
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
	dc = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[234])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[227])))
	ad = Fn10369(m, z, hP, r, l)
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
	hR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[191])))
	hS = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[227])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[211])))
	ak = Fn10370(m, hV)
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
	p = Fn10371(m, u)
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
	v = Fn10372(m, p)
	a = m.M
	if v == 0 {
		fe = aY
		ff = u
		fg = p
		goto z
	}
	bq = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[235])))
	hW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[212])))
	hX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[236])))
	j = Fn10367(m, v, p, du, du, hW, hX)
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
	hZ = m.Env.PyDict_SetItemString(m, j, hY+104136, u)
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
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[194])))
	dz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[214])))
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
	h4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[237])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[212])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[191])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[238])))
	T = Fn10368(m, ax+822720, h4, h5, h6, h7)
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
	dB = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[239])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[240])))
	ig = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[212])))
	ih = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[191])))
	ii = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[241])))
	U = Fn10368(m, ay+822736, ie, ig, ih, ii)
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
	dF = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[242])))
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
	ip = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[243])))
	iq = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[212])))
	ir = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[191])))
	is = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[244])))
	V = Fn10368(m, az+822752, ip, iq, ir, is)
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
	dJ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[234])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[235])))
	ae = Fn10369(m, v, iA, p, j)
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
	iC = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[191])))
	iD = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[235])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[211])))
	al = Fn10370(m, iG)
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
	s = Fn10371(m, w)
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
	A = Fn10372(m, s)
	a = m.M
	if A == 0 {
		G = d1
		H = w
		I = s
		J = 0
		goto d
	}
	br = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[245])))
	iH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[212])))
	iI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[246])))
	n = Fn10367(m, A, s, d2, d2, iH, iI)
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
	iK = m.Env.PyDict_SetItemString(m, n, iJ+104136, w)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[194])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[214])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[247])))
	iQ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[212])))
	iR = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[191])))
	iS = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[248])))
	W = Fn10368(m, aA+822768, iP, iQ, iR, iS)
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
	ea = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[249])))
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
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[250])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[212])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[191])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[251])))
	X = Fn10368(m, aB+822784, iZ, i0, i1, i2)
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
	ef = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[252])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[245])))
	af = Fn10369(m, A, ja, s, n)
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
	jc = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[191])))
	jd = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[245])))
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
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[211])))
	am = Fn10370(m, jg)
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
	q = Fn10371(m, y)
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
	x = Fn10372(m, q)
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
	jk = m.Env.PyDict_SetItemString(m, k, jj+104136, y)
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
	eA = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[253])))
	jh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[212])))
	ji = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[254])))
	k = Fn10367(m, x, q, eA, eA, jh, ji)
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
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[194])))
	eG = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[214])))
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
	jp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[255])))
	jq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[212])))
	jr = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[191])))
	js = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[256])))
	Y = Fn10368(m, aC+822800, jp, jq, jr, js)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[257])))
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
	jz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[258])))
	jA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[212])))
	jB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[191])))
	jC = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[259])))
	Z = Fn10368(m, aD+822816, jz, jA, jB, jC)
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
	eO = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[260])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[261])))
	jK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[212])))
	jL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[191])))
	jM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[262])))
	aa = Fn10368(m, aE+822832, jJ, jK, jL, jM)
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
	eT = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[263])))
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
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[253])))
	ag = Fn10369(m, x, jU, q, k)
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
	jW = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[191])))
	jX = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[253])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[264])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[212])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[191])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[265])))
	ah = Fn10368(m, aF+822848, jZ, j0, j1, j2)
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
	j4 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[191])))
	j5 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[264])))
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
	j7 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[191])))
	j8 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[266])))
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
	m.Env.PyErr_SetString(m, kk, ki+25372)
	a = m.M
	goto e
au:
	fC = 0
	goto av
}
func Fn11952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	lC = *(*int64)(unsafe.Add(a, uint32(i6)+uint32(_consts[267])))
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
	i8 = Fn11866(m, l2, aE, b+48, aE, b+44, aE, cn, i7+40344, aE)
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
	bL = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[268])))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[269])))
	if dU < 1 {
		goto P
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if jf != 28 {
		goto P
	}
	dV = m.G1
	dW = dU + -1
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[269]))) = dW
	N = *(*int32)(unsafe.Add(a, uint32(dV+974084+dW<<2)+2492))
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
	jj = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[270])))
	bM = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[271])))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[272])))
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
	Fn11698(m, iI+40330, iE, iI+1643)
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
	Fn11698(m, dQ+40330, 796, dQ+1643)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ + 40344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ + 30144
	jb = m.G10
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_Format(m, jc, bJ+122397, b)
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
	eA = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[273])))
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
	d6 = Fn11701(m, bM)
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
	o = Fn11686(m, aF, ef, eg, cr)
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[274])))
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
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[275])))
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
	ez = Fn11701(m, bM)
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
	l = Fn11686(m, aH, eI, eJ, cw)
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
	jJ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[270])))
	cx = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[276])))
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
	e0 = Fn11686(m, aJ, eX, eY, eZ)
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
	jQ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[277])))
	jR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[278])))
	jS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[270])))
	jT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[279])))
	f = Fn11687(m, aK+849504, e8, jQ, c, jR, jS, jT)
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
	eS = Fn11701(m, cx)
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
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[280])))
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
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = jX + 7253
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
	cB = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[281])))
	fe = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fe {
		ff = cB
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fe + 1
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[281])))
	ff = j0
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ff
	j1 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[281])))
	fg = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fg {
		fh = cC
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fg + 1
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[281])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[270])))
	cV = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[282])))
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
	S = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[283])))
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
	j8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[270])))
	cH = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[284])))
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
	P = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[283])))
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
	fw = Fn11701(m, cH)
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
	kh = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[270])))
	cK = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[285])))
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
	fT = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[286])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[287])))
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
	fS = Fn11701(m, cK)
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
	bO = Fn11686(m, aP, f2, f3, f4)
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
	at = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[288])))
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
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[289])))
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
	k7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[270])))
	cR = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[285])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[290])))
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
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[291])))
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
	gI = Fn11701(m, cR)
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
	bQ = Fn11686(m, aS, gT, gS, gU)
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
	hd = Fn11701(m, cV)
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
	bT = Fn11686(m, f, b+52, -2147483647, c1)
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
func Fn12681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	jf = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[295])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw + 9422
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw + 30144
	gH = m.G10
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, aw+122397, b+48)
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
	Fn12445(m, gD+9322, 849, gD+854)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4 + 9422
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4 + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4 + 30144
	jc = m.G10
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_Format(m, jd, a4+122397, b+80)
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
	gX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[296])))
	bv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[297])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[298])))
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
	Fn12445(m, f2+9322, j, f2+854)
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
	gL = Fn12564(m, l3, b9, b+112, k, b+144, l2, av, gK+9422, 1)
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
	gG = Fn12564(m, l3, b9, b+112, k, b+144, l2, av, gF+9422, 1)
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
	cx = Fn12448(m, bv)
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
	cC = Fn12584(m, c, D)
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
	g9 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[296])))
	bw = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[299])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[300])))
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
	i1 = Fn12603(m)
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
	fP = 30144
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fO + fP
	i2 = m.G25
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_Format(m, i3, fO+59132, b+32)
	a = m.M
	W = fM
	X = z
	Y = fN
	goto i
D:
	dG = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[296])))
	bG = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[297])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[301])))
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
	Fn12582(m, U, b+188, b+184, b+180)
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
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[302])))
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
	cI = Fn12448(m, bw)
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
	hk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[304])))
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
	hs = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[296])))
	by = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[305])))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[306])))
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
	c0 = Fn12448(m, by)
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
	e = Fn12434(m, ae, c9, da, bB)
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
	hM = m.Env.PyErr_Format(m, hL, hJ+122481, b)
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
	do = 30144
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dn + do
	hN = m.G25
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, dn+59132, b+16)
	a = m.M
	B = e
	C = dm
	goto d
ch:
	do = 122975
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
	hS = Fn12606(m, hR)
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
	dJ = Fn12448(m, bG)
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
	eq = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[307])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[308])))
	h7 = m.Env.PyDict_SetItem(m, h, h6, gT)
	a = m.M
	if h7 < dO {
		O = dO
		goto b
	}
	dP = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[309])))
	ia = m.Env.PyDict_SetItem(m, h, h9, f)
	a = m.M
	if ia < dP {
		O = dP
		goto b
	}
	dQ = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[310])))
	id = m.Env.PyDict_SetItem(m, h, ic, gS)
	a = m.M
	if id < dQ {
		O = dQ
		goto b
	}
	dR = 0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[311])))
	ih = m.Env.PyDict_SetItem(m, h, ig, gR)
	a = m.M
	if ih < dR {
		O = dR
		goto b
	}
	dS = 0
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[312])))
	ik = m.G30
	il = m.Env.PyDict_SetItem(m, h, ij, ik)
	a = m.M
	if il < dS {
		O = dS
		goto b
	}
	dT = 0
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[313])))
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
	it = Fn12598(m, h, k)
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
	iu = Fn12599(m, h, k)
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
	E = Fn12434(m, am, d0, d1, h)
	a = m.M
	Fn12417(m, bM)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[307])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[302])))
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
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[314])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iG
	F = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[316])))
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
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[317])))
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
	et = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[309])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[302])))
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
	fP = 122975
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
func Fn13757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hi, b, bw, hj, cv, bx, by, cw, bz, cx, bA, cy, hk, hl, cz, hm int32
	var cA, hn, cB, bB, cC, ho, cD, hp, cE, bC, cF, aJ, cG, bD, hq, aK int32
	var hr, hs, ht, aL, cH, cI, bE, aM, cJ, cK, aN, cL, bF, bG, bH, cM int32
	var hu, cN, hv, cO, cP, hw, cQ, hx, cR, cS, aO, cT, c, E, bI, s int32
	var bJ, cU, hy, hz, hA, hB, R, hC, cV, cW, cX, hD, hE, hF, aP, cY int32
	var cZ, aQ, c0, c1, aR, c2, c3, c4, c5, c6, c7, c8, bK, hG, hH, c9 int32
	var da, db, dc, dd, hI, hJ, de, df, dg, hK, bL, aS, dh, e, di, hL int32
	var hM, dj, aT, hN, hO, hP, hQ, al, aU, aV, dk, dl, dm, dn, hR, bM int32
	var hS, am, do, dp, hT, hU, hV, dq, bN, F, hW, dr, hX, ds, hY, hZ int32
	var t, dt, du, dv, h0, h1, aW, aX, dw, dx, dy, dz, dA, S, an, dB int32
	var dC, T, dD, dE, dF, dG, dH, bO, bP, bQ, dI, dJ, l, n, aY, v int32
	var h2, bR, G, h3, dK, bS, dL, bT, dM, h4, aZ, i, j, dN, h5, bU int32
	var h6, ao, dO, dP, h7, h8, h9, bV, H, ia, dQ, ib, dR, ic, id, u int32
	var dS, dT, ie, dU, ig, dV, ih, ii, I, ij, ik, a0, bW, dW, dX, dY int32
	var dZ, ap, d0, d1, U, f, d2, d3, d4, d5, d6, d7, d8, d9, il, im int32
	var ea, eb, a1, ec, in, ed, a2, ee, ef, aq, io, ip, iq, ir, eg, eh int32
	var is, it, iu, ar, ei, as, ej, bX, bY, ek, el, k, em, en, bZ, iv int32
	var b0, V, at, eo, ep, eq, iw, er, es, ix, iy, iz, iA, iB, a3, et int32
	var o, h, eu, a4, b1, ev, ew, ex, ey, ez, eA, iC, iD, iE, iF, W int32
	var eB, eC, a5, eD, eE, a6, eF, eG, a7, eH, eI, B, b2, eJ, X, eK int32
	var Y, eL, w, d, eM, iG, b3, iH, au, eN, eO, iI, iJ, iK, eP, g int32
	var iL, iM, iN, iO, eQ, iP, eR, b4, eS, eT, b5, eU, iQ, eV, b6, eW int32
	var iR, av, eX, b7, b8, eY, iS, eZ, b9, Z, iT, iU, iV, a8, ca, e0 int32
	var cb, e1, iW, e2, cc, e3, iX, e4, aw, cd, iY, a9, e5, e6, iZ, i0 int32
	var ba, e7, e8, e9, fa, fb, fc, ax, fd, i1, fe, i2, ce, i3, ay, ff int32
	var fg, i4, i5, i6, fh, x, i7, fi, i8, fj, i9, ja, y, cf, fk, fl int32
	var jb, jc, cg, ch, fm, fn, fo, fp, aa, az, fq, fr, fs, ab, ft, fu int32
	var fv, fw, ci, fx, jd, je, jf, fy, fz, fA, fB, fC, jg, jh, ji, jj int32
	var bb, fD, jk, cj, jl, aA, fE, fF, jm, jn, jo, fG, z, jp, fH, jq int32
	var fI, jr, js, A, fJ, fK, fL, jt, ju, ck, cl, fM, fN, fO, fP, aB int32
	var ac, fQ, fR, bc, fS, fT, fU, fV, fW, fX, bd, fY, fZ, f0, be, f1 int32
	var f2, f3, bf, f4, f5, f6, bg, f7, f8, f9, ga, gb, gc, gd, jv, jw int32
	var ge, gf, gg, gh, gi, jx, cm, jy, aC, gj, gk, jz, jA, jB, gl, cn int32
	var gm, jC, jD, gn, C, jE, jF, bh, bi, gp, gq, gr, gs, ad, gt, aD int32
	var gu, co, gv, gw, gx, gy, gz, bj, bk, bl, bm, gA, aE, aF, aG, aH int32
	var gB, bn, gC, gD, gE, gF, gG, gH, gI, gJ, gK, bo, gL, gM, gN, gO int32
	var gP, p, q, r, cp, J, K, L, N, O, P, cq, ae, cr, af, cs int32
	var ct, cu, bp, gQ, gR, bq, gS, gT, br, gU, gV, gW, gX, gY, gZ, g0 int32
	var ag, ah, ai, aj, ak, g1, g2, g3, g4, g5, g6, D, Q, g7, g8, bs int32
	var g9, ha, bt, hb, hc, bu, hd, he, bv, hf, hg, aI int32
	var hh, jG, jH int64
	_, _, _, _, _, _, _, _ = ht, hC, hF, ir, iu, iz, i0, jf
	hi = m.G0
	b = hi - 192
	m.G0 = b
	hh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hh
	bw = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hj
	jG = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jH
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto af
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx < 0 {
		goto p
	}
	if bx == 0 {
		goto af
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 18031
	hC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a9
	}
	cV = R + 6181
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	if l2 < 1 {
		goto bb
	}
	cW = 3
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	if l2 < 1 {
		goto bd
	}
	cX = R + 30144
be:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cX
	hD = m.G10
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, R+122397, b)
	a = m.M
i:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aP == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cZ
	if cZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aQ == 0 {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c0 {
		goto r
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c1
	if c1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aR == 0 {
		goto s
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c2 {
		goto s
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = c3
	if c3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	c4 = m.G1
	Fn13657(m, c4+17968, 241, c4+1691)
	a = m.M
	aI = 0
j:
	m.G0 = b + 192
	return aI
e:
	g7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g7 {
		goto aj
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g8
	if g8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bs == 0 {
		goto t
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < g9 {
		goto t
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ha
	if ha != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bt == 0 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hb {
		goto u
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hc
	if hc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
u:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bu == 0 {
		goto v
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hd {
		goto v
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = he
	if he != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
v:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bv == 0 {
		aI = D
		goto j
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hf {
		aI = D
		goto j
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hg
	if hg != 0 {
		aI = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aI = D
	goto j
w:
	if ag == 0 {
		goto x
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g1 {
		goto x
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g2
	if g2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < g3 {
		goto y
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = g4
	if g4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if ai == 0 {
		D = ah
		Q = aj
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g5 {
		D = ah
		Q = aj
		goto e
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g6
	if g6 != 0 {
		D = ah
		Q = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	D = ah
	Q = aj
	goto e
z:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bp == 0 {
		goto A
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gQ {
		goto A
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gR
	if gR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
A:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bq == 0 {
		goto B
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gS {
		goto B
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gT
	if gT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
B:
	br = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if br == 0 {
		goto C
	}
	gU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gU {
		goto C
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gV
	if gV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
C:
	if af == 0 {
		goto D
	}
	gW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gW {
		goto D
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gX
	if gX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
D:
	if ae == 0 {
		goto E
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gY {
		goto E
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gZ
	if gZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	g0 = m.G1
	Fn13657(m, g0+17968, ct, g0+1691)
	a = m.M
	ag = cq
	ah = 0
	ai = cr
	aj = cs
	ak = cu
	goto w
c:
	cq = J
	ae = 0
	cr = K
	af = L
	cs = N
	ct = O
	cu = P
	goto z
a:
	cp = 0
	J = p
	K = cp
	L = cp
	N = q
	O = r
	P = cp
	goto c
ak:
	if c7 != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c8 + 1
bg:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	c9 = m.Env.PyObject_VectorcallMethod(m, hH, b+128, int32(-2147483647), bK)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dc
	if c9 == dc {
		goto bh
	}
	D = c9
	Q = c
	goto e
bi:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if c5 <= c6 {
		c7 = c6
		goto ak
	}
	p = c5
	q = c
	r = 252
	goto a
F:
	s = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bJ
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cU + 1
bj:
	hy = m.G31
	if E == hy {
		goto am
	}
	hz = m.G30
	if E == hz {
		goto am
	}
	hA = m.G5
	if E != hA {
		goto bi
	}
am:
	hB = m.G31
	c7 = base.B2i32(E == hB)
	goto ak
af:
	bE = 0
	switch l2 + -1 {
	case 0:
		bF = bE
		bG = bE
		goto an
	case 1:
		cK = bE
		goto ao
	case 2:
		goto bk
	default:
		goto a8
	}
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aL == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto i
ag:
	hk = m.G1
	hl = Fn13703(m, l3, l1+l2<<2, b+128, b+160, l2, bx, hk+18031)
	a = m.M
	if hl < 0 {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cz != 0 {
		bB = cz
		goto bl
	}
	hm = m.G31
	cA = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < cA {
		goto bm
	}
	hn = m.G31
	*(*int32)(unsafe.Add(a, uint32(hn))) = cA + 1
bm:
	cB = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cB
	bB = cB
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cC != 0 {
		bC = cC
		goto bn
	}
	ho = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < cD {
		goto bo
	}
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(hp))) = cD + 1
bo:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	bC = cE
bn:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cF != 0 {
		bD = cF
		goto bp
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cG {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cG + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	bD = aJ
bp:
	if l2 != 0 {
		c = bC
		E = bB
		bI = bD
		goto F
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hq != 0 {
		c = bC
		E = bB
		bI = bD
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK + 18031
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK + 122975
	hr = m.G10
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, aK+122397, b+96)
	a = m.M
	goto p
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cy {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cy + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	goto ag
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cx {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cx + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bz
	goto ah
a7:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cw + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	goto ai
an:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cM {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cM + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bH
	if bG != 0 {
		cP = bG
		goto bv
	}
	hu = m.G31
	cN = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < cN {
		goto bw
	}
	hv = m.G31
	*(*int32)(unsafe.Add(a, uint32(hv))) = cN + 1
bw:
	cO = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	cP = cO
bv:
	if bF != 0 {
		cS = bF
		goto bx
	}
	hw = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < cQ {
		goto by
	}
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(hx))) = cQ + 1
by:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	cS = cR
bx:
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cT + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	c = cS
	E = cP
	bI = aO
	goto F
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cL {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cL + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aN
	bF = cK
	bG = aN
	goto an
bk:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cJ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cJ + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	cK = aM
	goto ao
a9:
	cV = R + 7131
	goto ba
bb:
	cW = 1
	goto bc
bd:
	cX = R + 122975
	goto be
bf:
	dd = m.G5
	if c == dd {
		l = 0
		n = dd
		goto ap
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hJ = m.G36
	if hI != hJ {
		goto bC
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if de <= 1073741823 {
		goto bD
	}
	e = c
G:
	di = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[322])))
	dj = Fn13749(m, e, hM)
	a = m.M
	if di <= dj {
		goto bE
	}
	p = di
	q = e
	r = 256
	goto a
bh:
	p = bK
	q = c
	r = 253
	goto a
aq:
	gO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gO {
		goto ar
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gP
	if gP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ar:
	cq = gJ
	ae = gK
	cr = 0
	af = gL
	cs = gM
	ct = gN
	cu = 0
	goto z
ap:
	aY = b + 132
k:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bR = h2
bF:
	G = *(*int32)(unsafe.Add(a, uint32(bR)))
	if G == 0 {
		goto bG
	}
	h3 = m.G5
	if G != h3 {
		goto bH
	}
bG:
	dK = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if dK != 0 {
		bR = dK
		goto bF
	}
	bS = 0
	aZ = bS
	i = bS
	j = bS
bI:
	dN = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[323])))
	bU = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[324])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, h5, bU, h6)
	a = m.M
	if ao == 0 {
		goto bJ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ao
	H = ao
bL:
	ia = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[325])))
	ib = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dR == 0 {
		goto bM
	}
	ic = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, H, dQ)
	a = m.M
	u = ic
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	if u == 0 {
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	ie = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[326])))
	ig = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if dV == 0 {
		goto bO
	}
	ih = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, s, dU)
	a = m.M
	I = ih
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = I
	if I == 0 {
		goto d
	}
	ij = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ik = m.G43
	if ij == ik {
		goto bQ
	}
	ap = u
	d0 = -2147483647
	d1 = aY
	U = 0
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	f = Fn13652(m, ap, d1, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	if U == 0 {
		goto H
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	d4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d4 {
		goto at
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d5
	if d5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d6 {
		goto au
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d7
	if d7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d8
	if f == d8 {
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	il = m.G21
	if d9 == il {
		goto bS
	}
	im = m.G20
	if d9 != im {
		goto bT
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ea != 2 {
		aq = ea
		goto av
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ec {
		ed = eb
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ec + 1
	in = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ed = in
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ee {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ee + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a2
	bX = a2
	bY = a1
aw:
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ek {
		goto ax
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = el
	if el != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	o = bX
	h = bY
I:
	eu = *(*int32)(unsafe.Add(a, uint32(v)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = aZ
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b1
	if a4 == b1 {
		goto J
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
J:
	if i == 0 {
		goto K
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ex {
		goto K
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ey
	if ey != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ez {
		goto L
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eA
	if eA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	iC = m.G5
	if o == iC {
		goto bW
	}
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[327])))
	if iE == 0 {
		goto ay
	}
	iF = m.G5
	if h == iF {
		goto ay
	}
	W = m.Env.PyObject_Repr(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = W
	eB = 269
	if W != 0 {
		goto bX
	}
	J = l
	K = o
	L = 0
	N = n
	O = eB
	P = h
	goto c
az:
	if 1073741823 < bL {
		e = aS
		goto G
	}
	dh = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		e = aS
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = aS
	goto G
bC:
	dg = m.Env.PyNumber_Long(m, c)
	a = m.M
	if dg != 0 {
		goto bY
	}
	p = 0
	q = c
	r = 255
	goto a
bD:
	df = de + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	bL = df
	aS = c
	goto az
bY:
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = hK
	aS = dg
	goto az
bE:
	if dj == 0 {
		goto bZ
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hO
	hP = m.G25
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	al = Fn13652(m, hQ, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aT
	aU = 257
	if al == aT {
		p = aT
		q = e
		r = aU
		goto a
	}
	aV = 0
	Fn13719(m, al, aV)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		p = aV
		q = e
		r = aU
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dl
	if dl != 0 {
		p = aV
		q = e
		r = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	p = aV
	q = e
	r = aU
	goto a
bZ:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dm
	dn = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[323])))
	bM = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[329])))
	hS = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bM, hS)
	a = m.M
	if am == dm {
		goto b0
	}
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = do + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = am
	F = am
b2:
	hW = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[330])))
	hX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if ds == 0 {
		goto b3
	}
	hY = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, F, dr)
	a = m.M
	t = hY
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	dt = 258
	if t != 0 {
		goto b5
	}
	p = 0
	q = e
	r = dt
	goto a
b0:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto aA
	}
	hT = m.G11
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dp, hU)
	a = m.M
	if hV != 0 {
		goto b6
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	p = dq
	q = e
	r = 258
	goto a
aA:
	bN = Fn13659(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bN
	if bN != 0 {
		F = bN
		goto b2
	}
	p = 0
	q = e
	r = 258
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
b3:
	hZ = m.Env.PyObject_GetAttr(m, F, dr)
	a = m.M
	t = hZ
	goto b4
b5:
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto aB
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h1 = m.G43
	if h0 == h1 {
		goto b7
	}
	dA = -2147483648
	S = 0
	an = t
	dB = b + 132
b8:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	T = Fn13652(m, an, dB, dA)
	a = m.M
	if S == dC {
		goto M
	}
	dD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dD {
		goto M
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dE
	if dE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dG {
		goto aC
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dH
	if dH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if T != 0 {
		goto b9
	}
	bO = 0
	J = bO
	K = bO
	L = bO
	N = e
	O = dt
	P = dF
	goto c
b7:
	aW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dw {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dw + 1
ca:
	dx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dx {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dx + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aX
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		goto aD
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dz
	if dz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	dA = 1
	S = aW
	an = aX
	dB = b + 128
	goto b8
b9:
	bP = Fn13750(m, T, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bP
	if bP == 0 {
		bQ = 0
		gJ = bQ
		gK = bQ
		bo = T
		gL = bQ
		gM = e
		gN = 258
		goto aq
	}
	dI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dI {
		goto aE
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dJ
	if dJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	l = bP
	n = e
	goto ap
l:
	gB = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = aZ
	if bn == 0 {
		goto N
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
N:
	if i == 0 {
		goto O
	}
	gE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gE {
		goto O
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gF
	if gF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if j == 0 {
		goto P
	}
	gG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gG {
		goto P
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gH
	if gH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	if aF != 0 {
		gJ = l
		gK = aE
		bo = aF
		gL = aG
		gM = n
		gN = aH
		goto aq
	}
	gI = 0
	cq = l
	ae = aE
	cr = gI
	af = aG
	cs = n
	ct = aH
	cu = gI
	goto z
m:
	gA = 0
	aE = bl
	aF = gA
	aG = gA
	aH = bm
	goto l
aF:
	bl = 0
	bm = 262
	goto m
n:
	aE = bj
	aF = ax
	aG = 0
	aH = bk
	goto l
aG:
	bj = 0
	bk = 263
	goto n
aH:
	bj = 0
	bk = 265
	goto n
aI:
	jE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jF = m.G43
	if jE == jF {
		goto cc
	}
	ad = 0
	gt = -2147483647
	aD = C
	gu = aY
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	co = Fn13652(m, aD, gu, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = co
	if ad == 0 {
		goto Q
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gv {
		goto Q
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gw
	if gw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Q:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gy {
		goto aJ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gz
	if gz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if co != 0 {
		goto ce
	}
	J = l
	K = o
	L = gx
	N = n
	O = 270
	P = h
	goto c
bW:
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	jC = m.G5
	if 1073741823 < gm {
		gn = jC
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gm + 1
	jD = m.G5
	gn = jD
cf:
	ag = l
	ah = h
	ai = gn
	aj = n
	ak = h
	goto w
ay:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gh
	gi = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[323])))
	cm = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[331])))
	jy = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jx, cm, jy)
	a = m.M
	if aC == gh {
		goto cg
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gj {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gj + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aC
	C = aC
	goto aI
bX:
	jv = m.G23
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	Fn13719(m, jw, W)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ge {
		goto aK
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gf
	if gf != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aK:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gg
	J = l
	K = o
	L = gg
	N = n
	O = eB
	P = h
	goto c
bH:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dL + 1
ci:
	bT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dM {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dM + 1
cj:
	h4 = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	aZ = G
	i = bT
	j = h4
	goto bI
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a6 == 0 {
		goto R
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eF {
		goto R
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eG
	if eG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a7 == 0 {
		goto S
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eH {
		goto S
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eI
	if eI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
S:
	B = *(*int32)(unsafe.Add(a, uint32(v)+88))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = B
	if B != 0 {
		goto ck
	}
	eJ = 0
	w = eJ
	d = eJ
T:
	eM = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[323])))
	b3 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[332])))
	iH = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iG, b3, iH)
	a = m.M
	if au == 0 {
		goto cl
	}
	eN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eN {
		g = au
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eN + 1
	g = au
aL:
	if d == g {
		a9 = 1
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+84))
	if -1 < iM {
		goto U
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if iN&64 == 0 {
		goto U
	}
	iO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iO)+84))
	if -1 < eQ {
		goto aM
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iP&64 == 0 {
		goto aM
	}
	eR = 1
	if d == g {
		av = eR
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if b4 == 0 {
		goto cm
	}
	eS = 0
	eT = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if eT < 1 {
		av = eS
		goto f
	}
	b5 = b4 + 16
	eU = eT
cn:
	iQ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if iQ == g {
		goto co
	}
	eV = eU + -1
	if eV == 0 {
		av = eS
		goto f
	}
	b5 = b5 + 4
	eU = eV
	goto cn
bJ:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto cp
	}
	h7 = m.G11
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dP, h8)
	a = m.M
	if h9 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	bV = Fn13659(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bV
	if bV == 0 {
		goto d
	}
	H = bV
	goto bL
bM:
	id = m.Env.PyObject_GetAttr(m, H, dQ)
	a = m.M
	u = id
	goto bN
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if a5 == 0 {
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eD {
		goto d
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eE
	if eE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto d
bO:
	ii = m.Env.PyObject_GetAttr(m, s, dU)
	a = m.M
	I = ii
	goto bP
bQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dW {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dW + 1
cq:
	dX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dX {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dX + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a0
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	ap = a0
	d0 = 2
	d1 = b + 128
	U = bW
	goto bR
cs:
	if 1073741823 < a3 {
		goto b
	}
	eC = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eC
	if eC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
bT:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k == 0 {
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < em {
		goto aO
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	if en != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aO:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bZ
	iv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(iv)+112))
	V = m.T0[b0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	if V == bZ {
		eo = bZ
		goto ct
	}
	at = m.T0[b0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	if at != 0 {
		goto cu
	}
	eo = 1
ct:
	ep = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ep {
		goto aP
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eq
	if eq != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	iw = Fn13711(m)
	a = m.M
	if iw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eo
	er = m.G1
	if V != 0 {
		goto cv
	}
	es = 30144
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = er + es
	ix = m.G25
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_Format(m, iy, er+59132, b+80)
	a = m.M
	goto b
cx:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ar
	ei = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ei {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ei + 1
cy:
	as = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = as
	ej = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ej {
		bX = as
		bY = ar
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ej + 1
	bX = as
	bY = ar
	goto aw
av:
	if aq < 3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	io = m.G1
	ip = m.G25
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, io+122481, b+48)
	a = m.M
	goto b
bS:
	ef = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ef == 2 {
		goto cx
	}
	aq = ef
	goto av
cz:
	if aq < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	eg = m.G1
	if aq == 1 {
		goto cA
	}
	eh = 30144
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg + eh
	is = m.G25
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, eg+59132, b+64)
	a = m.M
	goto b
cA:
	eh = 122975
	goto cB
cu:
	iA = m.T0[b0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	iB = Fn13710(m, iA, 2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if iB < 0 {
		goto cs
	}
	if 1073741823 < a3 {
		o = at
		h = V
		goto I
	}
	et = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = et
	if et != 0 {
		o = at
		h = V
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = at
	h = V
	goto I
cv:
	es = 122975
	goto cw
ck:
	X = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = X
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eK + 1
cC:
	Y = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Y
	if Y == 0 {
		w = 0
		d = X
		goto T
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eL {
		w = Y
		d = X
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eL + 1
	w = Y
	d = X
	goto T
cl:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto cD
	}
	iI = m.G11
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, eO, iJ)
	a = m.M
	if iK == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	eP = Fn13659(m, b3)
	a = m.M
	if eP == 0 {
		goto aF
	}
	g = eP
	goto aL
o:
	e5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e5 {
		goto aQ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e6
	if e6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aQ:
	if B == 0 {
		goto aR
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if iZ == w {
		goto aR
	}
	i0 = m.Env.PyException_SetTraceback(m, B, w)
	a = m.M
aR:
	ba = *(*int32)(unsafe.Add(a, uint32(v)+88))
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = B
	if ba == 0 {
		goto V
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e7 {
		goto V
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e8
	if e8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e9 {
		goto W
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fa
	if fa != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if w == 0 {
		goto X
	}
	fb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fb {
		goto X
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fc
	if fc != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ax
	if a9 != 0 {
		goto cE
	}
	bj = 0
	bk = 261
	goto n
U:
	iY = m.Env.PyErr_GivenExceptionMatches(m, d, g)
	a = m.M
	a9 = iY
	goto o
aM:
	if eQ&67108864 == 0 {
		goto U
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= b7 {
		goto cF
	}
	cd = 0
aS:
	a9 = cd
	goto o
aT:
	a9 = eX
	goto o
f:
	eX = av
	goto aT
cm:
	b6 = d
cG:
	if b6 == 0 {
		goto cH
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b6)+128))
	if eW != g {
		b6 = eW
		goto cG
	}
	av = eR
	goto f
co:
	eX = 1
	goto aT
cH:
	iR = m.G14
	av = base.B2i32(g == iR)
	goto f
cF:
	b8 = g + 16
	eY = b7
cI:
	iS = *(*int32)(unsafe.Add(a, uint32(b8)))
	if d == iS {
		goto cJ
	}
	eZ = eY + -1
	if eZ != 0 {
		b8 = b8 + 4
		eY = eZ
		goto cI
	}
	b9 = 0
cK:
	Z = *(*int32)(unsafe.Add(a, uint32(g+16+b9<<2)))
	iT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+84))
	if -1 < iU {
		goto g
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if iV&64 == 0 {
		goto g
	}
	a8 = 1
	if d == Z {
		aw = a8
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ca == 0 {
		goto cL
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if e0 < 1 {
		goto g
	}
	cb = ca + 16
	e1 = e0
cM:
	iW = *(*int32)(unsafe.Add(a, uint32(cb)))
	if iW == Z {
		aw = a8
		goto h
	}
	e2 = e1 + -1
	if e2 == 0 {
		goto g
	}
	cb = cb + 4
	e1 = e2
	goto cM
cJ:
	cd = 1
	goto aS
h:
	cd = aw
	goto aS
cN:
	aw = 0
	goto h
g:
	e4 = b9 + 1
	if e4 != b7 {
		b9 = e4
		goto cK
	}
	goto cN
cL:
	cc = d
cO:
	if cc == 0 {
		goto cP
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if e3 != Z {
		cc = e3
		goto cO
	}
	aw = a8
	goto h
cP:
	iX = m.G14
	if Z == iX {
		aw = a8
		goto h
	}
	goto g
cE:
	fd = m.G1
	Fn13657(m, fd+17968, 261, fd+1691)
	a = m.M
	Fn13733(m, v, b+184, b+188, b+180)
	a = m.M
	i1 = m.G5
	if n == i1 {
		goto aU
	}
	fe = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[323])))
	ce = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[329])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, i2, ce, i3)
	a = m.M
	if ay == 0 {
		goto cQ
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ff {
		x = ay
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ff + 1
	x = ay
aV:
	i7 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[330])))
	i8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if fj == 0 {
		goto cR
	}
	i9 = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, x, fi)
	a = m.M
	y = i9
cS:
	cf = 263
	if y == 0 {
		bj = x
		bk = cf
		goto n
	}
	fk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fk {
		goto aW
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fl
	if fl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aW:
	jb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jc = m.G43
	if jb == jc {
		goto cT
	}
	aa = 0
	az = y
	fq = -2147483648
	fr = aY
cU:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = Fn13652(m, az, fr, fq)
	a = m.M
	if aa == fs {
		goto Y
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ft {
		goto Y
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fu
	if fu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	fv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fv {
		goto aX
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fw
	if fw != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aX:
	ci = 0
	if ab == ci {
		bl = ci
		bm = cf
		goto m
	}
	if l != 0 {
		goto cV
	}
	fx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fx + 85638
	jd = m.G27
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, fx+10998, b+32)
	a = m.M
	fA = ci
cW:
	aE = fA
	aF = ab
	aG = 0
	aH = cf
	goto l
aU:
	fD = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[323])))
	cj = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[329])))
	jl = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jk, cj, jl)
	a = m.M
	if aA == 0 {
		goto cX
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fE {
		z = aA
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fE + 1
	z = aA
aY:
	jp = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[333])))
	jq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if fI == 0 {
		goto cY
	}
	jr = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, z, fH)
	a = m.M
	A = jr
cZ:
	fJ = 265
	if A != 0 {
		goto c0
	}
	aE = 0
	aF = ax
	aG = z
	aH = fJ
	goto l
cQ:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto c1
	}
	i4 = m.G11
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, fg, i5)
	a = m.M
	if i6 == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fh = Fn13659(m, ce)
	a = m.M
	if fh == 0 {
		goto aG
	}
	x = fh
	goto aV
cR:
	ja = m.Env.PyObject_GetAttr(m, x, fi)
	a = m.M
	y = ja
	goto cS
cT:
	cg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fm {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fm + 1
c2:
	fn = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fn {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fn + 1
c3:
	fo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fo {
		goto aZ
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fp
	if fp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aZ:
	aa = ch
	az = cg
	fq = 1
	fr = b + 128
	goto cU
c4:
	fB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fB {
		goto a0
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fC
	if fC != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	if fz == 0 {
		goto aU
	}
	jg = m.Env.PyThreadState_Get(m)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn13715(m, jg, jh, ji, jj)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bb
	bl = bb
	bm = 264
	goto m
cV:
	fy = 0
	fz = Fn13751(m, ab, l)
	a = m.M
	if fy <= fz {
		goto c4
	}
	fA = fy
	goto cW
cX:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto c5
	}
	jm = m.G11
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, fF, jn)
	a = m.M
	if jo == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	fG = Fn13659(m, cj)
	a = m.M
	if fG == 0 {
		goto aH
	}
	z = fG
	goto aY
cY:
	js = m.Env.PyObject_GetAttr(m, z, fH)
	a = m.M
	A = js
	goto cZ
c0:
	fK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fK {
		goto a1
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fL
	if fL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	jt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ju = m.G43
	if jt == ju {
		goto c6
	}
	aB = A
	ac = 0
	fQ = -2147483647
	fR = aY
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	bc = Fn13652(m, aB, fR, fQ)
	a = m.M
	if ac == 0 {
		goto Z
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fS {
		goto Z
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fT
	if fT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Z:
	fU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fU {
		goto a2
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fV
	if fV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a2:
	if bc != 0 {
		goto c8
	}
	bl = 0
	bm = fJ
	goto m
c6:
	ck = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < fM {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = fM + 1
c9:
	fN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fN {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fN + 1
da:
	fO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fO {
		goto a3
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fP
	if fP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	aB = ck
	ac = cl
	fQ = 2
	fR = b + 128
	goto c7
c8:
	fW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fW {
		goto a4
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fX
	if fX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a4:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bd == 0 {
		goto aa
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fY {
		goto aa
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fZ
	if fZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f0
	be = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if be == f0 {
		goto ab
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f1 {
		goto ab
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f2
	if f2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f3
	bf = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bf == f3 {
		goto ac
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f4 {
		goto ac
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f5
	if f5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ac:
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = aZ
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f7
	if bg == f7 {
		goto ad
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f8 {
		goto ad
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f9
	if f9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ad:
	if i == 0 {
		goto ae
	}
	ga = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ga {
		goto ae
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gb
	if gb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	if j == 0 {
		goto k
	}
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gc {
		goto k
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gd
	if gd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto k
cg:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto a5
	}
	jz = m.G11
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, gk, jA)
	a = m.M
	if jB != 0 {
		goto db
	}
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gl
	J = l
	K = o
	L = gl
	N = n
	O = 270
	P = h
	goto c
a5:
	cn = Fn13659(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cn
	if cn != 0 {
		C = cn
		goto aI
	}
	J = l
	K = o
	L = 0
	N = n
	O = 270
	P = h
	goto c
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
cc:
	bh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gp {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gp + 1
dc:
	gq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gq {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gq + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	gr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gr {
		goto a6
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gs
	if gs != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	ad = bh
	gt = 2
	aD = bi
	gu = b + 128
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	ag = l
	ah = co
	ai = o
	aj = n
	ak = h
	goto w
}
