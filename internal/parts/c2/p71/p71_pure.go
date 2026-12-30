//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p70"
	"unsafe"
)

func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, fj, b, b3, bl, bm, b4, bn, b5, bo, fk, fl, b6, fm, b7, fn int32
	var b8, aC, fo, bp, fp, bq, b9, br, ca, fq, cb, fr, cc, aD, fs, ft int32
	var fu, B, cd, ce, f, fv, bs, fw, ab, cf, cg, fx, fy, fz, ch, q int32
	var fA, ci, fB, cj, fC, fD, z, ck, cl, fE, cm, fF, cn, fG, fH, N int32
	var ac, co, cp, fI, fJ, bt, bu, cq, cr, cs, ct, O, cu, ad, cv, cw int32
	var e, cx, cy, cz, cA, cB, cC, aE, cD, cE, fK, fL, cF, cG, aF, cH int32
	var fM, cI, bv, cJ, cK, ae, fN, fO, fP, fQ, bw, cL, cM, cN, fR, fS int32
	var fT, aG, cO, bx, cP, cQ, cR, by, af, ag, cS, cT, i, cU, cV, cW int32
	var fU, bz, F, ah, cX, fV, fW, bA, cY, cZ, c0, c1, c2, d, c, fX int32
	var fY, fZ, f0, c3, c4, c5, aH, f1, f2, c6, f3, f4, ai, bB, c7, c8 int32
	var c9, G, f5, f6, f7, f8, da, db, dc, f9, dd, aI, ga, gb, gc, de int32
	var P, gd, ge, aj, df, dg, dh, di, ak, dj, dk, bC, gf, gg, al, dl int32
	var dm, dn, bD, do, dp, dq, H, gh, gi, gj, gk, dr, ds, dt, aJ, gl int32
	var gm, du, gn, gp, am, bE, dv, dw, dx, I, gq, dy, gr, dz, gs, gt int32
	var r, dA, dB, dC, gu, gv, bF, s, dD, bG, dE, dF, dG, an, ao, dH int32
	var gw, ap, gx, gy, gz, bH, gA, gB, gC, gD, gE, gF, gG, gH, dI, dJ int32
	var aK, aL, aM, aN, bI, g, dK, dL, dM, gI, bJ, gJ, aq, dN, dO, gK int32
	var gL, gM, dP, t, gN, dQ, gO, dR, gP, gQ, A, dS, dT, gR, dU, gS int32
	var dV, gT, gU, C, dW, dX, gV, gW, bK, bL, dY, dZ, d0, d1, D, d2 int32
	var d3, J, gX, gY, K, d4, u, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var gZ, g0, ee, h, ef, eg, eh, ei, ej, g1, g2, ek, ar, el, em, g3 int32
	var g4, as, at, en, eo, bM, bN, ep, eq, E, aO, L, aP, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, bO, aQ, bP, bQ, bR, bS int32
	var bT, eE, eF, Q, aR, aS, aT, aU, aV, aW, aX, R, eG, eH, eI, eJ int32
	var eK, g5, eL, eM, g6, g7, g8, aY, bU, bV, bW, bX, bY, bZ, b0, au int32
	var aZ, S, a0, a1, a2, a3, a4, a5, a6, eN, eO, T, U, V, W, X int32
	var Y, Z, aa, eP, eQ, eR, eS, a7, a8, a9, ba, bb, bc, bd, b1, v int32
	var w, x, y, eT, j, k, l, n, o, p, eU, av, aw, ax, ay, az int32
	var aA, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, be, e5, e6, bf, e7 int32
	var e8, bg, e9, fa, fb, bh, g9, ha, hb, bi, fc, fd, bj, fe, ff, bk int32
	var fg, fh, fi, aB int32
	var hc, hd int64
	_, _, _, _, _ = fu, fQ, fT, g8, hb
	b2 = 0
	fj = m.G0
	b = fj - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	b3 = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hd
	if l3 == b2 {
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto l
	}
	if bl == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 58708
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD + 21106
	fs = m.G13
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, aD+104387, b+48)
	a = m.M
e:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bj == 0 {
		goto m
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fe {
		goto m
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ff
	if ff != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bk == 0 {
		goto n
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fg {
		goto n
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fh
	if fh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	fi = m.G1
	Fn702(m, fi+58662, 327, fi+1578)
	a = m.M
	aB = 0
f:
	m.G0 = b + 144
	return aB
l:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi == 0 {
		goto e
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fc {
		goto e
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fd
	if fd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh + 58708
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh + 21106
	g9 = m.G13
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bh+104387, b+80)
	a = m.M
	goto l
g:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fv = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[2])))
	bs = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[3])))
	fw = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fv, bs, fw)
	a = m.M
	if ab == 0 {
		goto au
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		q = ab
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf + 1
	q = ab
H:
	fA = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[4])))
	fB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cj == 0 {
		goto av
	}
	fC = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, f, ci)
	a = m.M
	z = fC
aw:
	ck = 331
	cl = 0
	if z != 0 {
		goto ax
	}
	df = q
	dg = cl
	dh = ck
	di = 0
ay:
	ak = 0
	aZ = ak
	S = df
	a0 = ak
	a1 = dg
	a2 = ak
	a3 = ak
	a4 = dh
	a5 = di
	a6 = ak
o:
	eN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eN {
		goto I
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eO
	if eO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	T = aZ
	U = a2
	V = a0
	W = a1
	X = a3
	Y = a4
	Z = a5
	aa = a6
J:
	if T == 0 {
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eP {
		goto p
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eQ
	if eQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if X == 0 {
		j = U
		k = V
		l = W
		n = Y
		o = Z
		p = aa
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eR {
		j = U
		k = V
		l = W
		n = Y
		o = Z
		p = aa
		goto a
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eS
	if eS != 0 {
		j = U
		k = V
		l = W
		n = Y
		o = Z
		p = aa
		goto a
	}
	a7 = U
	a8 = V
	a9 = W
	ba = X
	bb = Y
	bc = Z
	bd = aa
q:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	j = a7
	k = a8
	l = a9
	n = bb
	o = bc
	p = bd
a:
	eU = m.G1
	Fn702(m, eU+58662, n, eU+1578)
	a = m.M
	av = j
	aw = 0
	ax = k
	ay = l
	az = o
	aA = p
az:
	if ay == 0 {
		goto r
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eV {
		goto r
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eW
	if eW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	if az == 0 {
		goto s
	}
	eX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eX {
		goto s
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eY
	if eY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	if aA == 0 {
		goto t
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eZ {
		goto t
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e0
	if e0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if ax == 0 {
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e1 {
		goto u
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e2
	if e2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
u:
	if av == 0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e3 {
		goto v
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e4
	if e4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
v:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == 0 {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg == 0 {
		aB = aw
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e9 {
		aB = aw
		goto f
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fa
	if fa != 0 {
		aB = aw
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aB = aw
	goto f
D:
	if l2 != 2 {
		goto at
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b9 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b9 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ca {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ca + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	fq = m.G12
	cb = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < cb {
		goto aC
	}
	fr = m.G12
	*(*int32)(unsafe.Add(a, uint32(fr))) = cb + 1
aC:
	cc = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cc
	B = cc
	goto g
E:
	bo = 0
	fk = m.G1
	fl = Fn785(m, l3, l1+l2<<2, b+128, bo, b+112, l2, bl, fk+58708, bo)
	a = m.M
	if fl < bo {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b6 != 0 {
		aC = b6
		goto aD
	}
	fm = m.G12
	b7 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < b7 {
		goto aE
	}
	fn = m.G12
	*(*int32)(unsafe.Add(a, uint32(fn))) = b7 + 1
aE:
	b8 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	aC = b8
aD:
	if 1 < uint32(l2) {
		B = aC
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if fo == 0 {
		fb = l2
		goto G
	}
	bp = l2 + 1
	if bp == 2 {
		B = aC
		goto g
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b+112+bp<<2)))
	if fp == 0 {
		fb = bp
		goto G
	}
	B = aC
	goto g
F:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	goto E
as:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	goto F
b:
	eT = 0
	j = eT
	k = eT
	l = v
	n = w
	o = x
	p = y
	goto a
K:
	b1 = 0
	v = b1
	w = 331
	x = b1
	y = b1
	goto b
au:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aH
	}
	fx = m.G17
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, cg, fy)
	a = m.M
	if fz == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	ch = Fn709(m, bs)
	a = m.M
	if ch == 0 {
		goto K
	}
	q = ch
	goto H
av:
	fD = m.Env.PyObject_GetAttr(m, f, ci)
	a = m.M
	z = fD
	goto aw
L:
	au = 0
	if bV == au {
		T = bU
		U = au
		V = au
		W = bW
		X = bX
		Y = bY
		Z = bZ
		aa = b0
		goto J
	}
	aZ = bU
	S = bV
	a0 = au
	a1 = bW
	a2 = au
	a3 = bX
	a4 = bY
	a5 = bZ
	a6 = b0
	goto o
M:
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eJ {
		goto N
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eK
	if eK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	g5 = Fn788(m)
	a = m.M
	if g5 != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eI
	eL = m.G1
	if F != 0 {
		goto aJ
	}
	eM = 21106
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eL + eM
	g6 = m.G26
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eL+41674, b+32)
	a = m.M
aI:
	aY = 0
	bU = 0
	bV = F
	bW = aY
	bX = aY
	bY = 331
	bZ = aY
	b0 = aY
	goto L
h:
	eG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eG {
		goto O
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eH
	if eH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	bU = aR
	bV = aS
	bW = aU
	bX = aT
	bY = aV
	bZ = aW
	b0 = aX
	goto L
P:
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto Q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Q:
	Q = 0
	if bT == Q {
		T = bO
		U = Q
		V = Q
		W = bP
		X = Q
		Y = bQ
		Z = bR
		aa = bS
		goto J
	}
	aR = bO
	aS = Q
	aT = Q
	aU = bP
	aV = bQ
	aW = bR
	aX = bS
	R = bT
	goto h
c:
	dK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dK {
		goto R
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dL
	if dL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	dM = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[2])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[6])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bJ, gJ)
	a = m.M
	if aq == 0 {
		goto aL
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		t = aq
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dN + 1
	t = aq
S:
	gN = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[4])))
	gO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dR == 0 {
		goto aM
	}
	gP = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, f, dQ)
	a = m.M
	A = gP
aN:
	dS = 339
	dT = 0
	if A != 0 {
		goto aO
	}
	eA = 0
	eB = dT
	eC = dS
	eD = t
aP:
	aR = eA
	aS = 0
	aT = eB
	aU = d
	aV = eC
	aW = c
	aX = g
	R = eD
	goto h
i:
	bI = 0
	bO = bI
	aQ = aK
	bP = aL
	bQ = aM
	bR = aN
	bS = bI
	bT = bI
	goto P
aQ:
	gw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[7])))
	gx = m.G5
	if ap != gx {
		goto aR
	}
	gy = m.G5
	gz = m.G12
	if s != gy {
		goto j
	}
	g = gz
	goto c
d:
	dH = 0
	j = dH
	k = an
	l = d
	n = ao
	o = c
	p = dH
	goto a
aS:
	gh = m.G12
	if B == gh {
		goto T
	}
	gi = m.G11
	if B == gi {
		goto T
	}
	gj = m.G5
	if B != gj {
		goto aT
	}
T:
	gk = m.G12
	dt = base.B2i32(B == gk)
aU:
	if dt != 0 {
		goto aV
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gm
	du = 337
	gn = m.G9
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	am = Fn701(m, gp, b+132, -2147483647, aJ)
	a = m.M
	if am == aJ {
		v = d
		w = du
		x = c
		y = aJ
		goto b
	}
	bE = 0
	Fn735(m, am, bE, bE)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		v = d
		w = du
		x = c
		y = bE
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	dx = 337
	I = 0
	if dw == I {
		a7 = I
		a8 = I
		a9 = d
		ba = am
		bb = dx
		bc = c
		bd = I
		goto q
	}
	j = I
	k = I
	l = d
	n = dx
	o = c
	p = I
	goto a
aW:
	dj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dj {
		goto U
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dk
	if dk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	gf = m.G26
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	al = Fn701(m, gg, b+132, -2147483647, bC)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dl {
		goto V
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dm
	if dm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	dn = 335
	if al == 0 {
		v = d
		w = dn
		x = c
		y = bC
		goto b
	}
	bD = 0
	Fn735(m, al, bD, bD)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		an = bD
		ao = dn
		goto d
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dp
	dq = 335
	H = 0
	if dp == H {
		a7 = H
		a8 = H
		a9 = d
		ba = al
		bb = dq
		bc = c
		bd = H
		goto q
	}
	j = H
	k = H
	l = d
	n = dq
	o = c
	p = H
	goto a
ax:
	fE = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[5])))
	fF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cn == 0 {
		goto aX
	}
	fG = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, z, cm)
	a = m.M
	N = fG
aY:
	if N != 0 {
		goto aZ
	}
	ac = 0
	aZ = z
	S = q
	a0 = ac
	a1 = cl
	a2 = ac
	a3 = ac
	a4 = ck
	a5 = ac
	a6 = ac
	goto o
aX:
	fH = m.Env.PyObject_GetAttr(m, z, cm)
	a = m.M
	N = fH
	goto aY
aZ:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	fI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fJ = m.G22
	if fI == fJ {
		goto a0
	}
	O = 0
	cu = b + 132
	ad = q
	cv = -2147483646
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	cw = 0
	e = Fn701(m, ad, cu, cv, cw)
	a = m.M
	if O == cw {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cx {
		goto y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	if cy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cz {
		goto X
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cA
	if cA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	aE = 0
	if e != 0 {
		goto a2
	}
	cD = 0
	v = cD
	w = 331
	x = cD
	y = aE
	goto b
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cq {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cq + 1
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cr {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cr + 1
a4:
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cs {
		goto Z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ct
	if ct != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	O = bu
	cu = b + 128
	ad = bt
	cv = 3
	goto a1
a2:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fK = m.G32
	if cE == fK {
		goto a5
	}
	fL = m.G37
	if cE != fL {
		goto a6
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cF != 2 {
		ae = cF
		goto aa
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cH {
		cI = cG
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cH + 1
	fM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cI = fM
a7:
	bv = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cJ <= 1073741823 {
		cQ = cJ
		cR = aF
		by = bv
		goto ab
	}
	af = aF
	ag = bv
ac:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		d = af
		c = ag
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT == 0 {
		c0 = e
		c1 = af
		c2 = ag
		goto ad
	}
	d = af
	c = ag
k:
	fX = m.G12
	if d == fX {
		goto ae
	}
	fY = m.G11
	if d == fY {
		goto ae
	}
	fZ = m.G5
	if d != fZ {
		goto a8
	}
ae:
	f0 = m.G12
	c5 = base.B2i32(d == f0)
a9:
	if c5 == 0 {
		goto ba
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f2
	c6 = 333
	f3 = m.G9
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	ai = Fn701(m, f4, b+132, -2147483647, aH)
	a = m.M
	if ai == aH {
		v = d
		w = c6
		x = c
		y = aH
		goto b
	}
	bB = 0
	Fn735(m, ai, bB, bB)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c7 {
		v = d
		w = c6
		x = c
		y = bB
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c8
	c9 = 333
	G = 0
	if c8 == G {
		a7 = G
		a8 = G
		a9 = d
		ba = ai
		bb = c9
		bc = c
		bd = G
		goto q
	}
	j = G
	k = G
	l = d
	n = c9
	o = c
	p = G
	goto a
ad:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	d = c1
	c = c2
	goto k
bb:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	fU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(fU)+112))
	F = m.T0[bz].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if F != 0 {
		goto bc
	}
	eI = 0
	goto M
ag:
	cU = 0
	aK = e
	aL = cU
	aM = 331
	aN = cU
	goto i
a6:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto bb
	}
	goto ag
ab:
	*(*int32)(unsafe.Add(a, uint32(by))) = cQ + 1
	af = cR
	ag = by
	goto ac
bd:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cO {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cO + 1
be:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741824 <= cP {
		af = aG
		ag = bx
		goto ac
	}
	cQ = cP
	cR = aG
	by = bx
	goto ab
aa:
	if ae < 3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fN = m.G1
	fO = m.G26
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, fN+104471, b)
	a = m.M
	goto ag
a5:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cK == 2 {
		goto bd
	}
	ae = cK
	goto aa
bf:
	bw = 0
	cL = 331
	if !(bw <= ae) {
		aK = e
		aL = bw
		aM = cL
		aN = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	cM = m.G1
	if ae != 0 {
		goto bg
	}
	cN = 21106
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cM + cN
	fR = m.G26
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, cM+41674, b+16)
	a = m.M
	aK = e
	aL = bw
	aM = cL
	aN = 0
	goto i
bg:
	cN = 104795
	goto bh
bc:
	ah = m.T0[bz].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ah == 0 {
		eI = 1
		goto M
	}
	cX = 0
	fV = m.T0[bz].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	fW = Fn786(m, fV)
	a = m.M
	if !(cX <= fW) {
		bA = 0
		aR = cX
		aS = F
		aT = ah
		aU = bA
		aV = 331
		aW = bA
		aX = bA
		R = i
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		d = F
		c = ah
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ
	if cZ != 0 {
		d = F
		c = ah
		goto k
	}
	c0 = i
	c1 = F
	c2 = ah
	goto ad
a8:
	c3 = 0
	c4 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if c3 <= c4 {
		c5 = c4
		goto a9
	}
	an = c3
	ao = 332
	goto d
ba:
	f5 = m.G12
	if c == f5 {
		goto ah
	}
	f6 = m.G11
	if c == f6 {
		goto ah
	}
	f7 = m.G5
	if c != f7 {
		goto bi
	}
ah:
	f8 = m.G12
	dc = base.B2i32(c == f8)
bj:
	if dc != 0 {
		goto aS
	}
	f9 = m.G1
	dd = 335
	aI = m.Env.PyObject_Repr(m, ce)
	a = m.M
	if aI == 0 {
		v = d
		w = dd
		x = c
		y = aE
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[10])))
	gb = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	gc = m.G25
	if gb == gc {
		P = aI
		goto bk
	}
	de = Fn829(m, aI, ga)
	a = m.M
	if de == 0 {
		v = d
		w = dd
		x = c
		y = aE
		goto b
	}
	P = de
bk:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[11])))
	aj = m.Env.PyUnicode_Concat(m, ge, P)
	a = m.M
	if aj != 0 {
		goto aW
	}
	df = P
	dg = d
	dh = 335
	di = c
	goto ay
bi:
	da = 0
	db = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if da <= db {
		dc = db
		goto bj
	}
	an = da
	ao = 334
	goto d
aT:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if dr <= ds {
		dt = ds
		goto aU
	}
	an = dr
	ao = 336
	goto d
aV:
	gq = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[4])))
	gr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if dz == 0 {
		goto bl
	}
	gs = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, f, dy)
	a = m.M
	r = gs
bm:
	dA = 338
	if r == 0 {
		v = d
		w = dA
		x = c
		y = aE
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dB + 1
bn:
	dC = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	bF = 0
	s = m.Env.PyObject_VectorcallMethod(m, gv, b+128, int32(-2147483646), bF)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dD {
		goto z
	}
	bG = dD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		dF = bG
		goto bo
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE
bo:
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if s != 0 {
		goto aQ
	}
	an = bF
	ao = dA
	goto d
bl:
	gt = m.Env.PyObject_GetAttr(m, f, dy)
	a = m.M
	r = gt
	goto bm
j:
	dJ = m.Env.PyObject_RichCompare(m, s, ap, int32(2))
	a = m.M
	if dJ != 0 {
		g = dJ
		goto c
	}
	aK = s
	aL = d
	aM = 338
	aN = c
	goto i
aR:
	bH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gA = m.G23
	if bH == gA {
		goto j
	}
	gB = m.G24
	if bH != gB {
		goto bp
	}
	gC = m.G12
	if s == ap {
		g = gC
		goto c
	}
	goto j
bp:
	gD = m.G25
	if bH != gD {
		goto j
	}
	gE = m.G12
	if s == ap {
		g = gE
		goto c
	}
	gF = m.G11
	gG = m.G12
	gH = m.Env.PyUnicode_Equal(m, s, ap)
	a = m.M
	if gH != 0 {
		goto bq
	}
	dI = gF
br:
	g = dI
	goto c
bq:
	dI = gG
	goto br
ai:
	j = 0
	k = bF
	l = d
	n = 339
	o = c
	p = g
	goto a
aL:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bs
	}
	gK = m.G17
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, dO, gL)
	a = m.M
	if gM == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dP = Fn709(m, bJ)
	a = m.M
	if dP == 0 {
		goto ai
	}
	t = dP
	goto S
aM:
	gQ = m.Env.PyObject_GetAttr(m, f, dQ)
	a = m.M
	A = gQ
	goto aN
aO:
	gR = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[13])))
	gS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dV == 0 {
		goto bt
	}
	gT = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, A, dU)
	a = m.M
	C = gT
bu:
	if C != 0 {
		goto bv
	}
	aR = 0
	aS = A
	aT = dT
	aU = d
	aV = dS
	aW = c
	aX = g
	R = t
	goto h
bt:
	gU = m.Env.PyObject_GetAttr(m, A, dU)
	a = m.M
	C = gU
	goto bu
bv:
	dW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dW {
		goto aj
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dX
	if dX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	gV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gW = m.G22
	if gV == gW {
		goto bw
	}
	D = 0
	d2 = b + 128 | 4
	d3 = -2147483646
	J = t
bx:
	gX = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gX
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	gY = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[14])))
	if K == 0 {
		goto by
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d4 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d4 + 1
bz:
	u = m.Env.PyObject_Vectorcall(m, J, d2, d3, K)
	a = m.M
	if D == 0 {
		goto A
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d5 {
		goto A
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if d6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d7 {
		goto ak
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d8
	if d8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	d9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d9 {
		goto al
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ea
	if ea != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
al:
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	if u != 0 {
		goto bA
	}
	v = d
	w = 339
	x = c
	y = g
	goto b
bw:
	bK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dY + 1
bB:
	dZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dZ + 1
bC:
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d0 {
		goto an
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d1
	if d1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	D = bL
	d2 = b + 128
	d3 = 3
	J = bK
	goto bx
by:
	ez = 339
	if D != 0 {
		bO = C
		aQ = D
		bP = d
		bQ = ez
		bR = c
		bS = g
		bT = J
		goto P
	}
	eA = C
	eB = 0
	eC = ez
	eD = J
	goto aP
bA:
	ed = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ed {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ed + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	ee = 0
	h = m.Env.PyObject_VectorcallMethod(m, g0, b+128, int32(-2147483646), ee)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ef {
		goto ao
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eg
	if eg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	if h == 0 {
		j = ee
		k = u
		l = d
		n = 340
		o = c
		p = g
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eh {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eh + 1
bE:
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ei {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ei + 1
bF:
	ej = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	ek = 0
	ar = m.Env.PyObject_VectorcallMethod(m, g2, b+128, int32(-2147483646), ek)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < el {
		goto ap
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = em
	if em != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	if ar == 0 {
		aZ = 0
		S = h
		a0 = u
		a1 = d
		a2 = h
		a3 = ek
		a4 = 341
		a5 = c
		a6 = g
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g4 = m.G22
	if g3 == g4 {
		goto bG
	}
	E = 0
	aO = b + 132
	L = h
	aP = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	er = 0
	es = Fn701(m, L, aO, aP, er)
	a = m.M
	if E == er {
		goto C
	}
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < et {
		goto C
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	ev = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ev {
		goto aq
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ew
	if ew != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ex {
		goto ar
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ey
	if ey != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	if es == 0 {
		goto bH
	}
	av = h
	aw = es
	ax = u
	ay = d
	az = c
	aA = g
	goto az
bG:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	en = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < en {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = en + 1
bI:
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eo {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eo + 1
bJ:
	bM = 2
	bN = b + 128
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ep {
		E = at
		aO = bN
		L = as
		aP = bM
		goto B
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eq
	if eq != 0 {
		E = at
		aO = bN
		L = as
		aP = bM
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = at
	aO = bN
	L = as
	aP = bM
	goto B
bH:
	j = h
	k = u
	l = d
	n = 341
	o = c
	p = g
	goto a
aJ:
	eM = 104795
	goto aK
}
func Fn1189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, eI, b, eJ, bl, bm, bZ, eK, eL, E, aI, eM, eN, eO, aJ, b0 int32
	var an, bn, eP, b1, eQ, b2, eR, aK, eS, eT, eU, b3, b4, eV, j, aL int32
	var eW, eX, b5, eY, b6, eZ, e0, e1, e2, c, g, F, b7, e3, bo, e4 int32
	var ao, b8, b9, e5, e6, e7, ca, bp, G, e8, e9, fa, cb, cc, f, cd int32
	var ce, cf, cg, fb, bq, fc, ap, ch, ci, cj, fd, fe, ff, br, fg, aq int32
	var bs, ck, cl, fh, fi, bt, bu, cm, cn, bv, bw, co, cp, aM, aN, ar int32
	var aO, aP, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, aQ, cB, cC int32
	var as, fj, cD, fk, fl, fm, fn, cE, H, cF, cG, fo, fp, cH, cI, aR int32
	var cJ, fq, cK, aS, cL, cM, at, fr, fs, ft, fu, fv, bx, fw, cN, cO int32
	var cP, fx, fy, fz, fA, aT, cQ, aU, cR, u, fB, aV, cS, cT, cU, fC int32
	var by, af, bz, cV, fD, fE, fF, bA, cW, cX, au, av, cY, cZ, fG, c0 int32
	var fH, c1, fI, e, d, fJ, fK, fL, fM, c2, c3, c4, aW, fN, c5, fO int32
	var c6, fP, fQ, v, bB, c7, fR, bC, fS, aw, c8, c9, fT, fU, fV, da int32
	var bD, I, fW, db, fX, dc, fY, fZ, h, dd, de, bE, f0, df, f1, f2 int32
	var f3, f4, dg, f5, f6, dh, f7, f8, di, dj, bF, J, dk, dl, f9, ga int32
	var bG, bH, dm, dn, gb, y, ag, bI, bJ, do, K, dp, bK, z, A, gc int32
	var gd, ah, dq, dr, ds, ax, dt, du, ge, gf, dv, gg, gh, ai, aj, dw int32
	var dx, bL, bM, dy, dz, L, aX, B, aY, ak, dA, dB, dC, dD, dE, dF int32
	var gi, dG, dH, gj, dI, dJ, ay, az, N, O, gk, gl, gm, gn, dK, dL int32
	var dM, dN, gp, dO, gq, gr, gs, gt, dP, gu, gv, dQ, gw, gx, dR, dS int32
	var bN, P, dT, dU, gy, gz, bO, bP, dV, dW, gA, C, al, Q, dX, w int32
	var x, gB, gC, bQ, dY, dZ, d0, bR, d1, d2, gD, aA, aB, aC, aD, aE int32
	var d3, d4, aF, aG, d5, d6, d7, bS, bT, bU, d8, d9, ea, bV, gE, gF int32
	var eb, ec, gG, gH, gI, gJ, R, S, T, U, V, bW, bX, am, ed, D int32
	var k, l, n, i, o, p, q, r, s, t, aZ, ee, ef, eg, eh, a0 int32
	var ei, ej, a1, ek, el, em, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, en, eo, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, bk, eF, eG, eH, aH int32
	var gK int64
	_, _, _, _, _, _, _ = eO, eU, fu, fz, f3, gs, gI
	bY = 0
	eI = m.G0
	b = eI - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	eJ = m.G1
	gK = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gK
	if l3 == bY {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto c
	}
	if bl == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 55350
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 104795
	eS = m.G13
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, aK+104387, b+80)
	a = m.M
c:
	eH = m.G1
	Fn886(m, eH+55332, 1854, eH+2447)
	a = m.M
	aH = 0
g:
	m.G0 = b + 176
	return aH
L:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	aL = 0
	if j != 0 {
		goto au
	}
	ed = 1855
av:
	D = 0
	k = D
	l = D
	n = D
	i = aL
	o = D
	p = ed
	q = D
	r = D
	s = D
	t = D
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aZ == 0 {
		goto i
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ee {
		goto i
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ef
	if ef != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eg {
		goto j
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eh
	if eh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a0 == 0 {
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ei {
		goto k
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ej
	if ej != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a1 == 0 {
		goto l
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ek {
		goto l
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = el
	if el != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
l:
	em = m.G1
	Fn886(m, em+55332, p, em+2447)
	a = m.M
	a2 = k
	a3 = l
	a4 = n
	a5 = 0
	a6 = o
	a7 = q
	a8 = r
	a9 = s
	ba = t
M:
	if j == 0 {
		W = a2
		X = a3
		Y = a4
		Z = a5
		aa = a6
		ab = a7
		ac = a8
		ad = a9
		ae = ba
		goto m
	}
	bb = a2
	bc = a3
	bd = a4
	be = a5
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
aw:
	en = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < en {
		W = bb
		X = bc
		Y = bd
		Z = be
		aa = bf
		ab = bg
		ac = bh
		ad = bi
		ae = bj
		goto m
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eo
	if eo != 0 {
		W = bb
		X = bc
		Y = bd
		Z = be
		aa = bf
		ab = bg
		ac = bh
		ad = bi
		ae = bj
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = bb
	X = bc
	Y = bd
	Z = be
	aa = bf
	ab = bg
	ac = bh
	ad = bi
	ae = bj
m:
	if X == 0 {
		goto n
	}
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto n
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eq
	if eq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if aa == 0 {
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < er {
		goto o
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = es
	if es != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	et = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < et {
		goto p
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eu
	if eu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if Y == 0 {
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ev {
		goto q
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ew
	if ew != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	if ae == 0 {
		goto r
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ex {
		goto r
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ey
	if ey != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if ad == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	if ac == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	if ab == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bk == 0 {
		aH = Z
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eF {
		aH = Z
		goto g
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eG
	if eG != 0 {
		aH = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aH = Z
	goto g
ax:
	eV = m.Env.PyObject_GetAttr(m, an, b1)
	a = m.M
	j = eV
	goto L
ay:
	if E == 0 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
v:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bn
	eP = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[19])))
	eQ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if b2 == bn {
		goto ax
	}
	eR = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, an, b1)
	a = m.M
	j = eR
	goto L
J:
	if l2 != 1 {
		goto at
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b0 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	an = aJ
	goto v
K:
	eK = m.G1
	eL = Fn978(m, l3, l1+l2<<2, b+144, b+140, l2, bl, eK+55350)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eL < 0 {
		goto ay
	}
	if l2 != 0 {
		an = E
		goto v
	}
	if E != 0 {
		an = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI + 55350
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI + 104795
	eM = m.G13
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aI+104387, b+112)
	a = m.M
	goto c
as:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bZ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
	goto K
au:
	eW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eX = m.G37
	if eW != eX {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if b5 <= eY>>1 {
		goto aC
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b6
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+b6<<2)))
	c = e0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto aD
	}
	ed = 1856
	goto av
aB:
	e2 = Fn1099(m, j)
	a = m.M
	c = e2
	goto N
aC:
	e1 = Fn1098(m, j)
	a = m.M
	c = e1
	goto N
aD:
	g = Fn896(m, j, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	if g == 0 {
		F = 0
		k = F
		l = c
		n = F
		i = aL
		o = F
		p = 1857
		q = F
		r = F
		s = F
		t = F
		goto a
	}
	b7 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[20])))
	bo = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[21])))
	e4 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, e3, bo, e4)
	a = m.M
	if ao == 0 {
		goto aE
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b8 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	G = ao
aG:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[22])))
	fa = m.Env.PyObject_GetOptionalAttr(m, g, e9, b+144)
	a = m.M
	if fa != 0 {
		goto aH
	}
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cb + 1
aI:
	f = G
aJ:
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto O
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	cg = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[20])))
	bq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[21])))
	fc = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fb, bq, fc)
	a = m.M
	if ap == cf {
		goto aK
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ap)))
	if ch < 1073741824 {
		goto aL
	}
	if f != ap {
		goto w
	}
P:
	fj = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < cD {
		goto aM
	}
	fk = m.G5
	*(*int32)(unsafe.Add(a, uint32(fk))) = cD + 1
aM:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+87)))
	fn = m.G5
	if fm&4 == 0 {
		e = c
		d = fn
		goto Q
	}
	cE = m.Env.PyObject_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cE
	H = 0
	cF = m.G5
	switch cE + 1 {
	case 0:
		k = f
		l = c
		n = cF
		i = H
		o = g
		p = 1863
		q = H
		r = H
		s = H
		t = H
		goto a
	default:
		e = c
		d = cF
	case 3:
		goto aN
	}
Q:
	fJ = m.G12
	if e == fJ {
		goto R
	}
	fK = m.G11
	if e == fK {
		goto R
	}
	fL = m.G5
	if e != fL {
		goto aO
	}
R:
	fM = m.G12
	c4 = base.B2i32(e == fM)
aP:
	if c4 != 0 {
		goto aQ
	}
	aW = 0
	ay = aW
	az = aW
	N = aW
	O = aW
aR:
	gk = m.G12
	if d == gk {
		goto S
	}
	gl = m.G11
	if d == gl {
		goto S
	}
	gm = m.G5
	if d != gm {
		goto aS
	}
S:
	gn = m.G12
	dM = base.B2i32(d == gn)
aT:
	if dM != 0 {
		goto aU
	}
	aF = N
	aG = O
x:
	d5 = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < d6 {
		a2 = f
		a3 = e
		a4 = d
		a5 = d5
		a6 = g
		a7 = aF
		a8 = aG
		a9 = ay
		ba = az
		goto M
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = d6 + 1
	a2 = f
	a3 = e
	a4 = d
	a5 = d7
	a6 = g
	a7 = aF
	a8 = aG
	a9 = ay
	ba = az
	goto M
y:
	am = 0
	k = am
	l = c
	n = am
	i = bX
	o = g
	p = 1858
	q = am
	r = am
	s = am
	t = am
	goto a
aE:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto T
	}
	e5 = m.G17
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, b9, e6)
	a = m.M
	if e7 != 0 {
		goto aV
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ca
	bX = ca
	goto y
T:
	bp = Fn899(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bp
	if bp == 0 {
		bX = aL
		goto y
	}
	G = bp
	goto aG
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aH:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cc == 0 {
		bX = aL
		goto y
	}
	f = cc
	goto aJ
U:
	as = 0
	k = f
	l = c
	n = as
	i = cB
	o = g
	p = cC
	q = as
	r = as
	s = as
	t = as
	goto a
V:
	cB = 0
	cC = 1859
	goto U
w:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cl + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	fh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fi = m.G22
	if fh == fi {
		goto aX
	}
	aM = b + 148
	aN = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	ar = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ar
	aO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aP = Fn895(m, aO, aM, aN)
	a = m.M
	if ar == 0 {
		goto A
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cq {
		goto A
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cr
	if cr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if aP != 0 {
		goto aY
	}
	cB = cs
	cC = 1860
	goto U
X:
	if 1073741823 < bs {
		goto Y
	}
	ck = bs + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ck
	if ck != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	if f == aq {
		goto P
	}
	goto w
aK:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto aZ
	}
	fd = m.G17
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, cj, fe)
	a = m.M
	if ff == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	br = Fn899(m, bq)
	a = m.M
	if br == 0 {
		goto V
	}
	fg = *(*int32)(unsafe.Add(a, uint32(br)))
	aq = br
	bs = fg
	goto X
aL:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ci
	aq = ap
	bs = ci
	goto X
Y:
	if f == aq {
		goto P
	}
	goto w
aX:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cm {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cm + 1
a0:
	cn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cn {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cn + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = 2
	bw = b + 144
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		aM = bw
		aN = bv
		goto z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		aM = bw
		aN = bv
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aM = bw
	aN = bv
	goto z
aY:
	cv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cv {
		goto Z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cw
	if cw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Z:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		cA = cx
		goto a2
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	cA = cz
a2:
	aQ = 0
	bb = f
	bc = c
	bd = 0
	be = cA
	bf = g
	bg = aQ
	bh = aQ
	bi = aQ
	bj = aQ
	goto aw
b:
	bW = 0
	k = f
	l = R
	n = S
	i = T
	o = g
	p = U
	q = V
	r = bW
	s = bW
	t = bW
	goto a
aa:
	d9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d9 {
		goto ab
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ea
	if ea != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bV
	gE = m.G5
	gF = Fn1027(m)
	a = m.M
	if gF != 0 {
		R = c
		S = gE
		T = af
		U = aV
		V = bV
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d8
	eb = m.G1
	if af != 0 {
		goto a3
	}
	ec = 21106
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eb + ec
	gG = m.G26
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, eb+41674, b+64)
	a = m.M
	gJ = m.G5
	R = c
	S = gJ
	T = af
	U = aV
	V = bV
	goto b
aN:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = m.G32
	if cG == fo {
		goto a5
	}
	fp = m.G37
	if cG != fp {
		goto a6
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cH != 2 {
		at = cH
		goto ac
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cJ {
		cK = cI
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cJ + 1
	fq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = fq
a7:
	aS = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cL {
		au = aS
		av = aR
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cL + 1
	au = aS
	av = aR
h:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	fG = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < c0 {
		goto ae
	}
	fH = m.G5
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = c1
	if c1 != 0 {
		goto ae
	}
	fI = m.G5
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	e = av
	d = au
	goto Q
a8:
	fC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	by = *(*int32)(unsafe.Add(a, uint32(fC)+112))
	af = m.T0[by].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if af != 0 {
		goto a9
	}
	d8 = 0
	goto aa
af:
	R = c
	S = cS
	T = cT
	U = cU
	V = 0
	goto b
a6:
	u = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	fB = m.G5
	aV = 1864
	if u != 0 {
		goto a8
	}
	cS = fB
	cT = H
	cU = aV
	goto af
ba:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cQ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cQ + 1
bb:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cR {
		au = aU
		av = aT
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cR + 1
	au = aU
	av = aT
	goto h
ac:
	if at < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fr = m.G1
	fs = m.G26
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, fr+104471, b+32)
	a = m.M
	fv = m.G5
	R = c
	S = fv
	T = H
	U = 1864
	V = 0
	goto b
a5:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cM == 2 {
		goto ba
	}
	at = cM
	goto ac
bc:
	bx = 0
	fw = m.G5
	cN = 1864
	if at < bx {
		cS = fw
		cT = bx
		cU = cN
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	cO = m.G1
	if at == 1 {
		goto bd
	}
	cP = 21106
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO + cP
	fx = m.G26
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, cO+41674, b+48)
	a = m.M
	fA = m.G5
	R = c
	S = fA
	T = bx
	U = cN
	V = 0
	goto b
bd:
	cP = 104795
	goto be
a9:
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bz
	if bz == 0 {
		d8 = 1
		goto aa
	}
	cV = 0
	fD = m.T0[by].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	fE = Fn1032(m, fD, 2)
	a = m.M
	fF = m.G5
	if !(cV <= fE) {
		bA = 0
		k = f
		l = c
		n = fF
		i = af
		o = g
		p = aV
		q = cV
		r = bA
		s = bA
		t = bA
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cW {
		goto ag
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cX
	if cX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	au = bz
	av = af
	goto h
aO:
	c2 = 0
	c3 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if c2 <= c3 {
		c4 = c3
		goto aP
	}
	R = e
	S = d
	T = c2
	U = 1865
	V = 0
	goto b
B:
	bU = 0
	k = f
	l = e
	n = d
	i = bT
	o = g
	p = 1867
	q = bU
	r = bU
	s = bU
	t = v
	goto a
C:
	k = f
	l = e
	n = d
	i = K
	o = g
	p = bS
	q = ax
	r = ah
	s = h
	t = v
	goto a
aQ:
	fN = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[23])))
	fO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if c6 == 0 {
		goto bf
	}
	fP = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, g, c5)
	a = m.M
	v = fP
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v
	bB = 0
	if v != 0 {
		goto bh
	}
	R = e
	S = d
	T = bB
	U = 1866
	V = 0
	goto b
bf:
	fQ = m.Env.PyObject_GetAttr(m, g, c5)
	a = m.M
	v = fQ
	goto bg
bh:
	c7 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[20])))
	bC = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[24])))
	fS = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bC, fS)
	a = m.M
	if aw == 0 {
		goto bi
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	I = aw
bk:
	fW = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[25])))
	fX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if dc == 0 {
		goto bl
	}
	fY = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, I, db)
	a = m.M
	h = fY
bm:
	if h == 0 {
		bT = bB
		goto B
	}
	dd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ah:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bE
	f0 = m.G5
	if e != f0 {
		goto bn
	}
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = df + 14935
	f1 = m.G4
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, df+104551, b+16)
	a = m.M
	f4 = m.G5
	bI = f4
	bJ = bE
ai:
	do = 0
	k = f
	l = bI
	n = d
	i = bJ
	o = g
	p = 1868
	q = do
	r = do
	s = h
	t = v
	goto a
bi:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto aj
	}
	fT = m.G17
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c9, fU)
	a = m.M
	if fV != 0 {
		goto bo
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	bT = da
	goto B
aj:
	bD = Fn899(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bD
	if bD == 0 {
		bT = bB
		goto B
	}
	I = bD
	goto bk
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bl:
	fZ = m.Env.PyObject_GetAttr(m, I, db)
	a = m.M
	h = fZ
	goto bm
ak:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	z = bK
	A = bK
al:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gd = Fn1022(m, K, gc, b+164, b+168, b+172, dp)
	a = m.M
	switch gd + 1 {
	case 0:
		k = f
		l = e
		n = d
		i = K
		o = g
		p = 1868
		q = z
		r = A
		s = h
		t = v
		goto a
	case 1:
		goto bp
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if A == 0 {
		goto D
	}
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto D
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ds
	ax = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if z == ds {
		goto E
	}
	dt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dt {
		goto E
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = du
	if du != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ge = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gf = m.G25
	if ge != gf {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dv {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dv + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	gg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gh = m.G22
	if gg == gh {
		goto bs
	}
	L = h
	aX = -2147483647
	B = 0
	aY = b + 148
F:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	ak = Fn895(m, L, aY, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	if B == 0 {
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dA {
		goto G
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dB
	if dB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto am
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dD
	if dD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	dF = 1870
	if ak == dE {
		bS = dF
		goto C
	}
	gi = m.Env.PyObject_SetItem(m, v, ak, ax)
	a = m.M
	if gi < 0 {
		bS = dF
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dG {
		goto an
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dH
	if dH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	z = ax
	A = ah
	goto al
ao:
	K = J
	dp = 0
	goto ak
bn:
	dg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f5 = m.G10
	f6 = m.G1
	if dg == f5 {
		goto bt
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[26])))
	f7 = m.G38
	if dg != f7 {
		goto bu
	}
bt:
	f8 = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f8
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		y = e
		ag = 1
		goto d
	}
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = di + dj
	y = e
	ag = dj
d:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = y
	if y != 0 {
		K = y
		dp = ag
		goto ak
	}
	bI = e
	bJ = 0
	goto ai
bu:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	if dh == bF {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	J = m.Env.PyObject_VectorcallMethod(m, dh, b+144, int32(-2147483647), int32(0))
	a = m.M
	if J != 0 {
		goto bw
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	bI = e
	bJ = dk
	goto ai
bv:
	gb = m.Env.PyObject_GetIter(m, e)
	a = m.M
	y = gb
	ag = bF
	goto d
bw:
	dl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f9 = m.G32
	if dl == f9 {
		goto ao
	}
	ga = m.G37
	if dl == ga {
		goto ao
	}
	bG = m.Env.PyObject_GetIter(m, J)
	a = m.M
	bH = 0
	dm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dm {
		y = bG
		ag = bH
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dn
	if dn != 0 {
		y = bG
		ag = bH
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = bG
	ag = bH
	goto d
bp:
	dI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dI {
		goto ap
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dJ
	if dJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	ay = h
	az = v
	N = z
	O = A
	goto aR
bq:
	gj = m.Env.PyObject_SetItem(m, v, ah, ax)
	a = m.M
	if 0 <= gj {
		z = ax
		A = ah
		goto al
	}
	bS = 1872
	goto C
bs:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dw {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dw + 1
bx:
	dx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dx {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dx + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	bL = 2
	bM = b + 144
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		L = aj
		aX = bL
		B = ai
		aY = bM
		goto F
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		L = aj
		aX = bL
		B = ai
		aY = bM
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	L = aj
	aX = bL
	B = ai
	aY = bM
	goto F
bz:
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d3 {
		aF = w
		aG = x
		goto x
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d4
	if d4 != 0 {
		aF = w
		aG = x
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aF = w
	aG = x
	goto x
e:
	k = f
	l = e
	n = aA
	i = aB
	o = g
	p = aC
	q = aD
	r = aE
	s = ay
	t = az
	goto a
aS:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dK <= dL {
		dM = dL
		goto aT
	}
	aA = d
	aB = dK
	aC = 1873
	aD = N
	aE = O
	goto e
aU:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dN
	gp = m.G5
	if d == gp {
		dO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = dO + 14935
		gq = m.G4
		gr = *(*int32)(unsafe.Add(a, uint32(gq)))
		gs = m.Env.PyErr_Format(m, gr, dO+104551, b)
		a = m.M
		gt = m.G5
		aA = gt
		aB = dN
		aC = 1874
		aD = N
		aE = O
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gu = m.G10
	gv = m.G1
	if dP == gu {
		goto bA
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[26])))
	gw = m.G38
	if dP != gw {
		goto bB
	}
bA:
	gx = m.Env.PyDict_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gx
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dR {
		C = d
		al = 1
		goto f
	}
	dS = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dR + dS
	C = d
	al = dS
f:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	if C != 0 {
		Q = C
		dX = al
		goto aq
	}
	aA = d
	aB = 0
	aC = 1874
	aD = N
	aE = O
	goto e
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	w = N
	x = O
bC:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gC = Fn1022(m, Q, gB, b+160, b+172, b+156, dX)
	a = m.M
	switch gC + 1 {
	case 0:
		k = f
		l = e
		n = d
		i = Q
		o = g
		p = 1874
		q = w
		r = x
		s = ay
		t = az
		goto a
	case 1:
		goto bz
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if x == 0 {
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dY {
		goto H
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dZ
	if dZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d0
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if w == d0 {
		goto I
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gD = m.Env.PyObject_SetAttr(m, g, bQ, bR)
	a = m.M
	if gD != -1 {
		w = bR
		x = bQ
		goto bC
	}
	aA = d
	aB = Q
	aC = 1875
	aD = bR
	aE = bQ
	goto e
ar:
	Q = P
	dX = 0
	goto aq
bB:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	if dQ == bN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	P = m.Env.PyObject_VectorcallMethod(m, dQ, b+144, int32(-2147483647), int32(0))
	a = m.M
	if P != 0 {
		goto bE
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dT
	aA = d
	aB = dT
	aC = 1874
	aD = N
	aE = O
	goto e
bD:
	gA = m.Env.PyObject_GetIter(m, d)
	a = m.M
	C = gA
	al = bN
	goto f
bE:
	dU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gy = m.G32
	if dU == gy {
		goto ar
	}
	gz = m.G37
	if dU == gz {
		goto ar
	}
	bO = m.Env.PyObject_GetIter(m, P)
	a = m.M
	bP = 0
	dV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dV {
		C = bO
		al = bP
		goto f
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dW
	if dW != 0 {
		C = bO
		al = bP
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = bO
	al = bP
	goto f
a3:
	ec = 104795
	goto a4
}
func Fn1554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, d0, b, aw, d1, Z, ax, a4, a5, ay, d2, d3, a6, az, aA, aB int32
	var a7, aC, a8, aD, d4, a9, ba, bb, bc, aE, bd, d5, aF, be, bf, d6 int32
	var bg, d7, bh, d8, bi, aG, bj, d9, bk, ea, bl, aH, bm, eb, bn, ec int32
	var bo, aI, bp, ed, bq, ee, br, aJ, bs, ef, E, eg, bt, bu, eh, bv int32
	var ei, ej, bw, aK, ek, el, N, aa, em, en, eo, r, u, l, v, s int32
	var bx, aL, ep, eq, er, F, by, es, et, n, bz, O, bA, bB, bC, eu int32
	var aM, ev, P, bD, bE, ew, ex, ey, bF, k, bG, ez, aN, eA, Q, bH int32
	var bI, eB, eC, eD, bJ, G, eE, eF, aO, aP, bK, bL, bM, bN, R, bO int32
	var H, bP, bQ, c, bR, bS, bT, bU, bV, bW, bX, bY, eG, eH, eI, eJ int32
	var bZ, b0, aQ, aR, b1, b2, b3, b4, S, T, b5, eK, eL, o, b6, b7 int32
	var b8, b9, ca, cb, eM, eN, cc, ab, cd, aS, ce, cf, cg, ch, ci, eO int32
	var eP, eQ, eR, cj, ck, aT, cl, cm, ac, ad, cn, co, cp, U, cq, eS int32
	var eT, p, cr, cs, ct, cu, cv, cw, eU, eV, cx, ae, cy, aU, cz, cA int32
	var cB, cC, cD, eW, eX, eY, eZ, cE, cF, cG, cH, cI, cJ, cK, aV, cL int32
	var cM, e0, e1, aW, d, cN, cO, V, e2, e3, e4, e5, e6, cP, aX, e7 int32
	var cQ, q, e8, e9, fa, fb, fc, aY, cR, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, cS, fm, fn, fo, cT, cU, cV, fp, fq, fr, cW, i, fs, cX int32
	var cY, ft, fu, cZ, j, c0, c1, fv, fw, fx, fy, fz, c2, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, c3, aZ, fJ, c4, w, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, c5, c6, fX, fY, c7, fZ, f0, x int32
	var f1, f2, a0, a1, c8, c9, da, db, W, a2, dc, dd, f3, f4, af, de int32
	var df, dg, dh, f5, f6, f7, f8, f9, ag, di, dj, dk, t, y, B, z int32
	var A, dl, dm, dn, do, dp, dq, ah, ai, e, f, g, h, dr, ds, dt int32
	var du, I, J, K, L, dv, dw, aj, ak, C, D, dx, dy, dz, dA, X int32
	var al, dB, dC, am, dD, dE, an, dF, dG, ao, dH, dI, ap, dJ, dK, aq int32
	var dL, dM, dN, ga, gb, gc, ar, dO, dP, as, dQ, dR, at, dS, dT, au int32
	var dU, dV, av, dW, dX, dY, Y int32
	var dZ, gd, ge int64
	_, _, _, _ = eo, fl, fT, gc
	a3 = 0
	d0 = m.G0
	b = d0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dZ
	aw = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d1
	gd = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ge
	if l3 == a3 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto f
	}
	if Z == 0 {
		goto F
	}
	if l2 != 1 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	a5 = 4
	ay = b + 112 | a5
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+87)))
	if d3&a5 == 0 {
		goto ao
	}
	a6 = l1 + l2<<2
	az = 0
ap:
	aA = az << 2
	aB = *(*int32)(unsafe.Add(a, uint32(l3+16+aA)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a7 == 0 {
		goto aq
	}
	aC = ay
	a8 = a7
	aD = b + 80 | 4
ar:
	d4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if d4 == aB {
		goto as
	}
	a9 = 4
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ba != 0 {
		aC = aC + a9
		a8 = ba
		aD = aD + a9
		goto ar
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bb = b + 80
	bc = Fn1555(m, aB, bb, bb, b+140)
	a = m.M
	if bc != 1 {
		goto at
	}
	aE = *(*int32)(unsafe.Add(a, uint32(a6+aA)))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
au:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(ay+d5<<2))) = aE
av:
	bf = az + 1
	if bf != Z {
		az = bf
		goto ap
	}
aw:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bg != 0 {
		aG = bg
		goto ax
	}
	d7 = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bh {
		goto ay
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = bh + 1
ay:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	aG = bi
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bj != 0 {
		aH = bj
		goto az
	}
	d9 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bk {
		goto aA
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = bk + 1
aA:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	aH = bl
az:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bm != 0 {
		aI = bm
		goto aB
	}
	eb = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bn {
		goto aC
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bn + 1
aC:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	aI = bo
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bp != 0 {
		r = bp
		u = aG
		l = aI
		v = aH
		goto H
	}
	ed = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bq {
		goto aD
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = bq + 1
aD:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	r = br
	u = aG
	l = aI
	v = aH
H:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bx + 1
aE:
	aL = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[31])))
	er = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[32])))
	F = Fn1507(m, eq, b+80, 1, er, 2)
	a = m.M
	if F != 0 {
		goto aF
	}
	by = m.G1
	Fn1515(m, by+59269, 56, by+2560)
	a = m.M
	X = 0
	al = s
aG:
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dB {
		goto I
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dC
	if dC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if an == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ao == 0 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dH {
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dI
	if dI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap == 0 {
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aq == 0 {
		Y = X
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		Y = X
		goto g
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dM
	if dM != 0 {
		Y = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Y = X
g:
	m.G0 = b + 144
	return Y
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dQ {
		goto q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dR
	if dR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		goto r
	}
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		goto r
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dT
	if dT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if au == 0 {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dU {
		goto s
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dV
	if dV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if av == 0 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	dY = m.G1
	Fn1515(m, dY+59269, 47, dY+2560)
	a = m.M
	Y = 0
	goto g
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dO {
		goto c
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dP
	if dP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto c
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	dN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dN + 59303
	ga = m.G13
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, dN+104751, b+64)
	a = m.M
	goto f
at:
	if bc != -1 {
		goto aH
	}
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 59303
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 104795
	em = m.G13
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, aa+104387, b+32)
	a = m.M
	goto c
F:
	if l2 != 1 {
		goto G
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	ef = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ef)))
	if E < 1073741824 {
		goto aJ
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eg
aK:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	eh = *(*int32)(unsafe.Add(a, uint32(bu)))
	aK = eh
aL:
	ek = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ek
	if 1073741823 < aK {
		goto J
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = aK + 1
J:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	r = N
	u = N
	l = N
	v = N
	goto H
ao:
	d6 = Fn1556(m, l3, b+80, ay, Z)
	a = m.M
	if d6 < 0 {
		goto f
	}
	goto aw
as:
	aF = *(*int32)(unsafe.Add(a, uint32(a6+aA)))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aF
	goto av
aN:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	if E < 1073741822 {
		goto aO
	}
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ei
	goto J
aJ:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	if E != 1073741823 {
		goto aN
	}
	goto aK
aO:
	ej = m.G5
	bw = E + 3
	*(*int32)(unsafe.Add(a, uint32(ej))) = bw
	aK = bw
	goto aL
aF:
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[30])))
	n = Fn1508(m, F, et)
	a = m.M
	if n != 0 {
		goto aP
	}
	bz = 0
	t = F
	y = s
	B = 56
	z = bz
	A = bz
b:
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto K
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dm
	if dm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	dn = m.G1
	Fn1515(m, dn+59269, B, dn+2560)
	a = m.M
	do = 0
	if n != 0 {
		I = do
		J = y
		K = z
		L = A
		goto h
	}
	aj = do
	ak = y
	C = z
	D = A
u:
	if D == 0 {
		goto v
	}
	dx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if C == 0 {
		goto w
	}
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto w
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	X = aj
	al = ak
	goto aG
h:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		aj = I
		ak = J
		C = K
		D = L
		goto u
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		aj = I
		ak = J
		C = K
		D = L
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aj = I
	ak = J
	C = K
	D = L
	goto u
L:
	I = 0
	J = ds
	K = dt
	L = du
	goto h
a:
	dr = m.G1
	Fn1515(m, dr+59269, h, dr+2560)
	a = m.M
	ds = e
	dt = f
	du = g
	goto L
i:
	e = s
	f = ah
	g = 0
	h = ai
	goto a
x:
	ah = 0
	ai = 67
	goto i
M:
	dq = 0
	e = c
	f = dq
	g = dq
	h = dp
	goto a
aP:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	if O == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	bC = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[33])))
	aM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[34])))
	ev = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aM, ev)
	a = m.M
	if P == 0 {
		goto aQ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		k = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bD + 1
	k = P
O:
	bG = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[33])))
	aN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[35])))
	eA = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aN, eA)
	a = m.M
	if Q == 0 {
		goto aR
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bH {
		G = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH + 1
	G = Q
P:
	eE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eF = m.G22
	if eE == eF {
		goto aS
	}
	R = k
	bO = b + 84
	H = 0
	bP = -2147483646
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	bQ = 0
	c = Fn1517(m, R, bO, bP, bQ)
	a = m.M
	if H == bQ {
		goto z
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bR {
		goto z
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bS
	if bS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if c == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	eG = m.G12
	if u == eG {
		goto T
	}
	eH = m.G11
	if u == eH {
		goto T
	}
	eI = m.G5
	if u != eI {
		goto aU
	}
T:
	eJ = m.G12
	b3 = base.B2i32(u == eJ)
aV:
	if b3 == 0 {
		goto A
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
aW:
	S = 0
	T = m.Env.PyList_New(m, S)
	a = m.M
	if T == S {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	b5 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	o = m.Env.PyObject_VectorcallMethod(m, eL, b+80, int32(-2147483645), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	ca = 70
	if o == 0 {
		dp = ca
		goto M
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cb + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	cc = 0
	ab = m.Env.PyObject_VectorcallMethod(m, eN, b+80, int32(-2147483646), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto B
	}
	aS = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		cf = aS
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce
aZ:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if ab == 0 {
		ac = cc
		ad = ca
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ch {
		goto A
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ci
	if ci != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	eO = m.G12
	if v == eO {
		goto W
	}
	eP = m.G11
	if v == eP {
		goto W
	}
	eQ = m.G5
	if v != eQ {
		goto a0
	}
W:
	eR = m.G12
	cn = base.B2i32(v == eR)
a1:
	if cn == 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = co + 1
a2:
	cp = 0
	U = m.Env.PyList_New(m, cp)
	a = m.M
	if U == cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	cq = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	p = m.Env.PyObject_VectorcallMethod(m, eT, b+80, int32(-2147483645), int32(0))
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto X
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto Y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Y:
	cv = 73
	if p == 0 {
		dp = cv
		goto M
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cw + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	cx = 0
	ae = m.Env.PyObject_VectorcallMethod(m, eV, b+80, int32(-2147483646), cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto C
	}
	aU = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		cA = aU
		goto a5
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz
a5:
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	if ae != 0 {
		goto a6
	}
	e = c
	f = 0
	g = cx
	h = cv
	goto a
aQ:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto a7
	}
	ew = m.G17
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bE, ex)
	a = m.M
	if ey == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	bF = Fn1516(m, aM)
	a = m.M
	if bF == 0 {
		goto x
	}
	k = bF
	goto O
Z:
	aQ = 0
	aR = 67
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		ah = aQ
		ai = aR
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		ah = aQ
		ai = aR
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ah = aQ
	ai = aR
	goto i
aR:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto a8
	}
	eB = m.G17
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bI, eC)
	a = m.M
	if eD == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	bJ = Fn1516(m, aN)
	a = m.M
	if bJ == 0 {
		goto Z
	}
	G = bJ
	goto P
aS:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bK {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bK + 1
a9:
	bL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bL + 1
ba:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto aa
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	R = aO
	bO = b + 80
	H = aP
	bP = 3
	goto aT
aU:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if bZ <= b0 {
		b3 = b0
		goto aV
	}
	e = c
	f = bZ
	g = 0
	h = 69
	goto a
j:
	e = c
	f = ac
	g = 0
	h = ad
	goto a
aX:
	aT = 70
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		ac = S
		ad = aT
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		ac = S
		ad = aT
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = S
	ad = aT
	goto j
a0:
	cj = 0
	ck = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cj <= ck {
		cn = ck
		goto a1
	}
	e = c
	f = cj
	g = 0
	h = 72
	goto a
ab:
	aV = 0
	if cK == aV {
		i = aV
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + 1
bb:
	cM = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aW = 0
	d = m.Env.PyObject_VectorcallMethod(m, e1, b+80, int32(-2147483646), aW)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	if d != 0 {
		goto bc
	}
	e = c
	f = 0
	g = aW
	h = 76
	goto a
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	cI = m.G1
	Fn1515(m, cI+59269, 73, cI+2560)
	a = m.M
	cJ = 0
	ds = c
	dt = cJ
	du = cJ
	goto L
k:
	eW = m.G12
	if l == eW {
		goto ae
	}
	eX = m.G11
	if l == eX {
		goto ae
	}
	eY = m.G5
	if l != eY {
		goto bd
	}
ae:
	eZ = m.G12
	cK = base.B2i32(l == eZ)
	goto ab
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cD
	if cD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto k
bd:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cE <= cF {
		cK = cF
		goto ab
	}
	e = c
	f = cE
	g = 0
	h = 75
	goto a
d:
	fs = m.G5
	if r == fs {
		ag = aV
		goto D
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cX + 1
be:
	cY = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cZ = 0
	j = m.Env.PyObject_VectorcallMethod(m, fu, b+80, int32(-2147483646), cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if j != 0 {
		goto bf
	}
	e = c
	f = i
	g = cZ
	h = 82
	goto a
bc:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V < 1073741824 {
		goto bg
	}
	e2 = m.G5
	if d != e2 {
		goto E
	}
ag:
	cV = 0
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[40])))
	fr = m.Env.PyObject_SetItem(m, c, fq, l)
	a = m.M
	cW = m.G5
	if cV <= fr {
		i = cW
		goto d
	}
	e = c
	f = cW
	g = cV
	h = 79
	goto a
E:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = m.G10
	if e5 != e6 {
		goto bh
	}
	cP = m.Env.PyDict_Copy(m, d)
	a = m.M
	if cP != 0 {
		q = cP
		goto ah
	}
	e = c
	f = d
	g = aW
	h = 77
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
	if V == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e3 = m.G5
	if d == e3 {
		goto ag
	}
	goto E
ai:
	e4 = m.G5
	if d == e4 {
		goto ag
	}
	goto E
ah:
	e8 = m.G5
	if l != e8 {
		goto bi
	}
	e9 = m.G1
	fa = m.G13
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetString(m, fb, e9+49899)
	a = m.M
	t = q
	y = c
	B = 77
	z = d
	A = 0
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	e7 = m.G10
	cQ = Fn1517(m, e7, b+84, -2147483647, aX)
	a = m.M
	if cQ != 0 {
		q = cQ
		goto ah
	}
	e = c
	f = d
	g = aX
	h = 77
	goto a
bi:
	fc = m.Env.PyDict_Update(m, q, l)
	a = m.M
	if -1 < fc {
		goto bj
	}
	aY = 0
	cR = 77
	fd = m.G4
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_ExceptionMatches(m, fe)
	a = m.M
	if ff == aY {
		t = q
		y = c
		B = cR
		z = d
		A = aY
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	fi = m.G1
	fj = m.G13
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, fi+43708, b+16)
	a = m.M
	t = q
	y = c
	B = cR
	z = d
	A = aY
	goto b
bj:
	cS = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[40])))
	fo = m.Env.PyObject_SetItem(m, c, fn, q)
	a = m.M
	if !(cS <= fo) {
		t = q
		y = c
		B = 77
		z = d
		A = cS
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		i = d
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
aj:
	e = c
	f = i
	g = j
	h = 87
	goto a
D:
	di = m.G5
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dj <= 1073741823 {
		goto bk
	}
	I = di
	J = c
	K = i
	L = ag
	goto h
bf:
	fv = m.G5
	if j != fv {
		goto bl
	}
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[42])))
	fy = m.Env.PyObject_SetItem(m, c, fx, r)
	a = m.M
	fz = m.G5
	if !(0 <= fy) {
		e = c
		f = i
		g = fz
		h = 84
		goto a
	}
bl:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+87)))
	if fA&32 == 0 {
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+87)))
	if fC&32 == 0 {
		goto l
	}
	fD = m.G5
	if j != fD {
		goto bm
	}
	fE = m.G1
	fF = m.G13
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	m.Env.PyErr_SetString(m, fG, fE+49899)
	a = m.M
	fH = m.G5
	e = c
	f = i
	g = fH
	h = 87
	goto a
e:
	f5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+64))
	if f6 == 0 {
		ag = j
		goto D
	}
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[42])))
	f9 = m.Env.PyObject_SetItem(m, c, f8, r)
	a = m.M
	if 0 <= f9 {
		ag = j
		goto D
	}
	e = c
	f = i
	g = j
	h = 97
	goto a
l:
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+64))
	if fY == 0 {
		goto e
	}
	c7 = 89
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[43])))
	x = Fn1509(m, f0)
	a = m.M
	if x != 0 {
		goto bn
	}
	e = c
	f = i
	g = j
	h = c7
	goto a
bm:
	fI = m.G10
	if c2 != fI {
		goto bo
	}
	c3 = m.Env.PyDict_Copy(m, j)
	a = m.M
	if c3 != 0 {
		w = c3
		goto ak
	}
	goto aj
ak:
	fK = m.Env.PyDict_Update(m, w, r)
	a = m.M
	if -1 < fK {
		goto bp
	}
	fL = m.G4
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_ExceptionMatches(m, fM)
	a = m.M
	if fN == 0 {
		goto bq
	}
	fO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	fQ = m.G1
	fR = m.G13
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, fQ+43708, b)
	a = m.M
bq:
	t = w
	y = c
	B = 87
	z = i
	A = j
	goto b
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	fJ = m.G10
	c4 = Fn1517(m, fJ, b+84, -2147483647, aZ)
	a = m.M
	if c4 == aZ {
		goto aj
	}
	w = c4
	goto ak
bp:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[42])))
	fW = m.Env.PyObject_SetItem(m, c, fV, w)
	a = m.M
	if !(0 <= fW) {
		t = w
		y = c
		B = 87
		z = i
		A = j
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c5 {
		goto l
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c6
	if c6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto l
bn:
	f1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f2 = m.G22
	if f1 == f2 {
		goto br
	}
	W = x
	a2 = 0
	dc = b + 84
	dd = -2147483646
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f4
	af = Fn1517(m, W, dc, dd, 0)
	a = m.M
	Fn1502(m, a2)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		goto al
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = df
	if df != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	if af != 0 {
		goto bt
	}
	e = c
	f = i
	g = j
	h = c7
	goto a
br:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < c8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = c8 + 1
bu:
	c9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c9 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c9 + 1
bv:
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	W = a0
	a2 = a1
	dc = b + 80
	dd = 3
	goto bs
bt:
	dg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto e
bk:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj + 1
	I = dk
	J = c
	K = i
	L = ag
	goto h
}
func Fn1908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eH, b, bJ, eI, ak, bK, aS, bL, aT, bM, eJ, eK, aU, bN, aV, bO int32
	var al, eL, eM, eN, eO, eP, bP, aW, aX, bQ, eQ, bR, bS, aY, F, G int32
	var eR, eS, eT, eU, bT, f, e, bU, eV, eW, bV, bW, eX, aZ, eY, S int32
	var bX, bY, eZ, e0, e1, bZ, a0, b0, H, e2, a1, y, e3, b1, a2, b2 int32
	var a3, b3, e4, am, z, A, e5, e6, e7, b4, e8, e9, I, an, fa, fb int32
	var fc, b5, ao, b6, b7, b8, b9, ca, cb, a4, ap, fd, k, fe, ff, q int32
	var fg, fh, a5, a6, cc, cd, ce, cf, T, cg, ch, a7, U, ci, cj, fi int32
	var fj, a8, a9, ck, cl, cm, cn, co, ba, V, cp, cq, cr, cs, ct, cu int32
	var bb, cv, cw, bc, cx, cy, bd, cz, cA, be, bf, bg, r, fk, fl, aq int32
	var ar, cB, cC, cD, cE, cF, cG, W, J, h, cH, cI, as, cJ, cK, cL int32
	var cM, fm, fn, cN, cO, cP, at, fo, cQ, fp, bh, au, av, aw, cR, ax int32
	var s, X, bi, fq, t, n, o, K, fr, fs, cS, ft, bj, cT, bk, cU int32
	var cV, bl, bm, cW, bn, cX, fu, fv, fw, bo, cY, cZ, c0, bp, fx, c1 int32
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, ay, l, bq, fJ, c2 int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, az, p, fV, fW, c3 int32
	var fX, fY, c4, c5, c6, c7, c8, L, br, c9, da, db, dc, bs, fZ, f0 int32
	var N, dd, de, df, bt, dg, dh, aA, aB, di, dj, dk, dl, dm, dn, do int32
	var j, aC, dp, dq, f1, dr, f2, ds, f3, f4, g, dt, du, f5, bu, f6 int32
	var Y, dv, dw, f7, f8, f9, dx, O, ga, gb, c, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, gc, bv, gd, Z, dI, dJ, dK, ge, gf, gg, bw int32
	var bx, gh, aa, by, dL, dM, gi, gj, gk, gl, dN, gm, d, dO, dP, bz int32
	var gn, dQ, gp, gq, ab, ac, dR, dS, bA, bB, dT, dU, aD, u, B, aE int32
	var gr, ad, dV, dW, dX, dY, bC, bD, dZ, d0, d1, bE, d2, gs, d3, d4 int32
	var d5, d6, d7, ae, af, bF, bG, d8, d9, ea, eb, bH, ag, ec, ed, ee int32
	var aF, P, Q, R, v, w, x, ah, aG, ef, eg, aH, eh, ei, aI, ej int32
	var ek, el, em, en, eo, ep, eq, er, bI, aJ, aK, aL, aM, es, et, C int32
	var D, E, eu, ev, ew, ex, i, aN, ey, ez, aO, eA, eB, ai, aP, gt int32
	var gu, gv, aQ, eC, eD, aR, eE, eF, eG, aj int32
	var gw int64
	_, _ = eN, gv
	eH = m.G0
	b = eH - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bJ = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eI
	gw = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gw
	if l3 == 0 {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto e
	}
	if ak == 0 {
		goto E
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto F
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 18943
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 21106
	eL = m.G13
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, al+104387, b)
	a = m.M
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eE {
		goto k
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eF
	if eF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	eG = m.G1
	Fn1782(m, eG+18912, 357, eG+798)
	a = m.M
	aj = 0
g:
	m.G0 = b + 96
	return aj
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eC {
		goto f
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eD
	if eD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 18943
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 21106
	gt = m.G13
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, aP+104387, b+32)
	a = m.M
	goto e
aC:
	ai = F + 2
	goto b
aD:
	ai = F + 3
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+87)))
	if eW&4 == bU {
		goto aE
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[47])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[48])))
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aZ, eY)
	a = m.M
	if S == bV {
		goto aF
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bX + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	r = S
aH:
	fk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fl = m.G22
	if fk == fl {
		goto aI
	}
	cF = b + 76
	cG = -2147483647
	W = r
	J = 0
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	h = Fn1776(m, W, cF, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if J == 0 {
		goto l
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		goto l
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	cJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cJ {
		goto G
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cK
	if cK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
	if h == cL {
		ag = as
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fm = m.G37
	if cM == fm {
		goto aK
	}
	fn = m.G32
	if cM != fn {
		goto aL
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if cN <= 1073741823 {
		goto aM
	}
	ax = 0
	s = h
	X = 0
m:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	fq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	t = bi
	n = ax
	o = bi
	K = fq
n:
	if X != 0 {
		goto aN
	}
	fr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fs = m.G37
	cS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fr != fs {
		goto aO
	}
	if cS <= n {
		goto H
	}
	ft = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ft+n<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cT < 1073741824 {
		cV = cT
		bl = bj
		goto I
	}
	bm = bj
J:
	j = bm
	aC = n + 1
aP:
	if t == 0 {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto o
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dq
	if dq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	f1 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[49])))
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if ds == 0 {
		goto aQ
	}
	f3 = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, j, dr)
	a = m.M
	g = f3
aR:
	if g != 0 {
		goto aS
	}
	bF = K
	bG = 0
K:
	d8 = o
	d9 = bF
	ea = bG
	eb = 378
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d9
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH
	P = bH
	Q = d8
	R = j
	v = bH
	w = ea
	x = 0
	ah = eb
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aG == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
p:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aH == 0 {
		goto q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
q:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aI == 0 {
		goto r
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ej {
		goto r
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ek
	if ek != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
r:
	if w == 0 {
		goto s
	}
	el = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < el {
		goto s
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = em
	if em != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < en {
		goto t
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eo
	if eo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if x == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	er = m.G1
	Fn1782(m, er+18912, ah, er+798)
	a = m.M
	bI = 0
	if R == bI {
		C = P
		D = Q
		E = bI
		goto v
	}
	aJ = P
	aK = Q
	aL = bI
	aM = R
aU:
	es = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < es {
		C = aJ
		D = aK
		E = aL
		goto v
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = et
	if et != 0 {
		C = aJ
		D = aK
		E = aL
		goto v
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	C = aJ
	D = aK
	E = aL
v:
	if D == 0 {
		goto w
	}
	eu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eu {
		goto w
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ev
	if ev != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if C == 0 {
		i = E
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ew {
		i = E
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ex
	if ex != 0 {
		i = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	i = E
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN == 0 {
		goto x
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ey {
		goto x
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ez
	if ez != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO == 0 {
		aj = i
		goto g
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eA {
		aj = i
		goto g
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eB
	if eB != 0 {
		aj = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	aj = i
	goto g
L:
	bP = (2 - l2) & 3
	if bP == 0 {
		aY = l2
		goto aV
	}
	aW = l2
	aX = b + 56 + l2<<2
	bQ = bP
aW:
	eQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eQ == 0 {
		ai = aW
		goto b
	}
	bR = aW + 1
	bS = bQ + -1
	if bS != 0 {
		aW = bR
		aX = aX + 4
		bQ = bS
		goto aW
	}
	aY = bR
aV:
	if uint32(l2+1) < 3 {
		goto h
	}
	F = aY
	G = b + 56 + aY<<2
aX:
	eR = *(*int32)(unsafe.Add(a, uint32(G)))
	if eR == 0 {
		ai = F
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if eS != 0 {
		goto aY
	}
	ai = F + 1
	goto b
az:
	eO = m.G1
	eP = Fn1884(m, l3, bK, b+72, b+56, l2, ak, eO+18943)
	a = m.M
	if eP < 0 {
		goto e
	}
	goto L
E:
	if l2 != 2 {
		goto aB
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bN + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bO + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto h
F:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bM {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bM + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	eJ = m.G1
	eK = Fn1884(m, l3, bK, b+72, b+56, l2, ak, eJ+18943)
	a = m.M
	if eK < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto L
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bL {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bL + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	goto F
aY:
	eT = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if eT == 0 {
		goto aC
	}
	eU = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if eU == 0 {
		goto aD
	}
	bT = F + 4
	if bT != 2 {
		F = bT
		G = G + 16
		goto aX
	}
	goto h
M:
	aF = 0
	P = aF
	Q = aF
	R = aF
	v = ec
	w = aF
	x = ed
	ah = ee
	goto i
c:
	ec = 0
	ed = ag
	ee = 377
	goto M
aE:
	b0 = b + 76
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	a1 = e2
a3:
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	if y == 0 {
		goto a4
	}
	e3 = m.G5
	if y != e3 {
		goto a5
	}
a4:
	b1 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if b1 != 0 {
		a1 = b1
		goto a3
	}
	a2 = 0
	am = a2
	z = a2
	A = a2
a6:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+87)))
	if e6&16 == 0 {
		goto N
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if b4 == 0 {
		goto N
	}
	e8 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	I = e8
a7:
	if I != 0 {
		goto a8
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	fa = m.G4
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = Fn1893(m, H, fb)
	a = m.M
	if fc != 0 {
		goto a9
	}
	be = 387
O:
	bf = 0
	bg = be
P:
	Fn1894(m, H, A, am, z)
	a = m.M
	ec = an
	ed = bf
	ee = bg
	goto M
aF:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto Q
	}
	eZ = m.G17
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bY, e0)
	a = m.M
	if e1 != 0 {
		goto ba
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	ag = bZ
	goto c
Q:
	a0 = Fn1785(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	if a0 != 0 {
		r = a0
		goto aH
	}
	ag = 0
	goto c
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
a5:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b2 + 1
bb:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b3 + 1
bc:
	e4 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	am = y
	z = e4
	A = a3
	goto a6
N:
	e9 = m.Env.PyObject_GetAttr(m, e, f)
	a = m.M
	I = e9
	goto a7
a9:
	a4 = m.G1
	Fn1782(m, a4+18912, 387, a4+798)
	a = m.M
	Fn1892(m, H, b+84, b+88, b+92)
	a = m.M
	ap = 389
	fd = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[50])))
	k = Fn1773(m, fd)
	a = m.M
	if k == 0 {
		be = ap
		goto O
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[51])))
	q = Fn1773(m, ff)
	a = m.M
	if q == 0 {
		bf = k
		bg = ap
		goto P
	}
	fg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fh = m.G22
	if fg == fh {
		goto bd
	}
	T = q
	cg = b0
	ch = -2147483647
	a7 = 0
be:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	U = Fn1776(m, T, cg, ch)
	a = m.M
	Fn1760(m, a7)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto R
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cj
	if cj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	if U == 0 {
		bf = k
		bg = ap
		goto P
	}
	fi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fj = m.G22
	if fi == fj {
		goto bf
	}
	co = -2147483646
	ba = 0
	V = k
	cp = b0
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	cq = Fn1776(m, V, cp, co)
	a = m.M
	Fn1760(m, ba)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cr {
		goto S
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cs
	if cs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	if cq == 0 {
		be = ap
		goto O
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
U:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cx = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
V:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	Fn1894(m, H, A, am, z)
	a = m.M
	i = cq
	goto a
a8:
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = am
	if ao == 0 {
		goto y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
y:
	if A == 0 {
		goto z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if z == 0 {
		i = I
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		i = I
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		i = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = I
	goto a
bd:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cc {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cc + 1
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cd {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cd + 1
bi:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	T = a5
	cg = b + 72
	ch = 2
	a7 = a6
	goto be
bf:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ck {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ck + 1
bj:
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cl {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cl + 1
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	co = 3
	ba = a9
	V = a8
	cp = b + 72
	goto bg
aI:
	aq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cB {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cB + 1
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cC {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cC + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	cF = b + 72
	cG = 2
	W = ar
	J = aq
	goto aJ
aa:
	if 1073741823 < bh {
		ax = au
		s = av
		X = aw
		goto m
	}
	cR = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		ax = au
		s = av
		X = aw
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ax = au
	s = av
	X = aw
	goto m
aL:
	at = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	if at == 0 {
		ag = as
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fo)+112))
	if cQ == 0 {
		ag = as
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = fp
	au = -1
	av = at
	aw = cQ
	goto aa
aM:
	cO = cN + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	cP = 0
	bh = cO
	au = cP
	av = h
	aw = cP
	goto aa
ab:
	bF = g
	bG = g
	goto K
d:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aJ = ae
	aK = c
	aL = af
	aM = j
	goto aU
ac:
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	ae = d5
	af = d6
	goto d
ad:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 + 1
bn:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	gs = m.G5
	if 1073741823 < d2 {
		ae = gs
		af = c
		goto d
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = d3
	d4 = m.G5
	if d3 != 0 {
		ae = d4
		af = c
		goto d
	}
	d5 = d4
	d6 = c
	d7 = bE
	goto ac
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gn = m.G5
	if d == gn {
		goto ad
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dQ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dQ + 1
bp:
	gp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gq = m.G22
	if gp == gq {
		goto bq
	}
	aD = -2147483646
	u = 0
	B = d
	aE = b + 76
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	gr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	ad = Fn1776(m, B, aE, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	if u == 0 {
		goto B
	}
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dV {
		goto B
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dW
	if dW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto ae
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dY
	if dY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	if ad != 0 {
		goto br
	}
	bC = 0
	P = d
	Q = c
	R = j
	v = bC
	w = bC
	x = bC
	ah = 382
	goto i
af:
	bz = 0
	P = bz
	Q = c
	R = j
	v = bz
	w = bz
	x = dO
	ah = dP
	goto i
bs:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dM
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[52])))
	gk = m.Env.PyObject_GetOptionalAttr(m, c, gj, b+72)
	a = m.M
	if gk != 0 {
		goto bt
	}
	gl = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < dN {
		goto bu
	}
	gm = m.G5
	*(*int32)(unsafe.Add(a, uint32(gm))) = dN + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto ad
ag:
	P = 0
	Q = o
	R = t
	v = dl
	w = dm
	x = dn
	ah = do
	goto i
ah:
	dl = di
	dm = 0
	dn = dj
	do = dk
	goto ag
j:
	di = 0
	dj = aA
	dk = aB
	goto ah
C:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cY {
		goto ai
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = cZ
	if cZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ai:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c0
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fx = m.G25
	if bp != fx {
		goto bv
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c1 {
		l = f
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c1 + 1
	l = f
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fJ = m.G25
	if bq != fJ {
		goto bw
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		p = e
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c2 + 1
	p = e
ak:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	fX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c5 = 25
	c6 = 31
	c7 = 2
	c8 = 7
	L = Fn1909(m, b+72, 3, fX+fY+14, c4<<(uint(c5)%32)>>(uint(c6)%32)+int32(uint32(c4)>>(uint(c7)%32))&c8|(c3<<(uint(c5)%32)>>(uint(c6)%32)+int32(uint32(c3)>>(uint(c7)%32))&c8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	br = 384
	if L != 0 {
		goto bx
	}
	dl = l
	dm = p
	dn = 0
	do = br
	goto ag
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto C
aN:
	cW = m.T0[X].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if cW != 0 {
		j = cW
		aC = n
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == bn {
		goto C
	}
	fu = m.G27
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = Fn1806(m, cX, fv)
	a = m.M
	if fw != 0 {
		goto by
	}
	aA = bn
	aB = 377
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(bl))) = cV + 1
	bm = bl
	goto J
aO:
	if cS <= n {
		goto H
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s+16+n<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cU {
		bm = bk
		goto J
	}
	cV = cU
	bl = bk
	goto I
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
bv:
	fy = m.G24
	if bp != fy {
		goto bz
	}
	fz = m.G24
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+44))
	fB = m.T0[fA].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ay = fB
al:
	if ay != 0 {
		l = ay
		goto aj
	}
	aA = 0
	aB = 384
	goto j
bz:
	fC = m.G23
	if bp == fC {
		fD = m.G23
		fE = *(*int32)(unsafe.Add(a, uint32(fD)+44))
		fF = m.T0[fE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ay = fF
		goto al
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[54])))
	fI = m.Env.PyObject_Format(m, f, fH)
	a = m.M
	ay = fI
	goto al
bw:
	fK = m.G24
	if bq != fK {
		goto bA
	}
	fL = m.G24
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+44))
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	az = fN
am:
	if az != 0 {
		p = az
		goto ak
	}
	di = l
	dj = 0
	dk = 384
	goto ah
bA:
	fO = m.G23
	if bq == fO {
		fP = m.G23
		fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
		fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		az = fR
		goto am
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[54])))
	fU = m.Env.PyObject_Format(m, e, fT)
	a = m.M
	az = fU
	goto am
bx:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c9 {
		goto an
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto ao
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	fZ = m.G4
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	N = Fn1776(m, f0, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		goto ap
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	if de != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ap:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	if N == df {
		aA = bs
		aB = br
		goto j
	}
	bt = 0
	Fn1817(m, N, bt, bt)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aA = bt
	aB = br
	goto j
aQ:
	f4 = m.Env.PyObject_GetAttr(m, j, dr)
	a = m.M
	g = f4
	goto aR
aS:
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dt + 1
bB:
	du = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[47])))
	bu = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[55])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bu, f6)
	a = m.M
	if Y == 0 {
		goto bC
	}
	dv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dv {
		O = Y
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dv + 1
	O = Y
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	c = m.Env.PyObject_VectorcallMethod(m, gb, b+72, int32(-2147483645), int32(0))
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	dA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dA {
		goto at
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dB
	if dB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		goto au
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	dE = 0
	if c != 0 {
		goto bD
	}
	bF = dE
	bG = 0
	goto K
bC:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bE
	}
	f7 = m.G17
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, dw, f8)
	a = m.M
	if f9 == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	dx = Fn1785(m, bu)
	a = m.M
	if dx == 0 {
		goto ab
	}
	O = dx
	goto ar
bD:
	if o == 0 {
		goto D
	}
	dF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dF {
		goto D
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dG
	if dG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	dH = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[47])))
	bv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[55])))
	gd = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bv, gd)
	a = m.M
	if Z == 0 {
		goto bF
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dI < 1073741824 {
		goto bG
	}
	if c == Z {
		t = j
		n = aC
		o = c
		K = 0
		goto n
	}
av:
	goto bs
aw:
	if 1073741823 < by {
		goto ax
	}
	dL = by + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	if c == aa {
		t = j
		n = aC
		o = c
		K = 0
		goto n
	}
	goto av
bF:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto ay
	}
	ge = m.G17
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, dK, gf)
	a = m.M
	if gg != 0 {
		goto bH
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	dO = bw
	dP = 379
	goto af
bG:
	dJ = dI + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dJ
	aa = Z
	by = dJ
	goto aw
ay:
	bx = Fn1785(m, bv)
	a = m.M
	if bx != 0 {
		goto bI
	}
	d8 = c
	d9 = dE
	ea = 0
	eb = 379
	goto aT
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bI:
	gh = *(*int32)(unsafe.Add(a, uint32(bx)))
	aa = bx
	by = gh
	goto aw
ax:
	if c == aa {
		t = j
		n = aC
		o = c
		K = 0
		goto n
	}
	goto av
bt:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto bo
	}
	dO = dM
	dP = 380
	goto af
bq:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dR {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dR + 1
bJ:
	dS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dS {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dS + 1
bK:
	bA = 3
	bB = b + 72
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		aD = bA
		u = ac
		B = ab
		aE = bB
		goto A
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		aD = bA
		u = ac
		B = ab
		aE = bB
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aD = bA
	u = ac
	B = ab
	aE = bB
	goto A
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dZ {
		ae = d
		af = ad
		goto d
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = d0
	if d0 != 0 {
		ae = d
		af = ad
		goto d
	}
	d5 = d
	d6 = ad
	d7 = bD
	goto ac
}
func Fn2854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eS, b, bI, eT, aI, bJ, bi, bK, bj, bL, eU, eV, bk, bM, bl, bN int32
	var aJ, eW, eX, eY, eZ, e0, bO, bm, bn, bP, e1, bQ, bR, bo, aa, ab int32
	var e2, e3, e4, e5, bS, aK, f, bT, e6, e7, ar, bU, bV, e8, bW, e9 int32
	var fa, bX, fb, bY, fc, fd, l, fe, ff, bZ, fg, b0, fh, fi, j, fj int32
	var fk, fl, fm, fn, b1, b2, b3, b4, b5, b6, fo, as, b7, fp, bp, fq int32
	var at, b8, b9, fr, fs, ft, fu, fv, ca, n, fw, cb, fx, cc, fy, fz int32
	var o, fA, ac, cd, ce, fB, fC, bq, br, cf, cg, ch, ci, ad, cj, au int32
	var ck, c, cl, cm, cn, co, cp, fD, fE, cq, fF, cr, fG, fH, d, fI int32
	var cs, ct, cu, fJ, cv, fK, cw, fL, fM, ae, fN, cx, cy, fO, bs, fP int32
	var cz, fQ, cA, fR, fS, e, cB, fT, cC, cD, fU, fV, cE, cF, aL, cG int32
	var fW, cH, bt, cI, cJ, av, fX, fY, fZ, f0, cK, cL, cM, f1, f2, f3 int32
	var aM, cN, bu, cO, cP, bv, cQ, aw, ax, cR, cS, i, cT, cU, f4, bw int32
	var x, ay, cV, f5, f6, cW, cX, cY, cZ, c0, g, h, c1, f7, bx, f8 int32
	var az, c2, c3, f9, ga, gb, gc, gd, c4, p, ge, c5, gf, c6, gg, gh int32
	var k, gi, c7, c8, c9, gj, da, db, q, dc, gk, gl, gm, gn, gp, gq int32
	var by, bz, dd, de, df, dg, y, dh, u, di, gr, z, dj, A, dk, dl int32
	var dm, dn, do, dp, dq, dr, gs, ds, dt, gt, gu, du, gv, gw, gx, af int32
	var gy, gz, gA, dv, dw, dx, dy, dz, gB, gC, dA, gD, dB, gE, v, B int32
	var C, D, E, F, dC, gF, bA, gG, aA, dD, dE, gH, gI, gJ, dF, gK int32
	var dG, dH, dI, aN, dJ, dK, dL, dM, gL, dN, gM, gN, bB, r, gO, dO int32
	var gP, dP, gQ, gR, s, dQ, dR, gS, gT, bC, bD, dS, dT, dU, dV, dW int32
	var ag, dX, G, gU, H, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var I, t, J, K, L, N, O, P, Q, d9, ea, eb, ec, ed, ee, gV int32
	var gW, ef, eg, gX, gY, gZ, g0, eh, bE, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, ei, ej, a6, a7, a8 int32
	var a9, ba, bb, bc, R, ek, el, em, ah, S, ai, aj, en, g1, eo, g2 int32
	var g3, ep, eq, bF, bG, bH, aB, aC, aD, aE, aF, er, T, U, V, W int32
	var X, Y, Z, es, ak, al, am, an, ao, ap, aq, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, w, bd, eJ, eK, be int32
	var eL, eM, aG, bf, g4, g5, g6, bg, eN, eO, bh, eP, eQ, eR, aH int32
	var g7 int64
	_, _, _, _, _ = eY, f0, f3, gZ, g6
	eS = m.G0
	b = eS - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bI = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eT
	g7 = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g7
	if l3 == 0 {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto e
	}
	if aI == 0 {
		goto y
	}
	bJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto z
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ + 65796
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ + 21106
	eW = m.G13
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, aJ+104387, b+48)
	a = m.M
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh == 0 {
		goto l
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eP {
		goto l
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eQ
	if eQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
l:
	eR = m.G1
	Fn2460(m, eR+65745, 2087, eR+2690)
	a = m.M
	aH = 0
g:
	m.G0 = b + 144
	return aH
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg == 0 {
		goto f
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eN {
		goto f
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eO
	if eO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf + 65796
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf + 21106
	g4 = m.G13
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, bf+104387, b+80)
	a = m.M
	goto e
au:
	aG = aa + 2
	goto c
av:
	aG = aa + 3
	goto c
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	ar = m.Env.PyObject_VectorcallMethod(m, e7, b+112, int32(-2147483646), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if ar == 0 {
		goto ax
	}
	e8 = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < bW {
		goto ay
	}
	e9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e9))) = bW + 1
ay:
	fa = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[60])))
	fb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if bY == 0 {
		goto az
	}
	fc = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, f, bX)
	a = m.M
	l = fc
aA:
	fe = m.G5
	if l != 0 {
		goto aB
	}
	bF = fe
	bG = 2095
B:
	bH = 0
	aB = bF
	aC = bG
	aD = bH
	aE = bH
	aF = bH
i:
	er = 0
	T = aB
	U = aC
	V = aD
	W = aE
	X = er
	Y = er
	Z = aF
a:
	es = m.G1
	Fn2460(m, es+65745, U, es+2690)
	a = m.M
	ak = T
	al = V
	am = 0
	an = W
	ao = X
	ap = Y
	aq = Z
C:
	et = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < et {
		goto D
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eu
	if eu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	if ak == 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ev {
		goto m
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ew
	if ew != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ex {
		goto n
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ey
	if ey != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if al == 0 {
		goto o
	}
	ez = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ez {
		goto o
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eA
	if eA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	if an == 0 {
		goto p
	}
	eB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eB {
		goto p
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eC
	if eC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	if aq == 0 {
		goto q
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eD {
		goto q
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eE
	if eE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	if ap == 0 {
		goto r
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eF {
		goto r
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eG
	if eG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	if ao == 0 {
		w = am
		goto j
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eH {
		w = am
		goto j
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eI
	if eI != 0 {
		w = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	w = am
j:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bd == 0 {
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eJ {
		goto s
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eK
	if eK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
s:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be == 0 {
		aH = w
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eL {
		aH = w
		goto g
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eM
	if eM != 0 {
		aH = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aH = w
	goto g
E:
	bO = (2 - l2) & 3
	if bO == 0 {
		bo = l2
		goto aC
	}
	bm = l2
	bn = b + 104 + l2<<2
	bP = bO
aD:
	e1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if e1 == 0 {
		aG = bm
		goto c
	}
	bQ = bm + 1
	bR = bP + -1
	if bR != 0 {
		bm = bQ
		bn = bn + 4
		bP = bR
		goto aD
	}
	bo = bQ
aC:
	if uint32(l2+1) < 3 {
		goto h
	}
	aa = bo
	ab = b + 104 + bo<<2
aE:
	e2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if e2 == 0 {
		aG = aa
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if e3 != 0 {
		goto aF
	}
	aG = aa + 1
	goto c
ar:
	eZ = m.G1
	e0 = Fn2662(m, l3, bJ, b+112, b+104, l2, aI, eZ+65796)
	a = m.M
	if e0 < 0 {
		goto e
	}
	goto E
y:
	if l2 != 2 {
		goto at
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bM {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bM + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bN {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bN + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	goto h
z:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bL + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	eU = m.G1
	eV = Fn2662(m, l3, bJ, b+112, b+104, l2, aI, eU+65796)
	a = m.M
	if eV < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto E
as:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bK + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	goto z
aF:
	e4 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if e4 == 0 {
		goto au
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if e5 == 0 {
		goto av
	}
	bS = aa + 4
	if bS != 2 {
		aa = bS
		ab = ab + 16
		goto aE
	}
	goto h
F:
	bF = eq
	bG = 2097
	goto B
d:
	en = *(*int32)(unsafe.Add(a, uint32(S)))
	g1 = m.G5
	if 1073741823 < en {
		ep = g1
		goto G
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eo
	g2 = m.G5
	if eo != 0 {
		ep = g2
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	g3 = m.G5
	aB = g3
	aC = ah
	aD = ai
	aE = aj
	aF = 0
	goto i
H:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		goto I
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b6
	if b6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	fo = m.G5
	if b4 != 0 {
		goto aK
	}
	as = 0
	v = fo
	B = as
	C = as
	D = as
	E = as
	F = as
J:
	dC = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[61])))
	bA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[62])))
	gG = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gF, bA, gG)
	a = m.M
	if aA == 0 {
		goto aL
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dD {
		r = aA
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dD + 1
	r = aA
K:
	gO = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[63])))
	gP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if dP == 0 {
		goto aM
	}
	gQ = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, r, dO)
	a = m.M
	s = gQ
aN:
	if s != 0 {
		goto aO
	}
	I = v
	t = r
	J = 0
	K = B
	L = C
	N = D
	O = E
	P = 2106
	Q = F
b:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	aO = I
	aP = J
	aQ = K
	aR = L
	aS = N
	aT = O
	aU = Q
	aV = P
	aW = 0
M:
	if aP == 0 {
		a6 = aO
		a7 = aQ
		a8 = aR
		a9 = aS
		ba = aT
		bb = aU
		bc = aV
		R = aW
		goto t
	}
	aX = aO
	aY = aP
	aZ = aQ
	a0 = aR
	a1 = aS
	a2 = aT
	a3 = aU
	a4 = aV
	a5 = aW
aP:
	ei = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ei {
		a6 = aX
		a7 = aZ
		a8 = a0
		a9 = a1
		ba = a2
		bb = a3
		bc = a4
		R = a5
		goto t
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ej
	if ej != 0 {
		a6 = aX
		a7 = aZ
		a8 = a0
		a9 = a1
		ba = a2
		bb = a3
		bc = a4
		R = a5
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	a6 = aX
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
	bb = a3
	bc = a4
	R = a5
t:
	if R == 0 {
		goto u
	}
	ek = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ek {
		goto u
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = el
	if el != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	em = m.G1
	Fn2460(m, em+65745, bc, em+2690)
	a = m.M
	ak = a6
	al = a7
	am = 0
	an = a8
	ao = a9
	ap = ba
	aq = bb
	goto C
ax:
	b3 = m.G1
	Fn2460(m, b3+65745, 2092, b3+2690)
	a = m.M
	w = 0
	goto j
az:
	fd = m.Env.PyObject_GetAttr(m, f, bX)
	a = m.M
	l = fd
	goto aA
aB:
	ff = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[64])))
	fg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b0 == 0 {
		goto aQ
	}
	fh = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, l, bZ)
	a = m.M
	j = fh
aR:
	fj = m.G5
	if j != 0 {
		goto aS
	}
	bF = fj
	bG = 2096
	goto B
aQ:
	fi = m.Env.PyObject_GetAttr(m, l, bZ)
	a = m.M
	j = fi
	goto aR
aS:
	fk = m.G12
	if j == fk {
		goto N
	}
	fl = m.G11
	if j == fl {
		goto N
	}
	fm = m.G5
	if j != fm {
		goto aT
	}
N:
	fn = m.G12
	b4 = base.B2i32(j == fn)
	goto H
aT:
	b1 = 0
	b2 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if b1 <= b2 {
		b4 = b2
		goto H
	}
	ah = 2096
	S = j
	ai = b1
	aj = 0
	goto d
O:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto P
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	gV = m.G5
	gW = Fn2678(m)
	a = m.M
	if gW != 0 {
		eh = gV
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ec
	ef = m.G1
	if x != 0 {
		goto aV
	}
	eg = 21106
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef + eg
	gX = m.G26
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, ef+41674, b+32)
	a = m.M
	g0 = m.G5
	eh = g0
aU:
	bE = 0
	aO = eh
	aP = x
	aQ = c
	aR = d
	aS = bE
	aT = bE
	aU = 0
	aV = 2100
	aW = bE
	goto M
Q:
	T = eb
	U = 2101
	V = c
	W = d
	X = cB
	Y = g
	Z = h
	goto a
aX:
	I = gK
	t = y
	J = q
	K = c
	L = d
	N = 0
	O = g
	P = dG
	Q = h
	goto b
R:
	dM = *(*int32)(unsafe.Add(a, uint32(aN)))
	gL = m.G5
	if 1073741823 < dM {
		bB = gL
		goto S
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dN
	gM = m.G5
	if dN != 0 {
		bB = gM
		goto S
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	gN = m.G5
	bB = gN
S:
	I = bB
	t = dH
	J = dI
	K = c
	L = d
	N = 0
	O = dL
	P = dJ
	Q = dK
	goto b
aY:
	gK = m.G5
	dG = 2101
	if u == 0 {
		goto aX
	}
	dH = y
	dI = q
	aN = u
	dJ = dG
	dK = h
	dL = g
	goto R
aK:
	b7 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[61])))
	bp = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[65])))
	fq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bp, fq)
	a = m.M
	if at == 0 {
		goto aZ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b8 {
		n = at
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b8 + 1
	n = at
T:
	fw = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[66])))
	fx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if cc == 0 {
		goto a0
	}
	fy = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, n, cb)
	a = m.M
	o = fy
a1:
	fA = m.G5
	if o != 0 {
		goto a2
	}
	ac = 0
	I = fA
	t = n
	J = ac
	K = ac
	L = ac
	N = ac
	O = ac
	P = 2097
	Q = ac
	goto b
aZ:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto a3
	}
	fr = m.G17
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.G5
	fu = m.Env.PyErr_GivenExceptionMatches(m, b9, fs)
	a = m.M
	if fu == 0 {
		eq = ft
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	fv = m.G5
	ca = Fn2463(m, bp)
	a = m.M
	if ca == 0 {
		eq = fv
		goto F
	}
	n = ca
	goto T
a0:
	fz = m.Env.PyObject_GetAttr(m, n, cb)
	a = m.M
	o = fz
	goto a1
a2:
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	fB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fC = m.G22
	if fB == fC {
		goto a4
	}
	ad = 0
	cj = b + 116
	au = o
	ck = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	c = Fn2447(m, au, cj, ck)
	a = m.M
	if ad == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		goto v
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm
	if cm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	cn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
V:
	cp = 0
	fD = m.G5
	if c != 0 {
		goto a6
	}
	cs = fD
	ct = 2097
	cu = 0
a7:
	aB = cs
	aC = ct
	aD = cu
	aE = 0
	aF = cp
	goto i
a4:
	bq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	br = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cf {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cf + 1
a8:
	cg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cg + 1
a9:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	ad = br
	cj = b + 112
	au = bq
	ck = 2
	goto a5
ba:
	fJ = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[67])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cw == 0 {
		goto bb
	}
	fL = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	ae = fL
bc:
	fN = m.G5
	if ae != 0 {
		goto bd
	}
	aB = fN
	aC = 2099
	aD = c
	aE = d
	aF = cp
	goto i
a6:
	fE = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[68])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cr == 0 {
		goto be
	}
	fG = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	d = fG
bf:
	fI = m.G5
	if d != 0 {
		goto ba
	}
	cs = fI
	ct = 2098
	cu = c
	goto a7
be:
	fH = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	d = fH
	goto bf
bb:
	fM = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	ae = fM
	goto bc
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
X:
	fO = m.G5
	if d == ae {
		bs = 0
		v = fO
		B = c
		C = d
		D = bs
		E = bs
		F = bs
		goto J
	}
	fP = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[69])))
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cA == 0 {
		goto bg
	}
	fR = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, f, cz)
	a = m.M
	e = fR
bh:
	cB = 0
	fT = m.G5
	if e != 0 {
		goto bi
	}
	cC = 0
	T = fT
	U = 2100
	V = c
	W = d
	X = cB
	Y = cC
	Z = cC
	goto a
bg:
	fS = m.Env.PyObject_GetAttr(m, f, cz)
	a = m.M
	e = fS
	goto bh
bi:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fU = m.G32
	if cD == fU {
		goto bj
	}
	fV = m.G37
	if cD != fV {
		goto bk
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cE != 2 {
		av = cE
		goto Y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cG {
		cH = cF
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cG + 1
	fW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cH = fW
bl:
	bt = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cI <= 1073741823 {
		cP = cI
		bv = bt
		cQ = aL
		goto Z
	}
	aw = bt
	ax = aL
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		g = aw
		h = ax
		goto k
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	if cS == 0 {
		cY = e
		cZ = aw
		c0 = ax
		goto ab
	}
	g = aw
	h = ax
k:
	c1 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[61])))
	bx = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[65])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bx, f8)
	a = m.M
	if az == 0 {
		goto bm
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c2 {
		p = az
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = c2 + 1
	p = az
ac:
	ge = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[70])))
	gf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c6 == 0 {
		goto bn
	}
	gg = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, p, c5)
	a = m.M
	k = gg
bo:
	gi = m.G5
	if k != 0 {
		goto bp
	}
	c7 = 0
	aX = gi
	aY = p
	aZ = c
	a0 = d
	a1 = c7
	a2 = g
	a3 = h
	a4 = 2101
	a5 = c7
	goto aP
ab:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	g = cZ
	h = c0
	goto k
bk:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto bq
	}
	ah = 2100
	S = e
	ai = c
	aj = d
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(bv))) = cP + 1
	aw = bv
	ax = cQ
	goto aa
br:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cN + 1
bs:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741824 <= cO {
		aw = bu
		ax = aM
		goto aa
	}
	cP = cO
	bv = bu
	cQ = aM
	goto Z
Y:
	if av < 3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fX = m.G1
	fY = m.G26
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_Format(m, fZ, fX+104471, b)
	a = m.M
	ah = 2100
	S = e
	ai = c
	aj = d
	goto d
bj:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cJ == 2 {
		goto br
	}
	av = cJ
	goto Y
bt:
	cK = 2100
	if av < 0 {
		ah = cK
		S = e
		ai = c
		aj = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	cL = m.G1
	if av == 1 {
		goto bu
	}
	cM = 21106
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL + cM
	f1 = m.G26
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, cL+41674, b+16)
	a = m.M
	ah = cK
	S = e
	ai = c
	aj = d
	goto d
bu:
	cM = 104795
	goto bv
bq:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto ad
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(f4)+112))
	x = m.T0[bw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if x == 0 {
		ec = 0
		goto O
	}
	ay = m.T0[bw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ay == 0 {
		ec = 1
		goto O
	}
	cV = 0
	f5 = m.T0[bw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	f6 = Fn2681(m, f5, 2)
	a = m.M
	if !(cV <= f6) {
		dH = i
		dI = x
		aN = ay
		dJ = 2100
		dK = 0
		dL = cV
		goto R
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		g = ay
		h = x
		goto k
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		g = ay
		h = x
		goto k
	}
	cY = i
	cZ = ay
	c0 = x
	goto ab
bm:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bw
	}
	f9 = m.G17
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.G5
	gc = m.Env.PyErr_GivenExceptionMatches(m, c3, ga)
	a = m.M
	if gc == 0 {
		eb = gb
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	gd = m.G5
	c4 = Fn2463(m, bx)
	a = m.M
	if c4 == 0 {
		eb = gd
		goto Q
	}
	p = c4
	goto ac
bn:
	gh = m.Env.PyObject_GetAttr(m, p, c5)
	a = m.M
	k = gh
	goto bo
bp:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ae
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	gj = m.G5
	da = 2102
	db = 0
	q = m.Env.PySet_New(m, db)
	a = m.M
	if q == 0 {
		I = gj
		t = k
		J = 0
		K = c
		L = d
		N = db
		O = g
		P = da
		Q = h
		goto b
	}
	dc = 0
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[71])))
	gm = m.Env.PySet_Add(m, q, gl)
	a = m.M
	gn = m.G5
	if gm < dc {
		I = gn
		t = k
		J = q
		K = c
		L = d
		N = dc
		O = g
		P = da
		Q = h
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gq = m.G22
	if gp == gq {
		goto bx
	}
	y = k
	dh = b + 112 | 4
	u = 0
	di = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	gr = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[72])))
	if z == 0 {
		goto aY
	}
	dj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dj {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dj + 1
bz:
	A = m.Env.PyObject_Vectorcall(m, y, dh, di, z)
	a = m.M
	if u == 0 {
		goto w
	}
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto af
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	if dn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	dq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	gs = m.G5
	if A != 0 {
		goto bA
	}
	T = gs
	U = 2101
	V = c
	W = d
	X = 0
	Y = g
	Z = h
	goto a
bx:
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dd {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dd + 1
bB:
	de = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < de {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = de + 1
bC:
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < df {
		goto ai
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	if dg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	y = by
	dh = b + 112
	u = bz
	di = 2
	goto by
bA:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ds + 1
bD:
	dt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gt = m.G10
	gu = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[71])))
	if dt == gt {
		goto bE
	}
	gv = m.G38
	if dt != gv {
		goto bF
	}
bE:
	gw = Fn2446(m, A, du)
	a = m.M
	af = gw
bG:
	gy = m.G5
	if af != 0 {
		goto bH
	}
	I = gy
	t = f
	J = 0
	K = c
	L = d
	N = A
	O = g
	P = 2104
	Q = h
	goto b
bF:
	gx = m.Env.PyObject_GetItem(m, A, du)
	a = m.M
	af = gx
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	dv = m.Env.PyObject_VectorcallMethod(m, gA, b+112, int32(-2147483646), int32(0))
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dx
	if dx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	dy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	gB = m.G5
	if dv == 0 {
		T = gB
		U = 2104
		V = c
		W = d
		X = A
		Y = g
		Z = h
		goto a
	}
	gC = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < dA {
		goto al
	}
	gD = m.G5
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = dB
	if dB != 0 {
		goto al
	}
	gE = m.G5
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
al:
	v = dv
	B = c
	C = d
	D = A
	E = g
	F = h
	goto J
aL:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto am
	}
	gH = m.G17
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_GivenExceptionMatches(m, dE, gI)
	a = m.M
	if gJ != 0 {
		goto bI
	}
	T = v
	U = 2106
	V = B
	W = C
	X = D
	Y = E
	Z = F
	goto a
am:
	dF = Fn2463(m, bA)
	a = m.M
	if dF != 0 {
		r = dF
		goto K
	}
	T = v
	U = 2106
	V = B
	W = C
	X = D
	Y = E
	Z = F
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
aM:
	gR = m.Env.PyObject_GetAttr(m, r, dO)
	a = m.M
	s = gR
	goto aN
aO:
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	gS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gT = m.G22
	if gS == gT {
		goto bJ
	}
	dW = b + 112 | 4
	ag = s
	dX = -2147483646
	G = 0
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	gU = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[74])))
	if H == 0 {
		d7 = ag
		d8 = G
		goto bL
	}
	dY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dY + 1
bM:
	dZ = m.Env.PyObject_Vectorcall(m, ag, dW, dX, H)
	a = m.M
	if G == 0 {
		goto x
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d0 {
		goto x
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d1
	if d1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	d2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	d4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d4 {
		goto ap
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d5
	if d5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ap:
	if dZ != 0 {
		ak = v
		al = B
		am = dZ
		an = C
		ao = D
		ap = E
		aq = F
		goto C
	}
	d6 = 0
	d7 = d6
	d8 = d6
bL:
	aO = v
	aP = d7
	aQ = B
	aR = C
	aS = D
	aT = E
	aU = F
	aV = 2106
	aW = d8
	goto M
bJ:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dS {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dS + 1
bN:
	dT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dT {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dT + 1
bO:
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dU {
		goto aq
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	dW = b + 112
	ag = bC
	dX = 3
	G = bD
	goto bK
aV:
	eg = 104795
	goto aW
G:
	aB = ep
	aC = ah
	aD = ai
	aE = aj
	aF = 0
	goto i
}
func Fn3264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, cl, fr, bt, bu, cm, bv, cn, fs, ft, co, fu, cp, fv, cq int32
	var bw, fw, a2, fx, fy, fz, a3, cr, cs, a4, ct, bx, by, cu, fA, cv int32
	var fB, cw, g, cx, a5, bz, cy, fC, cz, cA, ar, fD, D, fE, cB, cC int32
	var cD, fF, fG, fH, a6, cE, cF, cG, fI, cH, cI, cJ, cK, cL, o, cM int32
	var bA, cN, bB, fJ, cO, fK, bC, cP, fL, fM, cQ, fN, fO, bD, a7, cR int32
	var h, fP, cS, bE, fQ, cT, fR, fS, e, bF, fT, cU, cV, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, a8, bG, f5, bH, a9, cW, i, bI int32
	var f6, cX, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, ba, as, j int32
	var gi, cY, bJ, gj, cZ, gk, gl, f, c0, bK, c1, c2, c3, c4, c5, bL int32
	var bM, gm, c6, c7, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, bb int32
	var gz, bc, bN, c8, p, bd, gA, gB, gC, gD, c9, be, gE, gF, gG, da int32
	var bO, bP, bQ, db, d, bR, dc, dd, de, df, dg, dh, q, di, dj, dk int32
	var gH, gI, gJ, dl, dm, dn, gK, gL, gM, at, gN, gO, gP, gQ, c, au int32
	var do, gR, bS, gS, av, dp, dq, gT, gU, gV, dr, k, ds, bT, aw, gW int32
	var gX, gY, gZ, E, F, bU, bV, bW, bX, bY, bZ, dt, du, dv, g0, g1 int32
	var b0, b1, dw, dx, dy, dz, r, G, dA, dB, dC, g2, s, dD, t, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, b2, dM, dN, dO, g3, dP, b3, g4, dQ int32
	var g5, g6, dR, dS, dT, dU, dV, g7, b4, g8, ax, dW, dX, g9, ha, hb int32
	var dY, l, dZ, b5, ay, hc, hd, he, hf, H, d0, I, d1, d2, hg, hh int32
	var b6, b7, d3, d4, d5, d6, u, J, d7, d8, b8, hi, hj, v, d9, w int32
	var ea, eb, ec, ed, ee, ef, eg, eh, b9, ei, ej, ek, hk, el, ca, hl int32
	var em, hm, hn, en, eo, ep, eq, er, ho, cb, hp, az, es, et, hq, hr int32
	var hs, eu, n, ev, aA, ht, hu, hv, hw, K, L, ew, ex, hx, hy, cc int32
	var cd, ey, ez, eA, eB, eC, x, N, eD, ce, hz, hA, y, eE, z, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, cf, eN, eO, eP, bf, bg, bh, bi, bj int32
	var cg, O, P, Q, R, S, T, U, V, eQ, eR, aB, aC, aD, aE, aF int32
	var aG, aH, W, X, Y, Z, aa, ab, ac, eS, eT, aI, aJ, aK, aL, aM int32
	var aN, hB, eU, ch, hC, eV, hD, hE, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var ad, ae, af, ag, ah, ai, e4, e5, aO, aP, aQ, aR, aS, aj, ak, al int32
	var am, an, e6, e7, aT, aU, aV, aW, bk, bl, bm, bn, e8, e9, bo, aX int32
	var aY, fa, fb, A, B, fc, ao, ap, aq, fd, fe, bp, C, ff, fg, ci int32
	var cj, ck, fh, aZ, bq, a0, fi, fj, fk, fl, br, fm, fn, bs, fo, fp int32
	var a1 int32
	var hF int64
	_, _, _, _ = fz, fD, fE, fH
	fq = m.G0
	b = fq - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cl = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	hF = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hF
	if l3 == 0 {
		goto D
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt < 0 {
		goto f
	}
	if bt == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 16279
	fE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ax
	}
	cB = D + 4536
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cB
	if l2 < 1 {
		goto az
	}
	cC = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cC
	if l2 < 1 {
		goto aB
	}
	cD = D + 21106
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cD
	fF = m.G13
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, D+104387, b)
	a = m.M
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cE {
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cF
	if cF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
g:
	cG = m.G1
	Fn3157(m, cG+16246, 160, cG+1858)
	a = m.M
	a1 = 0
c:
	m.G0 = b + 128
	return a1
G:
	if aZ == 0 {
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fi {
		goto h
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fj
	if fj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
h:
	fk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fk {
		goto H
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fl
	if fl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if br == 0 {
		goto i
	}
	fm = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fm {
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fn
	if fn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
i:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bs == 0 {
		a1 = a0
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fo {
		a1 = a0
		goto c
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fp
	if fp != 0 {
		a1 = a0
		goto c
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	a1 = a0
	goto c
j:
	fh = m.G1
	Fn3157(m, fh+16246, ci, fh+1858)
	a = m.M
	aZ = cj
	bq = ck
	a0 = 0
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bz
	cM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cM + 1
aD:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		bB = bA
		goto aE
	}
	cN = bA + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	bB = cN
aE:
	fJ = m.G5
	if g == fJ {
		goto aF
	}
	if bB <= 1073741823 {
		goto aG
	}
	h = g
k:
	fP = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[80])))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cT == 0 {
		goto aH
	}
	fR = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, bE, cS)
	a = m.M
	e = fR
aI:
	if e != 0 {
		goto aJ
	}
	ci = 170
	cj = h
	ck = o
	goto j
J:
	fI = *(*int32)(unsafe.Add(a, uint32(a5)+152))
	cH = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, a5, 0)
	a = m.M
	if cH != 0 {
		o = cH
		goto I
	}
	cI = 160
	cJ = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < cK {
		ci = cI
		cj = g
		ck = cJ
		goto j
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = cK + 1
	ci = cI
	cj = g
	ck = cL
	goto j
d:
	cx = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[77])))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[78])))
	if cy < 1 {
		goto J
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if fC != 12 {
		goto J
	}
	cz = m.G1
	cA = cy + -1
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[78]))) = cA
	ar = *(*int32)(unsafe.Add(a, uint32(cz+815668+cA<<2)+1124))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 0
	fD = m.Env.PyObject_Init(m, ar, a5)
	a = m.M
	m.Env.PyObject_GC_Track(m, ar)
	a = m.M
	o = ar
	goto I
D:
	switch l2 + -1 {
	case 0:
		bx = 0
		goto K
	case 1:
		goto aK
	default:
		goto aw
	}
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a3 == 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cr {
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cs
	if cs != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto b
E:
	fs = m.G1
	ft = Fn3241(m, l3, l1+l2<<2, b+96, b+56, l2, bt, fs+16279)
	a = m.M
	if ft < 0 {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co != 0 {
		bw = co
		goto aL
	}
	fu = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < cp {
		goto aM
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = cp + 1
aM:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	bw = cq
aL:
	if l2 != 0 {
		g = bw
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fw != 0 {
		g = bw
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2 + 16279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2 + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2 + 104795
	fx = m.G13
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, a2+104387, b+32)
	a = m.M
	goto f
F:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cn {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	goto E
av:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cm + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	goto F
K:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	if bx != 0 {
		g = bx
		goto d
	}
	fA = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < cv {
		goto aQ
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = cv + 1
aQ:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	g = cw
	goto d
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ct {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ct + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	bx = a4
	goto K
ax:
	cB = D + 5039
	goto ay
az:
	cC = 1
	goto aA
aB:
	cD = D + 104795
	goto aC
L:
	if 1073741823 < bD {
		h = a7
		goto k
	}
	cR = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		h = a7
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = a7
	goto k
aF:
	fK = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[79])))
	cP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cP {
		cQ = bC
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cP + 1
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[79])))
	cQ = fM
aS:
	fN = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	bD = fO
	a7 = cQ
	goto L
aG:
	cO = bB + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	bD = cO
	a7 = g
	goto L
aH:
	fS = m.Env.PyObject_GetAttr(m, bE, cS)
	a = m.M
	e = fS
	goto aI
aJ:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fT = m.G25
	if bF != fT {
		goto aT
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if cU <= 1073741823 {
		goto aU
	}
	i = e
l:
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f6 = m.G25
	if bI != f6 {
		goto aV
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cX {
		j = h
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cX + 1
	j = h
M:
	gi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[80])))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cZ == 0 {
		goto aW
	}
	gk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, bJ, cY)
	a = m.M
	f = gk
aX:
	c0 = 171
	bK = 0
	if f != 0 {
		goto aY
	}
	c1 = j
	c2 = i
	c3 = c0
	c4 = 0
	c5 = bK
aZ:
	bL = 0
	O = bL
	P = bL
	Q = c1
	R = c2
	S = bL
	T = c3
	U = c4
	V = c5
m:
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eQ {
		aB = O
		aC = P
		aD = R
		aE = S
		aF = T
		aG = U
		aH = V
		goto n
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eR
	if eR != 0 {
		aB = O
		aC = P
		aD = R
		aE = S
		aF = T
		aG = U
		aH = V
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aB = O
	aC = P
	aD = R
	aE = S
	aF = T
	aG = U
	aH = V
n:
	if aD == 0 {
		aI = aB
		aJ = aC
		aK = aE
		aL = aF
		aM = aG
		aN = aH
		goto o
	}
	W = aB
	X = aC
	Y = aD
	Z = aE
	aa = aF
	ab = aG
	ac = aH
p:
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eS {
		aI = W
		aJ = X
		aK = Z
		aL = aa
		aM = ab
		aN = ac
		goto o
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eT
	if eT != 0 {
		aI = W
		aJ = X
		aK = Z
		aL = aa
		aM = ab
		aN = ac
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aI = W
	aJ = X
	aK = Z
	aL = aa
	aM = ab
	aN = ac
o:
	if aJ == 0 {
		aO = aI
		aP = aK
		aQ = aL
		aR = aM
		aS = aN
		goto q
	}
	ad = aI
	ae = aJ
	af = aK
	ag = aL
	ah = aM
	ai = aN
r:
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e4 {
		aO = ad
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		goto q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e5
	if e5 != 0 {
		aO = ad
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aO = ad
	aP = af
	aQ = ag
	aR = ah
	aS = ai
q:
	if aO == 0 {
		aT = aP
		aU = aQ
		aV = aR
		aW = aS
		goto s
	}
	aj = aO
	ak = aP
	al = aQ
	am = aR
	an = aS
t:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		aT = ak
		aU = al
		aV = am
		aW = an
		goto s
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		aT = ak
		aU = al
		aV = am
		aW = an
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	aT = ak
	aU = al
	aV = am
	aW = an
s:
	if aT == 0 {
		bo = aU
		aX = aV
		aY = aW
		goto u
	}
	bk = aT
	bl = aU
	bm = aV
	bn = aW
a0:
	e8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e8 {
		bo = bl
		aX = bm
		aY = bn
		goto u
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e9
	if e9 != 0 {
		bo = bl
		aX = bm
		aY = bn
		goto u
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	bo = bl
	aX = bm
	aY = bn
u:
	fa = m.G1
	Fn3157(m, fa+16246, bo, fa+1858)
	a = m.M
	fb = 0
	if aX != 0 {
		ao = fb
		ap = aX
		aq = aY
		goto e
	}
	bp = fb
	C = aY
v:
	if C == 0 {
		goto w
	}
	ff = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ff {
		goto w
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fg
	if fg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	aZ = h
	bq = o
	a0 = bp
	goto G
e:
	fd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fd {
		bp = ao
		C = aq
		goto v
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fe
	if fe != 0 {
		bp = ao
		C = aq
		goto v
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bp = ao
	C = aq
	goto v
a:
	fc = m.G1
	Fn3157(m, fc+16246, A, fc+1858)
	a = m.M
	ao = 0
	ap = d
	aq = B
	goto e
N:
	e3 = 0
	ad = e3
	ae = q
	af = dm
	ag = dj
	ah = d
	ai = e3
	goto r
a1:
	hB = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[81])))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(hC)+76))
	if eV == 0 {
		goto a2
	}
	hD = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, ch, eU, z)
	a = m.M
	eW = hD
a3:
	eX = 0
	if eX <= eW {
		goto a4
	}
	aj = z
	ak = eX
	al = 193
	am = d
	an = c
	goto t
aY:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gm = m.G25
	if bM != gm {
		goto a5
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c6 <= 1073741823 {
		goto a6
	}
	p = f
x:
	bd = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	be = 7
	gE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	da = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bO = 25
	bP = 31
	bQ = 2
	db = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d = Fn3257(m, b+96, be, gE+gF+gG+74, da<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(da)>>(uint(bQ)%32))&be|(c9<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(c9)>>(uint(bQ)%32))&be)|(db<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(db)>>(uint(bQ)%32))&be))
	a = m.M
	if d != 0 {
		goto a7
	}
	bR = 0
	O = p
	P = bR
	Q = j
	R = i
	S = bR
	T = 170
	U = bR
	V = bK
	goto m
O:
	if 1073741823 < bH {
		i = a9
		goto l
	}
	cW = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	if cW != 0 {
		i = a9
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = a9
	goto l
aT:
	fU = m.G24
	if bF != fU {
		goto a8
	}
	fV = m.G24
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+44))
	fX = m.T0[fW].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	a8 = fX
P:
	if a8 != 0 {
		goto a9
	}
	bG = 0
	c1 = e
	c2 = bG
	c3 = 170
	c4 = bG
	c5 = bG
	goto aZ
aU:
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	bH = cV
	a9 = e
	goto O
a8:
	fY = m.G23
	if bF == fY {
		fZ = m.G23
		f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+44))
		f1 = m.T0[f0].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		a8 = f1
		goto P
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[86])))
	f4 = m.Env.PyObject_Format(m, e, f3)
	a = m.M
	a8 = f4
	goto P
a9:
	f5 = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = f5
	a9 = a8
	goto O
aV:
	f7 = m.G24
	if bI != f7 {
		goto ba
	}
	f8 = m.G24
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+44))
	ga = m.T0[f9].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ba = ga
Q:
	if ba != 0 {
		j = ba
		goto M
	}
	as = 0
	W = as
	X = as
	Y = i
	Z = as
	aa = 170
	ab = as
	ac = as
	goto p
ba:
	gb = m.G23
	if bI == gb {
		gc = m.G23
		gd = *(*int32)(unsafe.Add(a, uint32(gc)+44))
		ge = m.T0[gd].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ba = ge
		goto Q
	}
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[86])))
	gh = m.Env.PyObject_Format(m, h, gg)
	a = m.M
	ba = gh
	goto Q
aW:
	gl = m.Env.PyObject_GetAttr(m, bJ, cY)
	a = m.M
	f = gl
	goto aX
bb:
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < du {
		goto R
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dv
	if dv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g1 = m.G22
	if g0 == g1 {
		goto bc
	}
	r = 0
	G = k
	dA = b + 64 | 4
	dB = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	dC = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g2
	s = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[88])))
	if s == 0 {
		dM = r
		dN = G
		dO = F
		goto be
	}
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dD + 1
bf:
	t = m.Env.PyObject_Vectorcall(m, G, dA, dB, s)
	a = m.M
	if r == 0 {
		goto y
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	dG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dG {
		goto S
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dH
	if dH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto T
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	dK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dK {
		goto U
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dL
	if dL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if t != 0 {
		goto bg
	}
	b2 = 0
	dM = b2
	dN = b2
	dO = b2
be:
	bf = dM
	bg = dN
	bh = 0
	bi = dO
	bj = 182
V:
	cg = 0
	if bg == cg {
		aB = cg
		aC = bf
		aD = bh
		aE = bi
		aF = bj
		aG = d
		aH = c
		goto n
	}
	O = cg
	P = bf
	Q = bg
	R = bh
	S = bi
	T = bj
	U = d
	V = c
	goto m
z:
	dt = 0
	O = dt
	P = bU
	Q = bV
	R = bW
	S = dt
	T = bX
	U = bY
	V = bZ
	goto m
W:
	if 1073741823 < bN {
		p = bc
		goto x
	}
	c8 = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		p = bc
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = bc
	goto x
a5:
	gn = m.G24
	if bM != gn {
		goto bh
	}
	gp = m.G24
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
	gr = m.T0[gq].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bb = gr
X:
	if bb != 0 {
		goto bi
	}
	bU = f
	bV = j
	bW = i
	bX = c0
	bY = 0
	bZ = bK
	goto z
a6:
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	bc = f
	bN = c7
	goto W
bh:
	gs = m.G23
	if bM == gs {
		gt = m.G23
		gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
		gv = m.T0[gu].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bb = gv
		goto X
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[86])))
	gy = m.Env.PyObject_Format(m, f, gx)
	a = m.M
	bb = gy
	goto X
bi:
	gz = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = bb
	bN = gz
	goto W
a7:
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dc {
		goto Y
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dd
	if dd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < de {
		goto Z
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = df
	if df != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dg {
		goto aa
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	if dh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		A = 174
		B = 0
		goto a
	}
	di = 0
	dj = 174
	dk = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[89])))
	gI = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[90])))
	gJ = m.Env.PyDict_SetItem(m, q, gH, gI)
	a = m.M
	if !(di <= gJ) {
		dl = 0
		ad = dl
		ae = q
		af = dl
		ag = dj
		ah = d
		ai = di
		goto r
	}
	dm = 0
	dn = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[91])))
	gL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[92])))
	gM = m.Env.PyDict_SetItem(m, q, gK, gL)
	a = m.M
	if gM < dm {
		goto N
	}
	at = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[93])))
	gO = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[94])))
	gP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[95])))
	gQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[96])))
	c = Fn3155(m, at+688608, gN, o, gO, gP, gQ)
	a = m.M
	if c == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	if au == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	do = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[95])))
	bS = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[97])))
	gS = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bS, gS)
	a = m.M
	if av == 0 {
		goto bj
	}
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		k = av
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dp + 1
	k = av
ab:
	ds = 185
	bT = 0
	aw = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[98])))
	gX = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[94])))
	gY = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[95])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[99])))
	E = Fn3155(m, aw+688624, gW, bT, gX, gY, gZ)
	a = m.M
	if E != 0 {
		goto bk
	}
	bU = bT
	bV = k
	bW = 0
	bX = ds
	bY = d
	bZ = c
	goto z
bj:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto ac
	}
	gT = m.G17
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dq, gU)
	a = m.M
	if gV != 0 {
		goto bl
	}
	A = 182
	B = c
	goto a
ac:
	dr = Fn3160(m, bS)
	a = m.M
	if dr != 0 {
		k = dr
		goto ab
	}
	A = 182
	B = c
	goto a
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bk:
	F = Fn3265(m, c, E)
	a = m.M
	if F != 0 {
		goto bb
	}
	bU = bT
	bV = k
	bW = E
	bX = ds
	bY = d
	bZ = c
	goto z
bc:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dw + 1
bm:
	dx = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dx {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dx + 1
bn:
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	r = b1
	G = b0
	dA = b + 64
	dB = 2
	goto bd
bg:
	g3 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[100])))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(g4)+76))
	if dQ == 0 {
		goto bo
	}
	g5 = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, b3, dP, t)
	a = m.M
	dR = g5
bp:
	dS = 0
	if dS <= dR {
		goto bq
	}
	aj = t
	ak = dS
	al = 182
	am = d
	an = c
	goto t
bo:
	g6 = m.Env.PyObject_SetAttr(m, b3, dP, t)
	a = m.M
	dR = g6
	goto bp
bq:
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dT {
		goto ae
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dU
	if dU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	dV = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[95])))
	b4 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[101])))
	g8 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, g7, b4, g8)
	a = m.M
	if ax == 0 {
		goto br
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dW {
		l = ax
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dW + 1
	l = ax
af:
	dZ = 191
	b5 = 0
	ay = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[98])))
	hd = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[94])))
	he = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[95])))
	hf = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[102])))
	H = Fn3155(m, ay+688640, hc, b5, hd, he, hf)
	a = m.M
	if H != 0 {
		goto bs
	}
	d0 = 0
	W = b5
	X = d0
	Y = l
	Z = d0
	aa = dZ
	ab = d
	ac = c
	goto p
br:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto ag
	}
	g9 = m.G17
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, dX, ha)
	a = m.M
	if hb != 0 {
		goto bt
	}
	A = 187
	B = c
	goto a
ag:
	dY = Fn3160(m, b4)
	a = m.M
	if dY != 0 {
		l = dY
		goto af
	}
	A = 187
	B = c
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bs:
	I = Fn3265(m, c, H)
	a = m.M
	if I == 0 {
		W = b5
		X = 0
		Y = l
		Z = H
		aa = dZ
		ab = d
		ac = c
		goto p
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d1 {
		goto ah
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d2
	if d2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	hg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hh = m.G22
	if hg == hh {
		goto bu
	}
	u = 0
	J = l
	d7 = b + 64 | 4
	d8 = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	b8 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hj
	v = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[104])))
	if v == 0 {
		ei = I
		ej = u
		ek = J
		goto bw
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d9 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = d9 + 1
bx:
	w = m.Env.PyObject_Vectorcall(m, J, d7, d8, v)
	a = m.M
	if u == 0 {
		goto B
	}
	ea = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	ec = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ec {
		goto ai
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ed
	if ed != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto aj
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	eg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eg {
		goto ak
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eh
	if eh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	if w != 0 {
		goto by
	}
	b9 = 0
	ei = b9
	ej = b9
	ek = b9
bw:
	bf = ei
	bg = ej
	bh = ek
	bi = 0
	bj = 187
	goto V
bu:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < d3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = d3 + 1
bz:
	d4 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < d4 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = d4 + 1
bA:
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		goto al
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	if d6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	u = b7
	J = b6
	d7 = b + 64
	d8 = 2
	goto bv
by:
	hk = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[105])))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hl)+76))
	if em == 0 {
		goto bB
	}
	hm = m.T0[em].(func(*base.Module, int32, int32, int32) int32)(m, ca, el, w)
	a = m.M
	en = hm
bC:
	eo = 0
	if eo <= en {
		goto bD
	}
	aj = w
	ak = eo
	al = 187
	am = d
	an = c
	goto t
bB:
	hn = m.Env.PyObject_SetAttr(m, ca, el, w)
	a = m.M
	en = hn
	goto bC
bD:
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		goto am
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	er = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[95])))
	cb = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[101])))
	hp = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ho, cb, hp)
	a = m.M
	if az == 0 {
		goto bE
	}
	es = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < es {
		n = az
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = es + 1
	n = az
an:
	ev = 0
	aA = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[98])))
	hu = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	hv = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[95])))
	hw = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[106])))
	K = Fn3155(m, aA+688656, ht, ev, hu, hv, hw)
	a = m.M
	if K != 0 {
		goto bF
	}
	bk = n
	bl = 197
	bm = d
	bn = c
	goto a0
bE:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto ao
	}
	hq = m.G17
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, et, hr)
	a = m.M
	if hs != 0 {
		goto bG
	}
	A = 193
	B = c
	goto a
ao:
	eu = Fn3160(m, cb)
	a = m.M
	if eu != 0 {
		n = eu
		goto an
	}
	A = 193
	B = c
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bF:
	L = Fn3265(m, c, K)
	a = m.M
	if L == 0 {
		ad = ev
		ae = K
		af = n
		ag = 197
		ah = d
		ai = c
		goto r
	}
	ew = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ew {
		goto ap
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ex
	if ex != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	hx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hy = m.G22
	if hx == hy {
		goto bH
	}
	eC = b + 64 | 4
	x = 0
	N = n
	eD = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	ce = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hA
	y = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[104])))
	if y == 0 {
		eN = L
		eO = x
		eP = N
		goto bJ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eE {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eE + 1
bK:
	z = m.Env.PyObject_Vectorcall(m, N, eC, eD, y)
	a = m.M
	if x == 0 {
		goto C
	}
	eF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eF {
		goto C
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eG
	if eG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	eH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eH {
		goto aq
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eI
	if eI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		goto ar
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	eL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eL {
		goto as
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eM
	if eM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	if z != 0 {
		goto a1
	}
	cf = 0
	eN = cf
	eO = cf
	eP = cf
bJ:
	bf = 0
	bg = eN
	bh = eO
	bi = eP
	bj = 193
	goto V
bH:
	cc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ey {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ey + 1
bL:
	ez = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ez {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ez + 1
bM:
	eA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eA {
		goto at
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eB
	if eB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	eC = b + 64
	x = cd
	N = cc
	eD = 2
	goto bI
a2:
	hE = m.Env.PyObject_SetAttr(m, ch, eU, z)
	a = m.M
	eW = hE
	goto a3
a4:
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eY {
		goto au
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	e0 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < e1 {
		ao = e0
		ap = d
		aq = c
		goto e
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 + 1
	ao = e2
	ap = d
	aq = c
	goto e
}
func Fn4851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, b, aA, bO, ak, al, aB, am, aC, bP, bQ, aD, bR, S, aE, an int32
	var bS, T, bT, bU, bV, U, aF, aG, V, aH, ao, ap, aI, bW, W, aJ int32
	var h, X, aq, Y, bX, ar, n, bY, aK, as, t, bZ, aL, aM, aN, b0 int32
	var b1, b2, Z, aO, aP, aQ, aR, at, aS, b3, u, v, w, aT, b4, b5 int32
	var b6, aU, b7, b8, b9, aV, aW, aX, aY, aZ, a0, c, aa, a1, au, E int32
	var ca, x, cb, cc, F, a2, a3, y, a4, a5, o, p, a6, cd, ce, z int32
	var cf, av, cg, a7, i, ch, ci, cj, ck, cl, ab, a8, a9, cm, cn, G int32
	var ba, co, bb, cp, cq, cr, cs, ct, aw, ax, j, bc, bd, A, be, H int32
	var bf, bg, bh, cu, cv, g, bi, q, bj, bk, cw, cx, cy, cz, cA, B int32
	var I, bl, bm, ay, az, bn, bo, ac, r, J, ad, bp, cB, cC, C, bq int32
	var br, bs, bt, ae, af, bu, bv, bw, bx, K, L, N, O, by, bz, d int32
	var e, f, ag, bA, bB, k, P, l, ah, bC, bD, bE, bF, bG, bH, bI int32
	var s, ai, bJ, bK, aj, bL, bM, Q int32
	var cD int64
	var cE, cF, cG, R, D, cH, cI float64
	_, _, _ = bV, bZ, b2
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aA = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	cD = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto j
	}
	if ak == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 46835
	bZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	aL = t + 4536
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 1 {
		goto Q
	}
	aM = 2
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	if l2 < 1 {
		goto S
	}
	aN = t + 21106
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	b0 = m.G13
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, t+104387, b)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aQ = m.G1
	Fn4675(m, aQ+46784, 355, aQ+1805)
	a = m.M
	Q = 0
f:
	m.G0 = b + 96
	return Q
x:
	aT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b4 = m.G23
	if aT != b4 {
		goto U
	}
	cE = *(*float64)(unsafe.Add(a, uint32(X)+8))
	R = cE
y:
	if base.F64_ne(R, float64(-1)) != 0 {
		goto z
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto z
	}
	aU = 0
	b7 = m.G26
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = Fn4813(m, Y, b8)
	a = m.M
	if b9 != 0 {
		goto V
	}
	o = 369
	p = 0
d:
	Fn4815(m, Y, v, w, u)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 == 0 {
		d = aU
		e = o
		f = p
		goto a
	}
	K = a6
	L = aU
	N = o
	O = p
A:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		d = L
		e = N
		f = O
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		d = L
		e = N
		f = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	d = L
	e = N
	f = O
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		k = d
		P = e
		l = f
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bA {
		k = d
		P = e
		l = f
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB
	if bB != 0 {
		k = d
		P = e
		l = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k = d
	P = e
	l = f
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bI = m.G1
	Fn4675(m, bI+46784, P, bI+1805)
	a = m.M
	s = 0
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		Q = s
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bL {
		Q = s
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM
	if bM != 0 {
		Q = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Q = s
	goto f
W:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
X:
	at = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
Y:
	b3 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	u = b3
	v = at
	w = n
	goto x
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ar = bX
Z:
	n = *(*int32)(unsafe.Add(a, uint32(ar)))
	if n == 0 {
		goto aa
	}
	bY = m.G5
	if n != bY {
		goto W
	}
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aK != 0 {
		ar = aK
		goto Z
	}
	as = 0
	u = as
	v = as
	w = as
	goto x
u:
	switch l2 + -1 {
	case 0:
		ao = 0
		goto B
	case 1:
		goto ab
	default:
		goto N
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
v:
	bP = m.G1
	bQ = Fn4803(m, l3, l1+l2<<2, b+64, b+56, l2, ak, bP+46835)
	a = m.M
	if bQ < 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD != 0 {
		an = aD
		goto ac
	}
	bR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[110])))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	an = S
ac:
	if l2 != 0 {
		h = an
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS != 0 {
		h = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 46835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 104795
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, T+104387, b+32)
	a = m.M
	goto j
w:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	goto v
M:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aB + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	goto w
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aI + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	if ao != 0 {
		h = ao
		goto h
	}
	bW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[110])))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	h = W
	goto h
ab:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	ao = V
	goto B
O:
	aL = t + 5039
	goto P
Q:
	aM = 1
	goto R
S:
	aN = t + 104795
	goto T
U:
	b5 = m.G24
	if aT == b5 {
		cF = m.Env.PyLong_AsDouble(m, X)
		a = m.M
		R = cF
		goto y
	}
	cG = Fn4852(m, X)
	a = m.M
	R = cG
	goto y
aj:
	cd = m.G5
	ce = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[111])))
	if c == cd {
		goto C
	}
	cf = m.G5
	if z == cf {
		goto C
	}
	if z == c {
		goto c
	}
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 15 < uint32(av) {
		goto ak
	}
	cg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if base.F64_ge(D, base.F64_convert_i32_s(cg*(1-av&3))) != 0 {
		goto c
	}
	j = 0
b:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if j == 0 {
		goto al
	}
	A = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	if A != 0 {
		goto am
	}
	be = 0
	d = be
	e = 373
	f = be
	goto a
V:
	au = m.G1
	Fn4675(m, au+46784, 369, au+1805)
	a = m.M
	Fn4814(m, Y, b+92, b+88, b+84)
	a = m.M
	E = 371
	ca = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[112])))
	x = Fn4662(m, ca)
	a = m.M
	if x != 0 {
		goto an
	}
	o = E
	p = 0
	goto d
z:
	if v == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if w == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	c = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	aa = 372
	a1 = 0
	if c != 0 {
		goto aj
	}
	d = a1
	e = aa
	f = 0
	goto a
an:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[113])))
	F = Fn4714(m, x, cc)
	a = m.M
	if F == 0 {
		o = E
		p = x
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	y = 0
	Fn4713(m, F, y, y, y)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		o = E
		p = y
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		o = E
		p = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = E
	p = y
	goto d
F:
	ax = 0
	if aw < ax {
		d = ax
		e = aa
		f = ax
		goto a
	}
	j = aw
	goto b
G:
	cs = m.Env.PyObject_RichCompare(m, c, h, int32(1))
	a = m.M
	ct = Fn4853(m, cs)
	a = m.M
	aw = ct
	goto F
c:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = m.G23
	if bb != cp {
		goto ao
	}
	cH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cI = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_le(cH, cI) == 0 {
		goto ap
	}
	j = 1
	goto b
i:
	ba = 0
	if ba <= G {
		goto aq
	}
	d = ba
	e = aa
	f = 0
	goto a
C:
	cm = m.Env.PyObject_RichCompare(m, z, c, int32(1))
	a = m.M
	cn = Fn4853(m, cm)
	a = m.M
	G = cn
	goto i
ak:
	if uint64(base.I64_reinterpret_f64(D)<<1) < 18437736874454810624 {
		goto ar
	}
	if base.F64_ge(D, float64(0)) != 0 {
		goto c
	}
	j = 0
	goto b
ar:
	a7 = av & 3
	if base.F64_ge(D, float64(0)) == 0 {
		goto as
	}
	if 1 < uint32(a7) {
		goto c
	}
	if base.F64_lt(D, float64(1.073741824e+09)) != 0 {
		j = 0
		goto b
	}
at:
	i = m.Env.PyObject_RichCompare(m, z, c, int32(1))
	a = m.M
	if i != 0 {
		goto au
	}
	d = a1
	e = aa
	f = 0
	goto a
as:
	if a7 == 0 {
		j = 0
		goto b
	}
	if base.F64_gt(D, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto at
au:
	ch = m.G12
	if i == ch {
		goto H
	}
	ci = m.G11
	if i == ci {
		goto H
	}
	cj = m.G5
	if i != cj {
		goto av
	}
H:
	ck = m.G12
	ab = base.B2i32(i == ck)
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		G = ab
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		G = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = ab
	goto i
av:
	cl = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ab = cl
	goto aw
aq:
	if G == 0 {
		j = 0
		goto b
	}
	co = m.G5
	if c == co {
		goto G
	}
	goto c
ap:
	j = 0
	goto b
ao:
	cq = m.G24
	if bb != cq {
		goto G
	}
	cr = Fn4854(m, c, h)
	a = m.M
	aw = cr
	goto F
I:
	k = 0
	P = bw
	l = bx
	goto g
al:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[112])))
	g = Fn4662(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	bi = 375
	if g != 0 {
		goto ax
	}
	d = bh
	e = bi
	f = 0
	goto a
am:
	H = m.Env.PyNumber_TrueDivide(m, A, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if H == 0 {
		bw = 373
		bx = 0
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		s = H
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		s = H
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = H
	goto o
ax:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		bj = 0
		K = g
		L = bj
		N = 378
		O = bj
		goto A
	}
	bk = 0
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[114])))
	cy = m.Env.PyDict_SetItem(m, q, cx, h)
	a = m.M
	if !(bk <= cy) {
		K = g
		L = q
		N = 378
		O = bk
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = m.G22
	if cz == cA {
		goto ay
	}
	ac = -2147483645
	r = g
	J = 0
	ad = b + 64 | 4
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	bp = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	C = Fn4668(m, r, ad, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	Fn4641(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	if C == ae {
		d = ae
		e = bi
		f = ae
		goto a
	}
	af = 0
	Fn4713(m, C, af, af, af)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bw = 375
	bx = af
	goto I
ay:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bl + 1
az:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bm + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	ay = 4
	az = b + 64
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		ac = ay
		r = B
		J = I
		ad = az
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		ac = ay
		r = B
		J = I
		ad = az
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ac = ay
	r = B
	J = I
	ad = az
	goto t
}
func Fn6642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eg, b, bf, eh, am, bg, aL, bh, aM, bi, ei, ej, aN, bj, aO, bk int32
	var an, ek, el, em, en, eo, bl, aP, aQ, bm, ep, bn, bo, aR, C, D int32
	var eq, er, es, et, bp, c, E, bq, br, O, eu, aS, t, ev, bs, aT int32
	var bt, aU, bu, ew, aV, h, i, bv, ex, aW, ey, P, bw, bx, ez, eA int32
	var eB, by, j, eC, bz, eD, bA, eE, eF, u, bB, bC, bD, eG, eH, k int32
	var eI, eJ, eK, eL, eM, aX, bE, bF, bG, bH, bI, bJ, bK, eN, aY, eO int32
	var Q, bL, bM, eP, eQ, eR, aZ, bN, bO, eS, a0, eT, R, bP, bQ, eU int32
	var eV, eW, bR, l, eX, bS, eY, bT, eZ, e0, f, bU, bV, e1, e2, ao int32
	var ap, bW, bX, bY, bZ, S, b0, F, b1, a1, b2, b3, b4, b5, b6, T int32
	var e3, e4, G, b7, b8, b9, ca, cb, cc, a2, cd, e5, a3, e6, U, ce int32
	var cf, e7, e8, e9, cg, n, fa, ch, fb, ci, fc, fd, g, cj, ck, fe int32
	var ff, aq, ar, cl, cm, cn, co, V, H, cp, cq, fg, fh, v, cr, cs int32
	var ct, cu, cv, cw, cx, cy, fi, W, X, cz, as, cA, cB, cC, cD, cE int32
	var cF, cG, I, J, K, cH, cI, Y, Z, aa, o, at, cJ, cK, cL, au int32
	var cM, cN, cO, av, cP, cQ, cR, cS, fj, w, q, fk, cT, fl, fm, fn int32
	var fo, fp, a4, cU, a5, cV, fq, cW, a6, cX, fr, fs, a7, cY, e, cZ int32
	var c0, ft, a8, fu, ab, c1, c2, fv, fw, fx, c3, d, c4, r, fy, fz int32
	var c5, c6, x, fA, fB, fC, c7, c8, fD, fE, a9, ba, c9, da, db, dc int32
	var ac, dd, L, de, df, fF, fG, ad, dg, dh, di, dj, dk, dl, ae, dm int32
	var dn, aw, do, y, z, A, af, ax, dp, dq, dr, ds, dt, du, dv, p int32
	var bb, fH, dw, dx, bc, dy, ag, dz, bd, dA, ah, dB, ai, dC, dD, dE int32
	var ay, dF, dG, dH, dI, dJ, dK, N, az, aA, fI, fJ, aB, dL, dM, dN int32
	var dO, dP, dQ, be, aj, dR, aC, dS, dT, dU, dV, dW, dX, aD, dY, dZ int32
	var aE, d0, d1, aF, d2, d3, d4, B, s, d5, d6, aG, d7, d8, aH, d9 int32
	var ea, ak, aI, fK, fL, fM, aJ, eb, ec, aK, ed, ee, ef, al int32
	var fN int64
	_, _, _ = em, fJ, fM
	eg = m.G0
	b = eg - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bf = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eh
	fN = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fN
	if l3 == 0 {
		goto R
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto R
	}
	bg = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto S
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 53662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 21106
	ek = m.G13
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, an+104387, b)
	a = m.M
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK == 0 {
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ed {
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ee
	if ee != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
m:
	ef = m.G1
	Fn6406(m, ef+53556, 2485, ef+1553)
	a = m.M
	al = 0
d:
	m.G0 = b + 112
	return al
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aJ == 0 {
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eb {
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ec
	if ec != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 53662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 21106
	fK = m.G13
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, aI+104387, b+32)
	a = m.M
	goto b
aC:
	ak = C + 2
	goto a
aD:
	ak = C + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aE:
	br = b + 68
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aS = eu
aF:
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	if t == 0 {
		goto aG
	}
	ev = m.G5
	if t != ev {
		goto aH
	}
aG:
	bs = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bs != 0 {
		aS = bs
		goto aF
	}
	aT = 0
	aV = aT
	h = aT
	i = aT
aI:
	bv = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[119])))
	aW = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[120])))
	ey = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aW, ey)
	a = m.M
	if P == 0 {
		goto aJ
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		j = P
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bw + 1
	j = P
T:
	eC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[121])))
	eD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bA == 0 {
		goto aK
	}
	eE = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, j, bz)
	a = m.M
	u = eE
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if u != 0 {
		goto aM
	}
	I = j
	J = c
	K = 2496
n:
	cH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cH {
		Y = J
		Z = K
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cI
	if cI != 0 {
		Y = J
		Z = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	Y = J
	Z = K
f:
	aa = Y
	o = Z
g:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cJ {
		goto o
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cK
	if cK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cL
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == cL {
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cM {
		goto p
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cN
	if cN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cO
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == cO {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(O)+88))
	fj = m.G26
	if cS == cR {
		aj = o
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	q = *(*int32)(unsafe.Add(a, uint32(fj)))
	if w == q {
		goto r
	}
	fk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fk)+84))
	if cT&67108864 == 0 {
		goto aN
	}
	fl = Fn6604(m, w, q)
	a = m.M
	a7 = fl
U:
	if a7 == 0 {
		aj = o
		goto h
	}
r:
	cY = m.G1
	Fn6406(m, cY+53556, o, cY+1553)
	a = m.M
	Fn6522(m, O, b+108, b+104, b+100)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ + 1
aO:
	c0 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[119])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[122])))
	fu = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, ft, a8, fu)
	a = m.M
	if ab == 0 {
		goto aP
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c1 {
		d = ab
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c1 + 1
	d = ab
V:
	c4 = 0
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto aQ
	}
	y = d
	z = 0
	A = c4
s:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	if y == ax {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto t
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dq
	if dq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	dr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dr {
		goto u
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ds
	if ds != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if A == 0 {
		goto v
	}
	dt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dt {
		goto v
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = du
	if du != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	dv = *(*int32)(unsafe.Add(a, uint32(af)+92))
	p = *(*int32)(unsafe.Add(a, uint32(dv)))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(dv))) = bb
	if p == bb {
		goto aR
	}
	fH = m.G5
	if p != fH {
		goto aS
	}
aR:
	if p == 0 {
		goto w
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto w
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	dA = 0
	ah = dA
	dB = bb
	ai = dA
aT:
	Fn6522(m, af, b+96, b+92, b+88)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	dE = *(*int32)(unsafe.Add(a, uint32(af)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dB
	if ay == 0 {
		goto x
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dF {
		goto x
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dG
	if dG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
x:
	if ai == 0 {
		goto y
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dH {
		goto y
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dI
	if dI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	if ah == 0 {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == 0 {
		goto X
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if fI == N {
		goto X
	}
	fJ = m.Env.PyException_SetTraceback(m, aA, N)
	a = m.M
X:
	aB = *(*int32)(unsafe.Add(a, uint32(af)+88))
	*(*int32)(unsafe.Add(a, uint32(af)+88)) = aA
	if aB == 0 {
		goto A
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dL {
		goto A
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dM
	if dM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if az == 0 {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	if N == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	aj = 2506
h:
	dR = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aV
	if aC == 0 {
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		goto D
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dT
	if dT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	if h == 0 {
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dU {
		goto E
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dV
	if dV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aD == 0 {
		goto G
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dY {
		goto G
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dZ
	if dZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE == 0 {
		goto H
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d0 {
		goto H
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d1
	if d1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF == 0 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
I:
	d4 = m.G1
	Fn6406(m, d4+53556, aj, d4+1553)
	a = m.M
	B = aa
	s = 0
i:
	d5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d5 {
		goto Y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d6
	if d6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == 0 {
		goto J
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d7 {
		goto J
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d8
	if d8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
J:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		al = s
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d9 {
		al = s
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ea
	if ea != 0 {
		al = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	al = s
	goto d
Z:
	bl = (2 - l2) & 3
	if bl == 0 {
		aR = l2
		goto aU
	}
	aP = l2
	aQ = b + 56 + l2<<2
	bm = bl
aV:
	ep = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ep == 0 {
		ak = aP
		goto a
	}
	bn = aP + 1
	bo = bm + -1
	if bo != 0 {
		aP = bn
		aQ = aQ + 4
		bm = bo
		goto aV
	}
	aR = bn
aU:
	if uint32(l2+1) < 3 {
		goto e
	}
	C = aR
	D = b + 56 + aR<<2
aW:
	eq = *(*int32)(unsafe.Add(a, uint32(D)))
	if eq == 0 {
		ak = C
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if er != 0 {
		goto aX
	}
	ak = C + 1
	goto a
az:
	en = m.G1
	eo = Fn6510(m, l3, bg, b+64, b+56, l2, am, en+53662)
	a = m.M
	if eo < 0 {
		goto b
	}
	goto Z
R:
	if l2 != 2 {
		goto aB
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bj + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bk {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bk + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	goto e
S:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bi {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bi + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	ei = m.G1
	ej = Fn6510(m, l3, bg, b+64, b+56, l2, am, ei+53662)
	a = m.M
	if ej < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto Z
aA:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bh {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bh + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	goto S
aX:
	es = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if es == 0 {
		goto aC
	}
	et = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if et == 0 {
		goto aD
	}
	bp = C + 4
	if bp != 2 {
		C = bp
		D = D + 16
		goto aW
	}
	goto e
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bt + 1
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bu {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bu + 1
a3:
	ew = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	aV = t
	h = aU
	i = ew
	goto aI
aa:
	aa = c
	o = 2496
	goto g
aJ:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto a4
	}
	ez = m.G17
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, bx, eA)
	a = m.M
	if eB == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	by = Fn6409(m, aW)
	a = m.M
	if by == 0 {
		goto aa
	}
	j = by
	goto T
aK:
	eF = m.Env.PyObject_GetAttr(m, j, bz)
	a = m.M
	u = eF
	goto aL
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto ab
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	bD = 2496
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[123])))
	k = m.Env.PyObject_RichCompare(m, u, eH, int32(5))
	a = m.M
	if k == 0 {
		Y = c
		Z = bD
		goto f
	}
	eI = m.G12
	if k == eI {
		goto ac
	}
	eJ = m.G11
	if k == eJ {
		goto ac
	}
	eK = m.G5
	if k != eK {
		goto a5
	}
ac:
	eL = m.G12
	aX = base.B2i32(k == eL)
a6:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto ad
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if aX < 0 {
		Y = c
		Z = bD
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto ae
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ae:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	if aX == bI {
		goto a7
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
a8:
	bK = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[119])))
	aY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[124])))
	eO = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aY, eO)
	a = m.M
	if Q == 0 {
		goto a9
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	T = Q
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, e4, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto af
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto ag
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if G != 0 {
		goto bc
	}
	aa = c
	o = 2501
	goto g
a5:
	eM = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aX = eM
	goto a6
ah:
	cz = *(*int32)(unsafe.Add(a, uint32(O)+92))
	as = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aV
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	if as == cA {
		goto K
	}
	cB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cB {
		goto K
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cC
	if cC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto L
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	if i == 0 {
		B = W
		s = X
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		B = W
		s = X
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		B = W
		s = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	B = W
	s = X
	goto i
a7:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[119])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[126])))
	eT = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eS, a0, eT)
	a = m.M
	if R == bN {
		goto bd
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		l = R
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bP + 1
	l = R
ai:
	eX = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[127])))
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if bT == 0 {
		goto be
	}
	eZ = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, l, bS)
	a = m.M
	f = eZ
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	if f != 0 {
		goto bg
	}
	I = l
	J = c
	K = 2504
	goto n
a9:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aj
	}
	eP = m.G17
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bM, eQ)
	a = m.M
	if eR != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
bi:
	I = c
	J = c
	K = 2501
	goto n
aj:
	aZ = Fn6409(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	if aZ != 0 {
		T = aZ
		goto bb
	}
	goto bi
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
M:
	aa = c
	o = 2504
	goto g
bd:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto bj
	}
	eU = m.G17
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, bQ, eV)
	a = m.M
	if eW == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	bR = Fn6409(m, a0)
	a = m.M
	if bR == 0 {
		goto M
	}
	l = bR
	goto ai
be:
	e0 = m.Env.PyObject_GetAttr(m, l, bS)
	a = m.M
	f = e0
	goto bf
bg:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto ak
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e2 = m.G22
	if e1 == e2 {
		goto bk
	}
	S = f
	b0 = -2147483647
	F = 0
	b1 = br
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	a1 = Fn6392(m, S, b1, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	if F == 0 {
		goto N
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto al
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	if a1 == b6 {
		goto M
	}
	W = c
	X = a1
	goto ah
bk:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bW {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bW + 1
bm:
	bX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bX + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto am
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	S = ap
	b0 = 2
	F = ao
	b1 = b + 64
	goto bl
bc:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto an
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	cd = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[119])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[126])))
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, e5, a3, e6)
	a = m.M
	if U == a2 {
		goto bo
	}
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ce {
		n = U
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ce + 1
	n = U
ao:
	fa = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[127])))
	fb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if ci == 0 {
		goto bp
	}
	fc = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, n, ch)
	a = m.M
	g = fc
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	if g != 0 {
		goto br
	}
	I = n
	J = G
	K = 2502
	goto n
bs:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	W = G
	X = fi
	goto ah
j:
	aa = G
	o = 2502
	goto g
bo:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bt
	}
	e7 = m.G17
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cf, e8)
	a = m.M
	if e9 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cg = Fn6409(m, a3)
	a = m.M
	if cg == 0 {
		goto j
	}
	n = cg
	goto ao
bp:
	fd = m.Env.PyObject_GetAttr(m, n, ch)
	a = m.M
	g = fd
	goto bq
br:
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto ap
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	fe = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ff = m.G22
	if fe == ff {
		goto bu
	}
	V = g
	H = 0
	cp = br
	cq = -2147483647
bv:
	fg = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	fh = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[128])))
	if v == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cr + 1
bw:
	cs = m.Env.PyObject_Vectorcall(m, V, cp, cq, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	if H == 0 {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		goto O
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cu
	if cu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto aq
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto ar
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if cs != 0 {
		goto bs
	}
	goto j
bu:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cl {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cl + 1
bx:
	cm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cm {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cm + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto as
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	V = ar
	H = aq
	cp = b + 64
	cq = 2
	goto bv
aN:
	fm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+84))
	if -1 < fn {
		goto k
	}
	if -1 < cT {
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if fo&1073741824 == 0 {
		goto k
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if fp&64 == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if a4 == 0 {
		goto bz
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if cU < 1 {
		aj = o
		goto h
	}
	a5 = a4 + 16
	cV = cU
bA:
	fq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if fq == q {
		goto r
	}
	cW = cV + -1
	if cW == 0 {
		aj = o
		goto h
	}
	a5 = a5 + 4
	cV = cW
	goto bA
k:
	fs = m.Env.PyErr_GivenExceptionMatches(m, w, q)
	a = m.M
	a7 = fs
	goto U
bz:
	a6 = w
bB:
	if a6 == 0 {
		goto bC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if cX != q {
		a6 = cX
		goto bB
	}
	goto r
bC:
	fr = m.G19
	a7 = base.B2i32(q == fr)
	goto U
l:
	do = 0
	y = do
	z = do
	A = aw
	goto s
P:
	aw = 0
	goto l
aP:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bD
	}
	fv = m.G17
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, c2, fw)
	a = m.M
	if fx == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	c3 = Fn6409(m, a8)
	a = m.M
	if c3 == 0 {
		goto P
	}
	d = c3
	goto V
aQ:
	fy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fz = m.G25
	if fy != fz {
		goto bE
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		x = e
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c5 + 1
	x = e
at:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[129])))
	fC = m.Env.PyDict_SetItem(m, r, fB, x)
	a = m.M
	if 0 <= fC {
		goto bF
	}
	y = d
	z = r
	A = x
	goto s
bE:
	c6 = m.Env.PyObject_Str(m, e)
	a = m.M
	if c6 == 0 {
		y = d
		z = r
		A = c4
		goto s
	}
	x = c6
	goto at
bF:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto au
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fE = m.G22
	if fD == fE {
		goto bG
	}
	ac = d
	dd = b + 64 | 4
	L = 0
	de = -2147483645
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	df = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	ad = Fn6392(m, ac, dd, de)
	a = m.M
	if L == 0 {
		goto Q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dg {
		goto Q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dh
	if dh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		goto av
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	dk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dk {
		goto aw
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dl
	if dl != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aw:
	if ad == 0 {
		goto P
	}
	ae = 0
	Fn6447(m, ad, ae, ae)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dm {
		aw = ae
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dn
	if dn != 0 {
		aw = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aw = ae
	goto l
bG:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c9 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c9 + 1
bI:
	da = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < da {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = da + 1
bJ:
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < db {
		goto ax
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dc
	if dc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	ac = a9
	dd = b + 64
	L = ba
	de = 4
	goto bH
aS:
	bc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dy {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dy + 1
bK:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ag != 0 {
		goto bL
	}
	bd = 0
ay:
	ah = bd
	dB = p
	ai = bc
	goto aT
bL:
	dz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dz {
		bd = ag
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dz + 1
	bd = ag
	goto ay
}
func Fn6678(m *base.Module, l0 int32) int32 {
	a := m.M
	var do, d, dp, aY, dq, dr, ds, aZ, a0, ac, aq, a1, a2, a3, a4, a5 int32
	var a6, ar, dt, du, dv, dw, as, a7, at, a8, dx, a9, au, dy, ba, dz int32
	var bb, bc, bd, be, bf, bg, bh, av, i, P, bi, bj, aw, dA, dB, C int32
	var ad, y, dC, dD, bk, bl, dE, bm, bn, ax, Q, dF, dG, ay, ae, az int32
	var aA, af, ag, aB, ah, aC, aD, dH, bo, bp, ai, dI, aj, bq, br, dJ int32
	var bs, bt, dK, R, bu, dL, bv, dM, bw, dN, bx, dO, by, bz, bA, aE int32
	var aF, aG, dP, dQ, dR, bB, dS, bC, dT, bD, dU, dV, bE, S, bF, bG int32
	var bH, bI, dW, dX, bJ, dY, dZ, aH, d0, bK, d1, d2, d3, aI, d4, d5 int32
	var d6, d7, aJ, d8, d9, bL, ea, eb, s, aK, ec, ed, ee, ef, ak, eg int32
	var eh, D, bM, ei, ej, ek, bN, bO, E, el, em, en, eo, ep, F, T int32
	var eq, er, es, et, aL, bP, G, eu, ev, ew, bQ, bR, bS, bT, bU, bV int32
	var ex, o, ey, z, bW, ez, bX, H, eA, eB, eC, bY, bZ, b0, b1, aM int32
	var eD, eE, eF, p, b2, b3, al, b4, I, eG, eH, eI, b5, b6, J, eJ int32
	var eK, eL, b7, b8, b9, ca, cb, eM, q, cc, cd, am, ce, K, eN, eO int32
	var eP, cf, cg, L, eQ, eR, eS, ch, ci, cj, ck, eT, eU, r, eV, eW int32
	var eX, eY, cl, cm, cn, co, cp, cq, eZ, e0, A, cr, e1, cs, N, e2 int32
	var e3, e4, ct, cu, cv, cw, e5, e6, t, e7, cx, e8, cy, e9, fa, B int32
	var cz, cA, fb, fc, cB, fd, cC, cD, cE, h, aN, cF, fe, ff, fg, cG int32
	var fh, fi, fj, U, fk, fl, fm, fn, u, fo, V, cH, cI, fp, fq, fr int32
	var cJ, cK, cL, aO, cM, fs, ft, fu, aP, cN, fv, fw, fx, W, fy, fz int32
	var fA, fB, v, fC, X, cO, fD, fE, fF, cP, cQ, cR, l, an, cS, fG int32
	var fH, fI, cT, fJ, fK, fL, cU, fM, fN, fO, Y, fP, fQ, fR, fS, w int32
	var fT, Z, cV, cW, fU, fV, fW, cX, cY, n, cZ, ao, c0, fX, fY, fZ int32
	var c1, c2, f0, f1, f2, aQ, c3, f3, f4, f5, aa, f6, f7, f8, f9, x int32
	var ga, ab, c4, gb, gc, gd, c5, c6, O, c7, ge, gf, gg, c8, c9, f int32
	var g, e, da, db, j, k, aR, dc, dd, de, aS, aT, df, dg, gh, gi int32
	var gj, aU, aV, dh, di, b, c, gk, dj, gl, gm, aW, dk, ap, gn, dl int32
	var dm, gp, gq, gr, gs, gt, gu, dn, aX int32
	var gv, gw, gx int64
	_, _, _, _, _ = dx, fo, fC, fT, ga
	do = m.G0
	d = do - 256
	m.G0 = d
	dp = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[132])))
	if aY == 0 {
		goto O
	}
	if aY != l0 {
		goto P
	}
	aX = 0
m:
	m.G0 = d + 256
	return aX
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aZ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ + 1
Q:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[132]))) = l0
	ac = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[133]))) = ac
	aq = 0
	if ac != 0 {
		goto R
	}
	b = aq
	c = 1
a:
	gk = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[132])))
	if dj == 0 {
		goto S
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[133])))
	if b^1|base.B2i32(gm == 0) != 0 {
		ap = dj
		goto T
	}
	aW = m.G1
	Fn6689(m, aW+19157, c, aW+1515)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[132])))
	if dk == 0 {
		goto e
	}
	ap = dk
T:
	gn = m.G1
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[132]))) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dl {
		goto e
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dm
	if dm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
e:
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[132])))
	if gu != 0 {
		goto U
	}
	dn = -1
V:
	aX = dn
	goto m
P:
	dq = m.G1
	dr = m.G6
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	m.Env.PyErr_SetString(m, ds, dq+101416)
	a = m.M
	aX = -1
	goto m
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1 + 1
W:
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134]))) = a3
	if a3 == 0 {
		b = aq
		c = 1
		goto a
	}
	a4 = m.G1
	a5 = m.Env.PyImport_AddModuleRef(m, a4+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[135]))) = a5
	if a5 == 0 {
		b = aq
		c = 1
		goto a
	}
	a6 = 0
	ar = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[132])))
	du = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[134])))
	dv = m.Env.PyObject_SetAttrString(m, dt, ar+79008, du)
	a = m.M
	if !(a6 <= dv) {
		b = a6
		c = 1
		goto a
	}
	dw = m.G7
	as = *(*int32)(unsafe.Add(a, uint32(dw)))
	if as&-65536 == 51314688 {
		goto X
	}
	a7 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(as) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(as)>>(uint(a7)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at + 19162
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = at + 43003
	a8 = d + 48
	dx = m.Env.PyOS_snprintf(m, a8, int32(200), at+57353, d+a7)
	a = m.M
	a9 = 1
	au = 0
	dy = m.Env.PyErr_WarnEx(m, au, a8, a9)
	a = m.M
	if dy < au {
		b = au
		c = a9
		goto a
	}
X:
	ba = 0
	dz = m.G1
	bb = m.Env.PyTuple_New(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[136]))) = bb
	if bb == 0 {
		b = ba
		c = 1
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, bd+104795, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[137]))) = be
	if be == 0 {
		b = bc
		c = 1
		goto a
	}
	bf = 0
	bg = m.G1
	bh = m.Env.PyUnicode_FromStringAndSize(m, bg+104795, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[138]))) = bh
	if bh == 0 {
		b = bf
		c = 1
		goto a
	}
	av = 0
	i = m.Env.PyBytes_FromStringAndSize(m, av, int32(1412))
	a = m.M
	if i == av {
		b = av
		c = 1
		goto a
	}
	P = i + 16
	bi = 0
	bj = bi
	aw = bi
Y:
	dA = m.G1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+530544+aw))))
	C = bj
	ad = dB | 65280
	y = aw + 1
Z:
	if ad&1 == 0 {
		goto aa
	}
	dC = m.G1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+530544+y))))
	*(*uint8)(unsafe.Add(a, uint32(P+C))) = uint8(dD)
	bk = 1
	af = C + bk
	ag = y + bk
ab:
	if 1412 <= uint32(af) {
		goto ac
	}
	if ad&512 == 0 {
		bj = af
		aw = ag
		goto Y
	}
	C = af
	ad = int32(uint32(ad) >> 1)
	y = ag
	goto Z
ac:
	if ag != 975 {
		goto ad
	}
	aB = 0
	ah = aB
	aC = aB
	aD = aB
ae:
	dH = m.G1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(dH+530240+ah))))
	bp = 0
	ai = m.Env.PyUnicode_DecodeUTF8(m, P+aC, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ai
	if ai == bp {
		aj = ai
		goto n
	}
	if uint32(aD) < 12 {
		aj = ai
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aj = dI
n:
	if aj != 0 {
		goto af
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	b = 0
	c = 1
	goto a
aa:
	bl = y + 2
	dE = m.G1
	bm = dE + 530544 + y
	bn = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	ax = bn & 255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(bm+1))))
	if bn <= -1 {
		goto ag
	}
	ay = bl
	ae = Q
	az = ax
p:
	aA = ae + 3
	if aA == 0 {
		goto ah
	}
	base.MemoryCopy(m, P+C, P+(C-(az+ae))+-3, aA)
ah:
	af = aA + C
	ag = ay
	goto ab
ag:
	if !(base.I32_extend8_s(Q) < 0) {
		ay = bl
		ae = Q & 31
		az = Q<<2&384 + ax
		goto p
	}
	dF = m.G1
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+530544+y+2))))
	ay = y + 3
	ae = dG
	az = Q<<7&16256 + ax
	goto p
ad:
	gh = m.G1
	gi = m.G6
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	m.Env.PyErr_SetString(m, gj, gh+56996)
	a = m.M
	aU = 0
	aV = 1
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dh {
		b = aU
		c = aV
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		b = aU
		c = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = aU
	c = aV
	goto a
ai:
	dK = m.G1
	R = P + bs
	bu = m.Env.PyBytes_FromStringAndSize(m, R, int32(123))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[139]))) = bu
	if bu == 0 {
		goto f
	}
	dL = m.G1
	bv = m.Env.PyBytes_FromStringAndSize(m, R+123, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[140]))) = bv
	if bv == 0 {
		goto f
	}
	dM = m.G1
	bw = m.Env.PyBytes_FromStringAndSize(m, R+125, int32(88))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[141]))) = bw
	if bw == 0 {
		goto f
	}
	dN = m.G1
	bx = m.Env.PyBytes_FromStringAndSize(m, R+213, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[142]))) = bx
	if bx == 0 {
		goto f
	}
	dO = m.G1
	by = m.Env.PyBytes_FromStringAndSize(m, R+225, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[143]))) = by
	if by == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aE = 116
aj:
	aF = 0
	aG = 1
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+854724+aE)))
	dR = m.Env.PyObject_Hash(m, dQ)
	a = m.M
	if dR == -1 {
		b = aF
		c = aG
		goto a
	}
	bB = aE + 4
	if bB != 428 {
		aE = bB
		goto aj
	}
	dS = m.G1
	bC = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[144]))) = bC
	if bC == 0 {
		b = aF
		c = aG
		goto a
	}
	dT = m.G1
	bD = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[145]))) = bD
	if bD == 0 {
		b = aF
		c = aG
		goto a
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU != 0 {
		goto c
	}
	dV = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	bE = 1
	S = m.Env.PyTuple_Pack(m, bE, d)
	a = m.M
	if S == 0 {
		goto ak
	}
	bF = m.G1
	bG = Fn6679(m, 0, bF+740112, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[146]))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		bJ = bG
		goto al
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
am:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[146])))
	bJ = dX
al:
	if bJ != 0 {
		goto r
	}
ak:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto r
	}
	b = 1
	c = bE
	goto a
af:
	dJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(dJ+854724+ah+116))) = aj
	bs = aC + bo
	bt = aD + 1
	if bt != 73 {
		ah = ah + 4
		aC = bs
		aD = bt
		goto ae
	}
	goto ai
f:
	aS = 0
	aT = 1
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < df {
		b = aS
		c = aT
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		b = aS
		c = aT
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = aS
	c = aT
	goto a
c:
	de = 1
	b = de
	c = de
	goto a
r:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto c
	}
	aH = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[146])))
	bK = Fn6679(m, d0, aH+740200, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[147]))) = bK
	if bK != 0 {
		goto an
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 != 0 {
		goto c
	}
an:
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[148])))
	if d3 == 0 {
		goto ao
	}
	aI = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[132])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[149])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[150])))
	d7 = m.Env.PyObject_SetAttr(m, d4, d5, d6)
	a = m.M
	if d7 < 0 {
		goto c
	}
ao:
	aJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aJ == 0 {
		goto c
	}
	d8 = m.G1
	d9 = m.Env.PyDict_GetItemString(m, aJ, d8+19162)
	a = m.M
	if d9 != 0 {
		goto ap
	}
	bL = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[132])))
	eb = m.Env.PyDict_SetItemString(m, aJ, bL+19162, ea)
	a = m.M
	if eb < 0 {
		goto c
	}
ap:
	s = m.G1
	aK = m.G10
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151]))) = aK
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152]))) = aK
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153]))) = aK
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154]))) = s + 855124
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155]))) = s + 855060
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[156]))) = s + 855036
	ec = Fn6680(m)
	a = m.M
	if ec < 0 {
		goto c
	}
	ed = Fn6681(m)
	a = m.M
	if ed < 0 {
		goto c
	}
	ee = Fn6682(m)
	a = m.M
	if ee < 0 {
		goto c
	}
	ef = Fn6683(m)
	a = m.M
	if ef < 0 {
		goto c
	}
	ak = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[157])))
	D = Fn6684(m, eh, ak, ak)
	a = m.M
	if D == ak {
		goto c
	}
	bM = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[133])))
	ej = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[157])))
	ek = m.Env.PyDict_SetItem(m, ei, ej, D)
	a = m.M
	if 0 <= ek {
		goto aq
	}
	f = ak
	g = 1
	e = D
b:
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f == 0 {
		goto ar
	}
	j = g
	k = f
d:
	aR = 1
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		b = aR
		c = j
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dd
	if dd != 0 {
		b = aR
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = aR
	c = j
	goto a
ar:
	b = 1
	c = g
	goto a
aq:
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	E = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = el
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = em
	en = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = en
	gv = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = gv
	eo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	F = Fn6684(m, ep, d+48, 6)
	a = m.M
	if F == 0 {
		b = 1
		c = 2
		goto a
	}
	T = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = er
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = es
	gw = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = gw
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = et
	aL = 0
as:
	bP = *(*int32)(unsafe.Add(a, uint32(d+48+aL)))
	G = Fn6685(m, F, bP)
	a = m.M
	if G == 0 {
		goto u
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[133])))
	ew = m.Env.PyDict_SetItem(m, ev, bP, G)
	a = m.M
	if ew < 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	bS = aL + 4
	if bS != 24 {
		aL = bS
		goto as
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	bV = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ex
	o = 1
	ey = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[165])))
	z = Fn6684(m, ey, d+48, o)
	a = m.M
	if z != 0 {
		goto at
	}
	b = o
	c = 4
	goto a
x:
	co = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if cn == 0 {
		goto h
	}
	cq = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[167])))
	A = Fn6684(m, e0, d+48, 1)
	a = m.M
	if A != 0 {
		goto au
	}
	b = 1
	c = 9
	goto a
u:
	f = G
	g = 2
	e = F
	goto b
at:
	bW = 4
	ez = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[164])))
	H = Fn6685(m, z, bX)
	a = m.M
	if H == 0 {
		f = 0
		g = bW
		e = z
		goto b
	}
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[133])))
	eC = m.Env.PyDict_SetItem(m, eB, bX, H)
	a = m.M
	if eC < 0 {
		f = H
		g = bW
		e = z
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	aM = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[170])))
	p = Fn6684(m, eF, d+48, 2)
	a = m.M
	if p == 0 {
		b = o
		c = 5
		goto a
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[169])))
	al = 5
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[168])))
	I = Fn6685(m, p, b4)
	a = m.M
	if I == 0 {
		f = 0
		g = al
		e = p
		goto b
	}
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[133])))
	eI = m.Env.PyDict_SetItem(m, eH, b4, I)
	a = m.M
	if eI < 0 {
		f = I
		g = al
		e = p
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto B
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	J = Fn6685(m, p, b3)
	a = m.M
	if J == 0 {
		f = 0
		g = al
		e = p
		goto b
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[133])))
	eL = m.Env.PyDict_SetItem(m, eK, b3, J)
	a = m.M
	if eL < 0 {
		f = J
		g = al
		e = p
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		goto D
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	cb = m.G1
	gx = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = gx
	eM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[172])))
	q = Fn6684(m, eM, d+48, 2)
	a = m.M
	if q == 0 {
		b = o
		c = 6
		goto a
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[173])))
	am = 6
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[171])))
	K = Fn6685(m, q, ce)
	a = m.M
	if K == 0 {
		f = 0
		g = am
		e = q
		goto b
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[133])))
	eP = m.Env.PyDict_SetItem(m, eO, ce, K)
	a = m.M
	if eP < 0 {
		f = K
		g = am
		e = q
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cf {
		goto E
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cg
	if cg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	L = Fn6685(m, q, cd)
	a = m.M
	if L == 0 {
		f = 0
		g = am
		e = q
		goto b
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[133])))
	eS = m.Env.PyDict_SetItem(m, eR, cd, L)
	a = m.M
	if eS < 0 {
		f = L
		g = am
		e = q
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto G
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[158])))
	r = Fn6686(m, eU)
	a = m.M
	if r == 0 {
		b = o
		c = 8
		goto a
	}
	eV = m.G12
	if r == eV {
		goto H
	}
	eW = m.G11
	if r == eW {
		goto H
	}
	eX = m.G5
	if r != eX {
		goto av
	}
H:
	eY = m.G12
	cn = base.B2i32(r == eY)
	goto x
av:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cl <= cm {
		cn = cm
		goto x
	}
	f = cl
	g = 8
	e = r
	goto b
h:
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[157])))
	t = Fn6686(m, e6)
	a = m.M
	if t != 0 {
		goto aw
	}
	b = o
	c = 11
	goto a
au:
	cr = 9
	e1 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[166])))
	N = Fn6685(m, A, cs)
	a = m.M
	if N == 0 {
		f = 0
		g = cr
		e = A
		goto b
	}
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[133])))
	e4 = m.Env.PyDict_SetItem(m, e3, cs, N)
	a = m.M
	if e4 < 0 {
		f = N
		g = cr
		e = A
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto I
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto h
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto h
aw:
	e7 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[174])))
	e8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cy == 0 {
		goto ax
	}
	e9 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, t, cx)
	a = m.M
	B = e9
ay:
	if B != 0 {
		goto az
	}
	f = 0
	g = 11
	e = t
	goto b
ax:
	fa = m.Env.PyObject_GetAttr(m, t, cx)
	a = m.M
	B = fa
	goto ay
az:
	cz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[175])))
	cB = 0
	fd = m.Env.PyObject_RichCompare(m, B, fc, cB)
	a = m.M
	cC = Fn6687(m, fd)
	a = m.M
	if !(cB <= cC) {
		j = 11
		k = B
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cD {
		goto K
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cE
	if cE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	h = m.Env.PyDict_New(m)
	a = m.M
	if cC == 0 {
		goto aA
	}
	if h != 0 {
		goto aB
	}
	b = o
	c = 13
	goto a
g:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aC
	}
	b = o
	c = 22
	goto a
L:
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto g
aA:
	if h != 0 {
		goto aD
	}
	b = o
	c = 18
	goto a
aB:
	aN = 13
	cF = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[176])))
	ff = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[177])))
	fg = m.Env.PyDict_SetItem(m, h, fe, ff)
	a = m.M
	if fg < 0 {
		j = aN
		k = h
		goto d
	}
	cG = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[178])))
	fi = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[179])))
	fj = m.Env.PyDict_SetItem(m, h, fh, fi)
	a = m.M
	if fj < 0 {
		j = aN
		k = h
		goto d
	}
	U = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[180])))
	fl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[181])))
	fm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[133])))
	fn = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[182])))
	u = Fn6688(m, U+740048, fk, fl, fm, fn)
	a = m.M
	if u == 0 {
		j = aN
		k = h
		goto d
	}
	fo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = h
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	if V == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	cH = 0
	cI = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[133])))
	fq = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[180])))
	fr = m.Env.PyDict_SetItem(m, fp, fq, u)
	a = m.M
	if !(cH <= fr) {
		f = cH
		g = 13
		e = u
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK == 0 {
		cR = u
		goto L
	}
	goto g
aD:
	cL = 0
	aO = 18
	cM = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[183])))
	ft = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[159])))
	fu = m.Env.PyDict_SetItem(m, h, fs, ft)
	a = m.M
	if !(cL <= fu) {
		f = cL
		g = aO
		e = h
		goto b
	}
	aP = 0
	cN = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[178])))
	fw = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[159])))
	fx = m.Env.PyDict_SetItem(m, h, fv, fw)
	a = m.M
	if !(aP <= fx) {
		f = aP
		g = aO
		e = h
		goto b
	}
	W = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[180])))
	fz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[181])))
	fA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[133])))
	fB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[184])))
	v = Fn6688(m, W+740064, fy, fz, fA, fB)
	a = m.M
	if v == 0 {
		f = aP
		g = aO
		e = h
		goto b
	}
	fC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = h
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	if X == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	cO = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[133])))
	fE = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[180])))
	fF = m.Env.PyDict_SetItem(m, fD, fE, v)
	a = m.M
	if !(0 <= fF) {
		j = 18
		k = v
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto g
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto g
	}
	cR = v
	goto L
aC:
	an = 22
	cS = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[176])))
	fH = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[177])))
	fI = m.Env.PyDict_SetItem(m, l, fG, fH)
	a = m.M
	if fI < 0 {
		j = an
		k = l
		goto d
	}
	cT = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[185])))
	fK = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[159])))
	fL = m.Env.PyDict_SetItem(m, l, fJ, fK)
	a = m.M
	if fL < 0 {
		j = an
		k = l
		goto d
	}
	cU = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[178])))
	fN = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[186])))
	fO = m.Env.PyDict_SetItem(m, l, fM, fN)
	a = m.M
	if fO < 0 {
		j = an
		k = l
		goto d
	}
	Y = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[187])))
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[181])))
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[133])))
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[188])))
	w = Fn6688(m, Y+740080, fP, fQ, fR, fS)
	a = m.M
	if w == 0 {
		j = an
		k = l
		goto d
	}
	fT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = l
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
	if Z == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	cV = 0
	cW = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[133])))
	fV = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[187])))
	fW = m.Env.PyDict_SetItem(m, fU, fV, w)
	a = m.M
	if !(cV <= fW) {
		f = cV
		g = 22
		e = w
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cX {
		goto M
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cY
	if cY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = o
		c = 58
		goto a
	}
	cZ = 0
	ao = 58
	c0 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[189])))
	fY = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[190])))
	fZ = m.Env.PyDict_SetItem(m, n, fX, fY)
	a = m.M
	if fZ < cZ {
		f = cZ
		g = ao
		e = n
		goto b
	}
	c1 = 0
	c2 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[185])))
	f1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[159])))
	f2 = m.Env.PyDict_SetItem(m, n, f0, f1)
	a = m.M
	if f2 < c1 {
		f = c1
		g = ao
		e = n
		goto b
	}
	aQ = 0
	c3 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[178])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[186])))
	f5 = m.Env.PyDict_SetItem(m, n, f3, f4)
	a = m.M
	if f5 < aQ {
		f = aQ
		g = ao
		e = n
		goto b
	}
	aa = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[191])))
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[181])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[133])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[192])))
	x = Fn6688(m, aa+740096, f6, f7, f8, f9)
	a = m.M
	if x == 0 {
		f = aQ
		g = ao
		e = n
		goto b
	}
	ga = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	if ab == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	c4 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[133])))
	gc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[191])))
	gd = m.Env.PyDict_SetItem(m, gb, gc, x)
	a = m.M
	if !(0 <= gd) {
		j = 58
		k = x
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c6
	if c6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		goto c
	}
	c7 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[133])))
	gf = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[193])))
	gg = m.Env.PyDict_SetItem(m, ge, gf, O)
	a = m.M
	if !(0 <= gg) {
		j = 1
		k = O
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c8 {
		goto e
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c9
	if c9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
S:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp != 0 {
		goto e
	}
	gq = m.G1
	gr = m.G3
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	m.Env.PyErr_SetString(m, gs, gq+19157)
	a = m.M
	goto e
U:
	dn = 0
	goto V
}
func Fn7199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, ff, b, fg, a8, a9, b4, fh, fi, t, aE, fj, fk, fl, aF, b5 int32
	var i, fm, aG, fn, fo, fp, b6, b7, b8, aH, b9, fq, ca, cb, u, fr int32
	var fs, cc, cd, ce, cf, cg, ch, ci, cj, ft, fu, fv, fw, fx, fy, fz int32
	var j, ck, aI, cl, fA, cm, cn, v, fB, fC, co, cp, cq, cr, aJ, fD int32
	var fE, r, fF, fG, ba, bb, cs, ct, cu, cv, cw, F, aK, cx, cy, fH int32
	var w, cz, Y, cA, cB, cC, cD, cE, cF, cG, bc, cH, cI, x, cJ, fI int32
	var Z, fJ, fK, fL, fM, fN, d, cK, cL, cM, cN, cO, fO, fP, cP, cQ int32
	var aL, cR, fQ, bd, aM, cS, fR, cT, be, cU, aa, aN, cV, bf, cW, cX int32
	var cY, ab, fS, fT, fU, fV, bg, cZ, c0, c1, fW, fX, fY, aO, c2, aP int32
	var c3, bh, c4, c5, c6, bi, c7, ac, ad, ae, c8, c9, e, da, db, fZ int32
	var f0, aQ, G, dc, f1, H, f2, af, f3, f4, dd, de, df, dg, dh, di int32
	var l, n, o, dj, f5, bj, f6, ag, dk, dl, f7, f8, f9, dm, g, dn int32
	var ga, bk, gb, ah, do, dp, gc, gd, ge, dq, k, dr, ds, ai, gf, gg int32
	var bl, bm, dt, du, dv, dw, I, aj, dx, dy, ak, dz, dA, dB, dC, dD int32
	var dE, gh, gi, bn, bo, dF, dG, dH, dI, J, dJ, al, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, bp, bq, br, dU, dV, gj, gk, gl, gm, gn int32
	var bs, bt, bu, aR, bv, bw, y, dW, gp, am, gq, gr, gs, gt, gu, c int32
	var dX, dY, dZ, gv, gw, d0, d1, aS, d2, gx, bx, aT, d3, gy, d4, by int32
	var d5, an, aU, d6, d7, d8, h, d9, ea, ao, gz, gA, gB, gC, bz, eb int32
	var ec, ed, gD, gE, gF, aV, ee, aW, ef, bA, eg, eh, ei, bB, ej, ap int32
	var aq, ar, ek, el, f, em, en, gG, eo, gH, aX, K, gI, L, gJ, as int32
	var gK, gL, ep, eq, er, es, et, eu, z, A, B, ev, gM, bC, gN, at int32
	var ew, ex, gO, gP, gQ, ey, p, gR, gS, bD, bE, ez, eA, eB, eC, au int32
	var eD, N, eE, gT, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, bF, bG int32
	var bH, eP, eQ, gU, gV, gW, gX, gY, O, P, Q, eR, av, bI, bJ, bK int32
	var bL, eS, eT, bM, bN, bO, bP, bQ, aY, aZ, a0, a1, a2, eU, eV, aw int32
	var ax, ay, az, a3, a4, a5, a6, eW, eX, R, S, T, q, bR, aA, bS int32
	var bT, bU, bV, bW, eY, eZ, bX, bY, aB, bZ, aC, e0, e1, e2, e3, e4 int32
	var e5, b0, U, V, W, X, e6, e7, C, D, E, e8, e9, fa, fb, s int32
	var a7, fc, fd, fe, aD int32
	var gZ, b1, b2 int64
	_, _, _, _, _, _, _, _, _, _, _ = fl, fp, fr, fx, fB, fV, fY, gn, gC, gF, gY
	b3 = 0
	ff = m.G0
	b = ff - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b3
	fg = m.G1
	gZ = *(*int64)(unsafe.Add(a, uint32(fg)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gZ
	if l3 == b3 {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto b
	}
	if a8 == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG + 51994
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG + 104795
	fn = m.G13
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aG+104387, b+112)
	a = m.M
b:
	fe = m.G1
	Fn7028(m, fe+51976, 208, fe+1830)
	a = m.M
	aD = 0
h:
	m.G0 = b + 208
	return aD
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a7 == 0 {
		aD = s
		goto h
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fc {
		aD = s
		goto h
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fd
	if fd != 0 {
		aD = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aD = s
	goto h
i:
	if C == 0 {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e8 {
		goto l
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e9
	if e9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if E == 0 {
		s = D
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fa {
		s = D
		goto d
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fb
	if fb != 0 {
		s = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = D
	goto d
j:
	e6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e6 {
		C = V
		D = W
		E = X
		goto i
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e7
	if e7 != 0 {
		C = V
		D = W
		E = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	C = V
	D = W
	E = X
	goto i
F:
	if aC == 0 {
		goto m
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e1 {
		goto m
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e2
	if e2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	if aB == 0 {
		goto n
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e3 {
		goto n
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e4
	if e4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	e5 = m.G1
	Fn7028(m, e5+51976, e0, e5+1830)
	a = m.M
	b0 = 0
	if bX == b0 {
		C = bY
		D = b0
		E = bZ
		goto i
	}
	U = bX
	V = bY
	W = b0
	X = bZ
	goto j
o:
	eY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eY {
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eZ
	if eZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
G:
	bX = bR
	bY = bV
	aB = bS
	bZ = bW
	aC = bT
	e0 = bU
	goto F
e:
	q = 0
	if R == q {
		bX = q
		bY = q
		aB = q
		bZ = q
		aC = S
		e0 = T
		goto F
	}
	bR = q
	aA = R
	bS = q
	bT = S
	bU = T
	bV = q
	bW = q
	goto o
H:
	eW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eW {
		R = a4
		S = a5
		T = a6
		goto e
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eX
	if eX != 0 {
		R = a4
		S = a5
		T = a6
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	R = a4
	S = a5
	T = a6
	goto e
k:
	if aw == 0 {
		R = ax
		S = ay
		T = az
		goto e
	}
	a3 = aw
	a4 = ax
	a5 = ay
	a6 = az
	goto H
I:
	eU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eU {
		aw = aZ
		ax = a0
		ay = a1
		az = a2
		goto k
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eV
	if eV != 0 {
		aw = aZ
		ax = a0
		ay = a1
		az = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aw = aZ
	ax = a0
	ay = a1
	az = a2
	goto k
J:
	if bM == 0 {
		aw = bN
		ax = bO
		ay = bP
		az = bQ
		goto k
	}
	aY = bM
	aZ = bN
	a0 = bO
	a1 = bP
	a2 = bQ
	goto I
p:
	eS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eS {
		goto K
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eT
	if eT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	bM = bK
	bN = 0
	bO = bI
	bP = bJ
	bQ = bL
	goto J
c:
	eR = 0
	av = O
	bI = eR
	bJ = eR
	bK = P
	bL = Q
	goto p
q:
	eP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eP {
		goto L
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ
	if eQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	gU = Fn7038(m)
	a = m.M
	if gU != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	gV = m.G1
	gW = m.G26
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, gV+41674, b+96)
	a = m.M
ax:
	bM = K
	bN = bF
	bO = 0
	bP = 0
	bQ = 213
	goto J
M:
	eO = m.G1
	Fn7028(m, eO+51976, eM, eO+1830)
	a = m.M
	U = eK
	V = eL
	W = 0
	X = eN
	goto j
f:
	ev = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[195])))
	bC = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[196])))
	gN = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bC, gN)
	a = m.M
	if at == 0 {
		goto ay
	}
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ew {
		p = at
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ew + 1
	p = at
N:
	gR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gS = m.G22
	if gR == gS {
		goto az
	}
	au = p
	eD = b + 176 | 4
	N = 0
	eE = -2147483644
aA:
	gT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	eF = Fn7021(m, au, eD, eE)
	a = m.M
	if N == 0 {
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eG {
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eH
	if eH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	eI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eI {
		goto O
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eJ
	if eJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	if eF == 0 {
		goto s
	}
	U = z
	V = A
	W = eF
	X = B
	goto j
P:
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	z = er
	A = es
	B = eu
	goto f
aB:
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto Q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	gG = m.G1
	eo = 0
	gH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(gH)+112))
	K = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if K != 0 {
		goto aC
	}
	bF = eo
	bG = gG + 21106
	bH = 0
	goto q
R:
	O = c
	P = 0
	Q = 213
	goto c
aD:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aB
	}
	goto R
t:
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ek {
		z = ap
		A = aq
		B = ar
		goto f
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = el
	if el == 0 {
		er = ap
		es = aq
		et = c
		eu = ar
		goto P
	}
	z = ap
	A = aq
	B = ar
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(bB))) = ej + 1
	ap = eh
	aq = ei
	ar = bB
	goto t
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ee {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee + 1
aF:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ef {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ef + 1
aG:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eg = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741824 <= eg {
		ap = aV
		aq = aW
		ar = bA
		goto t
	}
	eh = aV
	ei = aW
	bB = bA
	ej = eg
	goto S
T:
	if ao < 4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	gz = m.G1
	gA = m.G26
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, gz+104471, b+64)
	a = m.M
	goto R
aI:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ea == 3 {
		goto aE
	}
	ao = ea
	goto T
a:
	d9 = m.G1
	Fn7028(m, d9+51976, h, d9+1830)
	a = m.M
	s = 0
	goto d
u:
	aU = 213
	d6 = m.G1
	Fn7028(m, d6+27409, aU, d6+1830)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d7 {
		h = aU
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d8
	if d8 != 0 {
		h = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	h = aU
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dW + 1
aJ:
	gp = m.G2
	am = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[197])))
	gr = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[198])))
	gs = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[199])))
	gt = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[200])))
	gu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[201])))
	c = Fn7178(m, gq, gp+3885, gr, y, gs, gt, gu)
	a = m.M
	if c == 0 {
		an = y
		goto u
	}
	dX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dX {
		goto V
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dY
	if dY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gv = m.G32
	if dZ == gv {
		goto aI
	}
	gw = m.G37
	if dZ != gw {
		goto aD
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d0 != 3 {
		ao = d0
		goto T
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d2 {
		bx = d1
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d2 + 1
	gx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = gx
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d3 {
		d4 = bx
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d3 + 1
	gy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d4 = gy
aL:
	by = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if d5 <= 1073741823 {
		eh = aS
		ei = aT
		bB = by
		ej = d5
		goto S
	}
	ap = aS
	aq = aT
	ar = by
	goto t
aM:
	cg = m.Env.PyObject_Size(m, i)
	a = m.M
	if cg == 4 {
		goto aN
	}
	if cg != -1 {
		goto aO
	}
	h = 215
	goto a
aP:
	b8 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[202])))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[203])))
	if b9 < 1 {
		goto W
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fq != 28 {
		goto W
	}
	ca = m.G1
	cb = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[203]))) = cb
	u = *(*int32)(unsafe.Add(a, uint32(ca+856948+cb<<2)+3208))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 0
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = b1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(u))) = b1
	fr = m.Env.PyObject_Init(m, u, aH)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	y = u
	goto U
aQ:
	if t == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
v:
	fm = m.Env.PyObject_Size(m, i)
	a = m.M
	switch fm + 1 {
	case 0:
		h = 212
		goto a
	default:
		goto aM
	case 4:
		goto aP
	}
D:
	if l2 != 1 {
		goto aw
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aF
	i = aF
	goto v
E:
	fh = m.G1
	fi = Fn7161(m, l3, l1+l2<<2, b+176, b+172, l2, a8, fh+51994)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fi < 0 {
		goto aQ
	}
	if l2 != 0 {
		i = t
		goto v
	}
	if t != 0 {
		i = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE + 51994
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aE + 104795
	fj = m.G13
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, aE+104387, b+144)
	a = m.M
	goto b
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	goto E
W:
	fs = *(*int32)(unsafe.Add(a, uint32(aH)+152))
	cc = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, aH, 0)
	a = m.M
	if cc != 0 {
		y = cc
		goto U
	}
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		an = cd
		goto u
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	an = cf
	goto u
w:
	a3 = d
	a4 = bv
	a5 = 0
	a6 = bw
	goto H
X:
	aR = 0
	if bs == aR {
		R = bt
		S = aR
		T = bu
		goto e
	}
	av = bs
	bI = bt
	bJ = aR
	bK = aR
	bL = bu
	goto p
x:
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		goto Y
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	gj = Fn7038(m)
	a = m.M
	if gj != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	gk = m.G1
	gl = m.G26
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, gk+41674, b+48)
	a = m.M
aT:
	bs = G
	bt = br
	bu = 216
	goto X
g:
	dj = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[195])))
	bj = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[196])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bj, f6)
	a = m.M
	if ag == 0 {
		goto aU
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		g = ag
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dk + 1
	g = ag
Z:
	dn = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[195])))
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[204])))
	gb = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bk, gb)
	a = m.M
	if ah == 0 {
		goto aV
	}
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		k = ah
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = do + 1
	k = ah
aa:
	dr = 0
	ds = 217
	ai = Fn7156(m, i, 3, dr)
	a = m.M
	if ai != 0 {
		goto aW
	}
	bR = l
	aA = g
	bS = k
	bT = dr
	bU = ds
	bV = o
	bW = n
	goto o
ab:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	l = dg
	n = dh
	o = di
	goto g
aX:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(f0)+112))
	G = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if G != 0 {
		goto aY
	}
	dc = 0
	bp = fZ + 21106
	bq = dc
	br = dc
	goto x
ad:
	bv = 0
	bw = 216
	goto w
aZ:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto aX
	}
	goto ad
y:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		l = ac
		n = ad
		o = ae
		goto g
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c9
	if c9 == 0 {
		df = d
		dg = ac
		dh = ad
		di = ae
		goto ab
	}
	l = ac
	n = ad
	o = ae
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(bi))) = c6 + 1
	ac = c5
	ad = bi
	ae = c7
	goto y
a0:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c2 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c2 + 1
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c3 + 1
a2:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741824 <= c4 {
		ac = aO
		ad = bh
		ae = aP
		goto y
	}
	c5 = aO
	c6 = c4
	bi = bh
	c7 = aP
	goto ae
af:
	if ab < 4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	fS = m.G1
	fT = m.G26
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, fS+104471, b+16)
	a = m.M
	goto ad
a4:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cY == 3 {
		goto a0
	}
	ab = cY
	goto af
z:
	aN = 216
	cV = m.G1
	Fn7028(m, cV+27409, aN, cV+1830)
	a = m.M
	bf = 0
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cW {
		O = j
		P = bf
		Q = aN
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cX
	if cX != 0 {
		O = j
		P = bf
		Q = aN
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	O = j
	P = bf
	Q = aN
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cJ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ + 1
a5:
	fI = m.G2
	Z = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[197])))
	fK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[205])))
	fL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[199])))
	fM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[200])))
	fN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[201])))
	d = Fn7178(m, fJ, fI+3884, fK, x, fL, fM, fN)
	a = m.M
	if d == 0 {
		aa = x
		goto z
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto ah
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cL
	if cL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto ai
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fO = m.G32
	if cO == fO {
		goto a4
	}
	fP = m.G37
	if cO != fP {
		goto aZ
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cP != 3 {
		ab = cP
		goto af
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cR {
		bd = cQ
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cR + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = fQ
a6:
	aM = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cS {
		cT = bd
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cS + 1
	fR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cT = fR
a7:
	be = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(be)))
	if cU <= 1073741823 {
		c5 = aL
		c6 = cU
		bi = be
		c7 = aM
		goto ae
	}
	ac = aL
	ad = be
	ae = aM
	goto y
aO:
	aJ = 219
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[206])))
	r = Fn7014(m, fE)
	a = m.M
	if r == 0 {
		h = aJ
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fG = m.G22
	if fF == fG {
		goto a8
	}
	cw = b + 180
	F = r
	aK = 0
	cx = -2147483648
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aK
	cy = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH
	w = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[208])))
	if w == 0 {
		cF = F
		cG = aK
		goto ba
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cz + 1
bb:
	Y = m.Env.PyObject_Vectorcall(m, F, cw, cx, w)
	a = m.M
	Fn6994(m, aK)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto aj
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		goto ak
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	if Y != 0 {
		goto bc
	}
	cE = 0
	cF = cE
	cG = cE
ba:
	bs = cF
	bt = cG
	bu = 219
	goto X
aN:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+56))
	if ci == 0 {
		goto bd
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj != 0 {
		goto be
	}
bd:
	ft = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ft
	fu = m.G1
	fv = m.G13
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, fu+52717, b)
	a = m.M
	h = 216
	goto a
be:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[209])))
	j = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, i, fz)
	a = m.M
	if j == 0 {
		h = 216
		goto a
	}
	ck = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[210])))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[211])))
	if cl < 1 {
		goto bf
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if fA == 28 {
		cm = m.G1
		cn = cl + -1
		*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[211]))) = cn
		v = *(*int32)(unsafe.Add(a, uint32(cm+856948+cn<<2)+3244))
		*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
		b2 = 0
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = b2
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = b2
		*(*int64)(unsafe.Add(a, uint32(v))) = b2
		fB = m.Env.PyObject_Init(m, v, aI)
		a = m.M
		m.Env.PyObject_GC_Track(m, v)
		a = m.M
		x = v
		goto ag
	}
bf:
	fC = *(*int32)(unsafe.Add(a, uint32(aI)+152))
	co = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, aI, 0)
	a = m.M
	if co != 0 {
		x = co
		goto ag
	}
	cp = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < cq {
		aa = cp
		goto z
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = cq + 1
	aa = cr
	goto z
a8:
	ba = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cs {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cs + 1
bg:
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ct {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ct + 1
bh:
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cu {
		goto al
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cv
	if cv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cw = b + 176
	F = ba
	aK = bb
	cx = 1
	goto a9
bc:
	bc = 0
	Fn7066(m, Y, bc, bc, bc)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		h = aJ
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		h = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	h = aJ
	goto a
a3:
	bg = 0
	cZ = 216
	if ab < bg {
		bv = bg
		bw = cZ
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	c0 = m.G1
	if ab == 1 {
		goto bi
	}
	c1 = 21106
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c0 + c1
	fW = m.G26
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, c0+41674, b+32)
	a = m.M
	bv = bg
	bw = cZ
	goto w
bi:
	c1 = 104795
	goto bj
aY:
	f1 = m.G1
	H = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if H == 0 {
		bp = f1 + 104795
		bq = 1
		br = 0
		goto x
	}
	f2 = m.G1
	af = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if af == 0 {
		bp = f2 + 21106
		bq = 2
		br = H
		goto x
	}
	f3 = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	f4 = Fn7185(m, f3, 3)
	a = m.M
	if !(0 <= f4) {
		av = G
		bI = H
		bJ = e
		bK = af
		bL = 216
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		l = G
		n = af
		o = H
		goto g
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		l = G
		n = af
		o = H
		goto g
	}
	df = e
	dg = G
	dh = af
	di = H
	goto ab
A:
	eK = l
	eL = o
	eM = 217
	eN = n
	goto M
aU:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bk
	}
	f7 = m.G17
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, dl, f8)
	a = m.M
	if f9 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	dm = Fn7031(m, bj)
	a = m.M
	if dm == 0 {
		goto A
	}
	g = dm
	goto Z
am:
	bR = l
	aA = g
	bS = dS
	bT = 0
	bU = dT
	bV = o
	bW = n
	goto o
an:
	dS = 0
	dT = 217
	goto am
aV:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bl
	}
	gc = m.G17
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, dp, gd)
	a = m.M
	if ge == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	dq = Fn7031(m, bk)
	a = m.M
	if dq == 0 {
		goto an
	}
	k = dq
	goto aa
aW:
	gf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gg = m.G22
	if gf == gg {
		goto bm
	}
	I = 0
	aj = k
	dx = b + 180
	dy = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = I
	ak = Fn7021(m, aj, dx, dy)
	a = m.M
	if I == 0 {
		goto B
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dz {
		goto B
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	dB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dB {
		goto ao
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dC
	if dC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ao:
	dD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dD {
		goto ap
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dE
	if dE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ap:
	if ak != 0 {
		goto bo
	}
	dS = 0
	dT = ds
	goto am
bm:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dt {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dt + 1
bp:
	du = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < du {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = du + 1
bq:
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto aq
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	if dw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	I = bm
	aj = bl
	dx = b + 176
	dy = 2
	goto bn
bo:
	gh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gi = m.G22
	if gh == gi {
		goto br
	}
	J = 0
	dJ = b + 176 | 4
	al = g
	dK = -2147483644
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = J
	dL = Fn7021(m, al, dJ, dK)
	a = m.M
	if J == 0 {
		goto C
	}
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	dO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dO {
		goto ar
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dP
	if dP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ar:
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		goto as
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dR
	if dR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
as:
	if dL == 0 {
		goto A
	}
	U = l
	V = o
	W = dL
	X = n
	goto j
br:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dF {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dF + 1
bt:
	dG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dG {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dG + 1
bu:
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dH {
		goto at
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	if dI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	J = bo
	dJ = b + 176
	al = bn
	dK = 5
	goto bs
aH:
	bz = 0
	eb = 213
	if ao < bz {
		O = c
		P = bz
		Q = eb
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ec = m.G1
	if ao == 1 {
		goto bv
	}
	ed = 21106
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ec + ed
	gD = m.G26
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, ec+41674, b+80)
	a = m.M
	O = c
	P = bz
	Q = eb
	goto c
bv:
	ed = 104795
	goto bw
aC:
	gI = m.G1
	L = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if L == 0 {
		bF = eo
		bG = gI + 104795
		bH = 1
		goto q
	}
	gJ = m.G1
	as = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if as == 0 {
		bF = L
		bG = gJ + 21106
		bH = 2
		goto q
	}
	gK = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	gL = Fn7185(m, gK, 3)
	a = m.M
	if !(0 <= gL) {
		aY = K
		aZ = L
		a0 = as
		a1 = f
		a2 = 213
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ep {
		z = K
		A = L
		B = as
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eq
	if eq != 0 {
		z = K
		A = L
		B = as
		goto f
	}
	er = K
	es = L
	et = f
	eu = as
	goto P
s:
	eK = z
	eL = A
	eM = 214
	eN = B
	goto M
ay:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto bx
	}
	gO = m.G17
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, ex, gP)
	a = m.M
	if gQ == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	ey = Fn7031(m, bC)
	a = m.M
	if ey == 0 {
		goto s
	}
	p = ey
	goto N
az:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ez {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ez + 1
by:
	eA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eA {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eA + 1
bz:
	eB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eB {
		goto au
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eC
	if eC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	au = bD
	eD = b + 176
	N = bE
	eE = 5
	goto aA
}
func Fn8818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, ex, b, l, ey, aX, aY, by, ez, eA, v, aw, eB, eC, eD, ax int32
	var bz, e, w, bA, eE, aZ, eF, Z, bB, ay, eG, eH, eI, bC, bD, bE int32
	var eJ, eK, eL, bF, i, eM, bG, eN, bH, eO, eP, az, eQ, eR, aA, a0 int32
	var bI, bJ, bK, bL, aa, bM, bN, bO, bP, eS, aB, bQ, bR, a1, bS, bT int32
	var bU, bV, c, a2, bW, eT, eU, bX, bY, a3, bZ, eV, a4, aC, b0, eW int32
	var b1, aD, b2, b3, ab, eX, eY, eZ, e0, a5, b4, b5, b6, e1, e2, e3 int32
	var aE, b7, ac, b8, ad, b9, a6, a7, a8, ca, cb, cc, f, cd, ce, cf int32
	var cg, e4, e5, aF, ae, af, e6, ag, e7, e8, e9, ch, ci, d, g, h int32
	var cj, fa, fb, fc, fd, ck, cl, cm, ah, cn, aG, fe, a9, x, ff, co int32
	var ba, cp, bb, cq, fg, L, n, o, cr, cs, fh, bc, fi, ai, ct, cu int32
	var fj, fk, fl, bd, q, fm, fn, N, O, cv, cw, be, bf, cx, cy, r int32
	var y, aH, aI, fo, fp, cz, aj, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, fq, bg, fr, ak, cQ, aJ, cR, cS, cT int32
	var aK, cU, cV, bh, cW, fs, aL, z, s, ft, cX, fu, fv, fw, fx, fy int32
	var bi, cY, cZ, bj, fz, c0, bk, c1, fA, fB, bl, c2, P, c3, bm, fC int32
	var fD, fE, fF, al, c4, c5, c6, am, c7, p, c8, fG, c9, da, db, bn int32
	var dc, an, dd, bo, de, fH, fI, fJ, df, bp, dg, dh, di, dj, dk, dl int32
	var ao, ap, dm, dn, do, dp, aM, dq, dr, ds, dt, du, dv, Q, aN, aO int32
	var fK, fL, aP, dw, dx, dy, dz, dA, dB, bq, aq, dC, aQ, dD, dE, dF int32
	var dG, dH, dI, dJ, t, fM, fN, R, S, dK, dL, br, bs, dM, dN, u int32
	var A, aR, aS, fO, fP, dO, ar, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var bt, fQ, fR, as, dY, dZ, d0, d1, d2, d3, d4, bu, bv, d5, d6, d7 int32
	var fS, fT, fU, fV, fW, bw, d8, T, U, V, bx, B, C, D, E, F int32
	var G, aT, d9, ea, j, k, H, I, J, K, aU, eb, ec, ed, ee, aV int32
	var ef, eg, eh, ei, ej, at, W, X, Y, ek, el, em, en, eo, ep, aW int32
	var eq, er, es, et, eu, ev, ew, au int32
	var fX int64
	_, _, _, _, _, _ = eD, eI, e0, e3, fL, fW
	av = 0
	ex = m.G0
	b = ex - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == av {
		au = av
		goto e
	}
	ey = m.G1
	fX = *(*int64)(unsafe.Add(a, uint32(ey)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fX
	if l3 == 0 {
		goto T
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto b
	}
	if aX == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay + 104795
	eG = m.G13
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, ay+104387, b+48)
	a = m.M
b:
	eu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	ew = m.G1
	Fn8637(m, ew+75854, 355, ew+2181)
	a = m.M
	au = av
e:
	m.G0 = b + 160
	return au
i:
	if Y == 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ek {
		goto j
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = el
	if el != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	if X == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < em {
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = en
	if en != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	if W == 0 {
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto l
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW == 0 {
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eq {
		goto m
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = er
	if er != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
m:
	es = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < es {
		au = at
		goto e
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = et
	if et != 0 {
		au = at
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	au = at
	goto e
a:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aU == 0 {
		goto n
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eb {
		goto n
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ec
	if ec != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		goto o
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	if ee != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aV == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eh {
		goto q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ei
	if ei != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ej = m.G1
	Fn8637(m, ej+75854, K, ej+2181)
	a = m.M
	at = 0
	W = H
	X = I
	Y = J
	goto i
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aT == 0 {
		j = B
		k = C
		H = D
		I = E
		J = F
		K = G
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d9 {
		j = B
		k = C
		H = D
		I = E
		J = F
		K = G
		goto a
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ea
	if ea != 0 {
		j = B
		k = C
		H = D
		I = E
		J = F
		K = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	j = B
	k = C
	H = D
	I = E
	J = F
	K = G
	goto a
c:
	bx = 0
	B = T
	C = U
	D = bx
	E = bx
	F = bx
	G = V
	goto f
r:
	d8 = 0
	T = d8
	U = d8
	V = 362
	goto c
s:
	eM = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[213])))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if bH == 0 {
		goto av
	}
	eO = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, e, bG)
	a = m.M
	az = eO
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az
	if az != 0 {
		goto ax
	}
	T = 0
	U = i
	V = 362
	goto c
ay:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto az
	}
	eJ = m.G17
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, bE, eK)
	a = m.M
	if eL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bF = Fn8640(m, aZ)
	a = m.M
	if bF == 0 {
		goto r
	}
	i = bF
	goto s
aA:
	if v == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
t:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	bA = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[214])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[215])))
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aZ, eF)
	a = m.M
	if Z == w {
		goto ay
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bB {
		i = Z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB + 1
	i = Z
	goto s
T:
	if l2 != 1 {
		goto au
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bz + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	e = ax
	goto t
U:
	ez = m.G1
	eA = Fn8768(m, l3, l1+l2<<2, b+112, l, b+108, l2, aX, ez+77019, 1)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eA < 0 {
		goto aA
	}
	if l2 != 0 {
		e = v
		goto t
	}
	if v != 0 {
		e = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw + 104795
	eB = m.G13
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aw+104387, b+80)
	a = m.M
	goto b
at:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < by {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = by + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	goto U
av:
	eP = m.Env.PyObject_GetAttr(m, e, bG)
	a = m.M
	az = eP
	goto aw
ax:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eR = m.G22
	if eQ == eR {
		goto aD
	}
	aa = i
	bM = 0
	bN = b + 116
	bO = -2147483646
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	bP = 0
	eS = Fn8623(m, aa, bN, bO, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aB == bP {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bQ {
		goto u
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR
	if bR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bU {
		goto X
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bV
	if bV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
X:
	c = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c != 0 {
		goto aF
	}
	a2 = 0
	dg = a2
	dh = a2
	di = a2
	dj = 362
aG:
	dk = 0
	j = dk
	k = dk
	H = dg
	I = dh
	J = di
	K = dj
	goto a
aD:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bI + 1
aH:
	bJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bJ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bJ + 1
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto Y
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	aa = a0
	bM = aA
	bN = b + 112
	bO = 3
	goto aE
v:
	T = bw
	U = ae
	V = cc
	goto c
w:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d5 {
		goto Z
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d6
	if d6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	d7 = 0
	fS = Fn8791(m)
	a = m.M
	if fS != 0 {
		bw = d7
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	fT = m.G1
	fU = m.G26
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, fT+41674, b+32)
	a = m.M
	bw = d7
	goto v
aJ:
	dV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dV {
		goto aa
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dW
	if dW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dX + 1
aK:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	as = m.Env.PyObject_VectorcallMethod(m, fR, b+112, int32(-2147483647), bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = as
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto ab
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if as != 0 {
		goto aL
	}
	j = 0
	k = bt
	H = d
	I = g
	J = h
	K = 372
	goto a
ac:
	j = 0
	k = dU
	H = d
	I = g
	J = h
	K = 371
	goto a
ad:
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fN = m.G22
	if fM == fN {
		goto aM
	}
	u = 0
	A = t
	aR = -2147483645
	aS = cn
x:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fP
	dO = 0
	ar = Fn8623(m, A, aS, aR, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ar
	if u == dO {
		goto y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		goto y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dS {
		goto ae
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dT
	if dT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if ar != 0 {
		goto aJ
	}
	dU = dR
	goto ac
d:
	dC = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = L
	if aQ == 0 {
		goto z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dD {
		goto z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dE
	if dE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
z:
	if n == 0 {
		goto A
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto A
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	dH = 0
	if o == dH {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dI {
		goto B
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dJ
	if dJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	B = dH
	C = 0
	D = d
	E = g
	F = h
	G = aq
	goto f
af:
	Fn8809(m, am, b+144, b+140, b+136)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dn {
		goto ag
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = do
	if do != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	dp = *(*int32)(unsafe.Add(a, uint32(am)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dm
	if aM == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
C:
	if ap == 0 {
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ds {
		goto D
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dt
	if dt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if ao == 0 {
		goto E
	}
	du = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < du {
		goto E
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dv
	if dv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
E:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aO == 0 {
		goto ah
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if fK == Q {
		goto ah
	}
	fL = m.Env.PyException_SetTraceback(m, aO, Q)
	a = m.M
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(am)+88))
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = aO
	if aP == 0 {
		goto F
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dw {
		goto F
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dx
	if dx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
F:
	if aN == 0 {
		goto G
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dy {
		goto G
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dz
	if dz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
G:
	if Q == 0 {
		goto H
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dA {
		goto H
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dB
	if dB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	aq = 368
	goto d
g:
	dl = 0
	ao = dl
	ap = dl
	dm = c9
	goto af
aF:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = m.G32
	if bW == eT {
		goto aN
	}
	eU = m.G37
	if bW != eU {
		goto aO
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX != 3 {
		ab = bX
		goto ai
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bZ {
		a4 = bY
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bZ + 1
	eV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = eV
aP:
	aC = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b0 {
		b1 = a4
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b0 + 1
	eW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b1 = eW
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	a6 = aD
	a7 = aC
	a8 = a3
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto ak
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	d = a6
	g = a7
	h = a8
I:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cj
	fa = m.G12
	if d == fa {
		goto al
	}
	fb = m.G11
	if d == fb {
		goto al
	}
	fc = m.G5
	if d != fc {
		goto aS
	}
al:
	fd = m.G12
	cm = base.B2i32(d == fd)
aT:
	if cm == 0 {
		goto aU
	}
	ah = 0
	Fn8672(m, d, ah, ah, ah)
	a = m.M
	B = ah
	C = ah
	D = d
	E = g
	F = h
	G = 364
	goto f
aO:
	cc = 362
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aV
	}
	cd = 0
	T = cd
	U = cd
	V = cc
	goto c
aW:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b7 + 1
aX:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b8 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8 + 1
aY:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b9 {
		a6 = ad
		a7 = ac
		a8 = aE
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9 + 1
	a6 = ad
	a7 = ac
	a8 = aE
	goto aj
ai:
	if ab < 4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	eX = m.G1
	eY = m.G26
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, eX+104471, b)
	a = m.M
	goto r
aN:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b3 == 3 {
		goto aW
	}
	ab = b3
	goto ai
aZ:
	a5 = 0
	b4 = 362
	if !(a5 <= ab) {
		T = a5
		U = 0
		V = b4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	b5 = m.G1
	if ab == 1 {
		goto a0
	}
	b6 = 21106
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5 + b6
	e1 = m.G26
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, b5+41674, b+16)
	a = m.M
	T = a5
	U = 0
	V = b4
	goto c
a0:
	b6 = 104795
	goto a1
aV:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto am
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cg
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(e5)+112))
	ae = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if ae == 0 {
		bu = e4 + 21106
		bv = cg
		goto w
	}
	af = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	e6 = m.G1
	if af == 0 {
		bu = e6 + 104795
		bv = 1
		goto w
	}
	ag = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	e7 = m.G1
	if ag == 0 {
		bu = e7 + 21106
		bv = 2
		goto w
	}
	e8 = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	e9 = Fn8792(m, e8, 3)
	a = m.M
	if e9 < 0 {
		bw = f
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		d = ag
		g = af
		h = ae
		goto I
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		d = ag
		g = af
		h = ae
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = ag
	g = af
	h = ae
	goto I
aS:
	ck = 0
	cl = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ck <= cl {
		cm = cl
		goto aT
	}
	B = ck
	C = 0
	D = d
	E = g
	F = h
	G = 363
	goto f
aU:
	cn = b + 112 | 4
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	a9 = fe
a2:
	x = *(*int32)(unsafe.Add(a, uint32(a9)))
	if x == 0 {
		goto a3
	}
	ff = m.G5
	if x != ff {
		goto a4
	}
a3:
	co = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if co != 0 {
		a9 = co
		goto a2
	}
	ba = 0
	L = ba
	n = ba
	o = ba
a5:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[214])))
	bc = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[218])))
	fi = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fh, bc, fi)
	a = m.M
	if ai == cr {
		goto a6
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	q = ai
a8:
	fm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fn = m.G22
	if fm == fn {
		goto a9
	}
	r = 0
	y = q
	aH = cn
	aI = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fp
	cz = 0
	aj = Fn8623(m, y, aH, aI, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	if r == cz {
		goto K
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cA {
		goto K
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cC {
		goto an
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cD
	if cD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	if aj == cE {
		goto L
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cF {
		goto ao
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cG
	if cG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cH
	if n == cH {
		goto M
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto M
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cK {
		goto N
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cL
	if cL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	if o == 0 {
		goto O
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto O
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cN
	if cN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cO
	cP = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[214])))
	bg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[218])))
	fr = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fq, bg, fr)
	a = m.M
	if ak == cO {
		goto ba
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	t = ak
	goto ad
a4:
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cp + 1
bc:
	bb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cq {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cq + 1
bd:
	fg = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	L = x
	n = bb
	o = fg
	goto a5
ba:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto ap
	}
	fH = m.G17
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, de, fI)
	a = m.M
	if fJ != 0 {
		goto be
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = df
	dU = df
	goto ac
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aJ == 0 {
		goto P
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
P:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	aK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aK == cT {
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cU {
		goto Q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cV
	if cV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Q:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bh
	cW = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	fs = m.G13
	aL = 366
	if cW == bh {
		aq = aL
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	s = *(*int32)(unsafe.Add(a, uint32(fs)))
	if z == s {
		goto R
	}
	ft = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	if cX&67108864 == 0 {
		goto bf
	}
	fu = Fn8819(m, z, s)
	a = m.M
	bl = fu
aq:
	if bl == 0 {
		aq = aL
		goto d
	}
R:
	c2 = m.G1
	Fn8637(m, c2+75854, 366, c2+2181)
	a = m.M
	Fn8809(m, aG, b+156, b+148, b+152)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c3 + 1
bg:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fD
	fE = m.G13
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	al = Fn8623(m, fF, b+116, -2147483647, bm)
	a = m.M
	if al == bm {
		goto S
	}
	c4 = 0
	Fn8672(m, al, c4, c4, P)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c5 {
		goto S
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c6
	if c6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
S:
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(am)+92))
	p = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if p == c8 {
		goto bh
	}
	fG = m.G5
	if p != fG {
		goto bi
	}
bh:
	c9 = 0
	if p == c9 {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		goto g
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	if db != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto g
a6:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bj
	}
	fj = m.G17
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cu, fk)
	a = m.M
	if fl == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	bd = Fn8640(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bd
	if bd == 0 {
		goto L
	}
	q = bd
	goto a8
a9:
	N = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cv + 1
bk:
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cw + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	be = 4
	bf = b + 112
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		r = N
		y = O
		aH = bf
		aI = be
		goto J
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		r = N
		y = O
		aH = bf
		aI = be
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = N
	y = O
	aH = bf
	aI = be
	goto J
bf:
	fv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+84))
	if -1 < fw {
		goto h
	}
	if -1 < cX {
		goto h
	}
	fx = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if fx&1073741824 == 0 {
		goto h
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if fy&64 == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if bi == 0 {
		goto bm
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if cY < 1 {
		aq = aL
		goto d
	}
	cZ = cY
	bj = bi + 16
bn:
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fz == s {
		goto R
	}
	c0 = cZ + -1
	if c0 == 0 {
		aq = aL
		goto d
	}
	cZ = c0
	bj = bj + 4
	goto bn
h:
	fB = m.Env.PyErr_GivenExceptionMatches(m, z, s)
	a = m.M
	bl = fB
	goto aq
bm:
	bk = z
bo:
	if bk == 0 {
		goto bp
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bk)+128))
	if c1 != s {
		bk = c1
		goto bo
	}
	goto R
bp:
	fA = m.G19
	bl = base.B2i32(s == fA)
	goto aq
bi:
	bn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dc {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dc + 1
bq:
	an = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if an != 0 {
		goto br
	}
	bo = 0
ar:
	ao = bo
	ap = bn
	dm = p
	goto af
br:
	dd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dd {
		bo = an
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dd + 1
	bo = an
	goto ar
ap:
	bp = Fn8640(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	if bp != 0 {
		t = bp
		goto ad
	}
	dg = d
	dh = g
	di = h
	dj = 371
	goto aG
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
aM:
	R = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	S = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dK + 1
bs:
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dL {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dL + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	br = 4
	bs = b + 112
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		u = R
		A = S
		aR = br
		aS = bs
		goto x
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		u = R
		A = S
		aR = br
		aS = bs
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = R
	A = S
	aR = br
	aS = bs
	goto x
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	d2 = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < d3 {
		at = d2
		W = d
		X = g
		Y = h
		goto i
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = d3 + 1
	at = d4
	W = d
	X = g
	Y = h
	goto i
}
